package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"sync"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/db"
	"github.com/cubevlmu/CashewBlog/internal/model"
	"gorm.io/gorm"
)

const ViewDedupeWindow = 30 * time.Minute

type ViewResult struct {
	Counted   bool  `json:"counted"`
	ViewCount int64 `json:"viewCount"`
}

type DailyViewsDto struct {
	Date  string `json:"date"`
	Views int64  `json:"views"`
}

type TopPostDto struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Slug      string `json:"slug"`
	ViewCount int64  `json:"viewCount"`
}

type RecentPostDto struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Status      string     `json:"status"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	PublishedAt *time.Time `json:"publishedAt"`
}

type AnalyticsOverviewDto struct {
	TotalPosts     int             `json:"totalPosts"`
	PublishedPosts int             `json:"publishedPosts"`
	Drafts         int             `json:"drafts"`
	PrivatePosts   int             `json:"privatePosts"`
	Trash          int             `json:"trash"`
	TotalViews     int64           `json:"totalViews"`
	TodayViews     int64           `json:"todayViews"`
	Range          string          `json:"range"`
	Timezone       string          `json:"timezone"`
	Daily          []DailyViewsDto `json:"daily"`
	TopPosts       []TopPostDto    `json:"topPosts"`
	RecentPosts    []RecentPostDto `json:"recentPosts"`
}

type PostAnalyticsDto struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"publishedAt"`
	ViewCount   int64      `json:"viewCount"`
	TodayViews  int64      `json:"todayViews"`
	Views7d     int64      `json:"views7d"`
	Views30d    int64      `json:"views30d"`
}

type AnalyticsService struct {
	dbm      *db.Manager
	store    *config.Store
	settings *SettingsService
	viewMu   sync.Mutex
}

func NewAnalyticsService(dbm *db.Manager, store *config.Store, settings *SettingsService) *AnalyticsService {
	return &AnalyticsService{dbm: dbm, store: store, settings: settings}
}

func HashVisitor(ip, ua string, pepper []byte) string {
	h := sha256.New()
	h.Write([]byte(ip))
	h.Write([]byte{'\n'})
	h.Write([]byte(ua))
	h.Write([]byte{'\n'})
	h.Write(pepper)
	return hex.EncodeToString(h.Sum(nil))
}

func (s *AnalyticsService) RecordView(ctx context.Context, slug, ip, userAgent string) (*ViewResult, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return nil, ErrSetupRequired()
	}
	var post model.Post
	if err := gdb.WithContext(ctx).Select("\"Id\", \"ViewCount\"").
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ? AND \"Slug\" = ?", model.PostStatusPublished, slug).
		First(&post).Error; err != nil {
		return nil, nil
	}

	tz := "Asia/Shanghai"
	if cfg, err := s.settings.Get(ctx); err == nil && cfg.General.Timezone != "" {
		tz = cfg.General.Timezone
	}
	now := time.Now().UTC()
	today := LocalDate(now, tz)
	visitorHash := HashVisitor(ip, userAgent, s.store.VisitorPepper())

	s.viewMu.Lock()
	defer s.viewMu.Unlock()

	counted := false
	var currentViews int64
	err := gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var dedupe model.PostViewDedupe
		findErr := tx.Where("\"PostId\" = ? AND \"VisitorHash\" = ?", post.ID, visitorHash).First(&dedupe).Error
		expiresAt := now.Add(ViewDedupeWindow)
		if findErr != nil {
			if err := tx.Create(&model.PostViewDedupe{
				PostID:      post.ID,
				VisitorHash: visitorHash,
				ExpiresAt:   expiresAt,
			}).Error; err != nil {
				return err
			}
			counted = true
		} else if !dedupe.ExpiresAt.After(now) {
			if err := tx.Model(&model.PostViewDedupe{}).
				Where("\"PostId\" = ? AND \"VisitorHash\" = ?", post.ID, visitorHash).
				Update("ExpiresAt", expiresAt).Error; err != nil {
				return err
			}
			counted = true
		}

		if counted {
			if err := tx.Model(&model.Post{}).Where("\"Id\" = ?", post.ID).
				UpdateColumn("ViewCount", gorm.Expr("\"ViewCount\" + 1")).Error; err != nil {
				return err
			}
			res := tx.Model(&model.PostDailyStat{}).
				Where("\"PostId\" = ? AND \"Date\" = ?", post.ID, today).
				UpdateColumn("Views", gorm.Expr("\"Views\" + 1"))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				if err := tx.Create(&model.PostDailyStat{
					PostID: post.ID,
					Date:   today,
					Views:  1,
				}).Error; err != nil {
					return err
				}
			}
		}

		var updatedPost model.Post
		if err := tx.Select("\"ViewCount\"").Where("\"Id\" = ?", post.ID).First(&updatedPost).Error; err != nil {
			return err
		}
		currentViews = updatedPost.ViewCount
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &ViewResult{Counted: counted, ViewCount: currentViews}, nil
}

func (s *AnalyticsService) Overview(ctx context.Context, rangeStr string) (AnalyticsOverviewDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AnalyticsOverviewDto{}, ErrSetupRequired()
	}
	days := 7
	if rangeStr == "30d" {
		days = 30
	}
	site, err := s.settings.Get(ctx)
	if err != nil {
		return AnalyticsOverviewDto{}, err
	}
	now := time.Now().UTC()
	todayStr := LocalDate(now, site.General.Timezone)
	todayDate, _ := time.Parse("2006-01-02", todayStr)
	fromDate := todayDate.AddDate(0, 0, -(days - 1))
	fromStr := fromDate.Format("2006-01-02")

	var statusCounts []struct {
		Status model.PostStatus `gorm:"column:Status"`
		Cnt    int              `gorm:"column:cnt"`
	}
	_ = gdb.WithContext(ctx).Model(&model.Post{}).
		Select("\"Status\", COUNT(*) as cnt").
		Where("\"DeletedAt\" IS NULL").
		Group("\"Status\"").Scan(&statusCounts).Error
	byStatus := make(map[model.PostStatus]int)
	totalPosts := 0
	for _, c := range statusCounts {
		byStatus[c.Status] = c.Cnt
		totalPosts += c.Cnt
	}

	var trash int64
	_ = gdb.WithContext(ctx).Model(&model.Post{}).Where("\"DeletedAt\" IS NOT NULL").Count(&trash).Error
	var totalViews int64
	_ = gdb.WithContext(ctx).Model(&model.Post{}).Select("COALESCE(SUM(\"ViewCount\"), 0)").Where("\"DeletedAt\" IS NULL").Scan(&totalViews).Error

	var dailyRows []struct {
		Date  string `gorm:"column:Date"`
		Views int64  `gorm:"column:views"`
	}
	_ = gdb.WithContext(ctx).Model(&model.PostDailyStat{}).
		Select("\"Date\", COALESCE(SUM(\"Views\"), 0) as views").
		Where("\"Date\" >= ? AND \"Date\" <= ?", fromStr, todayStr).
		Group("\"Date\"").Scan(&dailyRows).Error
	dailyMap := make(map[string]int64, len(dailyRows))
	for _, r := range dailyRows {
		dailyMap[r.Date] = r.Views
	}

	series := make([]DailyViewsDto, 0, days)
	for i := 0; i < days; i++ {
		d := fromDate.AddDate(0, 0, i).Format("2006-01-02")
		series = append(series, DailyViewsDto{Date: d, Views: dailyMap[d]})
	}

	var topModels []model.Post
	_ = gdb.WithContext(ctx).Select("\"Id\", \"Title\", \"Slug\", \"ViewCount\"").
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ?", model.PostStatusPublished).
		Order("\"ViewCount\" DESC, \"PublishedAt\" DESC").Limit(10).Find(&topModels).Error
	topPosts := make([]TopPostDto, 0, len(topModels))
	for _, p := range topModels {
		topPosts = append(topPosts, TopPostDto{ID: p.ID, Title: p.Title, Slug: p.Slug, ViewCount: p.ViewCount})
	}

	var recentModels []model.Post
	_ = gdb.WithContext(ctx).Select("\"Id\", \"Title\", \"Slug\", \"Status\", \"UpdatedAt\", \"PublishedAt\"").
		Where("\"DeletedAt\" IS NULL").
		Order("\"UpdatedAt\" DESC").Limit(10).Find(&recentModels).Error
	recentPosts := make([]RecentPostDto, 0, len(recentModels))
	for _, p := range recentModels {
		recentPosts = append(recentPosts, RecentPostDto{
			ID: p.ID, Title: p.Title, Slug: p.Slug, Status: p.Status.String(),
			UpdatedAt: p.UpdatedAt, PublishedAt: p.PublishedAt,
		})
	}

	todayViews := int64(0)
	if len(series) > 0 {
		todayViews = series[len(series)-1].Views
	}

	return AnalyticsOverviewDto{
		TotalPosts:     totalPosts,
		PublishedPosts: byStatus[model.PostStatusPublished],
		Drafts:         byStatus[model.PostStatusDraft],
		PrivatePosts:   byStatus[model.PostStatusPrivate],
		Trash:          int(trash),
		TotalViews:     totalViews,
		TodayViews:     todayViews,
		Range:          rangeStrOr(days),
		Timezone:       site.General.Timezone,
		Daily:          series,
		TopPosts:       topPosts,
		RecentPosts:    recentPosts,
	}, nil
}

func rangeStrOr(days int) string {
	if days == 30 {
		return "30d"
	}
	return "7d"
}

func (s *AnalyticsService) Posts(ctx context.Context, sortBy string, page, pageSize int) (PagedResult[PostAnalyticsDto], error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return PagedResult[PostAnalyticsDto]{}, ErrSetupRequired()
	}
	p, size := NormalizePaging(page, pageSize, 20, 100)
	site, _ := s.settings.Get(ctx)
	todayStr := LocalDate(time.Now().UTC(), site.General.Timezone)
	todayDate, _ := time.Parse("2006-01-02", todayStr)
	d7Str := todayDate.AddDate(0, 0, -6).Format("2006-01-02")
	d30Str := todayDate.AddDate(0, 0, -29).Format("2006-01-02")

	var posts []model.Post
	if err := gdb.WithContext(ctx).Select("\"Id\", \"Title\", \"Slug\", \"Status\", \"PublishedAt\", \"ViewCount\"").
		Where("\"DeletedAt\" IS NULL").Find(&posts).Error; err != nil {
		return PagedResult[PostAnalyticsDto]{}, err
	}
	var stats []model.PostDailyStat
	_ = gdb.WithContext(ctx).Where("\"Date\" >= ?", d30Str).Find(&stats).Error

	todayMap := make(map[string]int64)
	d7Map := make(map[string]int64)
	d30Map := make(map[string]int64)
	for _, st := range stats {
		d30Map[st.PostID] += st.Views
		if st.Date >= d7Str {
			d7Map[st.PostID] += st.Views
		}
		if st.Date == todayStr {
			todayMap[st.PostID] += st.Views
		}
	}

	rows := make([]PostAnalyticsDto, 0, len(posts))
	for _, post := range posts {
		rows = append(rows, PostAnalyticsDto{
			ID: post.ID, Title: post.Title, Slug: post.Slug, Status: post.Status.String(),
			PublishedAt: post.PublishedAt, ViewCount: post.ViewCount,
			TodayViews: todayMap[post.ID], Views7d: d7Map[post.ID], Views30d: d30Map[post.ID],
		})
	}

	sort.Slice(rows, func(i, j int) bool {
		switch sortBy {
		case "today":
			if rows[i].TodayViews != rows[j].TodayViews {
				return rows[i].TodayViews > rows[j].TodayViews
			}
		case "views7d":
			if rows[i].Views7d != rows[j].Views7d {
				return rows[i].Views7d > rows[j].Views7d
			}
		case "views30d":
			if rows[i].Views30d != rows[j].Views30d {
				return rows[i].Views30d > rows[j].Views30d
			}
		case "title":
			return rows[i].Title < rows[j].Title
		case "publishedAt":
			pi, pj := rows[i].PublishedAt, rows[j].PublishedAt
			if (pi != nil) != (pj != nil) {
				return pi != nil
			}
			if pi != nil && pj != nil {
				return pi.After(*pj)
			}
		}
		return rows[i].ViewCount > rows[j].ViewCount
	})

	total := len(rows)
	start := (p - 1) * size
	if start >= total {
		return NewPagedResult([]PostAnalyticsDto{}, p, size, total), nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return NewPagedResult(rows[start:end], p, size, total), nil
}

func (s *AnalyticsService) PruneExpired(ctx context.Context, now time.Time) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return
	}
	_ = gdb.WithContext(ctx).Where("\"ExpiresAt\" <= ?", now).Delete(&model.PostViewDedupe{}).Error
}
