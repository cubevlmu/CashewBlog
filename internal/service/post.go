package service

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/db"
	"github.com/cubevlmu/CashewBlog/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const TrashRetentionDays = 30

type SeriesRef struct {
	Title string `json:"title"`
	Slug  string `json:"slug"`
	Order *int   `json:"order"`
}

type CoverDto struct {
	Url      string  `json:"url"`
	ThumbUrl *string `json:"thumbUrl"`
	Width    *int    `json:"width"`
	Height   *int    `json:"height"`
	Alt      *string `json:"alt"`
}

type PostLinkDto struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type SeriesPostLinkDto struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Order *int   `json:"order"`
}

type AdminTagRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type PostSummaryDto struct {
	ID          string     `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Cover       *CoverDto  `json:"cover"`
	Category    *TermRef   `json:"category"`
	Tags        []TermRef  `json:"tags"`
	Series      *SeriesRef `json:"series"`
	IsPinned    bool       `json:"isPinned"`
	PublishedAt *time.Time `json:"publishedAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	WordCount   int        `json:"wordCount"`
	ViewCount   int64      `json:"viewCount"`
}

type PostDetailDto struct {
	ID              string              `json:"id"`
	Slug            string              `json:"slug"`
	Title           string              `json:"title"`
	Description     string              `json:"description"`
	Cover           *CoverDto           `json:"cover"`
	Category        *TermRef            `json:"category"`
	Tags            []TermRef           `json:"tags"`
	Series          *SeriesRef          `json:"series"`
	IsPinned        bool                `json:"isPinned"`
	PublishedAt     *time.Time          `json:"publishedAt"`
	UpdatedAt       time.Time           `json:"updatedAt"`
	WordCount       int                 `json:"wordCount"`
	ViewCount       int64               `json:"viewCount"`
	ContentMarkdown string              `json:"contentMarkdown"`
	SeoTitle        string              `json:"seoTitle"`
	SeoDescription  string              `json:"seoDescription"`
	Status          string              `json:"status"`
	Previous        *PostLinkDto        `json:"previous"`
	Next            *PostLinkDto        `json:"next"`
	Related         []PostSummaryDto    `json:"related"`
	SeriesPosts     []SeriesPostLinkDto `json:"seriesPosts"`
}

type FeedItemDto struct {
	ID              string     `json:"id"`
	Slug            string     `json:"slug"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Cover           *CoverDto  `json:"cover"`
	Category        *TermRef   `json:"category"`
	Tags            []TermRef  `json:"tags"`
	Series          *SeriesRef `json:"series"`
	IsPinned        bool       `json:"isPinned"`
	PublishedAt     *time.Time `json:"publishedAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	WordCount       int        `json:"wordCount"`
	ViewCount       int64      `json:"viewCount"`
	ContentMarkdown string     `json:"contentMarkdown"`
}

type SeriesDetailDto struct {
	Title             string           `json:"title"`
	Slug              string           `json:"slug"`
	Description       *string          `json:"description"`
	Status            string           `json:"status"`
	Count             int              `json:"count"`
	DefaultCategory   *TermRef         `json:"defaultCategory"`
	LatestPublishedAt *time.Time       `json:"latestPublishedAt"`
	UpdatedAt         time.Time        `json:"updatedAt"`
	Posts             []PostSummaryDto `json:"posts"`
}

type SitemapEntry struct {
	Slug      string    `json:"slug"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type SitemapDto struct {
	Posts      []SitemapEntry `json:"posts"`
	Pages      []SitemapEntry `json:"pages"`
	Categories []string       `json:"categories"`
	Tags       []string       `json:"tags"`
	Series     []string       `json:"series"`
}

type AdminPostListItemDto struct {
	ID             string        `json:"id"`
	Title          string        `json:"title"`
	Slug           string        `json:"slug"`
	Status         string        `json:"status"`
	Cover          *CoverDto     `json:"cover"`
	Category       *TermRef      `json:"category"`
	Tags           []AdminTagRef `json:"tags"`
	Series         *SeriesRef    `json:"series"`
	IsPinned       bool          `json:"isPinned"`
	HasWorkingCopy bool          `json:"hasWorkingCopy"`
	WordCount      int           `json:"wordCount"`
	ViewCount      int64         `json:"viewCount"`
	CreatedAt      time.Time     `json:"createdAt"`
	UpdatedAt      time.Time     `json:"updatedAt"`
	PublishedAt    *time.Time    `json:"publishedAt"`
	DeletedAt      *time.Time    `json:"deletedAt"`
	PurgeAt        *time.Time    `json:"purgeAt"`
}

type AdminPostDto struct {
	ID                     string        `json:"id"`
	Title                  string        `json:"title"`
	Slug                   string        `json:"slug"`
	Description            *string       `json:"description"`
	Excerpt                string        `json:"excerpt"`
	ContentMarkdown        string        `json:"contentMarkdown"`
	EditingContentMarkdown *string       `json:"editingContentMarkdown"`
	EditingSavedAt         *time.Time    `json:"editingSavedAt"`
	HasWorkingCopy         bool          `json:"hasWorkingCopy"`
	CoverMediaId           *string       `json:"coverMediaId"`
	Cover                  *CoverDto     `json:"cover"`
	CategoryId             *string       `json:"categoryId"`
	Category               *TermRef      `json:"category"`
	SeriesId               *string       `json:"seriesId"`
	Series                 *SeriesRef    `json:"series"`
	SeriesOrder            *int          `json:"seriesOrder"`
	Tags                   []AdminTagRef `json:"tags"`
	Status                 string        `json:"status"`
	IsPinned               bool          `json:"isPinned"`
	SeoTitle               *string       `json:"seoTitle"`
	SeoDescription         *string       `json:"seoDescription"`
	WordCount              int           `json:"wordCount"`
	ViewCount              int64         `json:"viewCount"`
	CreatedAt              time.Time     `json:"createdAt"`
	UpdatedAt              time.Time     `json:"updatedAt"`
	PublishedAt            *time.Time    `json:"publishedAt"`
	DeletedAt              *time.Time    `json:"deletedAt"`
	PurgeAt                *time.Time    `json:"purgeAt"`
}

type UpsertPostRequest struct {
	Title           *string  `json:"title"`
	Slug            *string  `json:"slug"`
	Description     *string  `json:"description"`
	ContentMarkdown *string  `json:"contentMarkdown"`
	CoverMediaId    *string  `json:"coverMediaId"`
	CategoryId      *string  `json:"categoryId"`
	SeriesId        *string  `json:"seriesId"`
	SeriesOrder     *int     `json:"seriesOrder"`
	Tags            []string `json:"tags"`
	IsPinned        *bool    `json:"isPinned"`
	SeoTitle        *string  `json:"seoTitle"`
	SeoDescription  *string  `json:"seoDescription"`
}

type AutosavePostRequest struct {
	ContentMarkdown *string `json:"contentMarkdown"`
	Title           *string `json:"title"`
}

type AutosaveResult struct {
	Status         string    `json:"status"`
	HasWorkingCopy bool      `json:"hasWorkingCopy"`
	EditingSavedAt time.Time `json:"editingSavedAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type BulkDeleteRequest struct {
	Ids []string `json:"ids"`
}

type BulkDeleteResult struct {
	DeletedCount int `json:"deletedCount"`
}

type PostService struct {
	dbm      *db.Manager
	taxonomy *TaxonomyService
	cache    *PublicCache
}

func NewPostService(dbm *db.Manager, taxonomy *TaxonomyService, cache *PublicCache) *PostService {
	return &PostService{dbm: dbm, taxonomy: taxonomy, cache: cache}
}

type AdminPostQuery struct {
	Q          string
	Status     *model.PostStatus
	CategoryID string
	TagID      string
	SeriesID   string
	Trash      bool
	Sort       string
	Order      string
	Page       int
	PageSize   int
}

func (s *PostService) List(ctx context.Context, q AdminPostQuery) (PagedResult[AdminPostListItemDto], error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return PagedResult[AdminPostListItemDto]{}, ErrSetupRequired()
	}
	page, size := NormalizePaging(q.Page, q.PageSize, 20, 200)
	query := gdb.WithContext(ctx).Model(&model.Post{})
	if q.Trash {
		query = query.Where("\"DeletedAt\" IS NOT NULL")
	} else {
		query = query.Where("\"DeletedAt\" IS NULL")
	}

	if strings.TrimSpace(q.Q) != "" {
		like := "%" + strings.ToLower(strings.TrimSpace(q.Q)) + "%"
		query = query.Where("LOWER(\"Title\") LIKE ? OR LOWER(\"Slug\") LIKE ?", like, like)
	}
	if q.Status != nil {
		query = query.Where("\"Status\" = ?", *q.Status)
	}
	if q.CategoryID != "" {
		query = query.Where("\"CategoryId\" = ?", q.CategoryID)
	}
	if q.TagID != "" {
		query = query.Where("\"Id\" IN (?)", gdb.Table("PostTags").Select("\"PostId\"").Where("\"TagId\" = ?", q.TagID))
	}
	if q.SeriesID != "" {
		query = query.Where("\"SeriesId\" = ?", q.SeriesID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return PagedResult[AdminPostListItemDto]{}, err
	}

	dir := "DESC"
	if strings.EqualFold(q.Order, "asc") {
		dir = "ASC"
	}
	col := "\"UpdatedAt\""
	switch strings.ToLower(q.Sort) {
	case "title":
		col = "\"Title\""
	case "createdat":
		col = "\"CreatedAt\""
	case "publishedat":
		col = "\"PublishedAt\""
	case "viewcount":
		col = "\"ViewCount\""
	case "deletedat":
		col = "\"DeletedAt\""
	}

	var posts []model.Post
	if err := query.
		Preload("Category").
		Preload("Series").
		Preload("Series.DefaultCategory").
		Preload("CoverMedia").
		Preload("PostTags.Tag").
		Order(col + " " + dir).
		Offset((page - 1) * size).
		Limit(size).
		Find(&posts).Error; err != nil {
		return PagedResult[AdminPostListItemDto]{}, err
	}

	items := make([]AdminPostListItemDto, 0, len(posts))
	for _, p := range posts {
		items = append(items, toAdminPostListItem(p))
	}
	return NewPagedResult(items, page, size, int(total)), nil
}

func (s *PostService) Get(ctx context.Context, id string) (AdminPostDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AdminPostDto{}, ErrSetupRequired()
	}
	p, err := loadPostByID(ctx, gdb, id, true)
	if err != nil {
		return AdminPostDto{}, err
	}
	return toAdminPostDto(*p), nil
}

func (s *PostService) Create(ctx context.Context, req UpsertPostRequest) (AdminPostDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AdminPostDto{}, ErrSetupRequired()
	}
	now := time.Now().UTC()
	p := &model.Post{ID: uuid.NewString(), CreatedAt: now, UpdatedAt: now}
	if err := s.applyUpsert(ctx, gdb, p, req); err != nil {
		return AdminPostDto{}, err
	}
	if err := gdb.WithContext(ctx).Create(p).Error; err != nil {
		return AdminPostDto{}, err
	}
	if err := s.syncTagsAndMedia(ctx, gdb, p, req.Tags); err != nil {
		return AdminPostDto{}, err
	}
	s.cache.Invalidate()
	return s.Get(ctx, p.ID)
}

func (s *PostService) Update(ctx context.Context, id string, req UpsertPostRequest) (AdminPostDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AdminPostDto{}, ErrSetupRequired()
	}
	p, err := loadPostByID(ctx, gdb, id, false)
	if err != nil {
		return AdminPostDto{}, err
	}
	if err := s.applyUpsert(ctx, gdb, p, req); err != nil {
		return AdminPostDto{}, err
	}
	if err := gdb.WithContext(ctx).Save(p).Error; err != nil {
		return AdminPostDto{}, err
	}
	if err := s.syncTagsAndMedia(ctx, gdb, p, req.Tags); err != nil {
		return AdminPostDto{}, err
	}
	s.cache.Invalidate()
	return s.Get(ctx, p.ID)
}

func (s *PostService) Publish(ctx context.Context, id string, req *UpsertPostRequest) (AdminPostDto, error) {
	return s.transition(ctx, id, req, func(gdb *gorm.DB, p *model.Post, now time.Time) {
		if p.PublishedAt == nil {
			t := now
			p.PublishedAt = &t
		}
		p.Status = model.PostStatusPublished
		p.UpdatedAt = now
	})
}

func (s *PostService) MakePrivate(ctx context.Context, id string, req *UpsertPostRequest) (AdminPostDto, error) {
	return s.transition(ctx, id, req, func(gdb *gorm.DB, p *model.Post, now time.Time) {
		p.Status = model.PostStatusPrivate
		p.UpdatedAt = now
	})
}

func (s *PostService) MakeDraft(ctx context.Context, id string, req *UpsertPostRequest) (AdminPostDto, error) {
	return s.transition(ctx, id, req, func(gdb *gorm.DB, p *model.Post, now time.Time) {
		if p.EditingContentMarkdown != nil {
			p.ContentMarkdown = *p.EditingContentMarkdown
			p.EditingContentMarkdown = nil
			p.EditingSavedAt = nil
			plain := ExtractMarkdownPlainText(p.ContentMarkdown)
			p.WordCount = CountWords(plain)
			p.Excerpt = BuildExcerpt(plain, ExcerptLength)
			tagNames := tagNamesOf(*p)
			p.SearchText = BuildSearchText(p.Title, tagNames, p.Description, plain)
		}
		p.Status = model.PostStatusDraft
		p.UpdatedAt = now
	})
}

func (s *PostService) transition(ctx context.Context, id string, req *UpsertPostRequest, fn func(*gorm.DB, *model.Post, time.Time)) (AdminPostDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AdminPostDto{}, ErrSetupRequired()
	}
	p, err := loadPostByID(ctx, gdb, id, false)
	if err != nil {
		return AdminPostDto{}, err
	}
	if req != nil {
		if err := s.applyUpsert(ctx, gdb, p, *req); err != nil {
			return AdminPostDto{}, err
		}
	}
	fn(gdb, p, time.Now().UTC())
	if err := gdb.WithContext(ctx).Save(p).Error; err != nil {
		return AdminPostDto{}, err
	}
	if req != nil {
		if err := s.syncTagsAndMedia(ctx, gdb, p, req.Tags); err != nil {
			return AdminPostDto{}, err
		}
	}
	s.cache.Invalidate()
	return s.Get(ctx, p.ID)
}

func (s *PostService) Autosave(ctx context.Context, id string, req AutosavePostRequest) (AutosaveResult, error) {
	if req.ContentMarkdown == nil {
		return AutosaveResult{}, ErrSingleValidation("contentMarkdown", "Content is required.")
	}
	gdb := s.dbm.Get()
	if gdb == nil {
		return AutosaveResult{}, ErrSetupRequired()
	}
	p, err := loadPostByID(ctx, gdb, id, false)
	if err != nil {
		return AutosaveResult{}, err
	}
	now := time.Now().UTC()
	contentChanged := false
	if p.Status == model.PostStatusDraft {
		if p.ContentMarkdown != *req.ContentMarkdown {
			p.ContentMarkdown = *req.ContentMarkdown
			contentChanged = true
		}
		p.EditingContentMarkdown = nil
		p.EditingSavedAt = nil
		p.UpdatedAt = now
		if req.Title != nil && strings.TrimSpace(*req.Title) != "" {
			p.Title = strings.TrimSpace(*req.Title)
			contentChanged = true
		}
	} else {
		val := *req.ContentMarkdown
		p.EditingContentMarkdown = &val
		p.EditingSavedAt = &now
	}

	if contentChanged {
		plain := ExtractMarkdownPlainText(p.ContentMarkdown)
		p.WordCount = CountWords(plain)
		p.Excerpt = BuildExcerpt(plain, ExcerptLength)
		p.SearchText = BuildSearchText(p.Title, tagNamesOf(*p), p.Description, plain)
	}
	if err := gdb.WithContext(ctx).Save(p).Error; err != nil {
		return AutosaveResult{}, err
	}
	_ = syncPostMediaRefs(ctx, gdb, p)
	savedAt := p.UpdatedAt
	if p.EditingSavedAt != nil {
		savedAt = *p.EditingSavedAt
	}
	return AutosaveResult{
		Status:         p.Status.String(),
		HasWorkingCopy: p.EditingContentMarkdown != nil,
		EditingSavedAt: savedAt,
		UpdatedAt:      p.UpdatedAt,
	}, nil
}

func (s *PostService) SoftDelete(ctx context.Context, id string) error {
	gdb := s.dbm.Get()
	if gdb == nil {
		return ErrSetupRequired()
	}
	p, err := loadPostByID(ctx, gdb, id, false)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	purge := now.Add(TrashRetentionDays * 24 * time.Hour)
	if err := gdb.WithContext(ctx).Model(p).Updates(map[string]any{
		"Status": model.PostStatusDraft, "IsPinned": false,
		"DeletedAt": now, "PurgeAt": purge, "UpdatedAt": now,
	}).Error; err != nil {
		return err
	}
	s.cache.Invalidate()
	return nil
}

func (s *PostService) BulkSoftDelete(ctx context.Context, req BulkDeleteRequest) (BulkDeleteResult, error) {
	if len(req.Ids) == 0 {
		return BulkDeleteResult{}, ErrSingleValidation("ids", "At least one post id is required.")
	}
	gdb := s.dbm.Get()
	if gdb == nil {
		return BulkDeleteResult{}, ErrSetupRequired()
	}
	now := time.Now().UTC()
	purge := now.Add(TrashRetentionDays * 24 * time.Hour)
	res := gdb.WithContext(ctx).Model(&model.Post{}).
		Where("\"Id\" IN ? AND \"DeletedAt\" IS NULL", req.Ids).
		Updates(map[string]any{
			"Status": model.PostStatusDraft, "IsPinned": false,
			"DeletedAt": now, "PurgeAt": purge, "UpdatedAt": now,
		})
	if res.Error != nil {
		return BulkDeleteResult{}, res.Error
	}
	s.cache.Invalidate()
	return BulkDeleteResult{DeletedCount: int(res.RowsAffected)}, nil
}

func (s *PostService) Restore(ctx context.Context, id string) (AdminPostDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AdminPostDto{}, ErrSetupRequired()
	}
	p, err := loadPostByID(ctx, gdb, id, true)
	if err != nil {
		return AdminPostDto{}, err
	}
	if p.DeletedAt == nil {
		return AdminPostDto{}, ErrConflict("invalid_state", "Post is not in the trash.", nil)
	}
	now := time.Now().UTC()
	baseSlug := p.Slug
	var dup int64
	_ = gdb.WithContext(ctx).Model(&model.Post{}).Where("\"Slug\" = ? AND \"Id\" != ?", baseSlug, p.ID).Count(&dup).Error
	if dup > 0 {
		uniqueSlug, _ := MakeUniqueSlug(baseSlug, func(cand string) (bool, error) {
			var c int64
			err := gdb.WithContext(ctx).Model(&model.Post{}).Where("\"Slug\" = ? AND \"Id\" != ?", cand, p.ID).Count(&c).Error
			return c > 0, err
		})
		p.Slug = uniqueSlug
	}
	if err := gdb.WithContext(ctx).Model(p).Updates(map[string]any{
		"Slug": p.Slug, "DeletedAt": nil, "PurgeAt": nil, "UpdatedAt": now,
	}).Error; err != nil {
		return AdminPostDto{}, err
	}
	return s.Get(ctx, p.ID)
}

func (s *PostService) PermanentDelete(ctx context.Context, id string) error {
	gdb := s.dbm.Get()
	if gdb == nil {
		return ErrSetupRequired()
	}
	p, err := loadPostByID(ctx, gdb, id, true)
	if err != nil {
		return err
	}
	if p.DeletedAt == nil {
		return ErrConflict("invalid_state", "Move the post to trash before deleting permanently.", nil)
	}
	_ = RemoveMediaOwnerReferences(ctx, gdb, model.MediaOwnerPost, p.ID)
	_ = gdb.WithContext(ctx).Where("\"PostId\" = ?", p.ID).Delete(&model.PostTag{}).Error
	_ = gdb.WithContext(ctx).Where("\"PostId\" = ?", p.ID).Delete(&model.PostDailyStat{}).Error
	_ = gdb.WithContext(ctx).Where("\"PostId\" = ?", p.ID).Delete(&model.PostViewDedupe{}).Error
	if err := gdb.WithContext(ctx).Delete(p).Error; err != nil {
		return err
	}
	s.cache.Invalidate()
	return nil
}

func (s *PostService) applyUpsert(ctx context.Context, gdb *gorm.DB, p *model.Post, req UpsertPostRequest) error {
	errs := make(map[string][]string)
	title := ""
	if req.Title != nil {
		title = strings.TrimSpace(*req.Title)
	}
	if title == "" || len([]rune(title)) > 200 {
		errs["title"] = append(errs["title"], "Title is required (max 200 chars).")
	}

	slugIn := ""
	if req.Slug != nil {
		slugIn = *req.Slug
	}
	slug := SlugFromTitle(slugIn, title, "post")
	var dup int64
	_ = gdb.WithContext(ctx).Model(&model.Post{}).Where("\"Slug\" = ? AND \"Id\" != ?", slug, p.ID).Count(&dup).Error
	if dup > 0 {
		errs["slug"] = append(errs["slug"], "Slug is already in use.")
	}

	if req.CoverMediaId != nil && strings.TrimSpace(*req.CoverMediaId) != "" {
		var c int64
		_ = gdb.WithContext(ctx).Model(&model.MediaAsset{}).Where("\"Id\" = ?", *req.CoverMediaId).Count(&c).Error
		if c == 0 {
			errs["coverMediaId"] = append(errs["coverMediaId"], "Cover media not found.")
		}
	}
	if req.CategoryId != nil && strings.TrimSpace(*req.CategoryId) != "" {
		var c int64
		_ = gdb.WithContext(ctx).Model(&model.Category{}).Where("\"Id\" = ?", *req.CategoryId).Count(&c).Error
		if c == 0 {
			errs["categoryId"] = append(errs["categoryId"], "Category not found.")
		}
	}
	if req.SeriesId != nil && strings.TrimSpace(*req.SeriesId) != "" {
		var c int64
		_ = gdb.WithContext(ctx).Model(&model.Series{}).Where("\"Id\" = ?", *req.SeriesId).Count(&c).Error
		if c == 0 {
			errs["seriesId"] = append(errs["seriesId"], "Series not found.")
		}
	}
	if len(errs) > 0 {
		return ErrValidation(errs)
	}

	p.Title = title
	p.Slug = slug
	p.Description = trimOrNil(req.Description)
	if req.ContentMarkdown != nil {
		p.ContentMarkdown = *req.ContentMarkdown
	}
	p.EditingContentMarkdown = nil
	p.EditingSavedAt = nil
	p.CoverMediaID = trimOrNil(req.CoverMediaId)
	p.CategoryID = trimOrNil(req.CategoryId)
	p.SeriesID = trimOrNil(req.SeriesId)
	if p.SeriesID != nil {
		p.SeriesOrder = req.SeriesOrder
	} else {
		p.SeriesOrder = nil
	}
	if req.IsPinned != nil {
		p.IsPinned = *req.IsPinned
	}
	p.SeoTitle = trimOrNil(req.SeoTitle)
	p.SeoDescription = trimOrNil(req.SeoDescription)
	p.UpdatedAt = time.Now().UTC()

	plain := ExtractMarkdownPlainText(p.ContentMarkdown)
	p.WordCount = CountWords(plain)
	p.Excerpt = BuildExcerpt(plain, ExcerptLength)
	p.SearchText = BuildSearchText(p.Title, req.Tags, p.Description, plain)
	return nil
}

func (s *PostService) syncTagsAndMedia(ctx context.Context, gdb *gorm.DB, p *model.Post, rawTags []string) error {
	tags, err := s.taxonomy.ResolveTagNames(ctx, gdb, rawTags)
	if err != nil {
		return err
	}
	_ = gdb.WithContext(ctx).Where("\"PostId\" = ?", p.ID).Delete(&model.PostTag{}).Error
	if len(tags) > 0 {
		links := make([]model.PostTag, 0, len(tags))
		names := make([]string, 0, len(tags))
		for _, t := range tags {
			links = append(links, model.PostTag{PostID: p.ID, TagID: t.ID})
			names = append(names, t.Name)
		}
		if err := gdb.WithContext(ctx).Create(&links).Error; err != nil {
			return err
		}
		updatedSearch := RefreshSearchHeader(p.SearchText, p.Title, names, p.Description)
		_ = gdb.WithContext(ctx).Model(p).Update("SearchText", updatedSearch).Error
	} else {
		updatedSearch := RefreshSearchHeader(p.SearchText, p.Title, nil, p.Description)
		_ = gdb.WithContext(ctx).Model(p).Update("SearchText", updatedSearch).Error
	}
	return syncPostMediaRefs(ctx, gdb, p)
}

func syncPostMediaRefs(ctx context.Context, gdb *gorm.DB, p *model.Post) error {
	pid := p.ID
	body := p.ContentMarkdown
	fields := []MediaFieldInput{
		{FieldKey: "cover", AssetID: p.CoverMediaID},
		{FieldKey: "body", Text: &body},
	}
	if p.EditingContentMarkdown != nil {
		fields = append(fields, MediaFieldInput{FieldKey: "workingCopy", Text: p.EditingContentMarkdown})
	}
	return ReplaceMediaReferences(ctx, gdb, model.MediaOwnerPost, &pid, fields)
}

func loadPostByID(ctx context.Context, gdb *gorm.DB, id string, includeDeleted bool) (*model.Post, error) {
	var p model.Post
	q := gdb.WithContext(ctx).
		Preload("Category").
		Preload("Series").
		Preload("Series.DefaultCategory").
		Preload("CoverMedia").
		Preload("PostTags.Tag").
		Where("\"Id\" = ?", id)
	if !includeDeleted {
		q = q.Where("\"DeletedAt\" IS NULL")
	}
	if err := q.First(&p).Error; err != nil {
		return nil, ErrNotFound("Post not found.")
	}
	return &p, nil
}

// PublicPostService serves read-only public blog APIs.
type PublicPostService struct {
	dbm      *db.Manager
	settings *SettingsService
}

func NewPublicPostService(dbm *db.Manager, settings *SettingsService) *PublicPostService {
	return &PublicPostService{dbm: dbm, settings: settings}
}

func (s *PublicPostService) List(ctx context.Context, page, pageSize int, category, tag, series string) (PagedResult[PostSummaryDto], error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return PagedResult[PostSummaryDto]{}, ErrSetupRequired()
	}
	defaultSize := 8
	if cfg, err := s.settings.Get(ctx); err == nil && cfg.Article.PageSize > 0 {
		defaultSize = cfg.Article.PageSize
	}
	p, size := NormalizePaging(page, pageSize, defaultSize, 50)
	query := gdb.WithContext(ctx).Model(&model.Post{}).
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ?", model.PostStatusPublished)

	if strings.TrimSpace(category) != "" {
		catSub := gdb.Table("Categories").Select("\"Id\"").Where("\"Slug\" = ?", category)
		serSub := gdb.Table("Series").Select("\"Id\"").Where("\"DefaultCategoryId\" IN (?)", catSub)
		query = query.Where("\"CategoryId\" IN (?) OR (\"CategoryId\" IS NULL AND \"SeriesId\" IN (?))", catSub, serSub)
	}
	if strings.TrimSpace(tag) != "" {
		tagSub := gdb.Table("PostTags").
			Select("\"PostTags\".\"PostId\"").
			Joins("JOIN \"Tags\" ON \"Tags\".\"Id\" = \"PostTags\".\"TagId\"").
			Where("\"Tags\".\"Slug\" = ?", tag)
		query = query.Where("\"Id\" IN (?)", tagSub)
	}
	if strings.TrimSpace(series) != "" {
		serSub := gdb.Table("Series").Select("\"Id\"").Where("\"Slug\" = ?", series)
		query = query.Where("\"SeriesId\" IN (?)", serSub)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return PagedResult[PostSummaryDto]{}, err
	}

	var posts []model.Post
	if err := query.
		Preload("Category").
		Preload("Series").
		Preload("Series.DefaultCategory").
		Preload("CoverMedia").
		Preload("PostTags.Tag").
		Order("\"IsPinned\" DESC, \"PublishedAt\" DESC, \"Id\" DESC").
		Offset((p - 1) * size).
		Limit(size).
		Find(&posts).Error; err != nil {
		return PagedResult[PostSummaryDto]{}, err
	}

	items := make([]PostSummaryDto, 0, len(posts))
	for _, post := range posts {
		items = append(items, ToPostSummaryDto(post))
	}
	return NewPagedResult(items, p, size, int(total)), nil
}

func (s *PublicPostService) Get(ctx context.Context, slug string, isAdmin, preview bool) (*PostDetailDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return nil, ErrSetupRequired()
	}
	var post model.Post
	err := gdb.WithContext(ctx).
		Preload("Category").
		Preload("Series").
		Preload("Series.DefaultCategory").
		Preload("CoverMedia").
		Preload("PostTags.Tag").
		Where("\"DeletedAt\" IS NULL AND \"Slug\" = ?", slug).
		First(&post).Error
	if err != nil {
		return nil, nil
	}
	if !isAdmin && post.Status != model.PostStatusPublished {
		return nil, nil
	}

	markdown := post.ContentMarkdown
	if preview && isAdmin && post.EditingContentMarkdown != nil {
		markdown = *post.EditingContentMarkdown
	}

	var prevLink, nextLink *PostLinkDto
	if post.PublishedAt != nil && post.Status == model.PostStatusPublished {
		var prevPost model.Post
		if err := gdb.WithContext(ctx).Select("\"Slug\", \"Title\"").
			Where("\"DeletedAt\" IS NULL AND \"Status\" = ? AND (\"PublishedAt\" < ? OR (\"PublishedAt\" = ? AND \"Id\" < ?))",
				model.PostStatusPublished, *post.PublishedAt, *post.PublishedAt, post.ID).
			Order("\"PublishedAt\" DESC, \"Id\" DESC").First(&prevPost).Error; err == nil {
			prevLink = &PostLinkDto{Slug: prevPost.Slug, Title: prevPost.Title}
		}
		var nextPost model.Post
		if err := gdb.WithContext(ctx).Select("\"Slug\", \"Title\"").
			Where("\"DeletedAt\" IS NULL AND \"Status\" = ? AND (\"PublishedAt\" > ? OR (\"PublishedAt\" = ? AND \"Id\" > ?))",
				model.PostStatusPublished, *post.PublishedAt, *post.PublishedAt, post.ID).
			Order("\"PublishedAt\" ASC, \"Id\" ASC").First(&nextPost).Error; err == nil {
			nextLink = &PostLinkDto{Slug: nextPost.Slug, Title: nextPost.Title}
		}
	}

	seriesPosts := []SeriesPostLinkDto{}
	if post.SeriesID != nil {
		var sp []model.Post
		_ = gdb.WithContext(ctx).Select("\"Slug\", \"Title\", \"SeriesOrder\"").
			Where("\"DeletedAt\" IS NULL AND \"Status\" = ? AND \"SeriesId\" = ?", model.PostStatusPublished, *post.SeriesID).
			Order("\"SeriesOrder\" ASC, \"PublishedAt\" ASC").
			Find(&sp).Error
		for _, item := range sp {
			seriesPosts = append(seriesPosts, SeriesPostLinkDto{Slug: item.Slug, Title: item.Title, Order: item.SeriesOrder})
		}
	}

	relatedCount := 3
	if cfg, err := s.settings.Get(ctx); err == nil {
		relatedCount = cfg.Article.Discovery.RelatedCount
	}
	related := s.relatedPosts(ctx, gdb, post, relatedCount)

	summary := ToPostSummaryDto(post)
	seoTitle := post.Title
	if post.SeoTitle != nil && *post.SeoTitle != "" {
		seoTitle = *post.SeoTitle
	}
	seoDesc := summary.Description
	if post.SeoDescription != nil && *post.SeoDescription != "" {
		seoDesc = *post.SeoDescription
	}

	return &PostDetailDto{
		ID:              summary.ID,
		Slug:            summary.Slug,
		Title:           summary.Title,
		Description:     summary.Description,
		Cover:           summary.Cover,
		Category:        summary.Category,
		Tags:            summary.Tags,
		Series:          summary.Series,
		IsPinned:        summary.IsPinned,
		PublishedAt:     summary.PublishedAt,
		UpdatedAt:       summary.UpdatedAt,
		WordCount:       summary.WordCount,
		ViewCount:       summary.ViewCount,
		ContentMarkdown: markdown,
		SeoTitle:        seoTitle,
		SeoDescription:  seoDesc,
		Status:          post.Status.String(),
		Previous:        prevLink,
		Next:            nextLink,
		Related:         related,
		SeriesPosts:     seriesPosts,
	}, nil
}

func (s *PublicPostService) relatedPosts(ctx context.Context, gdb *gorm.DB, current model.Post, count int) []PostSummaryDto {
	if count <= 0 {
		return []PostSummaryDto{}
	}
	tagSet := make(map[string]struct{}, len(current.PostTags))
	for _, pt := range current.PostTags {
		tagSet[pt.TagID] = struct{}{}
	}
	effCat := effectiveCategoryID(current)
	if len(tagSet) == 0 && effCat == nil {
		return []PostSummaryDto{}
	}

	var all []model.Post
	_ = gdb.WithContext(ctx).
		Preload("Category").
		Preload("Series").
		Preload("Series.DefaultCategory").
		Preload("CoverMedia").
		Preload("PostTags.Tag").
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ? AND \"Id\" != ?", model.PostStatusPublished, current.ID).
		Order("\"PublishedAt\" DESC").
		Limit(200).
		Find(&all).Error

	type scored struct {
		post  model.Post
		score int
	}
	var list []scored
	for _, cand := range all {
		sc := 0
		for _, pt := range cand.PostTags {
			if _, ok := tagSet[pt.TagID]; ok {
				sc += 2
			}
		}
		candCat := effectiveCategoryID(cand)
		if effCat != nil && candCat != nil && *effCat == *candCat {
			sc++
		}
		if sc > 0 {
			list = append(list, scored{post: cand, score: sc})
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].score != list[j].score {
			return list[i].score > list[j].score
		}
		pi, pj := list[i].post.PublishedAt, list[j].post.PublishedAt
		if pi != nil && pj != nil {
			return pi.After(*pj)
		}
		return false
	})
	if len(list) > count {
		list = list[:count]
	}
	out := make([]PostSummaryDto, 0, len(list))
	for _, item := range list {
		out = append(out, ToPostSummaryDto(item.post))
	}
	return out
}

func (s *PublicPostService) Archive(ctx context.Context) ([]PostSummaryDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return nil, ErrSetupRequired()
	}
	var posts []model.Post
	if err := gdb.WithContext(ctx).
		Preload("Category").
		Preload("Series").
		Preload("Series.DefaultCategory").
		Preload("CoverMedia").
		Preload("PostTags.Tag").
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ?", model.PostStatusPublished).
		Order("\"PublishedAt\" DESC").
		Find(&posts).Error; err != nil {
		return nil, err
	}
	out := make([]PostSummaryDto, 0, len(posts))
	for _, p := range posts {
		out = append(out, ToPostSummaryDto(p))
	}
	return out, nil
}

func (s *PublicPostService) GetSeries(ctx context.Context, slug string) (*SeriesDetailDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return nil, ErrSetupRequired()
	}
	var series model.Series
	if err := gdb.WithContext(ctx).Preload("DefaultCategory").Where("\"Slug\" = ?", slug).First(&series).Error; err != nil {
		return nil, ErrNotFound("Series not found.")
	}
	var posts []model.Post
	_ = gdb.WithContext(ctx).
		Preload("Category").
		Preload("Series").
		Preload("Series.DefaultCategory").
		Preload("CoverMedia").
		Preload("PostTags.Tag").
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ? AND \"SeriesId\" = ?", model.PostStatusPublished, series.ID).
		Order("\"SeriesOrder\" ASC, \"PublishedAt\" ASC").
		Find(&posts).Error

	summaries := make([]PostSummaryDto, 0, len(posts))
	var latest *time.Time
	for _, p := range posts {
		summaries = append(summaries, ToPostSummaryDto(p))
		if p.PublishedAt != nil && (latest == nil || p.PublishedAt.After(*latest)) {
			t := *p.PublishedAt
			latest = &t
		}
	}
	var defCat *TermRef
	if series.DefaultCategory != nil {
		defCat = &TermRef{Name: series.DefaultCategory.Name, Slug: series.DefaultCategory.Slug}
	}
	return &SeriesDetailDto{
		Title: series.Title, Slug: series.Slug, Description: series.Description,
		Status: series.Status.String(), Count: len(summaries),
		DefaultCategory: defCat, LatestPublishedAt: latest, UpdatedAt: series.UpdatedAt,
		Posts: summaries,
	}, nil
}

func (s *PublicPostService) Feed(ctx context.Context, limit int) ([]FeedItemDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return nil, ErrSetupRequired()
	}
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}
	var posts []model.Post
	if err := gdb.WithContext(ctx).
		Preload("Category").
		Preload("Series").
		Preload("Series.DefaultCategory").
		Preload("CoverMedia").
		Preload("PostTags.Tag").
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ?", model.PostStatusPublished).
		Order("\"PublishedAt\" DESC").
		Limit(limit).
		Find(&posts).Error; err != nil {
		return nil, err
	}
	out := make([]FeedItemDto, 0, len(posts))
	for _, p := range posts {
		sm := ToPostSummaryDto(p)
		out = append(out, FeedItemDto{
			ID: sm.ID, Slug: sm.Slug, Title: sm.Title, Description: sm.Description,
			Cover: sm.Cover, Category: sm.Category, Tags: sm.Tags, Series: sm.Series,
			IsPinned: sm.IsPinned, PublishedAt: sm.PublishedAt, UpdatedAt: sm.UpdatedAt,
			WordCount: sm.WordCount, ViewCount: sm.ViewCount, ContentMarkdown: p.ContentMarkdown,
		})
	}
	return out, nil
}

func (s *PublicPostService) Sitemap(ctx context.Context, taxonomy *TaxonomyService) (SitemapDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return SitemapDto{}, ErrSetupRequired()
	}
	var posts []model.Post
	_ = gdb.WithContext(ctx).Select("\"Slug\", \"UpdatedAt\"").
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ?", model.PostStatusPublished).
		Order("\"PublishedAt\" DESC").Find(&posts).Error
	postEntries := make([]SitemapEntry, 0, len(posts))
	for _, p := range posts {
		postEntries = append(postEntries, SitemapEntry{Slug: p.Slug, UpdatedAt: p.UpdatedAt})
	}

	var pages []model.CustomPage
	_ = gdb.WithContext(ctx).Select("\"Slug\", \"UpdatedAt\"").Order("\"Slug\" ASC").Find(&pages).Error
	pageEntries := make([]SitemapEntry, 0, len(pages))
	for _, p := range pages {
		pageEntries = append(pageEntries, SitemapEntry{Slug: p.Slug, UpdatedAt: p.UpdatedAt})
	}

	cats, _ := taxonomy.PublicCategories(ctx)
	catSlugs := make([]string, 0, len(cats))
	for _, c := range cats {
		catSlugs = append(catSlugs, c.Slug)
	}
	tags, _ := taxonomy.PublicTags(ctx)
	tagSlugs := make([]string, 0, len(tags))
	for _, t := range tags {
		tagSlugs = append(tagSlugs, t.Slug)
	}
	series, _ := taxonomy.PublicSeries(ctx)
	seriesSlugs := make([]string, 0, len(series))
	for _, item := range series {
		if item.Count > 0 {
			seriesSlugs = append(seriesSlugs, item.Slug)
		}
	}
	return SitemapDto{Posts: postEntries, Pages: pageEntries, Categories: catSlugs, Tags: tagSlugs, Series: seriesSlugs}, nil
}

// Helpers

func effectiveCategoryID(p model.Post) *string {
	if p.CategoryID != nil {
		return p.CategoryID
	}
	if p.Series != nil {
		return p.Series.DefaultCategoryID
	}
	return nil
}

func effectiveCategory(p model.Post) *TermRef {
	if p.Category != nil {
		return &TermRef{Name: p.Category.Name, Slug: p.Category.Slug}
	}
	if p.Series != nil && p.Series.DefaultCategory != nil {
		return &TermRef{Name: p.Series.DefaultCategory.Name, Slug: p.Series.DefaultCategory.Slug}
	}
	return nil
}

func coverFromAsset(m *model.MediaAsset) *CoverDto {
	if m == nil {
		return nil
	}
	mainPath := m.OriginalPath
	if m.OptimizedPath != nil && *m.OptimizedPath != "" {
		mainPath = *m.OptimizedPath
	}
	return &CoverDto{
		Url:      MediaURLFor(mainPath),
		ThumbUrl: MediaURLOptional(m.ThumbnailPath),
		Width:    m.Width,
		Height:   m.Height,
		Alt:      m.AltText,
	}
}

func seriesRefOf(p model.Post) *SeriesRef {
	if p.Series == nil {
		return nil
	}
	return &SeriesRef{Title: p.Series.Title, Slug: p.Series.Slug, Order: p.SeriesOrder}
}

func tagNamesOf(p model.Post) []string {
	names := make([]string, 0, len(p.PostTags))
	for _, pt := range p.PostTags {
		if pt.Tag != nil {
			names = append(names, pt.Tag.Name)
		}
	}
	return names
}

func ToPostSummaryDto(p model.Post) PostSummaryDto {
	desc := p.Excerpt
	if p.Description != nil && strings.TrimSpace(*p.Description) != "" {
		desc = *p.Description
	}
	tags := make([]TermRef, 0, len(p.PostTags))
	for _, pt := range p.PostTags {
		if pt.Tag != nil {
			tags = append(tags, TermRef{Name: pt.Tag.Name, Slug: pt.Tag.Slug})
		}
	}
	sort.Slice(tags, func(i, j int) bool { return tags[i].Name < tags[j].Name })
	return PostSummaryDto{
		ID: p.ID, Slug: p.Slug, Title: p.Title, Description: desc,
		Cover: coverFromAsset(p.CoverMedia), Category: effectiveCategory(p),
		Tags: tags, Series: seriesRefOf(p), IsPinned: p.IsPinned,
		PublishedAt: p.PublishedAt, UpdatedAt: p.UpdatedAt,
		WordCount: p.WordCount, ViewCount: p.ViewCount,
	}
}

func toAdminTagRefs(p model.Post) []AdminTagRef {
	tags := make([]AdminTagRef, 0, len(p.PostTags))
	for _, pt := range p.PostTags {
		if pt.Tag != nil {
			tags = append(tags, AdminTagRef{ID: pt.Tag.ID, Name: pt.Tag.Name, Slug: pt.Tag.Slug})
		}
	}
	sort.Slice(tags, func(i, j int) bool { return tags[i].Name < tags[j].Name })
	return tags
}

func toAdminPostListItem(p model.Post) AdminPostListItemDto {
	return AdminPostListItemDto{
		ID: p.ID, Title: p.Title, Slug: p.Slug, Status: p.Status.String(),
		Cover: coverFromAsset(p.CoverMedia), Category: effectiveCategory(p),
		Tags: toAdminTagRefs(p), Series: seriesRefOf(p),
		IsPinned: p.IsPinned, HasWorkingCopy: p.EditingContentMarkdown != nil,
		WordCount: p.WordCount, ViewCount: p.ViewCount,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
		PublishedAt: p.PublishedAt, DeletedAt: p.DeletedAt, PurgeAt: p.PurgeAt,
	}
}

func toAdminPostDto(p model.Post) AdminPostDto {
	return AdminPostDto{
		ID: p.ID, Title: p.Title, Slug: p.Slug, Description: p.Description,
		Excerpt: p.Excerpt, ContentMarkdown: p.ContentMarkdown,
		EditingContentMarkdown: p.EditingContentMarkdown, EditingSavedAt: p.EditingSavedAt,
		HasWorkingCopy: p.EditingContentMarkdown != nil,
		CoverMediaId:   p.CoverMediaID, Cover: coverFromAsset(p.CoverMedia),
		CategoryId: p.CategoryID, Category: effectiveCategory(p),
		SeriesId: p.SeriesID, Series: seriesRefOf(p), SeriesOrder: p.SeriesOrder,
		Tags: toAdminTagRefs(p), Status: p.Status.String(), IsPinned: p.IsPinned,
		SeoTitle: p.SeoTitle, SeoDescription: p.SeoDescription,
		WordCount: p.WordCount, ViewCount: p.ViewCount,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
		PublishedAt: p.PublishedAt, DeletedAt: p.DeletedAt, PurgeAt: p.PurgeAt,
	}
}

func trimOrNil(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}
