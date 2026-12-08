package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/db"
	"github.com/cubevlmu/CashewBlog/internal/model"
	"golang.org/x/crypto/argon2"
)

const (
	AuthCookieName     = "cashewblog_auth"
	EntranceCookieName = "cashewblog_entrance"
	CsrfCookieName     = "cashewblog_af"
	CsrfHeaderName     = "X-XSRF-TOKEN"
	XsrfCookieName     = "XSRF-TOKEN"

	MinPasswordLength = 8
	MaxPasswordLength = 256
	SessionTTL        = 14 * 24 * time.Hour
	EntranceTTL       = 12 * time.Hour
)

// HashPassword produces an Argon2id PHC string compatible with ASP.NET / standard verifiers.
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	const (
		memory      = 19456
		iterations  = 2
		parallelism = 1
		keyLen      = 32
	)
	hash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLen)
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memory, iterations, parallelism, b64Salt, b64Hash), nil
}

// VerifyPassword verifies a plain password against an Argon2id PHC encoded hash.
func VerifyPassword(password, encoded string) bool {
	if password == "" || len(password) > MaxPasswordLength || encoded == "" {
		return false
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false
	}
	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) == 0 {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, uint32(len(expected)))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func PasswordStamp(store *config.Store) string {
	cfg := store.Current()
	if cfg == nil {
		return ""
	}
	sum := sha256.Sum256([]byte(cfg.Admin.PasswordHash))
	return hex.EncodeToString(sum[:])[:16]
}

// Signed tokens (HMAC-SHA256 over base64url JSON payload)

func signPayload(secret []byte, payload any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(enc))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return enc + "." + sig, nil
}

func verifyPayload(secret []byte, token string, out any) bool {
	dot := strings.IndexByte(token, '.')
	if dot <= 0 {
		return false
	}
	enc, sigEnc := token[:dot], token[dot+1:]
	sig, err := base64.RawURLEncoding.DecodeString(sigEnc)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(enc))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		return false
	}
	return json.Unmarshal(raw, out) == nil
}

type sessionPayload struct {
	Stamp string `json:"s"`
	Exp   int64  `json:"e"`
}

type entrancePayload struct {
	Path string `json:"p"`
	Exp  int64  `json:"e"`
}

func SignSessionToken(store *config.Store, now time.Time) (string, time.Time, error) {
	exp := now.Add(SessionTTL)
	tok, err := signPayload(store.AppSecret(), sessionPayload{
		Stamp: PasswordStamp(store),
		Exp:   exp.Unix(),
	})
	return tok, exp, err
}

func VerifySessionToken(store *config.Store, token string, now time.Time) (time.Time, bool) {
	if !store.IsInitialized() || token == "" {
		return time.Time{}, false
	}
	var p sessionPayload
	if !verifyPayload(store.AppSecret(), token, &p) {
		return time.Time{}, false
	}
	if p.Exp <= now.Unix() || p.Stamp != PasswordStamp(store) {
		return time.Time{}, false
	}
	return time.Unix(p.Exp, 0).UTC(), true
}

func SignEntranceToken(store *config.Store, path string, now time.Time) (string, error) {
	return signPayload(store.AppSecret(), entrancePayload{
		Path: path,
		Exp:  now.Add(EntranceTTL).Unix(),
	})
}

func VerifyEntranceToken(store *config.Store, token string, now time.Time) bool {
	cfg := store.Current()
	if cfg == nil || token == "" {
		return false
	}
	var p entrancePayload
	if !verifyPayload(store.AppSecret(), token, &p) {
		return false
	}
	return p.Exp > now.Unix() && p.Path == cfg.Admin.EffectiveLoginPath()
}

func GenerateCSRFToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func IssueCSRFCookies(w http.ResponseWriter, r *http.Request) string {
	token := GenerateCSRFToken()
	secure := IsHTTPS(r)
	http.SetCookie(w, &http.Cookie{
		Name:     CsrfCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     XsrfCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: false,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
	})
	return token
}

func ValidateCSRFTokens(r *http.Request) bool {
	c1, err1 := r.Cookie(CsrfCookieName)
	c2, err2 := r.Cookie(XsrfCookieName)
	hdr := strings.TrimSpace(r.Header.Get(CsrfHeaderName))
	if err1 != nil || err2 != nil || hdr == "" || c1.Value == "" || c2.Value == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(c1.Value), []byte(hdr)) == 1 &&
		subtle.ConstantTimeCompare([]byte(c2.Value), []byte(hdr)) == 1
}

func IsHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// LoginThrottle tracks repeated failed admin logins by IP.
type LoginThrottle struct {
	mu      sync.Mutex
	entries map[string]*throttleEntry
}

type throttleEntry struct {
	failures    int
	windowStart time.Time
	lastSeen    time.Time
	lockedUntil time.Time
}

func NewLoginThrottle() *LoginThrottle {
	return &LoginThrottle{entries: make(map[string]*throttleEntry)}
}

func (t *LoginThrottle) LockedFor(ip string, now time.Time) (time.Duration, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	e, ok := t.entries[ip]
	if !ok {
		return 0, false
	}
	if e.lockedUntil.After(now) {
		return e.lockedUntil.Sub(now), true
	}
	return 0, false
}

func (t *LoginThrottle) RecordFailure(ip string, now time.Time) *time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	const (
		window      = 15 * time.Minute
		lockAfter   = 8
		lockDur     = 15 * time.Minute
		pruneAfter  = time.Hour
		maxEntries  = 10000
	)
	if len(t.entries) >= maxEntries {
		for k, v := range t.entries {
			if now.Sub(v.lastSeen) > pruneAfter && !v.lockedUntil.After(now) {
				delete(t.entries, k)
			}
		}
		// If still full, evict oldest non-locked entries so memory stays bounded.
		if len(t.entries) >= maxEntries {
			for k, v := range t.entries {
				if !v.lockedUntil.After(now) {
					delete(t.entries, k)
					if len(t.entries) < maxEntries {
						break
					}
				}
			}
		}
	}
	e, ok := t.entries[ip]
	if !ok || now.Sub(e.windowStart) > window {
		if !ok && len(t.entries) >= maxEntries {
			return nil
		}
		e = &throttleEntry{windowStart: now, lastSeen: now}
		t.entries[ip] = e
	}
	e.lastSeen = now
	e.failures++
	if e.failures >= lockAfter {
		e.lockedUntil = now.Add(lockDur)
		e.failures = 0
		d := lockDur
		return &d
	}
	return nil
}

func (t *LoginThrottle) Reset(ip string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.entries, ip)
}

// TurnstileVerifier checks Cloudflare Turnstile responses.
type TurnstileVerifier struct {
	client *http.Client
}

func NewTurnstileVerifier() *TurnstileVerifier {
	return &TurnstileVerifier{client: &http.Client{Timeout: 8 * time.Second}}
}

func (v *TurnstileVerifier) Verify(ctx context.Context, secret, token, remoteIP string) bool {
	if strings.TrimSpace(secret) == "" || strings.TrimSpace(token) == "" {
		return false
	}
	form := url.Values{}
	form.Set("secret", secret)
	form.Set("response", token)
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://challenges.cloudflare.com/turnstile/v0/siteverify", strings.NewReader(form.Encode()))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := v.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var payload struct {
		Success bool `json:"success"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false
	}
	return payload.Success
}

// SecurityAlertRecorder deduplicates and records alerts into SecurityAlerts.
type SecurityAlertRecorder struct {
	dbm   *db.Manager
	mu    sync.Mutex
	queue chan pendingAlert
}

type pendingAlert struct {
	category string
	severity string
	sourceIP string
	path     string
	message  string
}

func NewSecurityAlertRecorder(dbm *db.Manager) *SecurityAlertRecorder {
	r := &SecurityAlertRecorder{
		dbm:   dbm,
		queue: make(chan pendingAlert, 256),
	}
	go func() {
		for item := range r.queue {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			r.Record(ctx, item.category, item.severity, item.sourceIP, item.path, item.message)
			cancel()
		}
	}()
	return r
}

// Enqueue schedules a security alert without blocking or spawning unbounded goroutines.
func (r *SecurityAlertRecorder) Enqueue(category, severity, sourceIP, path, message string) {
	if r == nil || r.queue == nil {
		return
	}
	select {
	case r.queue <- pendingAlert{
		category: category,
		severity: severity,
		sourceIP: sourceIP,
		path:     path,
		message:  message,
	}:
	default:
		// Drop under heavy probe flood to protect memory and goroutines.
	}
}

func (r *SecurityAlertRecorder) Record(ctx context.Context, category, severity, sourceIP, path, message string) {
	gdb := r.dbm.Get()
	if gdb == nil {
		return
	}
	if sourceIP == "" {
		sourceIP = "unknown"
	}
	if len(sourceIP) > 64 {
		sourceIP = sourceIP[:64]
	}
	if len(path) > 512 {
		path = path[:512]
	}
	if len(message) > 512 {
		message = message[:512]
	}

	rawFP := category + "|" + sourceIP + "|" + path
	sum := sha256.Sum256([]byte(rawFP))
	fp := hex.EncodeToString(sum[:])

	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	var existing model.SecurityAlert
	err := gdb.WithContext(ctx).Where("\"Fingerprint\" = ?", fp).First(&existing).Error
	if err == nil {
		_ = gdb.WithContext(ctx).Model(&existing).Updates(map[string]any{
			"Count":          existing.Count + 1,
			"LastSeenAt":     now,
			"Severity":       severity,
			"Message":        message,
			"AcknowledgedAt": nil,
		}).Error
		return
	}
	alert := model.SecurityAlert{
		Fingerprint: fp,
		Category:    category,
		Severity:    severity,
		SourceIP:    sourceIP,
		Path:        path,
		Message:     message,
		Count:       1,
		FirstSeenAt: now,
		LastSeenAt:  now,
	}
	_ = gdb.WithContext(ctx).Create(&alert).Error
}

type AuthService struct {
	store     *config.Store
	dbm       *db.Manager
	turnstile *TurnstileVerifier
}

func NewAuthService(store *config.Store, dbm *db.Manager, turnstile *TurnstileVerifier) *AuthService {
	return &AuthService{store: store, dbm: dbm, turnstile: turnstile}
}

type LoginRequest struct {
	Password       string  `json:"password"`
	TurnstileToken *string `json:"turnstileToken"`
}

type LoginOptionsDto struct {
	TurnstileSiteKey *string `json:"turnstileSiteKey"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

type SessionDto struct {
	Authenticated bool       `json:"authenticated"`
	Name          *string    `json:"name"`
	ExpiresAt     *time.Time `json:"expiresAt"`
}

type SecuritySettingsDto struct {
	LoginPath          string  `json:"loginPath"`
	LoginPathHidden    bool    `json:"loginPathHidden"`
	TurnstileSiteKey   *string `json:"turnstileSiteKey"`
	HasTurnstileSecret bool    `json:"hasTurnstileSecret"`
}

type UpdateSecuritySettingsRequest struct {
	CurrentPassword    string  `json:"currentPassword"`
	LoginPath          string  `json:"loginPath"`
	TurnstileEnabled   bool    `json:"turnstileEnabled"`
	TurnstileSiteKey   *string `json:"turnstileSiteKey"`
	TurnstileSecretKey *string `json:"turnstileSecretKey"`
	TurnstileToken     *string `json:"turnstileToken"`
}

func (a *AuthService) Turnstile() config.TurnstileConfig {
	if cfg := a.store.Current(); cfg != nil {
		return cfg.Admin.Turnstile
	}
	return config.TurnstileConfig{}
}

func (a *AuthService) VerifyPassword(password string) bool {
	cfg := a.store.Current()
	if cfg == nil {
		return false
	}
	return VerifyPassword(password, cfg.Admin.PasswordHash)
}

func (a *AuthService) VerifyTurnstile(ctx context.Context, token *string, remoteIP string) bool {
	t := a.Turnstile()
	if !t.Enabled() {
		return true
	}
	tok := ""
	if token != nil {
		tok = *token
	}
	return a.turnstile.Verify(ctx, t.SecretKey, tok, remoteIP)
}

func (a *AuthService) ValidateNewPassword(password, field string) error {
	if len(password) < MinPasswordLength {
		return ErrSingleValidation(field, fmt.Sprintf("Password must be at least %d characters.", MinPasswordLength))
	}
	if len(password) > MaxPasswordLength {
		return ErrSingleValidation(field, fmt.Sprintf("Password must be at most %d characters.", MaxPasswordLength))
	}
	return nil
}

func (a *AuthService) ChangePassword(req ChangePasswordRequest) error {
	if !a.VerifyPassword(req.CurrentPassword) {
		return ErrSingleValidation("currentPassword", "Current password is incorrect.")
	}
	if err := a.ValidateNewPassword(req.NewPassword, "newPassword"); err != nil {
		return err
	}
	current := a.store.Current()
	if current == nil {
		return ErrSetupRequired()
	}
	hash, err := HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	current.Admin.PasswordHash = hash
	return a.store.Save(*current)
}

func (a *AuthService) GetSecuritySettings() SecuritySettingsDto {
	var adminCfg config.AdminConfig
	if current := a.store.Current(); current != nil {
		adminCfg = current.Admin
	}
	path := adminCfg.EffectiveLoginPath()
	var siteKey *string
	if adminCfg.Turnstile.Enabled() {
		k := adminCfg.Turnstile.SiteKey
		siteKey = &k
	}
	return SecuritySettingsDto{
		LoginPath:          path,
		LoginPathHidden:    path != config.DefaultLoginPath,
		TurnstileSiteKey:   siteKey,
		HasTurnstileSecret: adminCfg.Turnstile.Enabled(),
	}
}

func (a *AuthService) UpdateSecuritySettings(ctx context.Context, req UpdateSecuritySettingsRequest, remoteIP string) (SecuritySettingsDto, error) {
	if !a.VerifyPassword(req.CurrentPassword) {
		return SecuritySettingsDto{}, ErrSingleValidation("currentPassword", "Current password is incorrect.")
	}
	current := a.store.Current()
	if current == nil {
		return SecuritySettingsDto{}, ErrSetupRequired()
	}
	loginPath, pathErr := NormalizeLoginPath(req.LoginPath)
	if pathErr != "" {
		return SecuritySettingsDto{}, ErrSingleValidation("loginPath", pathErr)
	}
	slug := strings.TrimPrefix(loginPath, "/")
	if gdb := a.dbm.Get(); gdb != nil {
		var count int64
		if err := gdb.WithContext(ctx).Model(&model.CustomPage{}).
			Where("\"Slug\" = ? OR \"Slug\" LIKE ?", slug, slug+"/%").Count(&count).Error; err == nil && count > 0 {
			return SecuritySettingsDto{}, ErrSingleValidation("loginPath", "A custom page already uses this address.")
		}
	}

	stored := current.Admin.Turnstile
	next := config.TurnstileConfig{}
	if req.TurnstileEnabled {
		if req.TurnstileSiteKey != nil {
			next.SiteKey = strings.TrimSpace(*req.TurnstileSiteKey)
		}
		if req.TurnstileSecretKey != nil && strings.TrimSpace(*req.TurnstileSecretKey) != "" {
			next.SecretKey = strings.TrimSpace(*req.TurnstileSecretKey)
		} else {
			next.SecretKey = stored.SecretKey
		}
		tok := ""
		if req.TurnstileToken != nil {
			tok = *req.TurnstileToken
		}
		if err := ValidateTurnstileKeys(ctx, a.turnstile, next, &stored, tok, remoteIP, "turnstile"); err != nil {
			return SecuritySettingsDto{}, err
		}
	}

	current.Admin.LoginPath = loginPath
	current.Admin.Turnstile = next
	if err := a.store.Save(*current); err != nil {
		return SecuritySettingsDto{}, err
	}
	return a.GetSecuritySettings(), nil
}

func ValidateTurnstileKeys(ctx context.Context, verifier *TurnstileVerifier, next config.TurnstileConfig, stored *config.TurnstileConfig, token, remoteIP, field string) error {
	if strings.TrimSpace(next.SiteKey) == "" || strings.TrimSpace(next.SecretKey) == "" {
		return ErrSingleValidation(field, "Both the Turnstile site key and secret key are required.")
	}
	if len(next.SiteKey) > 200 || len(next.SecretKey) > 200 {
		return ErrSingleValidation(field, "Turnstile keys must be at most 200 characters.")
	}
	unchanged := stored != nil && stored.Enabled() && stored.SiteKey == next.SiteKey && stored.SecretKey == next.SecretKey
	if !unchanged && !verifier.Verify(ctx, next.SecretKey, token, remoteIP) {
		return ErrSingleValidation(field, "Turnstile verification failed with these keys. Check both keys and complete the challenge again.")
	}
	return nil
}

// Keep strconv & bytes referenced cleanly if helpers need them later.
var _ = strconv.Itoa
var _ = bytes.Compare
