package service

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/db"
	"github.com/cubevlmu/CashewBlog/internal/model"
)

const DefaultTimezone = "Asia/Shanghai"

type SetupDefaultsDto struct {
	StorageRoot    string `json:"storageRoot"`
	MaxUploadBytes int64  `json:"maxUploadBytes"`
	Timezone       string `json:"timezone"`
	DatabasePort   int    `json:"databasePort"`
	SslMode        string `json:"sslMode"`
	SqlitePath     string `json:"sqlitePath"`
}

type SetupStatusDto struct {
	SetupRequired bool             `json:"setupRequired"`
	Defaults      SetupDefaultsDto `json:"defaults"`
}

type DatabaseTestRequest struct {
	Provider *string `json:"provider"`
	Host     *string `json:"host"`
	Port     *int    `json:"port"`
	Database string  `json:"database"`
	Username *string `json:"username"`
	Password *string `json:"password"`
	SslMode  *string `json:"sslMode"`
}

type DatabaseTestResult struct {
	Ok               bool    `json:"ok"`
	Code             string  `json:"code"`
	Message          *string `json:"message"`
	ServerVersion    *string `json:"serverVersion"`
	TrigramAvailable *bool   `json:"trigramAvailable"`
}

type SetupStorageRequest struct {
	Root           *string `json:"root"`
	MaxUploadBytes *int64  `json:"maxUploadBytes"`
}

type SetupSecurityRequest struct {
	LoginPath          *string `json:"loginPath"`
	TurnstileSiteKey   *string `json:"turnstileSiteKey"`
	TurnstileSecretKey *string `json:"turnstileSecretKey"`
	TurnstileToken     *string `json:"turnstileToken"`
}

type InitializeRequest struct {
	SiteName string                `json:"siteName"`
	SiteUrl  string                `json:"siteUrl"`
	AdminName string               `json:"adminName"`
	Timezone *string               `json:"timezone"`
	Password string                `json:"password"`
	Database DatabaseTestRequest   `json:"database"`
	Storage  *SetupStorageRequest  `json:"storage"`
	Security *SetupSecurityRequest `json:"security"`
}

type InitializeResult struct {
	Initialized bool   `json:"initialized"`
	RedirectTo  string `json:"redirectTo"`
}

type SetupService struct {
	store     *config.Store
	dbm       *db.Manager
	turnstile *TurnstileVerifier
	cache     *PublicCache
	initMu    sync.Mutex
}

func NewSetupService(store *config.Store, dbm *db.Manager, turnstile *TurnstileVerifier, cache *PublicCache) *SetupService {
	return &SetupService{
		store:     store,
		dbm:       dbm,
		turnstile: turnstile,
		cache:     cache,
	}
}

func (s *SetupService) GetStatus() SetupStatusDto {
	if s.store.IsInitialized() {
		return SetupStatusDto{
			SetupRequired: false,
		}
	}
	return SetupStatusDto{
		SetupRequired: true,
		Defaults: SetupDefaultsDto{
			StorageRoot:    s.store.ResolveStorageRoot(""),
			MaxUploadBytes: config.DefaultMaxUploadBytes,
			Timezone:       DefaultTimezone,
			DatabasePort:   5432,
			SslMode:        "Prefer",
			SqlitePath:     filepath.Join(s.store.DataDirectory(), "cashewblog.db"),
		},
	}
}

func (s *SetupService) TestDatabase(ctx context.Context, req DatabaseTestRequest) DatabaseTestResult {
	dbCfg, errMsg := toDatabaseConfig(&req)
	if errMsg != "" {
		return dbTestFail("invalid_input", errMsg)
	}

	gdb, isSqlite, err := db.Open(dbCfg, s.store.DataDirectory())
	if err != nil {
		return classifyDBError(err, dbCfg)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		return dbTestFail("error", err.Error())
	}
	defer sqlDB.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	if isSqlite {
		var ver string
		if err := sqlDB.QueryRowContext(pingCtx, "SELECT sqlite_version()").Scan(&ver); err != nil {
			return dbTestFail("error", err.Error())
		}
		trigram := true
		msg := "SQLite " + ver + " ready."
		return DatabaseTestResult{
			Ok:               true,
			Code:             "ok",
			Message:          &msg,
			ServerVersion:    &ver,
			TrigramAvailable: &trigram,
		}
	}

	if err := sqlDB.PingContext(pingCtx); err != nil {
		return classifyDBError(err, dbCfg)
	}

	var ver string
	_ = sqlDB.QueryRowContext(pingCtx, "SELECT version()").Scan(&ver)
	if idx := strings.Index(ver, " on "); idx > 0 {
		ver = strings.TrimPrefix(ver[:idx], "PostgreSQL ")
	}

	var trigram bool
	if err := sqlDB.QueryRowContext(pingCtx, "SELECT EXISTS (SELECT 1 FROM pg_available_extensions WHERE name = 'pg_trgm')").Scan(&trigram); err != nil {
		return classifyDBError(err, dbCfg)
	}
	if !trigram {
		msg := "Connected, but the pg_trgm extension is not available on this server (install postgresql-contrib)."
		return DatabaseTestResult{
			Ok:               false,
			Code:             "extension_unavailable",
			Message:          &msg,
			ServerVersion:    &ver,
			TrigramAvailable: &trigram,
		}
	}

	msg := "Connected to PostgreSQL " + ver + "."
	return DatabaseTestResult{
		Ok:               true,
		Code:             "ok",
		Message:          &msg,
		ServerVersion:    &ver,
		TrigramAvailable: &trigram,
	}
}

func (s *SetupService) Initialize(ctx context.Context, req InitializeRequest, remoteIP string) (InitializeResult, error) {
	s.initMu.Lock()
	defer s.initMu.Unlock()

	if s.store.IsInitialized() {
		return InitializeResult{}, ErrNotFound("Site is already initialized.")
	}

	errs := make(map[string][]string)
	siteName := strings.TrimSpace(req.SiteName)
	siteURL := strings.TrimSpace(req.SiteUrl)
	adminName := strings.TrimSpace(req.AdminName)
	tz := DefaultTimezone
	if req.Timezone != nil && strings.TrimSpace(*req.Timezone) != "" {
		tz = strings.TrimSpace(*req.Timezone)
	}

	if siteName == "" || len([]rune(siteName)) > 100 {
		errs["siteName"] = append(errs["siteName"], "Site name is required (max 100 characters).")
	}
	if u, err := url.Parse(siteURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs["siteUrl"] = append(errs["siteUrl"], "Site URL must be an absolute http(s) URL.")
	}
	if adminName == "" || len([]rune(adminName)) > 100 {
		errs["adminName"] = append(errs["adminName"], "Admin display name is required.")
	}
	if _, err := time.LoadLocation(tz); err != nil {
		errs["timezone"] = append(errs["timezone"], "Unknown time zone id.")
	}

	if len(req.Password) < 8 || len(req.Password) > 256 {
		errs["password"] = append(errs["password"], "Password must be 8-256 characters.")
	}

	dbCfg, dbErr := toDatabaseConfig(&req.Database)
	if dbErr != "" {
		errs["database"] = append(errs["database"], dbErr)
	}

	maxUpload := int64(config.DefaultMaxUploadBytes)
	storageSetting := ""
	if req.Storage != nil {
		if req.Storage.MaxUploadBytes != nil {
			maxUpload = *req.Storage.MaxUploadBytes
		}
		if req.Storage.Root != nil {
			storageSetting = strings.TrimSpace(*req.Storage.Root)
		}
	}
	if maxUpload < 1024*1024 || maxUpload > 10*1024*1024*1024 {
		errs["storage.maxUploadBytes"] = append(errs["storage.maxUploadBytes"], "Must be between 1 MiB and 10 GiB.")
	}
	storageRoot := s.store.ResolveStorageRoot(storageSetting)
	if err := os.MkdirAll(storageRoot, 0o755); err != nil {
		errs["storage.root"] = append(errs["storage.root"], "Cannot create or access '"+storageRoot+"': "+err.Error())
	}

	var loginPath string
	var loginErr string
	if req.Security != nil && req.Security.LoginPath != nil && strings.TrimSpace(*req.Security.LoginPath) != "" {
		loginPath, loginErr = NormalizeLoginPath(*req.Security.LoginPath)
	} else {
		loginPath = GenerateLoginPath()
	}
	if loginErr != "" {
		errs["security.loginPath"] = append(errs["security.loginPath"], loginErr)
	}

	var turnstileCfg config.TurnstileConfig
	var turnstileToken string
	if req.Security != nil {
		if req.Security.TurnstileSiteKey != nil {
			turnstileCfg.SiteKey = strings.TrimSpace(*req.Security.TurnstileSiteKey)
		}
		if req.Security.TurnstileSecretKey != nil {
			turnstileCfg.SecretKey = strings.TrimSpace(*req.Security.TurnstileSecretKey)
		}
		if req.Security.TurnstileToken != nil {
			turnstileToken = strings.TrimSpace(*req.Security.TurnstileToken)
		}
	}
	wantsTurnstile := turnstileCfg.SiteKey != "" || turnstileCfg.SecretKey != ""

	if len(errs) > 0 {
		return InitializeResult{}, ErrValidation(errs)
	}

	if wantsTurnstile {
		if err := ValidateTurnstileKeys(ctx, s.turnstile, turnstileCfg, nil, turnstileToken, remoteIP, "security.turnstile"); err != nil {
			return InitializeResult{}, err
		}
	}

	testRes := s.TestDatabase(ctx, req.Database)
	if !testRes.Ok {
		msg := testRes.Code
		if testRes.Message != nil {
			msg = *testRes.Message
		}
		return InitializeResult{}, ErrSingleValidation("database", msg)
	}

	if err := s.dbm.ConnectAndMigrate(dbCfg); err != nil {
		return InitializeResult{}, ErrSingleValidation("database", "Database initialization failed: "+err.Error())
	}

	// Seed SiteSettings if the database does not already have one.
	gdb := s.dbm.Get()
	var existingCount int64
	if err := gdb.WithContext(ctx).Model(&model.SiteSettingsRecord{}).Count(&existingCount).Error; err != nil {
		return InitializeResult{}, ErrSingleValidation("database", "Database initialization failed: "+err.Error())
	}
	if existingCount == 0 {
		now := time.Now().UTC()
		initial := CreateInitialSiteSettings(siteName, siteURL, adminName, tz, LocalDate(now, tz))
		encoded, err := jsonMarshalSiteSettings(initial)
		if err != nil {
			return InitializeResult{}, err
		}
		rec := model.SiteSettingsRecord{
			ID:            1,
			SchemaVersion: 1,
			Data:          string(encoded),
			UpdatedAt:     now,
		}
		if err := gdb.WithContext(ctx).Create(&rec).Error; err != nil {
			return InitializeResult{}, ErrSingleValidation("database", "Failed to seed site settings: "+err.Error())
		}
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		return InitializeResult{}, err
	}

	effectiveStorage := storageSetting
	if effectiveStorage == "" {
		effectiveStorage = storageRoot
	}
	if !wantsTurnstile {
		turnstileCfg = config.TurnstileConfig{}
	}

	appCfg := config.AppConfig{
		ConfigVersion: 1,
		Admin: config.AdminConfig{
			PasswordHash: hash,
			LoginPath:    loginPath,
			Turnstile:    turnstileCfg,
		},
		Database: dbCfg,
		Storage: config.StorageConfig{
			Root:           effectiveStorage,
			MaxUploadBytes: maxUpload,
		},
	}
	if err := s.store.Save(appCfg); err != nil {
		return InitializeResult{}, err
	}
	s.cache.Invalidate()

	return InitializeResult{
		Initialized: true,
		RedirectTo:  loginPath,
	}, nil
}

func jsonMarshalSiteSettings(s SiteSettings) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

func toDatabaseConfig(r *DatabaseTestRequest) (config.DatabaseConfig, string) {
	if r == nil {
		return config.DatabaseConfig{}, "Database configuration is required."
	}
	provider := "postgres"
	if r.Provider != nil && strings.EqualFold(strings.TrimSpace(*r.Provider), "sqlite") {
		provider = "sqlite"
	}

	if provider == "sqlite" {
		if strings.TrimSpace(r.Database) == "" {
			return config.DatabaseConfig{}, "SQLite database file path is required."
		}
		return config.DatabaseConfig{
			Provider: "sqlite",
			Database: strings.TrimSpace(r.Database),
		}, ""
	}

	host := ""
	if r.Host != nil {
		host = strings.TrimSpace(*r.Host)
	}
	username := ""
	if r.Username != nil {
		username = strings.TrimSpace(*r.Username)
	}
	if host == "" || strings.TrimSpace(r.Database) == "" || username == "" {
		return config.DatabaseConfig{}, "Host, database and username are required."
	}
	port := 5432
	if r.Port != nil {
		port = *r.Port
	}
	if port < 1 || port > 65535 {
		return config.DatabaseConfig{}, "Port must be between 1 and 65535."
	}
	pw := ""
	if r.Password != nil {
		pw = *r.Password
	}
	sslMode := "Prefer"
	if r.SslMode != nil && strings.TrimSpace(*r.SslMode) != "" {
		sslMode = strings.TrimSpace(*r.SslMode)
	}

	return config.DatabaseConfig{
		Provider: "postgres",
		Host:     host,
		Port:     port,
		Database: strings.TrimSpace(r.Database),
		Username: username,
		Password: pw,
		SslMode:  sslMode,
	}, ""
}

func dbTestFail(code, msg string) DatabaseTestResult {
	return DatabaseTestResult{
		Ok:      false,
		Code:    code,
		Message: &msg,
	}
}

func classifyDBError(err error, cfg config.DatabaseConfig) DatabaseTestResult {
	msg := err.Error()
	lower := strings.ToLower(msg)
	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(lower, "timeout") || strings.Contains(lower, "i/o timeout") {
		return dbTestFail("timeout", "Timed out connecting to "+cfg.Host+".")
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return dbTestFail("timeout", "Timed out connecting to "+cfg.Host+".")
	}
	if strings.Contains(lower, "3d000") || strings.Contains(lower, "does not exist") {
		return dbTestFail("database_not_found", `Database "`+cfg.Database+`" does not exist.`)
	}
	if strings.Contains(lower, "28p01") || strings.Contains(lower, "28000") || strings.Contains(lower, "password authentication failed") {
		return dbTestFail("auth_failed", `Authentication failed for user "`+cfg.Username+`".`)
	}
	if strings.Contains(lower, "ssl") || strings.Contains(lower, "tls") || strings.Contains(lower, "x509") {
		return dbTestFail("ssl_error", "SSL/TLS negotiation failed. Check the SSL mode and server certificate.")
	}
	if strings.Contains(lower, "connection refused") || strings.Contains(lower, "no such host") || strings.Contains(lower, "network is unreachable") {
		return dbTestFail("host_unreachable", "Cannot reach "+cfg.Host+".")
	}
	_ = sql.ErrNoRows
	return dbTestFail("error", msg)
}
