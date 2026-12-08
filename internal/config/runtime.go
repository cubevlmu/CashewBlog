package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// RuntimeOptions holds process-level paths, bind address, and limits resolved from env vars.
type RuntimeOptions struct {
	ListenAddr         string
	DataDirectory      string
	DefaultStorageRoot string
	WebDistDir         string
	TrustedProxies     []string
	LoginPermitsPerMin int
	ApiPermitsPerMin   int
	BackgroundJobs     bool
	Version            string
}

func ResolveRuntimeOptions(version string) RuntimeOptions {
	inContainer := strings.EqualFold(os.Getenv("DOTNET_RUNNING_IN_CONTAINER"), "true") ||
		strings.EqualFold(os.Getenv("CASHEWBLOG_IN_CONTAINER"), "true")

	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}

	dataDir := envOrDefault("CASHEWBLOG_DATA_DIR", "")
	if dataDir == "" {
		if inContainer {
			dataDir = "/data"
		} else {
			dataDir = "data"
		}
	}
	if !filepath.IsAbs(dataDir) {
		dataDir = filepath.Join(cwd, dataDir)
	}
	dataDir = filepath.Clean(dataDir)

	uploadsDir := envOrDefault("CASHEWBLOG_UPLOADS_DIR", "")
	if uploadsDir == "" {
		if inContainer {
			uploadsDir = "/uploads"
		} else {
			uploadsDir = "uploads"
		}
	}
	if !filepath.IsAbs(uploadsDir) {
		uploadsDir = filepath.Join(cwd, uploadsDir)
	}
	uploadsDir = filepath.Clean(uploadsDir)

	addr := envOrDefault("CASHEWBLOG_ADDR", "")
	if addr == "" {
		port := envOrDefault("CASHEWBLOG_PORT", "8080")
		addr = ":" + port
	}

	var proxies []string
	if raw := strings.TrimSpace(os.Getenv("CASHEWBLOG_TRUSTED_PROXIES")); raw != "" {
		for _, part := range strings.FieldsFunc(raw, func(r rune) bool {
			return r == ',' || r == ';' || r == ' '
		}) {
			if s := strings.TrimSpace(part); s != "" {
				proxies = append(proxies, s)
			}
		}
	}

	loginPermits := 5
	if v, err := strconv.Atoi(strings.TrimSpace(os.Getenv("CASHEWBLOG_LOGIN_RATE_LIMIT"))); err == nil && v > 0 {
		loginPermits = v
	}

	apiPermits := 300
	if v, err := strconv.Atoi(strings.TrimSpace(os.Getenv("CASHEWBLOG_API_RATE_LIMIT"))); err == nil && v >= 0 {
		apiPermits = v
	}

	bgJobs := true
	if raw := strings.TrimSpace(os.Getenv("CASHEWBLOG_BACKGROUND_JOBS")); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			bgJobs = parsed
		}
	}

	return RuntimeOptions{
		ListenAddr:         addr,
		DataDirectory:      dataDir,
		DefaultStorageRoot: uploadsDir,
		WebDistDir:         strings.TrimSpace(os.Getenv("CASHEWBLOG_WEB_DIST_DIR")),
		TrustedProxies:     proxies,
		LoginPermitsPerMin: loginPermits,
		ApiPermitsPerMin:   apiPermits,
		BackgroundJobs:     bgJobs,
		Version:            version,
	}
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
