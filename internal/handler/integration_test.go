package handler_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/handler"
	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func makeTestPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: 120, G: 180, B: 220, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

type testClient struct {
	t      *testing.T
	client *http.Client
	base   string
	csrf   string
}

func newTestClient(t *testing.T, base string) *testClient {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar: %v", err)
	}
	client := &http.Client{
		Jar: jar,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return &testClient{t: t, client: client, base: base}
}

func (tc *testClient) do(method, path string, body any) (*http.Response, []byte) {
	tc.t.Helper()
	var r io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			tc.t.Fatalf("marshal %s %s: %v", method, path, err)
		}
		r = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, tc.base+path, r)
	if err != nil {
		tc.t.Fatalf("NewRequest %s %s: %v", method, path, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tc.csrf != "" && method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("X-XSRF-TOKEN", tc.csrf)
	}
	resp, err := tc.client.Do(req)
	if err != nil {
		tc.t.Fatalf("Do %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		tc.t.Fatalf("ReadAll %s %s: %v", method, path, err)
	}
	return resp, data
}

func (tc *testClient) refreshCSRF() {
	resp, data := tc.do(http.MethodGet, "/api/admin/csrf", nil)
	if resp.StatusCode != http.StatusOK {
		tc.t.Fatalf("GET /api/admin/csrf -> %d: %s", resp.StatusCode, string(data))
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(data, &out); err != nil || out.Token == "" {
		tc.t.Fatalf("invalid csrf payload: %s", string(data))
	}
	tc.csrf = out.Token
}

func TestEndToEndBlogLifecycle(t *testing.T) {
	dir := t.TempDir()
	sqlitePath := filepath.Join(dir, "cashew.db")
	uploadsDir := filepath.Join(dir, "uploads")

	app, err := handler.BuildRouter(config.RuntimeOptions{
		ListenAddr:    ":0",
		DataDirectory: dir,
		Version:       "test-e2e",
	})
	if err != nil {
		t.Fatalf("BuildRouter: %v", err)
	}
	defer app.DB.Close()

	srv := httptest.NewServer(app.Handler)
	defer srv.Close()

	tc := newTestClient(t, srv.URL)

	// 1. Pre-setup behavior
	resp, data := tc.do(http.MethodGet, "/api/setup/status", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"setupRequired":true`) {
		t.Fatalf("unexpected setup status: %d %s", resp.StatusCode, string(data))
	}

	resp, _ = tc.do(http.MethodGet, "/", nil)
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "/setup" {
		t.Fatalf("expected 302 -> /setup before init, got %d (%s)", resp.StatusCode, resp.Header.Get("Location"))
	}

	resp, _ = tc.do(http.MethodGet, "/api/posts", nil)
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on /api/posts pre-setup, got %d", resp.StatusCode)
	}

	resp, _ = tc.do(http.MethodGet, "/setup", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on /setup, got %d", resp.StatusCode)
	}

	// Probe blocking
	resp, _ = tc.do(http.MethodGet, "/.env", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 on /.env probe, got %d", resp.StatusCode)
	}

	// 2. Test SQLite database + initialize with secret login path
	resp, data = tc.do(http.MethodPost, "/api/setup/database/test", map[string]any{
		"provider": "sqlite",
		"database": sqlitePath,
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"ok":true`) {
		t.Fatalf("sqlite db test failed: %d %s", resp.StatusCode, string(data))
	}

	resp, data = tc.do(http.MethodPost, "/api/setup/initialize", map[string]any{
		"siteName":  "Cashew Test Blog",
		"siteUrl":   srv.URL,
		"adminName": "Cashew Admin",
		"timezone":  "Asia/Shanghai",
		"password":  "super-secure-password-123",
		"database": map[string]any{
			"provider": "sqlite",
			"database": sqlitePath,
		},
		"storage": map[string]any{
			"root":           uploadsDir,
			"maxUploadBytes": 10 * 1024 * 1024,
		},
		"security": map[string]any{
			"loginPath": "/secret-entrance",
		},
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"redirectTo":"/secret-entrance"`) {
		t.Fatalf("setup initialize failed: %d %s", resp.StatusCode, string(data))
	}

	// 3. Post-setup SetupGate & AdminEntrance checks
	resp, _ = tc.do(http.MethodGet, "/setup", nil)
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "/" {
		t.Fatalf("expected /setup to redirect to / after init, got %d", resp.StatusCode)
	}

	// Visiting /admin/login directly without entrance cookie should hide behind 404
	resp, _ = tc.do(http.MethodGet, "/admin/login", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected hidden /admin/login to return 404, got %d", resp.StatusCode)
	}

	// Visiting /secret-entrance mints entrance cookie and serves admin.html
	resp, data = tc.do(http.MethodGet, "/secret-entrance", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "CashewBlog") {
		t.Fatalf("expected 200 on secret entrance, got %d", resp.StatusCode)
	}
	if csp := resp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatalf("expected AdminCSP header, got %q", csp)
	}

	// CSRF enforcement before login
	resp, data = tc.do(http.MethodPost, "/api/admin/login", map[string]any{"password": "super-secure-password-123"})
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(data), `"csrf_invalid"`) {
		t.Fatalf("expected 400 csrf_invalid without CSRF token, got %d %s", resp.StatusCode, string(data))
	}

	tc.refreshCSRF()

	// Auth enforcement on protected endpoints
	resp, _ = tc.do(http.MethodPost, "/api/admin/posts", map[string]any{"title": "Unauth", "contentMarkdown": "x"})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 unauth, got %d", resp.StatusCode)
	}

	// Wrong password
	resp, data = tc.do(http.MethodPost, "/api/admin/login", map[string]any{"password": "wrong-password"})
	if resp.StatusCode != http.StatusUnauthorized || !strings.Contains(string(data), `"invalid_credentials"`) {
		t.Fatalf("expected 401 invalid_credentials, got %d %s", resp.StatusCode, string(data))
	}

	// Correct login
	resp, data = tc.do(http.MethodPost, "/api/admin/login", map[string]any{"password": "super-secure-password-123"})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"authenticated":true`) {
		t.Fatalf("expected login success, got %d %s", resp.StatusCode, string(data))
	}
	tc.refreshCSRF()

	// 4. Category + Media Upload + Reference protection
	resp, data = tc.do(http.MethodPost, "/api/admin/categories", map[string]any{"name": "Engineering"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create category -> %d %s", resp.StatusCode, string(data))
	}
	var catOut struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
	}
	_ = json.Unmarshal(data, &catOut)

	// Upload PNG media
	var mbuf bytes.Buffer
	mw := multipart.NewWriter(&mbuf)
	fw, err := mw.CreateFormFile("file", "sample.png")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	_, _ = fw.Write(makeTestPNG(t))
	_ = mw.WriteField("altText", "Sample Diagram")
	_ = mw.Close()

	upReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/admin/media", &mbuf)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upReq.Header.Set("X-XSRF-TOKEN", tc.csrf)
	upResp, err := tc.client.Do(upReq)
	if err != nil {
		t.Fatalf("upload media: %v", err)
	}
	upBytes, _ := io.ReadAll(upResp.Body)
	upResp.Body.Close()
	if upResp.StatusCode != http.StatusCreated {
		t.Fatalf("upload media -> %d %s", upResp.StatusCode, string(upBytes))
	}
	var mediaOut struct {
		ID  string `json:"id"`
		Url string `json:"url"`
	}
	_ = json.Unmarshal(upBytes, &mediaOut)
	if mediaOut.ID == "" || !strings.HasPrefix(mediaOut.Url, "/uploads/") {
		t.Fatalf("unexpected media response: %s", string(upBytes))
	}

	// Verify /uploads/* serves the uploaded asset
	resp, data = tc.do(http.MethodGet, mediaOut.Url, nil)
	if resp.StatusCode != http.StatusOK || len(data) == 0 {
		t.Fatalf("GET %s failed: %d", mediaOut.Url, resp.StatusCode)
	}

	// 5. Create + Publish Post with media reference
	resp, data = tc.do(http.MethodPost, "/api/admin/posts", map[string]any{
		"title":           "Go Rewrite Architecture",
		"slug":            "go-rewrite-architecture",
		"description":     "Single binary blog backend with Gin and GORM.",
		"categoryId":      catOut.ID,
		"tags":            []string{"Go", "Gin"},
		"coverMediaId":    mediaOut.ID,
		"contentMarkdown": "# Intro\n\nCashewBlog runs on **Go** now! ![img](" + mediaOut.Url + ")",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create post -> %d %s", resp.StatusCode, string(data))
	}
	var postOut struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
	}
	_ = json.Unmarshal(data, &postOut)

	resp, data = tc.do(http.MethodPost, "/api/admin/posts/"+postOut.ID+"/publish", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"status":"published"`) {
		t.Fatalf("publish post -> %d %s", resp.StatusCode, string(data))
	}

	// Referenced media delete should be rejected with 409 media_in_use
	resp, data = tc.do(http.MethodDelete, "/api/admin/media/"+mediaOut.ID, nil)
	if resp.StatusCode != http.StatusConflict || !strings.Contains(string(data), `"media_in_use"`) {
		t.Fatalf("expected 409 media_in_use, got %d %s", resp.StatusCode, string(data))
	}

	// 6. Custom Page
	resp, data = tc.do(http.MethodPost, "/api/admin/pages", map[string]any{
		"title":       "About",
		"slug":        "about",
		"layout":      "default",
		"contentHtml": "<p>About CashewBlog</p><script>alert(1)</script>",
	})
	if resp.StatusCode != http.StatusCreated || strings.Contains(string(data), "<script") {
		t.Fatalf("create custom page failed or leaked script: %d %s", resp.StatusCode, string(data))
	}

	// 7. Public API + View Dedupe + Search + RSS/Sitemap/Robots + SEO Meta Injection
	resp, data = tc.do(http.MethodGet, "/api/posts", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"go-rewrite-architecture"`) {
		t.Fatalf("GET /api/posts -> %d %s", resp.StatusCode, string(data))
	}

	resp, data = tc.do(http.MethodPost, "/api/posts/go-rewrite-architecture/view", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"counted":true`) {
		t.Fatalf("first view expected counted:true, got %d %s", resp.StatusCode, string(data))
	}
	resp, data = tc.do(http.MethodPost, "/api/posts/go-rewrite-architecture/view", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"counted":false`) {
		t.Fatalf("second view expected dedupe counted:false, got %d %s", resp.StatusCode, string(data))
	}

	resp, data = tc.do(http.MethodGet, "/api/search?q=CashewBlog", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"totalItems":1`) {
		t.Fatalf("search failed: %d %s", resp.StatusCode, string(data))
	}

	// Bootstrap ETag & 304 check
	resp, _ = tc.do(http.MethodGet, "/api/site/bootstrap", nil)
	etag := resp.Header.Get("ETag")
	if resp.StatusCode != http.StatusOK || etag == "" {
		t.Fatalf("bootstrap failed: %d etag=%q", resp.StatusCode, etag)
	}
	req304, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/site/bootstrap", nil)
	req304.Header.Set("If-None-Match", etag)
	resp304, err := tc.client.Do(req304)
	if err != nil || resp304.StatusCode != http.StatusNotModified {
		t.Fatalf("expected 304 on ETag match, got %v %v", resp304, err)
	}
	resp304.Body.Close()

	// RSS, Sitemap, Robots
	resp, data = tc.do(http.MethodGet, "/rss.xml", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "Go Rewrite Architecture") {
		t.Fatalf("GET /rss.xml -> %d %s", resp.StatusCode, string(data))
	}
	resp, data = tc.do(http.MethodGet, "/sitemap.xml", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "/posts/go-rewrite-architecture") {
		t.Fatalf("GET /sitemap.xml -> %d %s", resp.StatusCode, string(data))
	}
	resp, data = tc.do(http.MethodGet, "/robots.txt", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "Disallow: /admin/") {
		t.Fatalf("GET /robots.txt -> %d %s", resp.StatusCode, string(data))
	}

	// SPA SEO meta injection on post page
	resp, data = tc.do(http.MethodGet, "/posts/go-rewrite-architecture", nil)
	htmlStr := string(data)
	if resp.StatusCode != http.StatusOK || !strings.Contains(htmlStr, "<title>Go Rewrite Architecture - Cashew Test Blog</title>") || !strings.Contains(htmlStr, `property="og:type" content="article"`) {
		t.Fatalf("SPA SEO meta injection failed on /posts/go-rewrite-architecture: status=%d html=%s", resp.StatusCode, htmlStr)
	}

	// Export posts ZIP
	resp, data = tc.do(http.MethodGet, "/api/admin/export/posts", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("export posts failed: %d", resp.StatusCode)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(zr.File) < 2 {
		t.Fatalf("expected valid zip with >= 2 entries, err=%v count=%d", err, len(zr.File))
	}

	// Category & tag filtering + custom page + analytics + media refs
	resp, data = tc.do(http.MethodGet, "/api/categories/engineering/posts", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"go-rewrite-architecture"`) {
		t.Fatalf("category posts failed: %d %s", resp.StatusCode, string(data))
	}
	resp, data = tc.do(http.MethodGet, "/api/tags/go/posts", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"go-rewrite-architecture"`) {
		t.Fatalf("tag posts failed: %d %s", resp.StatusCode, string(data))
	}
	resp, data = tc.do(http.MethodGet, "/about", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "<title>About - Cashew Test Blog</title>") {
		t.Fatalf("custom page SEO meta failed: %d %s", resp.StatusCode, string(data))
	}
	resp, data = tc.do(http.MethodGet, "/api/admin/media/"+mediaOut.ID+"/references", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "go-rewrite-architecture") {
		t.Fatalf("media references failed: %d %s", resp.StatusCode, string(data))
	}
	resp, data = tc.do(http.MethodGet, "/api/admin/analytics/overview", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"totalViews":1`) {
		t.Fatalf("analytics overview failed: %d %s", resp.StatusCode, string(data))
	}

	// System health & unknown API 404 JSON
	resp, data = tc.do(http.MethodGet, "/api/admin/system/health", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"healthy":true`) {
		t.Fatalf("system health failed: %d %s", resp.StatusCode, string(data))
	}
	resp, data = tc.do(http.MethodGet, "/api/does-not-exist", nil)
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(string(data), `"not_found"`) {
		t.Fatalf("expected 404 JSON for unknown /api route, got %d %s", resp.StatusCode, string(data))
	}

	// Custom SEO settings & server-side meta/twitter/canonical/sitemap/robots verification
	seoPatch := map[string]any{
		"seo": map[string]any{
			"titleSeparator":     " | ",
			"defaultDescription": "Default fallback SEO description",
			"keywords":           []string{"go", "sqlite", "seo"},
			"ogImage":            mediaOut.Url,
			"twitterHandle":      "cashewblog",
			"extraRobots":        "Disallow: /private-preview/",
		},
	}
	resp, data = tc.do(http.MethodPut, "/api/admin/settings", seoPatch)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT /api/admin/settings (seo) -> %d %s", resp.StatusCode, string(data))
	}

	// Home page should include defaultDescription, keywords, og:image, canonical, twitter cards
	resp, data = tc.do(http.MethodGet, "/", nil)
	homeHTML := string(data)
	for _, want := range []string{
		`<title>Cashew Test Blog</title>`,
		`<meta name="description" content="Default fallback SEO description" />`,
		`<meta name="keywords" content="go, sqlite, seo" />`,
		`<link rel="canonical" href="` + srv.URL + `/" />`,
		`<meta property="og:image" content="` + srv.URL + mediaOut.Url + `" />`,
		`<meta name="twitter:card" content="summary_large_image" />`,
		`<meta name="twitter:site" content="@cashewblog" />`,
	} {
		if !strings.Contains(homeHTML, want) {
			t.Fatalf("home SEO missing %q in:\n%s", want, homeHTML)
		}
	}

	// Archive page should use custom titleSeparator (" | ")
	resp, data = tc.do(http.MethodGet, "/archive", nil)
	if !strings.Contains(string(data), "<title>归档 | Cashew Test Blog</title>") {
		t.Fatalf("expected custom separator on /archive, got:\n%s", string(data))
	}

	// Post detail should include article OG tags, published_time, modified_time, and custom separator
	resp, data = tc.do(http.MethodGet, "/posts/go-rewrite-architecture", nil)
	postHTML := string(data)
	for _, want := range []string{
		`<title>Go Rewrite Architecture | Cashew Test Blog</title>`,
		`<meta property="og:type" content="article" />`,
		`<meta property="article:published_time"`,
		`<meta property="article:modified_time"`,
		`<meta name="twitter:title" content="Go Rewrite Architecture | Cashew Test Blog" />`,
	} {
		if !strings.Contains(postHTML, want) {
			t.Fatalf("post SEO missing %q in:\n%s", want, postHTML)
		}
	}

	// Robots.txt should include extraRobots and Sitemap link
	resp, data = tc.do(http.MethodGet, "/robots.txt", nil)
	robots := string(data)
	if !strings.Contains(robots, "Disallow: /private-preview/") || !strings.Contains(robots, "Sitemap: "+srv.URL+"/sitemap.xml") {
		t.Fatalf("robots.txt unexpected:\n%s", robots)
	}
}
