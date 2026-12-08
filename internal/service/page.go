package service

import (
	"context"
	"strings"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/db"
	"github.com/cubevlmu/CashewBlog/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CustomPageDto struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Slug        string    `json:"slug"`
	ContentHtml string    `json:"contentHtml"`
	CustomCss   *string   `json:"customCss"`
	Layout      string    `json:"layout"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type CustomPageListItemDto struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Slug      string    `json:"slug"`
	Layout    string    `json:"layout"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type PublicCustomPageDto struct {
	Title       string    `json:"title"`
	Slug        string    `json:"slug"`
	ContentHtml string    `json:"contentHtml"`
	CustomCss   *string   `json:"customCss"`
	Layout      string    `json:"layout"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type UpsertCustomPageRequest struct {
	Title       *string `json:"title"`
	Slug        *string `json:"slug"`
	ContentHtml *string `json:"contentHtml"`
	CustomCss   *string `json:"customCss"`
	Layout      *string `json:"layout"`
}

type CustomPageService struct {
	dbm   *db.Manager
	cache *PublicCache
}

func NewCustomPageService(dbm *db.Manager, cache *PublicCache) *CustomPageService {
	return &CustomPageService{dbm: dbm, cache: cache}
}

func (s *CustomPageService) List(ctx context.Context) ([]CustomPageListItemDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return nil, ErrSetupRequired()
	}
	var pages []model.CustomPage
	if err := gdb.WithContext(ctx).Order("\"Slug\" ASC").Find(&pages).Error; err != nil {
		return nil, err
	}
	out := make([]CustomPageListItemDto, 0, len(pages))
	for _, p := range pages {
		out = append(out, CustomPageListItemDto{
			ID: p.ID, Title: p.Title, Slug: p.Slug, Layout: p.Layout.String(),
			CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
		})
	}
	return out, nil
}

func (s *CustomPageService) Get(ctx context.Context, id string) (CustomPageDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return CustomPageDto{}, ErrSetupRequired()
	}
	var p model.CustomPage
	if err := gdb.WithContext(ctx).Where("\"Id\" = ?", id).First(&p).Error; err != nil {
		return CustomPageDto{}, ErrNotFound("Page not found.")
	}
	return toCustomPageDto(p), nil
}

func (s *CustomPageService) GetPublic(ctx context.Context, slug string) (*PublicCustomPageDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return nil, ErrSetupRequired()
	}
	normalized := strings.Trim(strings.TrimSpace(slug), "/")
	if normalized == "" {
		return nil, nil
	}
	var p model.CustomPage
	if err := gdb.WithContext(ctx).Where("\"Slug\" = ?", normalized).First(&p).Error; err != nil {
		return nil, nil
	}
	return &PublicCustomPageDto{
		Title: p.Title, Slug: p.Slug, ContentHtml: p.ContentHtml,
		CustomCss: p.CustomCss, Layout: p.Layout.String(),
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}, nil
}

func (s *CustomPageService) Create(ctx context.Context, req UpsertCustomPageRequest) (CustomPageDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return CustomPageDto{}, ErrSetupRequired()
	}
	now := time.Now().UTC()
	p := model.CustomPage{ID: uuid.NewString(), CreatedAt: now}
	if err := s.apply(ctx, gdb, &p, req); err != nil {
		return CustomPageDto{}, err
	}
	if err := gdb.WithContext(ctx).Create(&p).Error; err != nil {
		return CustomPageDto{}, err
	}
	if err := s.syncMedia(ctx, gdb, &p); err != nil {
		return CustomPageDto{}, err
	}
	s.cache.Invalidate()
	return toCustomPageDto(p), nil
}

func (s *CustomPageService) Update(ctx context.Context, id string, req UpsertCustomPageRequest) (CustomPageDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return CustomPageDto{}, ErrSetupRequired()
	}
	var p model.CustomPage
	if err := gdb.WithContext(ctx).Where("\"Id\" = ?", id).First(&p).Error; err != nil {
		return CustomPageDto{}, ErrNotFound("Page not found.")
	}
	if err := s.apply(ctx, gdb, &p, req); err != nil {
		return CustomPageDto{}, err
	}
	if err := gdb.WithContext(ctx).Save(&p).Error; err != nil {
		return CustomPageDto{}, err
	}
	if err := s.syncMedia(ctx, gdb, &p); err != nil {
		return CustomPageDto{}, err
	}
	s.cache.Invalidate()
	return toCustomPageDto(p), nil
}

func (s *CustomPageService) Delete(ctx context.Context, id string) error {
	gdb := s.dbm.Get()
	if gdb == nil {
		return ErrSetupRequired()
	}
	var p model.CustomPage
	if err := gdb.WithContext(ctx).Where("\"Id\" = ?", id).First(&p).Error; err != nil {
		return ErrNotFound("Page not found.")
	}
	_ = RemoveMediaOwnerReferences(ctx, gdb, model.MediaOwnerCustomPage, id)
	if err := gdb.WithContext(ctx).Delete(&p).Error; err != nil {
		return err
	}
	s.cache.Invalidate()
	return nil
}

func (s *CustomPageService) apply(ctx context.Context, gdb *gorm.DB, page *model.CustomPage, req UpsertCustomPageRequest) error {
	errs := make(map[string][]string)
	title := ""
	if req.Title != nil {
		title = strings.TrimSpace(*req.Title)
	}
	if title == "" || len([]rune(title)) > 200 {
		errs["title"] = append(errs["title"], "Title is required (max 200 characters).")
	}

	slugSrc := title
	if req.Slug != nil && strings.TrimSpace(*req.Slug) != "" {
		slugSrc = *req.Slug
	}
	slug, slugErr := NormalizePageSlug(slugSrc)
	if slugErr != "" {
		errs["slug"] = append(errs["slug"], slugErr)
	} else {
		var cnt int64
		_ = gdb.WithContext(ctx).Model(&model.CustomPage{}).Where("\"Slug\" = ? AND \"Id\" != ?", slug, page.ID).Count(&cnt).Error
		if cnt > 0 {
			errs["slug"] = append(errs["slug"], "Another page already uses this slug.")
		}
	}

	layout := model.PageLayoutDefault
	if req.Layout != nil && *req.Layout != "" {
		parsed, ok := model.ParsePageLayout(*req.Layout)
		if !ok {
			errs["layout"] = append(errs["layout"], "Invalid page layout.")
		} else {
			layout = parsed
		}
	}
	if len(errs) > 0 {
		return ErrValidation(errs)
	}

	rawHtml := ""
	if req.ContentHtml != nil {
		rawHtml = *req.ContentHtml
	}
	page.Title = title
	page.Slug = slug
	page.ContentHtml = SanitizeCustomHTML(rawHtml)
	page.CustomCss = SanitizeCustomCSS(req.CustomCss)
	page.Layout = layout
	page.UpdatedAt = time.Now().UTC()
	return nil
}

func (s *CustomPageService) syncMedia(ctx context.Context, gdb *gorm.DB, page *model.CustomPage) error {
	id := page.ID
	html := page.ContentHtml
	return ReplaceMediaReferences(ctx, gdb, model.MediaOwnerCustomPage, &id, []MediaFieldInput{
		{FieldKey: "html", Text: &html},
		{FieldKey: "css", Text: page.CustomCss},
	})
}

func toCustomPageDto(p model.CustomPage) CustomPageDto {
	return CustomPageDto{
		ID: p.ID, Title: p.Title, Slug: p.Slug,
		ContentHtml: p.ContentHtml, CustomCss: p.CustomCss,
		Layout: p.Layout.String(), CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}
