package handler_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/handler"
	"github.com/cubevlmu/CashewBlog/internal/service"
	"github.com/gin-gonic/gin"
)

func buildInitializedApp(t *testing.T) *handler.AppContainer {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dataDir := t.TempDir()
	uploadsDir := t.TempDir()

	app, err := handler.BuildRouter(config.RuntimeOptions{
		DataDirectory:      dataDir,
		DefaultStorageRoot: uploadsDir,
		ApiPermitsPerMin:   0,
		LoginPermitsPerMin: 20,
		Version:            "test",
	})
	if err != nil {
		t.Fatalf("BuildRouter: %v", err)
	}
	t.Cleanup(func() { app.DB.Close() })

	initPayload := `{"siteName":"SecBlog","siteUrl":"https://sec.example.com","adminName":"Admin","password":"password123","database":{"provider":"sqlite","database":"sec.db"},"security":{"loginPath":"/secret-login"}}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/setup/initialize", strings.NewReader(initPayload))
	req.Header.Set("Content-Type", "application/json")
	app.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("setup initialize failed: %d %s", rec.Code, rec.Body.String())
	}
	return app
}

func loginAdmin(t *testing.T, h http.Handler) ([]*http.Cookie, string) {
	t.Helper()
	recCsrf := httptest.NewRecorder()
	h.ServeHTTP(recCsrf, httptest.NewRequest(http.MethodGet, "/api/admin/csrf", nil))
	var csrfResp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(recCsrf.Body.Bytes(), &csrfResp); err != nil {
		t.Fatalf("csrf decode: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/admin/login", strings.NewReader(`{"password":"password123"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(service.CsrfHeaderName, csrfResp.Token)
	for _, c := range recCsrf.Result().Cookies() {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", rec.Code, rec.Body.String())
	}

	cookies := rec.Result().Cookies()
	var xsrf string
	for _, c := range cookies {
		if c.Name == service.XsrfCookieName {
			xsrf = c.Value
		}
	}
	return cookies, xsrf
}

func TestSetupStatusDoesNotLeakPathsAfterInit(t *testing.T) {
	app := buildInitializedApp(t)

	rec := httptest.NewRecorder()
	app.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/setup/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var status service.SetupStatusDto
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatalf("unmarshal status: %v", err)
	}
	if status.SetupRequired {
		t.Fatal("expected setupRequired=false after init")
	}
	if status.Defaults.StorageRoot != "" || status.Defaults.SqlitePath != "" {
		t.Fatalf("expected internal paths to be omitted after init, got %+v", status.Defaults)
	}

	// Re-running initialize must be rejected with 404.
	recReinit := httptest.NewRecorder()
	reqReinit := httptest.NewRequest(http.MethodPost, "/api/setup/initialize", strings.NewReader(`{}`))
	reqReinit.Header.Set("Content-Type", "application/json")
	app.Handler.ServeHTTP(recReinit, reqReinit)
	if recReinit.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on re-initialize, got %d", recReinit.Code)
	}
}

func TestUploadHardeningAgainstXSS(t *testing.T) {
	app := buildInitializedApp(t)
	cookies, xsrf := loginAdmin(t, app.Handler)

	uploadFile := func(filename string, body []byte) string {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		part, err := w.CreateFormFile("file", filename)
		if err != nil {
			t.Fatalf("CreateFormFile: %v", err)
		}
		_, _ = part.Write(body)
		_ = w.Close()

		req := httptest.NewRequest(http.MethodPost, "/api/admin/media", &buf)
		req.Header.Set("Content-Type", w.FormDataContentType())
		req.Header.Set(service.CsrfHeaderName, xsrf)
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		app.Handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("upload %s failed: %d %s", filename, rec.Code, rec.Body.String())
		}
		var dto service.MediaAssetDto
		if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
			t.Fatalf("decode media dto: %v", err)
		}
		return dto.OriginalUrl
	}

	// HTML attachment must be forced to download with octet-stream + sandbox CSP.
	htmlURL := uploadFile("evil.html", []byte("<html><script>alert(1)</script></html>"))
	recHTML := httptest.NewRecorder()
	app.Handler.ServeHTTP(recHTML, httptest.NewRequest(http.MethodGet, htmlURL, nil))
	if recHTML.Code != http.StatusOK {
		t.Fatalf("GET %s: expected 200, got %d", htmlURL, recHTML.Code)
	}
	if !strings.Contains(recHTML.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("HTML upload missing Content-Disposition: attachment, got %q", recHTML.Header().Get("Content-Disposition"))
	}
	if !strings.HasPrefix(recHTML.Header().Get("Content-Type"), "application/octet-stream") {
		t.Fatalf("HTML upload must be served as application/octet-stream, got %q", recHTML.Header().Get("Content-Type"))
	}
	if !strings.Contains(recHTML.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("HTML upload missing sandbox CSP, got %q", recHTML.Header().Get("Content-Security-Policy"))
	}

	// SVG upload must have sandbox CSP to prevent script execution on blog origin.
	svgURL := uploadFile("icon.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	recSVG := httptest.NewRecorder()
	app.Handler.ServeHTTP(recSVG, httptest.NewRequest(http.MethodGet, svgURL, nil))
	if recSVG.Code != http.StatusOK {
		t.Fatalf("GET %s: expected 200, got %d", svgURL, recSVG.Code)
	}
	if !strings.Contains(recSVG.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("SVG upload missing sandbox CSP, got %q", recSVG.Header().Get("Content-Security-Policy"))
	}

	// Path traversal on /uploads/ must be rejected with 404.
	recTrav := httptest.NewRecorder()
	app.Handler.ServeHTTP(recTrav, httptest.NewRequest(http.MethodGet, "/uploads/../../etc/passwd", nil))
	if recTrav.Code != http.StatusNotFound {
		t.Fatalf("path traversal expected 404, got %d", recTrav.Code)
	}
}

func TestPostgresSslModeHyphenated(t *testing.T) {
	for _, mode := range []string{"disable", "allow", "prefer", "require", "verify-ca", "verifyca", "verify-full", "verifyfull"} {
		dsn, err := config.BuildDatabaseDSN(config.DatabaseConfig{
			Provider: config.PostgresProvider,
			Host:     "localhost",
			Port:     5432,
			Database: "cashew",
			Username: "cashew",
			Password: "secret",
			SslMode:  mode,
		}, t.TempDir())
		if err != nil {
			t.Fatalf("BuildDatabaseDSN(%q) unexpected error: %v", mode, err)
		}
		if !strings.Contains(dsn, "sslmode=") {
			t.Fatalf("BuildDatabaseDSN(%q) missing sslmode in %q", mode, dsn)
		}
	}
}
