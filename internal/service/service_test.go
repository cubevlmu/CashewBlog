package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
)

func TestPasswordHashAndVerify(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("expected PHC argon2id prefix, got %q", hash)
	}
	if !VerifyPassword("correct-horse-battery-staple", hash) {
		t.Fatal("VerifyPassword returned false for matching password")
	}
	if VerifyPassword("wrong-password", hash) {
		t.Fatal("VerifyPassword returned true for wrong password")
	}
	if VerifyPassword("", hash) {
		t.Fatal("VerifyPassword returned true for empty password")
	}
}

func TestSessionAndEntranceTokens(t *testing.T) {
	dir := t.TempDir()
	store, err := config.NewStore(config.RuntimeOptions{DataDirectory: dir, Version: "test"})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	hash, _ := HashPassword("test-pass-1234")
	err = store.Save(config.AppConfig{
		ConfigVersion: 1,
		Admin: config.AdminConfig{
			PasswordHash: hash,
			LoginPath:    "/custom-gate",
		},
		Database: config.DatabaseConfig{Provider: "sqlite", Database: filepath.Join(dir, "test.db")},
		Storage:  config.StorageConfig{Root: filepath.Join(dir, "uploads"), MaxUploadBytes: 10 << 20},
	})
	if err != nil {
		t.Fatalf("Save config: %v", err)
	}

	now := time.Now().UTC()
	tok, exp, err := SignSessionToken(store, now)
	if err != nil {
		t.Fatalf("SignSessionToken: %v", err)
	}
	if !exp.After(now) {
		t.Fatal("expected expiry after now")
	}
	if _, ok := VerifySessionToken(store, tok, now.Add(time.Minute)); !ok {
		t.Fatal("VerifySessionToken failed for fresh token")
	}
	if _, ok := VerifySessionToken(store, tok, exp.Add(time.Second)); ok {
		t.Fatal("VerifySessionToken succeeded after expiry")
	}
	if _, ok := VerifySessionToken(store, tok+"tamper", now); ok {
		t.Fatal("VerifySessionToken succeeded for tampered token")
	}

	// Changing password invalidates existing session tokens.
	newHash, _ := HashPassword("new-password-5678")
	cfg := *store.Current()
	cfg.Admin.PasswordHash = newHash
	if err := store.Save(cfg); err != nil {
		t.Fatalf("Save updated hash: %v", err)
	}
	if _, ok := VerifySessionToken(store, tok, now.Add(time.Minute)); ok {
		t.Fatal("VerifySessionToken succeeded after password change")
	}

	// Entrance token verification
	ent, err := SignEntranceToken(store, "/custom-gate", now)
	if err != nil {
		t.Fatalf("SignEntranceToken: %v", err)
	}
	if !VerifyEntranceToken(store, ent, now.Add(time.Minute)) {
		t.Fatal("VerifyEntranceToken failed for valid token")
	}
	if VerifyEntranceToken(store, ent, now.Add(EntranceTTL+time.Second)) {
		t.Fatal("VerifyEntranceToken succeeded past TTL")
	}
}

func TestSlugAndPathRules(t *testing.T) {
	if got := NormalizeSlug("Hello, World! 2026"); got != "hello-world-2026" {
		t.Fatalf("NormalizeSlug mismatch: got %q", got)
	}
	if got := SlugFromTitle("", "Go 重写指南", "fallback"); got != "go-重写指南" {
		t.Fatalf("SlugFromTitle Chinese mismatch: got %q", got)
	}

	if norm, msg := NormalizePageSlug("/Links/Friends/"); norm != "links/friends" || msg != "" {
		t.Fatalf("NormalizePageSlug unexpected: (%q, %q)", norm, msg)
	}
	if _, msg := NormalizePageSlug("admin/hack"); msg == "" {
		t.Fatal("expected reserved prefix error for admin/hack")
	}

	if _, msg := NormalizeLoginPath("/posts"); msg == "" {
		t.Fatal("expected reserved path error for /posts")
	}
	if p, msg := NormalizeLoginPath("secret-gate"); p != "/secret-gate" || msg != "" {
		t.Fatalf("NormalizeLoginPath unexpected: (%q, %q)", p, msg)
	}

	if wc := CountWords("Hello world 你好世界"); wc != 6 {
		t.Fatalf("CountWords expected 6 (2 latin + 4 CJK), got %d", wc)
	}
}

func TestMarkdownAndSanitization(t *testing.T) {
	htmlOut := RenderMarkdownHTML("# Title\n\nHello **Go** <script>alert(1)</script>")
	if !strings.Contains(htmlOut, "<h1") || !strings.Contains(htmlOut, "<strong>Go</strong>") {
		t.Fatalf("unexpected rendered markdown HTML: %s", htmlOut)
	}
	if strings.Contains(htmlOut, "<script") {
		t.Fatalf("script tag leaked into sanitized HTML: %s", htmlOut)
	}

	plain := ExtractMarkdownPlainText("# Heading\n\nSome [link](https://example.com) text.")
	if !strings.Contains(plain, "Heading") || !strings.Contains(plain, "Some link text.") {
		t.Fatalf("unexpected plain text: %q", plain)
	}

	safePageHTML := SanitizeCustomHTML(`<div class="card" onclick="evil()">hi</div><script>bad()</script>`)
	if strings.Contains(safePageHTML, "onclick") || strings.Contains(safePageHTML, "<script") {
		t.Fatalf("unsafe custom page HTML not sanitized: %s", safePageHTML)
	}
	if !strings.Contains(safePageHTML, `class="card"`) {
		t.Fatalf("safe class attribute was stripped: %s", safePageHTML)
	}

	rawCSS := `@import url(evil.css); body { color: red; }</style><script>alert(1)</script>`
	safeCSS := SanitizeCustomCSS(&rawCSS)
	if safeCSS == nil || strings.Contains(strings.ToLower(*safeCSS), "</style") {
		t.Fatalf("closing </style> tag was not escaped: %v", safeCSS)
	}
}

func TestSearchHighlightAndThrottle(t *testing.T) {
	terms := ParseSearchTerms("go blog")
	if len(terms) != 2 {
		t.Fatalf("expected 2 terms, got %v", terms)
	}
	snip := BuildSnippetHTML("Learn Go for building a fast personal blog server in production.", terms, 120)
	if !strings.Contains(snip, "<mark>") {
		t.Fatalf("expected <mark> highlight in snippet: %s", snip)
	}

	th := NewLoginThrottle()
	now := time.Now().UTC()
	for i := 0; i < 7; i++ {
		if d := th.RecordFailure("1.2.3.4", now); d != nil {
			t.Fatalf("unexpected lockout at attempt %d", i+1)
		}
	}
	if d := th.RecordFailure("1.2.3.4", now); d == nil {
		t.Fatal("expected lockout on 8th failed attempt")
	}
	if _, locked := th.LockedFor("1.2.3.4", now.Add(time.Second)); !locked {
		t.Fatal("expected IP to be locked right after lockout")
	}
	th.Reset("1.2.3.4")
	if _, locked := th.LockedFor("1.2.3.4", now.Add(time.Second)); locked {
		t.Fatal("expected Reset to clear lockout")
	}

	_ = os.ErrNotExist
}
