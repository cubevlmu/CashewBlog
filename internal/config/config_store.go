package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	CurrentConfigVersion    = 1
	ConfigFileName          = "config.json"
	SecretFileName          = "app.key"
	PepperFileName          = "visitor.pepper"
	DefaultMaxUploadBytes   = int64(100) * 1024 * 1024
	PostgresProvider        = "postgres"
	SqliteProvider          = "sqlite"
	DefaultLoginPath        = "/admin/login"
)

type AppConfig struct {
	ConfigVersion int            `json:"ConfigVersion"`
	Admin         AdminConfig    `json:"Admin"`
	Database      DatabaseConfig `json:"Database"`
	Storage       StorageConfig  `json:"Storage"`
}

func (c *AppConfig) IsComplete() bool {
	if c == nil {
		return false
	}
	if strings.TrimSpace(c.Admin.PasswordHash) == "" || strings.TrimSpace(c.Database.Database) == "" {
		return false
	}
	if c.Database.IsSqlite() {
		return true
	}
	return strings.TrimSpace(c.Database.Host) != "" && strings.TrimSpace(c.Database.Username) != ""
}

type AdminConfig struct {
	PasswordHash string          `json:"PasswordHash"`
	LoginPath    string          `json:"LoginPath"`
	Turnstile    TurnstileConfig `json:"Turnstile"`
}

func (a AdminConfig) EffectiveLoginPath() string {
	if strings.TrimSpace(a.LoginPath) == "" {
		return DefaultLoginPath
	}
	return a.LoginPath
}

type TurnstileConfig struct {
	SiteKey   string `json:"SiteKey"`
	SecretKey string `json:"SecretKey"`
}

func (t TurnstileConfig) Enabled() bool {
	return strings.TrimSpace(t.SiteKey) != "" && strings.TrimSpace(t.SecretKey) != ""
}

type DatabaseConfig struct {
	Provider string `json:"Provider"`
	Host     string `json:"Host"`
	Port     int    `json:"Port"`
	Database string `json:"Database"`
	Username string `json:"Username"`
	Password string `json:"Password"`
	SslMode  string `json:"SslMode"`
}

func (d DatabaseConfig) NormalizedProvider() string {
	if strings.EqualFold(strings.TrimSpace(d.Provider), SqliteProvider) {
		return SqliteProvider
	}
	return PostgresProvider
}

func (d DatabaseConfig) IsSqlite() bool {
	return d.NormalizedProvider() == SqliteProvider
}

type StorageConfig struct {
	Root           string `json:"Root"`
	MaxUploadBytes int64  `json:"MaxUploadBytes"`
}

type Store struct {
	mu           sync.RWMutex
	writeMu      sync.Mutex
	paths        RuntimeOptions
	current      *AppConfig
	appSecret    []byte
	visitorPepper []byte
}

func NewStore(opts RuntimeOptions) (*Store, error) {
	if err := os.MkdirAll(opts.DataDirectory, 0o755); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}

	secret, err := loadOrCreateSecret(filepath.Join(opts.DataDirectory, SecretFileName), 32)
	if err != nil {
		return nil, fmt.Errorf("load app secret: %w", err)
	}

	pepper, err := loadOrCreateSecret(filepath.Join(opts.DataDirectory, PepperFileName), 32)
	if err != nil {
		return nil, fmt.Errorf("load visitor pepper: %w", err)
	}

	s := &Store{
		paths:         opts,
		appSecret:     secret,
		visitorPepper: pepper,
	}

	cfgPath := filepath.Join(opts.DataDirectory, ConfigFileName)
	raw, err := os.ReadFile(cfgPath)
	if err == nil {
		var cfg AppConfig
		if uErr := json.Unmarshal(raw, &cfg); uErr != nil {
			return nil, fmt.Errorf("invalid config file %s: %w", cfgPath, uErr)
		}
		if cfg.IsComplete() {
			if err := s.validate(&cfg); err != nil {
				return nil, fmt.Errorf("invalid config %s: %w", cfgPath, err)
			}
			s.current = &cfg
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read config %s: %w", cfgPath, err)
	}

	return s, nil
}

func (s *Store) DataDirectory() string { return s.paths.DataDirectory }
func (s *Store) ConfigPath() string    { return filepath.Join(s.paths.DataDirectory, ConfigFileName) }
func (s *Store) AppSecret() []byte     { return s.appSecret }
func (s *Store) VisitorPepper() []byte { return s.visitorPepper }

func (s *Store) IsInitialized() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current != nil
}

func (s *Store) Current() *AppConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.current == nil {
		return nil
	}
	copyCfg := *s.current
	return &copyCfg
}

func (s *Store) IsSqlite() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current != nil && s.current.Database.IsSqlite()
}

func (s *Store) StorageRoot() string {
	s.mu.RLock()
	var configured string
	if s.current != nil {
		configured = s.current.Storage.Root
	}
	s.mu.RUnlock()
	return s.ResolveStorageRoot(configured)
}

func (s *Store) ResolveStorageRoot(configured string) string {
	configured = strings.TrimSpace(configured)
	if configured == "" {
		return filepath.Clean(s.paths.DefaultStorageRoot)
	}
	if filepath.IsAbs(configured) {
		return filepath.Clean(configured)
	}
	return filepath.Clean(filepath.Join(s.paths.DataDirectory, configured))
}

func (s *Store) MaxUploadBytes() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.current != nil && s.current.Storage.MaxUploadBytes > 0 {
		return s.current.Storage.MaxUploadBytes
	}
	return DefaultMaxUploadBytes
}

func (s *Store) Save(cfg AppConfig) error {
	if cfg.ConfigVersion == 0 {
		cfg.ConfigVersion = CurrentConfigVersion
	}
	if cfg.Database.Provider == "" {
		cfg.Database.Provider = PostgresProvider
	}
	if err := s.validate(&cfg); err != nil {
		return err
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp := s.ConfigPath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.ConfigPath()); err != nil {
		_ = os.Remove(tmp)
		return err
	}

	s.mu.Lock()
	copyCfg := cfg
	s.current = &copyCfg
	s.mu.Unlock()
	return nil
}

func (s *Store) validate(cfg *AppConfig) error {
	if cfg.ConfigVersion > CurrentConfigVersion {
		return fmt.Errorf("ConfigVersion %d is newer than supported (%d)", cfg.ConfigVersion, CurrentConfigVersion)
	}
	if !strings.HasPrefix(cfg.Admin.PasswordHash, "$argon2id$") {
		return errors.New("Admin.PasswordHash must be an Argon2id PHC string")
	}
	if !cfg.Database.IsSqlite() && (cfg.Database.Port < 1 || cfg.Database.Port > 65535) {
		return errors.New("Database.Port must be between 1 and 65535")
	}
	if _, err := BuildDatabaseDSN(cfg.Database, s.paths.DataDirectory); err != nil {
		return err
	}
	return nil
}

func BuildDatabaseDSN(db DatabaseConfig, dataDir string) (string, error) {
	if db.IsSqlite() {
		raw := strings.TrimSpace(db.Database)
		if raw == "" {
			raw = "cashewblog.db"
		}
		resolved := raw
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Join(dataDir, resolved)
		}
		resolved = filepath.Clean(resolved)
		if err := os.MkdirAll(filepath.Dir(resolved), 0o755); err != nil {
			return "", fmt.Errorf("create sqlite parent directory: %w", err)
		}
		return resolved, nil
	}

	sslMode := strings.ToLower(strings.TrimSpace(db.SslMode))
	switch sslMode {
	case "", "prefer":
		sslMode = "prefer"
	case "disable", "allow", "require", "verifyca", "verify-ca", "verifyfull", "verify-full":
		if sslMode == "verifyca" {
			sslMode = "verify-ca"
		} else if sslMode == "verifyfull" {
			sslMode = "verify-full"
		}
	default:
		return "", fmt.Errorf("unknown Database.SslMode %q", db.SslMode)
	}

	port := db.Port
	if port == 0 {
		port = 5432
	}

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(db.Username, db.Password),
		Host:   fmt.Sprintf("%s:%d", db.Host, port),
		Path:   "/" + db.Database,
	}
	q := u.Query()
	q.Set("sslmode", sslMode)
	q.Set("connect_timeout", "10")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func loadOrCreateSecret(path string, byteLen int) ([]byte, error) {
	if raw, err := os.ReadFile(path); err == nil {
		decoded, decErr := hex.DecodeString(strings.TrimSpace(string(raw)))
		if decErr == nil && len(decoded) >= byteLen {
			return decoded, nil
		}
	}
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(hex.EncodeToString(buf)), 0o600); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return nil, err
	}
	return buf, nil
}
