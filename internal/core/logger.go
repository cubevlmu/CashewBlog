package core

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type LogConfig struct {
	Name             string
	LogDir           string
	RecordLog        bool
	AutoCleanOldLogs bool
	MaxLogFiles      int
	CleanUpAmount    int
	Level            zapcore.Level
}

func DefaultLogConfig(logDir string) LogConfig {
	lvl := zapcore.InfoLevel
	switch strings.ToLower(strings.TrimSpace(os.Getenv("CASHEWBLOG_LOG_LEVEL"))) {
	case "debug":
		lvl = zapcore.DebugLevel
	case "warn", "warning":
		lvl = zapcore.WarnLevel
	case "error":
		lvl = zapcore.ErrorLevel
	}

	record := logDir != ""
	if raw := strings.TrimSpace(os.Getenv("CASHEWBLOG_RECORD_LOG")); raw != "" {
		record = strings.EqualFold(raw, "true") || raw == "1"
	}

	return LogConfig{
		Name:             "cashew",
		LogDir:           logDir,
		RecordLog:        record,
		AutoCleanOldLogs: true,
		MaxLogFiles:      14,
		CleanUpAmount:    7,
		Level:            lvl,
	}
}

type Logger struct {
	logger *zap.Logger
	file   *os.File
}

var (
	loggerMu      sync.RWMutex
	defaultLogger *Logger
)

func InitLogger(cfg LogConfig) *Logger {
	l := createLogger(cfg)
	loggerMu.Lock()
	old := defaultLogger
	defaultLogger = l
	loggerMu.Unlock()
	if old != nil {
		old.Close()
	}
	return l
}

func GetLogger() *Logger {
	loggerMu.RLock()
	l := defaultLogger
	loggerMu.RUnlock()
	if l != nil {
		return l
	}

	loggerMu.Lock()
	defer loggerMu.Unlock()
	if defaultLogger == nil {
		defaultLogger = createLogger(LogConfig{
			Name:      "cashew",
			RecordLog: false,
			Level:     zapcore.InfoLevel,
		})
	}
	return defaultLogger
}

func Sync() {
	loggerMu.RLock()
	l := defaultLogger
	loggerMu.RUnlock()
	if l != nil {
		l.Close()
	}
}

func (l *Logger) Close() {
	if l == nil {
		return
	}
	if l.logger != nil {
		_ = l.logger.Sync()
	}
	if l.file != nil {
		_ = l.file.Close()
		l.file = nil
	}
}

func (l *Logger) GetZap() *zap.Logger {
	return l.logger
}

func formatMsg(tmp string, args ...any) string {
	if len(args) == 0 {
		return tmp
	}
	return fmt.Sprintf(tmp, args...)
}

func (l *Logger) Info(tmp string, args ...any) {
	l.logger.Info(formatMsg(tmp, args...))
}

func (l *Logger) Warn(tmp string, args ...any) {
	l.logger.Warn(formatMsg(tmp, args...))
}

func (l *Logger) Error(tmp string, args ...any) {
	l.logger.Error(formatMsg(tmp, args...))
}

func (l *Logger) Debug(tmp string, args ...any) {
	l.logger.Debug(formatMsg(tmp, args...))
}

func LogInfo(tmp string, args ...any) {
	GetLogger().logger.WithOptions(zap.AddCallerSkip(1)).Info(formatMsg(tmp, args...))
}

func LogWarn(tmp string, args ...any) {
	GetLogger().logger.WithOptions(zap.AddCallerSkip(1)).Warn(formatMsg(tmp, args...))
}

func LogError(tmp string, args ...any) {
	GetLogger().logger.WithOptions(zap.AddCallerSkip(1)).Error(formatMsg(tmp, args...))
}

func LogDebug(tmp string, args ...any) {
	GetLogger().logger.WithOptions(zap.AddCallerSkip(1)).Debug(formatMsg(tmp, args...))
}

func customTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format("15:04:05 -0700"))
}

func customLevelEncoder(l zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	var color string
	switch l {
	case zapcore.DebugLevel:
		color = "\033[36m[D]\033[0m"
	case zapcore.InfoLevel:
		color = "\033[32m[I]\033[0m"
	case zapcore.WarnLevel:
		color = "\033[33m[W]\033[0m"
	case zapcore.ErrorLevel:
		color = "\033[31m[E]\033[0m"
	default:
		color = fmt.Sprintf("%v", l)
	}
	enc.AppendString(color)
}

func customLevelEncoderWithoutColor(l zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	var level string
	switch l {
	case zapcore.DebugLevel:
		level = "[DEBUG]"
	case zapcore.InfoLevel:
		level = "[INFO]"
	case zapcore.WarnLevel:
		level = "[WARN]"
	case zapcore.ErrorLevel:
		level = "[ERROR]"
	default:
		level = fmt.Sprintf("%v", l)
	}
	enc.AppendString(level)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func setupLogFile(cfg LogConfig) (*os.File, error) {
	if err := os.MkdirAll(cfg.LogDir, 0o755); err != nil {
		return nil, fmt.Errorf("create log dir failed: %w", err)
	}
	logPath := filepath.Join(cfg.LogDir, "latest.log")

	if fileExists(logPath) {
		timestamp := time.Now().Format("2006_01_02_15_04_05")
		backupName := fmt.Sprintf("log_%s.log", timestamp)
		backupPath := filepath.Join(cfg.LogDir, backupName)
		if err := os.Rename(logPath, backupPath); err != nil {
			return nil, fmt.Errorf("log rotate failed: %w", err)
		}
	}

	if cfg.AutoCleanOldLogs && cfg.MaxLogFiles > 0 && cfg.CleanUpAmount > 0 {
		if err := cleanUpOldLogs(cfg.LogDir, cfg.MaxLogFiles, cfg.CleanUpAmount); err != nil {
			fmt.Printf("[WARN] remove old logs failed, err:%v\n", err)
		}
	}

	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log: %w", err)
	}
	return logFile, nil
}

type fileInfoWithPath struct {
	path string
	info fs.FileInfo
}

func cleanUpOldLogs(dir string, maxFiles, deleteCount int) error {
	var files []fileInfoWithPath

	err := filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			files = append(files, fileInfoWithPath{path: path, info: info})
		}
		return nil
	})
	if err != nil {
		return err
	}

	if len(files) <= maxFiles {
		return nil
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].info.ModTime().Before(files[j].info.ModTime())
	})

	toDelete := len(files) - maxFiles
	if toDelete > deleteCount {
		toDelete = deleteCount
	}

	for i := 0; i < toDelete; i++ {
		_ = os.Remove(files[i].path)
	}

	return nil
}

func createLogger(cfg LogConfig) *Logger {
	var logFile *os.File
	fileEnabled := false
	if cfg.RecordLog && cfg.LogDir != "" {
		f, err := setupLogFile(cfg)
		if err != nil {
			fmt.Println("[ERROR] Failed to create latest.log for logger", err)
		} else {
			logFile = f
			fileEnabled = true
		}
	}

	name := cfg.Name
	if name == "" {
		name = "cashew"
	}

	encoderCfg := zapcore.EncoderConfig{
		TimeKey:        "T",
		LevelKey:       "L",
		NameKey:        "N",
		CallerKey:      "",
		MessageKey:     "M",
		EncodeTime:     customTimeEncoder,
		EncodeLevel:    customLevelEncoder,
		EncodeName:     zapcore.FullNameEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
	}

	consoleEncoder := zapcore.NewConsoleEncoder(encoderCfg)
	consoleWS := zapcore.Lock(os.Stdout)
	cores := []zapcore.Core{
		zapcore.NewCore(consoleEncoder, consoleWS, cfg.Level),
	}

	if fileEnabled {
		encoderCfgForFile := zapcore.EncoderConfig{
			TimeKey:        "T",
			LevelKey:       "L",
			NameKey:        "N",
			CallerKey:      "",
			MessageKey:     "M",
			EncodeTime:     customTimeEncoder,
			EncodeLevel:    customLevelEncoderWithoutColor,
			EncodeName:     zapcore.FullNameEncoder,
			EncodeDuration: zapcore.SecondsDurationEncoder,
		}
		fileEncoder := zapcore.NewConsoleEncoder(encoderCfgForFile)
		fileWS := zapcore.AddSync(logFile)
		cores = append(cores, zapcore.NewCore(fileEncoder, fileWS, cfg.Level))
	}

	zcore := zapcore.NewTee(cores...)
	logger := zap.New(zcore, zap.AddCaller(), zap.AddCallerSkip(1)).Named(name)
	return &Logger{
		logger: logger,
		file:   logFile,
	}
}

func isStaticResourcePath(rawPath string) bool {
	p := strings.ToLower(rawPath)
	if strings.HasPrefix(p, "/assets/") || strings.HasPrefix(p, "/uploads/") {
		return true
	}
	switch p {
	case "/favicon.svg", "/favicon.ico", "/cashew_logo.png", "/browser-cache-worker.js", "/robots.txt":
		return true
	}
	ext := strings.ToLower(filepath.Ext(p))
	switch ext {
	case ".js", ".mjs", ".css", ".png", ".jpg", ".jpeg", ".webp", ".gif", ".svg", ".ico", ".woff", ".woff2", ".ttf", ".otf", ".map":
		return true
	}
	return false
}

// GinLogger logs HTTP requests through the zap logger instead of Gin's default stdout writer.
// Static asset/resource requests (<400) are logged at Debug level so Info stays clean.
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		reqPath := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		fullPath := reqPath
		if raw != "" {
			fullPath = reqPath + "?" + raw
		}

		msg := fmt.Sprintf("%3d %13v %-15s %-6s %s",
			status,
			latency.Round(time.Microsecond),
			c.ClientIP(),
			c.Request.Method,
			fullPath,
		)
		l := GetLogger()
		switch {
		case status >= http.StatusInternalServerError:
			l.Error("%s", msg)
		case status >= http.StatusBadRequest:
			l.Warn("%s", msg)
		case isStaticResourcePath(reqPath):
			l.Debug("%s", msg)
		default:
			l.Info("%s", msg)
		}
	}
}

// GinRecovery recovers from panics and records stack traces via zap.
func GinRecovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				GetLogger().Error("panic recovered on %s %s: %v\n%s",
					c.Request.Method,
					c.Request.URL.Path,
					rec,
					string(debug.Stack()),
				)
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()
		c.Next()
	}
}
