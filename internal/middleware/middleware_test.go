package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/service"
	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func newTestStore(t *testing.T, initialized bool, loginPath string) *config.Store {
	t.Helper()
	dir := t.TempDir()
	opts := config.RuntimeOptions{
		DataDirectory:      dir,
		DefaultStorageRoot: dir + "/uploads",
	}
	store, err := config.NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if initialized {
		hash, err := service.HashPassword("super-secret-password")
		if err != nil {
			t.Fatalf("HashPassword: %v", err)
		}
		if err := store.Save(config.AppConfig{
			ConfigVersion: 1,
			Admin: config.AdminConfig{
				PasswordHash: hash,
				LoginPath:    loginPath,
			},
			Database: config.DatabaseConfig{
				Provider: config.SqliteProvider,
				Database: "test.db",
			},
		}); err != nil {
			t.Fatalf("Save config: %v", err)
		}
	}
	return store
}

func TestClientIPTrustedProxies(t *testing.T) {
	t.Cleanup(func() { SetTrustedProxies(nil) })

	// Default (no trusted proxies): forwarded headers must be ignored to prevent spoofing.
	SetTrustedProxies(nil)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.10:54321"
	req.Header.Set("CF-Connecting-IP", "1.2.3.4")
	req.Header.Set("X-Forwarded-For", "5.6.7.8")
	req.Header.Set("X-Real-IP", "9.9.9.9")
	if got := ClientIP(req); got != "203.0.113.10" {
		t.Fatalf("expected peer IP 203.0.113.10 when no trusted proxies, got %q", got)
	}

	// Untrusted peer even when trusted proxies are configured.
	SetTrustedProxies([]string{"127.0.0.1", "10.0.0.0/8"})
	if got := ClientIP(req); got != "203.0.113.10" {
		t.Fatalf("expected peer IP 203.0.113.10 for untrusted peer, got %q", got)
	}

	// Trusted proxy peer: honors CF-Connecting-IP.
	reqProxy := httptest.NewRequest(http.MethodGet, "/", nil)
	reqProxy.RemoteAddr = "10.0.0.5:443"
	reqProxy.Header.Set("CF-Connecting-IP", "198.51.100.42")
	if got := ClientIP(reqProxy); got != "198.51.100.42" {
		t.Fatalf("expected CF-Connecting-IP 198.51.100.42, got %q", got)
	}

	// Trusted proxy peer with XFF chain: picks right-most untrusted IP.
	reqXFF := httptest.NewRequest(http.MethodGet, "/", nil)
	reqXFF.RemoteAddr = "127.0.0.1:8080"
	reqXFF.Header.Set("X-Forwarded-For", "1.1.1.1, 198.51.100.77, 10.0.0.2")
	if got := ClientIP(reqXFF); got != "198.51.100.77" {
		t.Fatalf("expected right-most untrusted XFF 198.51.100.77, got %q", got)
	}
}

func TestSecurityMiddlewareProbesAndHeaders(t *testing.T) {
	handler := SecurityMiddleware(nil)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, p := range []string{"/.env", "/.git/config", "/wp-admin/install.php", "/foo/../bar", "/shell.php"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, p, nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("probe %q: expected 404, got %d", p, rec.Code)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("probe %q: missing nosniff header", p)
		}
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/posts/hello-world", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("normal route: expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Fatalf("normal route: expected X-Frame-Options SAMEORIGIN")
	}
}

func TestFixedWindowRateLimiter(t *testing.T) {
	rl := NewRateLimiter(2, time.Minute)
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

	if ok, _ := rl.Allow("1.2.3.4", now); !ok {
		t.Fatal("1st request should be allowed")
	}
	if ok, _ := rl.Allow("1.2.3.4", now.Add(time.Second)); !ok {
		t.Fatal("2nd request should be allowed")
	}
	if ok, retry := rl.Allow("1.2.3.4", now.Add(2*time.Second)); ok || retry <= 0 {
		t.Fatalf("3rd request should be blocked with positive retry, got ok=%v retry=%d", ok, retry)
	}
	if ok, _ := rl.Allow("1.2.3.4", now.Add(time.Minute+time.Second)); !ok {
		t.Fatal("request after window reset should be allowed")
	}
}

func TestSetupGateMiddleware(t *testing.T) {
	uninitStore := newTestStore(t, false, "")
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mw := SetupGateMiddleware(uninitStore)(okHandler)

	// Before init: "/" redirects to /setup, "/api/posts" returns 503, "/setup" and "/api/setup/status" pass.
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/setup" {
		t.Fatalf("expected redirect to /setup, got %d %q", rec.Code, rec.Header().Get("Location"))
	}

	rec = httptest.NewRecorder()
	mw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/posts", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 for /api/posts before init, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	mw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/setup", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /setup before init, got %d", rec.Code)
	}

	// After init: "/setup" redirects to "/".
	initStore := newTestStore(t, true, "/admin/login")
	mwInit := SetupGateMiddleware(initStore)(okHandler)
	rec = httptest.NewRecorder()
	mwInit.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/setup", nil))
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/" {
		t.Fatalf("expected /setup to redirect to / after init, got %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestAdminEntranceMiddleware(t *testing.T) {
	store := newTestStore(t, true, "/secret-door")
	var seenPath string
	mw := AdminEntranceMiddleware(store, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))

	// Direct /admin/login without cookie must be masked.
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/login", nil))
	if seenPath != HiddenAdminPlaceholderPath {
		t.Fatalf("expected hidden placeholder path, got %q", seenPath)
	}

	// Visiting secret entrance mints entrance cookie and rewrites to /admin/login.
	rec = httptest.NewRecorder()
	mw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/secret-door", nil))
	if seenPath != "/admin/login" {
		t.Fatalf("expected /admin/login rewrite, got %q", seenPath)
	}
	var entranceCookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == service.EntranceCookieName {
			entranceCookie = c
		}
	}
	if entranceCookie == nil {
		t.Fatal("expected entrance cookie to be set")
	}

	// Subsequent request to /admin/login with entrance cookie is allowed through.
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/login", nil)
	req.AddCookie(entranceCookie)
	mw.ServeHTTP(rec, req)
	if seenPath != "/admin/login" {
		t.Fatalf("expected /admin/login with entrance cookie, got %q", seenPath)
	}
}

func TestCsrfMiddleware(t *testing.T) {
	r := gin.New()
	r.Use(CsrfMiddleware())
	r.GET("/csrf", func(c *gin.Context) {
		tok := service.IssueCSRFCookies(c.Writer, c.Request)
		c.String(http.StatusOK, tok)
	})
	r.POST("/action", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// POST without CSRF tokens must fail with 400.
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/action", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 without CSRF tokens, got %d", rec.Code)
	}

	// Obtain CSRF cookies and token.
	recGet := httptest.NewRecorder()
	r.ServeHTTP(recGet, httptest.NewRequest(http.MethodGet, "/csrf", nil))
	tok := recGet.Body.String()
	cookies := recGet.Result().Cookies()

	// POST with matching cookies + header succeeds.
	recPost := httptest.NewRecorder()
	reqPost := httptest.NewRequest(http.MethodPost, "/action", nil)
	for _, c := range cookies {
		reqPost.AddCookie(c)
	}
	reqPost.Header.Set(service.CsrfHeaderName, tok)
	r.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid CSRF tokens, got %d", recPost.Code)
	}
}
