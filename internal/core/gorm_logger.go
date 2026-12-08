package core

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// GormLogger bridges GORM logs into zap while allowing only Warn and Error output.
type GormLogger struct {
	slowThreshold time.Duration
	level         gormlogger.LogLevel
}

func NewGormLogger() gormlogger.Interface {
	return &GormLogger{
		slowThreshold: 250 * time.Millisecond,
		level:         gormlogger.Warn,
	}
}

// LogMode keeps GORM capped at Warn/Error (Info/Silent queries are never emitted).
func (g *GormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	next := *g
	switch level {
	case gormlogger.Silent, gormlogger.Error:
		next.level = level
	default:
		next.level = gormlogger.Warn
	}
	return &next
}

// Info intentionally suppresses normal GORM informational messages.
func (g *GormLogger) Info(context.Context, string, ...any) {}

func (g *GormLogger) Warn(_ context.Context, msg string, data ...any) {
	if g.level >= gormlogger.Warn {
		GetLogger().Warn("[gorm] "+msg, data...)
	}
}

func (g *GormLogger) Error(_ context.Context, msg string, data ...any) {
	if g.level >= gormlogger.Error {
		GetLogger().Error("[gorm] "+msg, data...)
	}
}

func (g *GormLogger) Trace(_ context.Context, begin time.Time, fc func() (string, int64), err error) {
	if g.level <= gormlogger.Silent {
		return
	}
	elapsed := time.Since(begin)

	if err != nil && g.level >= gormlogger.Error && !errors.Is(err, gorm.ErrRecordNotFound) {
		sql, rows := fc()
		GetLogger().Error("[gorm] sql error (%s, rows=%d): %v | %s", elapsed.Round(time.Millisecond), rows, err, sql)
		return
	}

	if g.slowThreshold > 0 && elapsed > g.slowThreshold && g.level >= gormlogger.Warn {
		sql, rows := fc()
		GetLogger().Warn("[gorm] slow query (%s >= %s, rows=%d) | %s", elapsed.Round(time.Millisecond), g.slowThreshold, rows, sql)
	}
}
