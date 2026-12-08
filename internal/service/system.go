package service

import (
	"bufio"
	"context"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/db"
	"github.com/cubevlmu/CashewBlog/internal/model"
)

type DiskInfoDto struct {
	Path       string `json:"path"`
	TotalBytes *int64 `json:"totalBytes"`
	FreeBytes  *int64 `json:"freeBytes"`
}

type DatabaseInfoDto struct {
	Healthy       bool     `json:"healthy"`
	ServerVersion *string  `json:"serverVersion"`
	LatencyMs     *float64 `json:"latencyMs"`
	Error         *string  `json:"error"`
}

type SystemInfoDto struct {
	Version                    string          `json:"version"`
	StartedAt                  time.Time       `json:"startedAt"`
	UptimeSeconds              int64           `json:"uptimeSeconds"`
	CpuUsagePercent            *float64        `json:"cpuUsagePercent"`
	ProcessorCount             int             `json:"processorCount"`
	ProcessMemoryBytes         int64           `json:"processMemoryBytes"`
	GcHeapBytes                int64           `json:"gcHeapBytes"`
	SystemMemoryTotalBytes     *int64          `json:"systemMemoryTotalBytes"`
	SystemMemoryAvailableBytes *int64          `json:"systemMemoryAvailableBytes"`
	DotnetVersion              string          `json:"dotnetVersion"`
	OsDescription              string          `json:"osDescription"`
	NodeVersion                *string         `json:"nodeVersion"`
	AstroVersion               *string         `json:"astroVersion"`
	Database                   DatabaseInfoDto `json:"database"`
	UploadsDisk                DiskInfoDto     `json:"uploadsDisk"`
	DataDisk                   DiskInfoDto     `json:"dataDisk"`
	UploadsUsageBytes          int64           `json:"uploadsUsageBytes"`
	MediaCount                 int             `json:"mediaCount"`
}

type HealthComponentDto struct {
	Name    string  `json:"name"`
	Healthy bool    `json:"healthy"`
	Detail  *string `json:"detail"`
}

type SystemHealthDto struct {
	Healthy    bool                 `json:"healthy"`
	Components []HealthComponentDto `json:"components"`
}

type SystemInfoService struct {
	opts      config.RuntimeOptions
	store     *config.Store
	dbm       *db.Manager
	storage   *MediaStorage
	startedAt time.Time

	cpuMu        sync.Mutex
	lastSampleAt time.Time
	lastCpuNanos int64
}

func NewSystemInfoService(opts config.RuntimeOptions, store *config.Store, dbm *db.Manager, storage *MediaStorage) *SystemInfoService {
	now := time.Now().UTC()
	return &SystemInfoService{
		opts:         opts,
		store:        store,
		dbm:          dbm,
		storage:      storage,
		startedAt:    now,
		lastSampleAt: now,
		lastCpuNanos: readProcessCpuNanos(),
	}
}

func (s *SystemInfoService) GetInfo(ctx context.Context) SystemInfoDto {
	now := time.Now().UTC()
	dbInfo := s.CheckDatabase(ctx)

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	rssBytes := readProcessRSSBytes()
	if rssBytes <= 0 {
		rssBytes = int64(memStats.Sys)
	}

	sysTotal, sysAvail := readLinuxMemInfo()
	uploadsRoot := s.storage.RootPath()
	dataDir := s.store.DataDirectory()

	mediaCount := 0
	if gdb := s.dbm.Get(); gdb != nil {
		var count int64
		if err := gdb.WithContext(ctx).Model(&model.MediaAsset{}).Count(&count).Error; err == nil {
			mediaCount = int(count)
		}
	}

	return SystemInfoDto{
		Version:                    s.opts.Version,
		StartedAt:                  s.startedAt,
		UptimeSeconds:              int64(now.Sub(s.startedAt).Seconds()),
		CpuUsagePercent:            s.sampleCpuPercent(now),
		ProcessorCount:             runtime.NumCPU(),
		ProcessMemoryBytes:         rssBytes,
		GcHeapBytes:                int64(memStats.HeapAlloc),
		SystemMemoryTotalBytes:     sysTotal,
		SystemMemoryAvailableBytes: sysAvail,
		DotnetVersion:              "Go " + strings.TrimPrefix(runtime.Version(), "go"),
		OsDescription:              readOsDescription(),
		NodeVersion:                nil,
		AstroVersion:               nil,
		Database:                   dbInfo,
		UploadsDisk:                readDiskInfo(uploadsRoot),
		DataDisk:                   readDiskInfo(dataDir),
		UploadsUsageBytes:          s.storage.GetUsageBytes(),
		MediaCount:                 mediaCount,
	}
}

func (s *SystemInfoService) CheckDatabase(ctx context.Context) DatabaseInfoDto {
	healthy, ver, lat, errMsg := s.dbm.HealthCheck(ctx)
	var verPtr *string
	if ver != "" {
		verPtr = &ver
	}
	var latPtr *float64
	if lat > 0 || healthy {
		latPtr = &lat
	}
	var errPtr *string
	if errMsg != "" {
		errPtr = &errMsg
	}
	return DatabaseInfoDto{
		Healthy:       healthy,
		ServerVersion: verPtr,
		LatencyMs:     latPtr,
		Error:         errPtr,
	}
}

func (s *SystemInfoService) GetHealth(ctx context.Context) SystemHealthDto {
	dbInfo := s.CheckDatabase(ctx)
	dbDetail := dbInfo.Error
	if dbInfo.Healthy {
		dbDetail = dbInfo.ServerVersion
	}

	storageHealthy := false
	storageDetail := "Uploads directory not writable"
	uploadsRoot := s.storage.RootPath()
	if err := os.MkdirAll(uploadsRoot, 0o755); err == nil {
		probe, err := os.CreateTemp(uploadsRoot, ".health-*")
		if err == nil {
			name := probe.Name()
			_ = probe.Close()
			_ = os.Remove(name)
			storageHealthy = true
			storageDetail = uploadsRoot
		} else {
			storageDetail = err.Error()
		}
	} else {
		storageDetail = err.Error()
	}

	webDetail := "Embedded Go/Vite static bundle"
	components := []HealthComponentDto{
		{Name: "database", Healthy: dbInfo.Healthy, Detail: dbDetail},
		{Name: "web", Healthy: true, Detail: &webDetail},
		{Name: "storage", Healthy: storageHealthy, Detail: &storageDetail},
	}

	return SystemHealthDto{
		Healthy:    dbInfo.Healthy && storageHealthy,
		Components: components,
	}
}

func (s *SystemInfoService) sampleCpuPercent(now time.Time) *float64 {
	s.cpuMu.Lock()
	defer s.cpuMu.Unlock()

	currentNanos := readProcessCpuNanos()
	elapsedWall := now.Sub(s.lastSampleAt).Nanoseconds()
	if elapsedWall <= 100_000_000 {
		return nil
	}

	cpuDelta := currentNanos - s.lastCpuNanos
	s.lastSampleAt = now
	s.lastCpuNanos = currentNanos
	if cpuDelta < 0 {
		cpuDelta = 0
	}

	cores := float64(runtime.NumCPU())
	if cores < 1 {
		cores = 1
	}
	pct := float64(cpuDelta) / (float64(elapsedWall) * cores) * 100.0
	if pct > 100 {
		pct = 100
	}
	return &pct
}

func readProcessCpuNanos() int64 {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0
	}
	return ru.Utime.Nano() + ru.Stime.Nano()
}

func readProcessRSSBytes() int64 {
	data, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) < 2 {
		return 0
	}
	pages, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return 0
	}
	return pages * int64(os.Getpagesize())
}

func readLinuxMemInfo() (*int64, *int64) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return nil, nil
	}
	defer f.Close()

	var total, avail *int64
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "MemTotal:") {
			if kb := parseMemInfoKB(line); kb >= 0 {
				v := kb * 1024
				total = &v
			}
		} else if strings.HasPrefix(line, "MemAvailable:") {
			if kb := parseMemInfoKB(line); kb >= 0 {
				v := kb * 1024
				avail = &v
			}
		}
		if total != nil && avail != nil {
			break
		}
	}
	return total, avail
}

func parseMemInfoKB(line string) int64 {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return -1
	}
	v, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return -1
	}
	return v
}

func readDiskInfo(path string) DiskInfoDto {
	if path == "" {
		return DiskInfoDto{Path: ""}
	}
	target := path
	if _, err := os.Stat(target); os.IsNotExist(err) {
		target = "/"
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(target, &st); err != nil {
		return DiskInfoDto{Path: path}
	}
	total := int64(st.Blocks) * int64(st.Bsize)
	free := int64(st.Bavail) * int64(st.Bsize)
	return DiskInfoDto{
		Path:       path,
		TotalBytes: &total,
		FreeBytes:  &free,
	}
}

func readOsDescription() string {
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				name := strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), `"`)
				if name != "" {
					return name + " (" + runtime.GOARCH + ")"
				}
			}
		}
	}
	return runtime.GOOS + "/" + runtime.GOARCH
}

// StartMaintenanceWorker runs periodic cleanup every hour until ctx is cancelled.
func StartMaintenanceWorker(ctx context.Context, dbm *db.Manager, analytics *AnalyticsService) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	run := func() {
		now := time.Now().UTC()
		analytics.PruneExpired(ctx, now)
		if gdb := dbm.Get(); gdb != nil {
			cutoff := now.AddDate(0, 0, -30)
			var expired []model.Post
			if err := gdb.WithContext(ctx).
				Where("\"DeletedAt\" IS NOT NULL AND \"DeletedAt\" < ?", cutoff).
				Find(&expired).Error; err == nil {
				for _, p := range expired {
					_ = RemoveMediaOwnerReferences(ctx, gdb, model.MediaOwnerPost, p.ID)
					_ = gdb.WithContext(ctx).Where("\"PostId\" = ?", p.ID).Delete(&model.PostTag{}).Error
					_ = gdb.WithContext(ctx).Where("\"PostId\" = ?", p.ID).Delete(&model.PostDailyStat{}).Error
					_ = gdb.WithContext(ctx).Where("\"PostId\" = ?", p.ID).Delete(&model.PostViewDedupe{}).Error
					_ = gdb.WithContext(ctx).Delete(&model.Post{}, "\"Id\" = ?", p.ID).Error
				}
			}
		}
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}
