package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func withObservedLogger(fn func(logs *observer.ObservedLogs)) {
	obsCore, recorded := observer.New(zapcore.DebugLevel)
	z := zap.New(obsCore).Named("cashew")
	loggerMu.Lock()
	old := defaultLogger
	defaultLogger = &Logger{logger: z}
	loggerMu.Unlock()
	defer func() {
		loggerMu.Lock()
		defaultLogger = old
		loggerMu.Unlock()
	}()
	fn(recorded)
}

func TestGormLoggerOnlyAllowsWarnAndError(t *testing.T) {
	withObservedLogger(func(recorded *observer.ObservedLogs) {
		gl := NewGormLogger().LogMode(gormlogger.Info) // must stay capped at Warn

		gl.Info(context.Background(), "normal info %s", "ignored")
		gl.Trace(context.Background(), time.Now(), func() (string, int64) {
			return "SELECT 1", 1
		}, nil)
		gl.Trace(context.Background(), time.Now(), func() (string, int64) {
			return "SELECT * FROM Posts WHERE Id = 'x'", 0
		}, gorm.ErrRecordNotFound)

		if recorded.Len() != 0 {
			t.Fatalf("expected 0 logs for Info/normal SQL/RecordNotFound, got %d: %v", recorded.Len(), recorded.All())
		}

		gl.Warn(context.Background(), "connection pool %s", "warm")
		gl.Trace(context.Background(), time.Now().Add(-500*time.Millisecond), func() (string, int64) {
			return "SELECT * FROM Posts", 10
		}, nil)
		gl.Trace(context.Background(), time.Now(), func() (string, int64) {
			return "INSERT INTO Posts ...", 0
		}, errors.New("constraint failed"))
		gl.Error(context.Background(), "fatal db err: %s", "disk full")

		entries := recorded.All()
		if len(entries) != 4 {
			t.Fatalf("expected 4 warn/error entries, got %d", len(entries))
		}
		if entries[0].Level != zapcore.WarnLevel || !strings.Contains(entries[0].Message, "connection pool warm") {
			t.Fatalf("unexpected entry 0: %+v", entries[0])
		}
		if entries[1].Level != zapcore.WarnLevel || !strings.Contains(entries[1].Message, "slow query") {
			t.Fatalf("unexpected entry 1: %+v", entries[1])
		}
		if entries[2].Level != zapcore.ErrorLevel || !strings.Contains(entries[2].Message, "sql error") {
			t.Fatalf("unexpected entry 2: %+v", entries[2])
		}
		if entries[3].Level != zapcore.ErrorLevel || !strings.Contains(entries[3].Message, "disk full") {
			t.Fatalf("unexpected entry 3: %+v", entries[3])
		}
	})
}

func TestSetupLogFileRotatesAndCleans(t *testing.T) {
	dir := t.TempDir()
	latest := filepath.Join(dir, "latest.log")
	if err := os.WriteFile(latest, []byte("old log\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg := LogConfig{
		Name:             "cashew",
		LogDir:           dir,
		RecordLog:        true,
		AutoCleanOldLogs: true,
		MaxLogFiles:      5,
		CleanUpAmount:    2,
		Level:            zapcore.InfoLevel,
	}
	l := createLogger(cfg)
	l.Info("rotated line %d", 1)
	l.Close()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 log files (latest.log + rotated), got %d", len(entries))
	}
	data, err := os.ReadFile(latest)
	if err != nil || !strings.Contains(string(data), "rotated line 1") {
		t.Fatalf("unexpected latest.log content: %q err=%v", string(data), err)
	}
}

func TestIsStaticResourcePath(t *testing.T) {
	staticPaths := []string{
		"/assets/main-abc.js",
		"/assets/style.css",
		"/uploads/2026/12/cover.webp",
		"/favicon.svg",
		"/cashew_logo.png",
		"/browser-cache-worker.js",
		"/robots.txt",
		"/fonts/inter.woff2",
	}
	for _, p := range staticPaths {
		if !isStaticResourcePath(p) {
			t.Fatalf("expected %q to be treated as static resource", p)
		}
	}

	nonStatic := []string{"/", "/posts/hello-world", "/api/posts", "/api/site/bootstrap", "/setup", "/admin"}
	for _, p := range nonStatic {
		if isStaticResourcePath(p) {
			t.Fatalf("expected %q NOT to be treated as static resource", p)
		}
	}
}
