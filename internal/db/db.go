package db

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/core"
	"github.com/cubevlmu/CashewBlog/internal/model"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Manager struct {
	mu       sync.RWMutex
	db       *gorm.DB
	isSqlite bool
	store    *config.Store
}

func NewManager(store *config.Store) *Manager {
	return &Manager{store: store}
}

func (m *Manager) InitFromConfig() error {
	cfg := m.store.Current()
	if cfg == nil {
		return nil
	}
	return m.ConnectAndMigrate(cfg.Database)
}

func (m *Manager) ConnectAndMigrate(dbCfg config.DatabaseConfig) error {
	gdb, isSqlite, err := Open(dbCfg, m.store.DataDirectory())
	if err != nil {
		return err
	}
	if err := AutoMigrate(gdb); err != nil {
		sqlDB, _ := gdb.DB()
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
		return err
	}
	m.mu.Lock()
	old := m.db
	m.db = gdb
	m.isSqlite = isSqlite
	m.mu.Unlock()

	if old != nil {
		if sqlDB, err := old.DB(); err == nil && sqlDB != nil {
			_ = sqlDB.Close()
		}
	}
	return nil
}

func (m *Manager) Get() *gorm.DB {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.db
}

func (m *Manager) IsSqlite() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.isSqlite
}

func (m *Manager) Close() {
	m.mu.Lock()
	old := m.db
	m.db = nil
	m.mu.Unlock()
	if old != nil {
		if sqlDB, err := old.DB(); err == nil && sqlDB != nil {
			_ = sqlDB.Close()
		}
	}
}

func (m *Manager) HealthCheck(ctx context.Context) (healthy bool, version string, latencyMs float64, errMsg string) {
	gdb := m.Get()
	if gdb == nil {
		return false, "", 0, "database not initialized"
	}
	start := time.Now()
	if m.IsSqlite() {
		var ver string
		if err := gdb.WithContext(ctx).Raw("SELECT 'SQLite ' || sqlite_version()").Scan(&ver).Error; err != nil {
			return false, "", 0, err.Error()
		}
		return true, ver, float64(time.Since(start).Microseconds()) / 1000.0, ""
	}
	var ver string
	if err := gdb.WithContext(ctx).Raw("SELECT current_setting('server_version')").Scan(&ver).Error; err != nil {
		return false, "", 0, err.Error()
	}
	return true, "PostgreSQL " + ver, float64(time.Since(start).Microseconds()) / 1000.0, ""
}

func Open(dbCfg config.DatabaseConfig, dataDir string) (*gorm.DB, bool, error) {
	dsn, err := config.BuildDatabaseDSN(dbCfg, dataDir)
	if err != nil {
		return nil, false, err
	}

	gormCfg := &gorm.Config{
		Logger: core.NewGormLogger(),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	}

	if dbCfg.IsSqlite() {
		gdb, err := gorm.Open(sqlite.Open(dsn), gormCfg)
		if err != nil {
			return nil, true, fmt.Errorf("open sqlite: %w", err)
		}
		if sqlDB, err := gdb.DB(); err == nil {
			sqlDB.SetMaxOpenConns(1)
			sqlDB.SetMaxIdleConns(1)
		}
		pragmas := []string{
			"PRAGMA journal_mode=WAL;",
			"PRAGMA busy_timeout=5000;",
			"PRAGMA foreign_keys=ON;",
			"PRAGMA synchronous=NORMAL;",
		}
		for _, p := range pragmas {
			if err := gdb.Exec(p).Error; err != nil {
				return nil, true, fmt.Errorf("sqlite pragma %q: %w", p, err)
			}
		}
		return gdb, true, nil
	}

	gdb, err := gorm.Open(postgres.Open(dsn), gormCfg)
	if err != nil {
		return nil, false, fmt.Errorf("open postgres: %w", err)
	}
	if sqlDB, err := gdb.DB(); err == nil {
		sqlDB.SetMaxOpenConns(20)
		sqlDB.SetMaxIdleConns(5)
		sqlDB.SetConnMaxLifetime(30 * time.Minute)
	}
	return gdb, false, nil
}

func AutoMigrate(gdb *gorm.DB) error {
	return gdb.AutoMigrate(
		&model.Category{},
		&model.Tag{},
		&model.Series{},
		&model.MediaAsset{},
		&model.Post{},
		&model.PostTag{},
		&model.CustomPage{},
		&model.MediaReference{},
		&model.PostDailyStat{},
		&model.PostViewDedupe{},
		&model.SiteSettingsRecord{},
		&model.SecurityAlert{},
	)
}
