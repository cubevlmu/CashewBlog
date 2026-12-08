package middleware

import (
	"encoding/json"
	"net/http"
	"path"
	"strings"

	"github.com/cubevlmu/CashewBlog/internal/config"
)

// SetupGateMiddleware redirects traffic to /setup before first-run initialization completes.
func SetupGateMiddleware(store *config.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := r.URL.Path
			isSetupUI := p == "/setup" || strings.HasPrefix(p, "/setup/")
			isSetupAPI := strings.HasPrefix(p, "/api/setup/")

			if store.IsInitialized() {
				if isSetupUI && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
					w.Header().Set("Cache-Control", "no-store")
					http.Redirect(w, r, "/", http.StatusFound)
					return
				}
				next.ServeHTTP(w, r)
				return
			}

			if isSetupUI || isSetupAPI || p == "/health/live" || isPublicSetupAsset(p) {
				next.ServeHTTP(w, r)
				return
			}

			if strings.HasPrefix(p, "/api/") || p == "/api" {
				w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				w.WriteHeader(http.StatusServiceUnavailable)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"status": http.StatusServiceUnavailable,
					"error":  "setup_required",
					"title":  "Site setup has not been completed yet.",
				})
				return
			}

			if r.Method == http.MethodGet || r.Method == http.MethodHead {
				w.Header().Set("Cache-Control", "no-store")
				http.Redirect(w, r, "/setup", http.StatusFound)
				return
			}

			w.WriteHeader(http.StatusServiceUnavailable)
		})
	}
}

func isPublicSetupAsset(p string) bool {
	if strings.HasPrefix(p, "/assets/") {
		return true
	}
	switch p {
	case "/cashew_logo.png", "/favicon.svg", "/robots.txt":
		return true
	}
	ext := strings.ToLower(path.Ext(p))
	switch ext {
	case ".js", ".css", ".svg", ".png", ".jpg", ".jpeg", ".webp", ".woff", ".woff2", ".ico", ".json", ".map":
		return true
	}
	return false
}
