package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"

	"github.com/cubevlmu/CashewBlog/internal/service"
)

const (
	PublicCSP = "default-src 'self'; script-src 'self' 'unsafe-inline' https://challenges.cloudflare.com https://cdn.jsdelivr.net https://unpkg.com; style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net https://unpkg.com https://fonts.googleapis.com; img-src 'self' data: blob: https: http:; font-src 'self' data: https://cdn.jsdelivr.net https://fonts.gstatic.com; connect-src 'self' https:; frame-src https://challenges.cloudflare.com https:; base-uri 'self'; form-action 'self'; frame-ancestors 'self'"
	AdminCSP  = "default-src 'self'; script-src 'self' 'unsafe-inline' https://challenges.cloudflare.com; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob: https: http:; font-src 'self' data:; connect-src 'self' https://challenges.cloudflare.com; frame-src https://challenges.cloudflare.com; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"
)

func ApplyBaseSecurityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("X-Frame-Options", "SAMEORIGIN")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
}

func ApplyAdminSecurityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Security-Policy", AdminCSP)
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Robots-Tag", "noindex, nofollow")
	h.Set("Cache-Control", "no-store")
}

func ClientIP(r *http.Request) string {
	if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
		if ip := net.ParseIP(cf); ip != nil {
			return ip.String()
		}
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			candidate := strings.TrimSpace(parts[0])
			if ip := net.ParseIP(candidate); ip != nil {
				return ip.String()
			}
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		if ip := net.ParseIP(xri); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown"
}

func IsSuspiciousProbe(rawPath, rawQuery string) bool {
	p := strings.ToLower(rawPath)
	q := strings.ToLower(rawQuery)

	if strings.Contains(p, "..") || strings.Contains(p, "\x00") || strings.Contains(q, "<script") {
		return true
	}

	probePrefixes := []string{
		"/.env",
		"/.git",
		"/.svn",
		"/.hg",
		"/.ds_store",
		"/.htaccess",
		"/.htpasswd",
		"/wp-admin",
		"/wp-login",
		"/wp-content",
		"/wp-includes",
		"/xmlrpc.php",
		"/phpmyadmin",
		"/adminer",
		"/cgi-bin",
		"/vendor/phpunit",
		"/actuator",
		"/config.json",
		"/appsettings",
	}
	for _, prefix := range probePrefixes {
		if strings.HasPrefix(p, prefix) || strings.Contains(p, "/.."+prefix) {
			return true
		}
	}

	probeExts := []string{".env", ".sql", ".bak", ".old", ".tar.gz", ".php", ".asp", ".aspx"}
	for _, ext := range probeExts {
		if strings.HasSuffix(p, ext) {
			return true
		}
	}
	return false
}

// SecurityMiddleware applies baseline security headers and blocks common scanner probes.
func SecurityMiddleware(alerts *service.SecurityAlertRecorder) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ApplyBaseSecurityHeaders(w)
			if IsSuspiciousProbe(r.URL.Path, r.URL.RawQuery) {
				if alerts != nil {
					ip := ClientIP(r)
					path := r.URL.Path
					go alerts.Record(context.Background(), "scanner_probe", "Warning", ip, path, "Blocked suspicious probe request")
				}
				w.Header().Set("Cache-Control", "no-store")
				w.WriteHeader(http.StatusNotFound)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
