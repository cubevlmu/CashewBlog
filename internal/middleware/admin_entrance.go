package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/service"
)

const HiddenAdminPlaceholderPath = "/__cashewblog_admin_hidden"

// AdminEntranceMiddleware maps a custom secret login path onto /admin/login and hides /admin/*
// behind a 404 page unless the visitor holds a valid entrance or session cookie.
func AdminEntranceMiddleware(store *config.Store, alerts *service.SecurityAlertRecorder) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !store.IsInitialized() {
				next.ServeHTTP(w, r)
				return
			}

			cfg := store.Current()
			loginPath := "/admin/login"
			if cfg != nil {
				loginPath = cfg.Admin.EffectiveLoginPath()
			}
			if loginPath == "/admin/login" {
				next.ServeHTTP(w, r)
				return
			}

			reqPath := strings.TrimRight(r.URL.Path, "/")
			if reqPath == "" {
				reqPath = "/"
			}
			target := strings.TrimRight(loginPath, "/")

			// Visiting the secret entrance path mints an entrance cookie and serves /admin/login.
			if strings.EqualFold(reqPath, target) && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
				now := time.Now().UTC()
				if tok, err := service.SignEntranceToken(store, loginPath, now); err == nil {
					http.SetCookie(w, &http.Cookie{
						Name:     service.EntranceCookieName,
						Value:    tok,
						Path:     "/admin",
						MaxAge:   int((12 * time.Hour).Seconds()),
						HttpOnly: true,
						Secure:   service.IsHTTPS(r),
						SameSite: http.SameSiteLaxMode,
					})
				}
				r2 := r.Clone(r.Context())
				u := *r.URL
				u.Path = "/admin/login"
				u.RawPath = ""
				r2.URL = &u
				next.ServeHTTP(w, r2)
				return
			}

			// Protect /admin HTML routes when hidden entrance is active.
			if reqPath == "/admin" || strings.HasPrefix(reqPath, "/admin/") {
				if strings.HasPrefix(reqPath, "/admin/assets/") {
					next.ServeHTTP(w, r)
					return
				}
				now := time.Now().UTC()
				hasSession := false
				if c, err := r.Cookie(service.AuthCookieName); err == nil {
					_, hasSession = service.VerifySessionToken(store, c.Value, now)
				}
				hasEntrance := false
				if c, err := r.Cookie(service.EntranceCookieName); err == nil {
					hasEntrance = service.VerifyEntranceToken(store, c.Value, now)
				}

				if !hasSession && !hasEntrance {
					if alerts != nil && (reqPath == "/admin" || reqPath == "/admin/login") {
						ip := ClientIP(r)
						p := r.URL.Path
						go alerts.Record(context.Background(), "hidden_admin_probe", "Warning", ip, p, "Unauthorized direct request to hidden admin route")
					}
					r2 := r.Clone(r.Context())
					u := *r.URL
					u.Path = HiddenAdminPlaceholderPath
					u.RawPath = ""
					r2.URL = &u
					next.ServeHTTP(w, r2)
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}
