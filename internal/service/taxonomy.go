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

type TermRef struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type CategorySummaryDto struct {
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
	Count       int     `json:"count"`
}

type TagSummaryDto struct {
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Count int    `json:"count"`
}

type SeriesSummaryDto struct {
	Title             string     `json:"title"`
	Slug              string     `json:"slug"`
	Description       *string    `json:"description"`
	Status            string     `json:"status"`
	Count             int        `json:"count"`
	DefaultCategory   *TermRef   `json:"defaultCategory"`
	LatestPublishedAt *time.Time `json:"latestPublishedAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
}

type AdminCategoryDto struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Slug           string    `json:"slug"`
	Description    *string   `json:"description"`
	PostCount      int       `json:"postCount"`
	PublishedCount int       `json:"publishedCount"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type AdminTagDto struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Slug           string    `json:"slug"`
	PostCount      int       `json:"postCount"`
	PublishedCount int       `json:"publishedCount"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type AdminSeriesDto struct {
	ID                string    `json:"id"`
	Title             string    `json:"title"`
	Slug              string    `json:"slug"`
	Description       *string   `json:"description"`
	Status            string    `json:"status"`
	DefaultCategoryId *string   `json:"defaultCategoryId"`
	PostCount         int       `json:"postCount"`
	PublishedCount    int       `json:"publishedCount"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

type AdminSeriesPostDto struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Status      string     `json:"status"`
	SeriesOrder *int       `json:"seriesOrder"`
	PublishedAt *time.Time `json:"publishedAt"`
}

type AdminSeriesDetailDto struct {
	Series AdminSeriesDto       `json:"series"`
	Posts  []AdminSeriesPostDto `json:"posts"`
}

type UpsertCategoryRequest struct {
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
}

type UpsertTagRequest struct {
	Name *string `json:"name"`
	Slug *string `json:"slug"`
}

type UpsertSeriesRequest struct {
	Title             *string `json:"title"`
	Slug              *string `json:"slug"`
	Description       *string `json:"description"`
	Status            *string `json:"status"`
	DefaultCategoryId *string `json:"defaultCategoryId"`
}

type ReorderSeriesRequest struct {
	PostIds []string `json:"postIds"`
}

type TaxonomyService struct {
	dbm   *db.Manager
	cache *PublicCache
}

func NewTaxonomyService(dbm *db.Manager, cache *PublicCache) *TaxonomyService {
	return &TaxonomyService{dbm: dbm, cache: cache}
}

func (s *TaxonomyService) PublicCategories(ctx context.Context) ([]CategorySummaryDto, error) {
	all, err := s.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]CategorySummaryDto, 0, len(all))
	for _, c := range all {
		if c.PublishedCount > 0 {
			out = append(out, CategorySummaryDto{
				Name: c.Name, Slug: c.Slug, Description: c.Description, Count: c.PublishedCount,
			})
		}
	}
	return out, nil
}

func (s *TaxonomyService) PublicCategory(ctx context.Context, slug string) (CategorySummaryDto, error) {
	all, err := s.ListCategories(ctx)
	if err != nil {
		return CategorySummaryDto{}, err
	}
	for _, c := range all {
		if c.Slug == slug {
			return CategorySummaryDto{Name: c.Name, Slug: c.Slug, Description: c.Description, Count: c.PublishedCount}, nil
		}
	}
	return CategorySummaryDto{}, ErrNotFound("Category not found.")
}

func (s *TaxonomyService) PublicTags(ctx context.Context) ([]TagSummaryDto, error) {
	all, err := s.ListTags(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TagSummaryDto, 0, len(all))
	for _, t := range all {
		if t.PublishedCount > 0 {
			out = append(out, TagSummaryDto{Name: t.Name, Slug: t.Slug, Count: t.PublishedCount})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func (s *TaxonomyService) PublicTag(ctx context.Context, slug string) (TagSummaryDto, error) {
	all, err := s.ListTags(ctx)
	if err != nil {
		return TagSummaryDto{}, err
	}
	for _, t := range all {
		if t.Slug == slug {
			return TagSummaryDto{Name: t.Name, Slug: t.Slug, Count: t.PublishedCount}, nil
		}
	}
	return TagSummaryDto{}, ErrNotFound("Tag not found.")
}

func (s *TaxonomyService) PublicSeries(ctx context.Context) ([]SeriesSummaryDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return nil, ErrSetupRequired()
	}
	var list []model.Series
	if err := gdb.WithContext(ctx).Preload("DefaultCategory").Order("\"Title\" ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	var posts []model.Post
	_ = gdb.WithContext(ctx).Select("\"SeriesId\", \"PublishedAt\"").
		Where("\"DeletedAt\" IS NULL AND \"Status\" = ? AND \"SeriesId\" IS NOT NULL", model.PostStatusPublished).
		Find(&posts).Error

	counts := make(map[string]int)
	latest := make(map[string]*time.Time)
	for _, p := range posts {
		if p.SeriesID == nil {
			continue
		}
		sid := *p.SeriesID
		counts[sid]++
		if p.PublishedAt != nil {
			if cur, ok := latest[sid]; !ok || p.PublishedAt.After(*cur) {
				t := *p.PublishedAt
				latest[sid] = &t
			}
		}
	}

	out := make([]SeriesSummaryDto, 0, len(list))
	for _, item := range list {
		var defCat *TermRef
		if item.DefaultCategory != nil {
			defCat = &TermRef{Name: item.DefaultCategory.Name, Slug: item.DefaultCategory.Slug}
		}
		out = append(out, SeriesSummaryDto{
			Title:             item.Title,
			Slug:              item.Slug,
			Description:       item.Description,
			Status:            item.Status.String(),
			Count:             counts[item.ID],
			DefaultCategory:   defCat,
			LatestPublishedAt: latest[item.ID],
			UpdatedAt:         item.UpdatedAt,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		li, lj := out[i].LatestPublishedAt, out[j].LatestPublishedAt
		if (li != nil) != (lj != nil) {
			return li != nil
		}
		if li != nil && lj != nil && !li.Equal(*lj) {
			return li.After(*lj)
		}
		return out[i].Title < out[j].Title
	})
	return out, nil
}

func (s *TaxonomyService) ListCategories(ctx context.Context) ([]AdminCategoryDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return nil, ErrSetupRequired()
	}
	var cats []model.Category
	if err := gdb.WithContext(ctx).Order("\"Name\" ASC").Find(&cats).Error; err != nil {
		return nil, err
	}
	var posts []model.Post
	_ = gdb.WithContext(ctx).Preload("Series").
		Select("\"CategoryId\", \"SeriesId\", \"Status\"").
		Where("\"DeletedAt\" IS NULL").Find(&posts).Error

	postCnt := make(map[string]int)
	pubCnt := make(map[string]int)
	for _, p := range posts {
		eff := p.CategoryID
		if eff == nil && p.Series != nil {
			eff = p.Series.DefaultCategoryID
		}
		if eff == nil {
			continue
		}
		postCnt[*eff]++
		if p.Status == model.PostStatusPublished {
			pubCnt[*eff]++
		}
	}

	out := make([]AdminCategoryDto, 0, len(cats))
	for _, c := range cats {
		out = append(out, AdminCategoryDto{
			ID:             c.ID,
			Name:           c.Name,
			Slug:           c.Slug,
			Description:    c.Description,
			PostCount:      postCnt[c.ID],
			PublishedCount: pubCnt[c.ID],
			CreatedAt:      c.CreatedAt,
			UpdatedAt:      c.UpdatedAt,
		})
	}
	return out, nil
}

func (s *TaxonomyService) CreateCategory(ctx context.Context, req UpsertCategoryRequest) (AdminCategoryDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AdminCategoryDto{}, ErrSetupRequired()
	}
	name, slug, desc, err := s.validateCategory(ctx, gdb, "", req)
	if err != nil {
		return AdminCategoryDto{}, err
	}
	now := time.Now().UTC()
	c := model.Category{ID: uuid.NewString(), Name: name, Slug: slug, Description: desc, CreatedAt: now, UpdatedAt: now}
	if err := gdb.WithContext(ctx).Create(&c).Error; err != nil {
		return AdminCategoryDto{}, err
	}
	s.cache.Invalidate()
	return AdminCategoryDto{ID: c.ID, Name: c.Name, Slug: c.Slug, Description: c.Description, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt}, nil
}

func (s *TaxonomyService) UpdateCategory(ctx context.Context, id string, req UpsertCategoryRequest) (AdminCategoryDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AdminCategoryDto{}, ErrSetupRequired()
	}
	var c model.Category
	if err := gdb.WithContext(ctx).Where("\"Id\" = ?", id).First(&c).Error; err != nil {
		return AdminCategoryDto{}, ErrNotFound("Category not found.")
	}
	name, slug, desc, err := s.validateCategory(ctx, gdb, id, req)
	if err != nil {
		return AdminCategoryDto{}, err
	}
	now := time.Now().UTC()
	if err := gdb.WithContext(ctx).Model(&c).Updates(map[string]any{
		"Name": name, "Slug": slug, "Description": desc, "UpdatedAt": now,
	}).Error; err != nil {
		return AdminCategoryDto{}, err
	}
	s.cache.Invalidate()
	all, err := s.ListCategories(ctx)
	if err != nil {
		return AdminCategoryDto{}, err
	}
	for _, item := range all {
		if item.ID == id {
			return item, nil
		}
	}
	return AdminCategoryDto{}, ErrNotFound("Category not found.")
}

func (s *TaxonomyService) DeleteCategory(ctx context.Context, id string) error {
	gdb := s.dbm.Get()
	if gdb == nil {
		return ErrSetupRequired()
	}
	var c model.Category
	if err := gdb.WithContext(ctx).Where("\"Id\" = ?", id).First(&c).Error; err != nil {
		return ErrNotFound("Category not found.")
	}
	_ = gdb.WithContext(ctx).Model(&model.Post{}).Where("\"CategoryId\" = ?", id).Update("CategoryId", nil).Error
	_ = gdb.WithContext(ctx).Model(&model.Series{}).Where("\"DefaultCategoryId\" = ?", id).Update("DefaultCategoryId", nil).Error
	if err := gdb.WithContext(ctx).Delete(&c).Error; err != nil {
		return err
	}
	s.cache.Invalidate()
	return nil
}

func (s *TaxonomyService) validateCategory(ctx context.Context, gdb *gorm.DB, excludeID string, req UpsertCategoryRequest) (string, string, *string, error) {
	name := ""
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	errs := make(map[string][]string)
	if name == "" || len([]rune(name)) > 100 {
		errs["name"] = append(errs["name"], "Name is required (max 100 chars).")
	}
	slugIn := ""
	if req.Slug != nil {
		slugIn = *req.Slug
	}
	slug := SlugFromTitle(slugIn, name, "category")
	var cnt int64
	q := gdb.WithContext(ctx).Model(&model.Category{}).Where("\"Slug\" = ?", slug)
	if excludeID != "" {
		q = q.Where("\"Id\" != ?", excludeID)
	}
	_ = q.Count(&cnt).Error
	if cnt > 0 {
		errs["slug"] = append(errs["slug"], "Slug is already in use.")
	}
	if len(errs) > 0 {
		return "", "", nil, ErrValidation(errs)
	}
	var desc *string
	if req.Description != nil && strings.TrimSpace(*req.Description) != "" {
		d := strings.TrimSpace(*req.Description)
		desc = &d
	}
	return name, slug, desc, nil
}

func (s *TaxonomyService) ListTags(ctx context.Context) ([]AdminTagDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return nil, ErrSetupRequired()
	}
	var tags []model.Tag
	if err := gdb.WithContext(ctx).Order("\"Name\" ASC").Find(&tags).Error; err != nil {
		return nil, err
	}
	var links []struct {
		TagID  string           `gorm:"column:TagId"`
		Status model.PostStatus `gorm:"column:Status"`
	}
	_ = gdb.WithContext(ctx).Table("PostTags").
		Select("\"PostTags\".\"TagId\", \"Posts\".\"Status\"").
		Joins("JOIN \"Posts\" ON \"Posts\".\"Id\" = \"PostTags\".\"PostId\"").
		Where("\"Posts\".\"DeletedAt\" IS NULL").
		Scan(&links).Error

	postCnt := make(map[string]int)
	pubCnt := make(map[string]int)
	for _, l := range links {
		postCnt[l.TagID]++
		if l.Status == model.PostStatusPublished {
			pubCnt[l.TagID]++
		}
	}

	out := make([]AdminTagDto, 0, len(tags))
	for _, t := range tags {
		out = append(out, AdminTagDto{
			ID: t.ID, Name: t.Name, Slug: t.Slug,
			PostCount: postCnt[t.ID], PublishedCount: pubCnt[t.ID],
			CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
		})
	}
	return out, nil
}

func (s *TaxonomyService) CreateTag(ctx context.Context, req UpsertTagRequest) (AdminTagDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AdminTagDto{}, ErrSetupRequired()
	}
	name, slug, err := s.validateTag(ctx, gdb, "", req)
	if err != nil {
		return AdminTagDto{}, err
	}
	now := time.Now().UTC()
	t := model.Tag{ID: uuid.NewString(), Name: name, Slug: slug, CreatedAt: now, UpdatedAt: now}
	if err := gdb.WithContext(ctx).Create(&t).Error; err != nil {
		return AdminTagDto{}, err
	}
	s.cache.Invalidate()
	return AdminTagDto{ID: t.ID, Name: t.Name, Slug: t.Slug, CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt}, nil
}

func (s *TaxonomyService) UpdateTag(ctx context.Context, id string, req UpsertTagRequest) (AdminTagDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AdminTagDto{}, ErrSetupRequired()
	}
	var t model.Tag
	if err := gdb.WithContext(ctx).Where("\"Id\" = ?", id).First(&t).Error; err != nil {
		return AdminTagDto{}, ErrNotFound("Tag not found.")
	}
	name, slug, err := s.validateTag(ctx, gdb, id, req)
	if err != nil {
		return AdminTagDto{}, err
	}
	now := time.Now().UTC()
	if err := gdb.WithContext(ctx).Model(&t).Updates(map[string]any{"Name": name, "Slug": slug, "UpdatedAt": now}).Error; err != nil {
		return AdminTagDto{}, err
	}
	s.cache.Invalidate()
	all, err := s.ListTags(ctx)
	if err != nil {
		return AdminTagDto{}, err
	}
	for _, item := range all {
		if item.ID == id {
			return item, nil
		}
	}
	return AdminTagDto{}, ErrNotFound("Tag not found.")
}

func (s *TaxonomyService) DeleteTag(ctx context.Context, id string) error {
	gdb := s.dbm.Get()
	if gdb == nil {
		return ErrSetupRequired()
	}
	var t model.Tag
	if err := gdb.WithContext(ctx).Where("\"Id\" = ?", id).First(&t).Error; err != nil {
		return ErrNotFound("Tag not found.")
	}
	_ = gdb.WithContext(ctx).Where("\"TagId\" = ?", id).Delete(&model.PostTag{}).Error
	if err := gdb.WithContext(ctx).Delete(&t).Error; err != nil {
		return err
	}
	s.cache.Invalidate()
	return nil
}

func (s *TaxonomyService) validateTag(ctx context.Context, gdb *gorm.DB, excludeID string, req UpsertTagRequest) (string, string, error) {
	name := ""
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	errs := make(map[string][]string)
	if name == "" || len([]rune(name)) > 50 {
		errs["name"] = append(errs["name"], "Name is required (max 50 chars).")
	}
	slugIn := ""
	if req.Slug != nil {
		slugIn = *req.Slug
	}
	slug := SlugFromTitle(slugIn, name, "tag")
	var cnt int64
	q := gdb.WithContext(ctx).Model(&model.Tag{}).Where("\"Slug\" = ?", slug)
	if excludeID != "" {
		q = q.Where("\"Id\" != ?", excludeID)
	}
	_ = q.Count(&cnt).Error
	if cnt > 0 {
		errs["slug"] = append(errs["slug"], "Slug is already in use.")
	}
	if len(errs) > 0 {
		return "", "", ErrValidation(errs)
	}
	return name, slug, nil
}

func (s *TaxonomyService) ResolveTagNames(ctx context.Context, gdb *gorm.DB, rawNames []string) ([]model.Tag, error) {
	cleaned := make([]string, 0, len(rawNames))
	seen := make(map[string]struct{})
	for _, raw := range rawNames {
		n := strings.TrimSpace(raw)
		if n == "" || len([]rune(n)) > 50 {
			continue
		}
		k := strings.ToLower(n)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		cleaned = append(cleaned, n)
	}
	if len(cleaned) == 0 {
		return []model.Tag{}, nil
	}

	var existing []model.Tag
	_ = gdb.WithContext(ctx).Find(&existing).Error
	byLowerName := make(map[string]model.Tag, len(existing))
	takenSlugs := make(map[string]struct{}, len(existing))
	for _, t := range existing {
		byLowerName[strings.ToLower(t.Name)] = t
		takenSlugs[t.Slug] = struct{}{}
	}

	now := time.Now().UTC()
	out := make([]model.Tag, 0, len(cleaned))
	for _, name := range cleaned {
		if ex, ok := byLowerName[strings.ToLower(name)]; ok {
			out = append(out, ex)
			continue
		}
		base := SlugFromTitle("", name, "tag")
		slug, _ := MakeUniqueSlug(base, func(cand string) (bool, error) {
			_, taken := takenSlugs[cand]
			return taken, nil
		})
		takenSlugs[slug] = struct{}{}
		created := model.Tag{ID: uuid.NewString(), Name: name, Slug: slug, CreatedAt: now, UpdatedAt: now}
		if err := gdb.WithContext(ctx).Create(&created).Error; err != nil {
			return nil, err
		}
		out = append(out, created)
	}
	return out, nil
}

func (s *TaxonomyService) ListSeries(ctx context.Context) ([]AdminSeriesDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return nil, ErrSetupRequired()
	}
	var list []model.Series
	if err := gdb.WithContext(ctx).Order("\"Title\" ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	var posts []model.Post
	_ = gdb.WithContext(ctx).Select("\"SeriesId\", \"Status\"").
		Where("\"DeletedAt\" IS NULL AND \"SeriesId\" IS NOT NULL").Find(&posts).Error

	postCnt := make(map[string]int)
	pubCnt := make(map[string]int)
	for _, p := range posts {
		if p.SeriesID == nil {
			continue
		}
		postCnt[*p.SeriesID]++
		if p.Status == model.PostStatusPublished {
			pubCnt[*p.SeriesID]++
		}
	}

	out := make([]AdminSeriesDto, 0, len(list))
	for _, item := range list {
		out = append(out, AdminSeriesDto{
			ID:                item.ID,
			Title:             item.Title,
			Slug:              item.Slug,
			Description:       item.Description,
			Status:            item.Status.String(),
			DefaultCategoryId: item.DefaultCategoryID,
			PostCount:         postCnt[item.ID],
			PublishedCount:    pubCnt[item.ID],
			CreatedAt:         item.CreatedAt,
			UpdatedAt:         item.UpdatedAt,
		})
	}
	return out, nil
}

func (s *TaxonomyService) GetSeries(ctx context.Context, id string) (AdminSeriesDetailDto, error) {
	all, err := s.ListSeries(ctx)
	if err != nil {
		return AdminSeriesDetailDto{}, err
	}
	var target *AdminSeriesDto
	for i := range all {
		if all[i].ID == id {
			target = &all[i]
			break
		}
	}
	if target == nil {
		return AdminSeriesDetailDto{}, ErrNotFound("Series not found.")
	}
	gdb := s.dbm.Get()
	var posts []model.Post
	_ = gdb.WithContext(ctx).
		Where("\"DeletedAt\" IS NULL AND \"SeriesId\" = ?", id).
		Order("\"SeriesOrder\" ASC, \"CreatedAt\" ASC").
		Find(&posts).Error

	postDtos := make([]AdminSeriesPostDto, 0, len(posts))
	for _, p := range posts {
		postDtos = append(postDtos, AdminSeriesPostDto{
			ID: p.ID, Title: p.Title, Slug: p.Slug, Status: p.Status.String(),
			SeriesOrder: p.SeriesOrder, PublishedAt: p.PublishedAt,
		})
	}
	return AdminSeriesDetailDto{Series: *target, Posts: postDtos}, nil
}

func (s *TaxonomyService) CreateSeries(ctx context.Context, req UpsertSeriesRequest) (AdminSeriesDetailDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AdminSeriesDetailDto{}, ErrSetupRequired()
	}
	title, slug, desc, status, defCatID, err := s.validateSeries(ctx, gdb, "", req)
	if err != nil {
		return AdminSeriesDetailDto{}, err
	}
	now := time.Now().UTC()
	item := model.Series{
		ID: uuid.NewString(), Title: title, Slug: slug, Description: desc,
		Status: status, DefaultCategoryID: defCatID, CreatedAt: now, UpdatedAt: now,
	}
	if err := gdb.WithContext(ctx).Create(&item).Error; err != nil {
		return AdminSeriesDetailDto{}, err
	}
	s.cache.Invalidate()
	return s.GetSeries(ctx, item.ID)
}

func (s *TaxonomyService) UpdateSeries(ctx context.Context, id string, req UpsertSeriesRequest) (AdminSeriesDetailDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AdminSeriesDetailDto{}, ErrSetupRequired()
	}
	var item model.Series
	if err := gdb.WithContext(ctx).Where("\"Id\" = ?", id).First(&item).Error; err != nil {
		return AdminSeriesDetailDto{}, ErrNotFound("Series not found.")
	}
	title, slug, desc, status, defCatID, err := s.validateSeries(ctx, gdb, id, req)
	if err != nil {
		return AdminSeriesDetailDto{}, err
	}
	now := time.Now().UTC()
	if err := gdb.WithContext(ctx).Model(&item).Updates(map[string]any{
		"Title": title, "Slug": slug, "Description": desc,
		"Status": status, "DefaultCategoryId": defCatID, "UpdatedAt": now,
	}).Error; err != nil {
		return AdminSeriesDetailDto{}, err
	}
	s.cache.Invalidate()
	return s.GetSeries(ctx, id)
}

func (s *TaxonomyService) ReorderSeries(ctx context.Context, id string, req ReorderSeriesRequest) (AdminSeriesDetailDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return AdminSeriesDetailDto{}, ErrSetupRequired()
	}
	var exists int64
	if err := gdb.WithContext(ctx).Model(&model.Series{}).Where("\"Id\" = ?", id).Count(&exists).Error; err != nil || exists == 0 {
		return AdminSeriesDetailDto{}, ErrNotFound("Series not found.")
	}
	var posts []model.Post
	_ = gdb.WithContext(ctx).Where("\"DeletedAt\" IS NULL AND \"SeriesId\" = ?", id).Order("\"SeriesOrder\" ASC").Find(&posts).Error
	byID := make(map[string]model.Post, len(posts))
	for _, p := range posts {
		byID[p.ID] = p
	}
	order := 1
	seen := make(map[string]struct{})
	for _, pid := range req.PostIds {
		if _, ok := byID[pid]; ok {
			if _, dup := seen[pid]; !dup {
				seen[pid] = struct{}{}
				_ = gdb.WithContext(ctx).Model(&model.Post{}).Where("\"Id\" = ?", pid).Update("SeriesOrder", order).Error
				order++
			}
		}
	}
	for _, p := range posts {
		if _, done := seen[p.ID]; !done {
			_ = gdb.WithContext(ctx).Model(&model.Post{}).Where("\"Id\" = ?", p.ID).Update("SeriesOrder", order).Error
			order++
		}
	}
	s.cache.Invalidate()
	return s.GetSeries(ctx, id)
}

func (s *TaxonomyService) DeleteSeries(ctx context.Context, id string) error {
	gdb := s.dbm.Get()
	if gdb == nil {
		return ErrSetupRequired()
	}
	var item model.Series
	if err := gdb.WithContext(ctx).Where("\"Id\" = ?", id).First(&item).Error; err != nil {
		return ErrNotFound("Series not found.")
	}
	_ = gdb.WithContext(ctx).Model(&model.Post{}).Where("\"SeriesId\" = ?", id).
		Updates(map[string]any{"SeriesId": nil, "SeriesOrder": nil}).Error
	if err := gdb.WithContext(ctx).Delete(&item).Error; err != nil {
		return err
	}
	s.cache.Invalidate()
	return nil
}

func (s *TaxonomyService) validateSeries(ctx context.Context, gdb *gorm.DB, excludeID string, req UpsertSeriesRequest) (string, string, *string, model.SeriesStatus, *string, error) {
	title := ""
	if req.Title != nil {
		title = strings.TrimSpace(*req.Title)
	}
	errs := make(map[string][]string)
	if title == "" || len([]rune(title)) > 200 {
		errs["title"] = append(errs["title"], "Title is required (max 200 chars).")
	}
	slugIn := ""
	if req.Slug != nil {
		slugIn = *req.Slug
	}
	slug := SlugFromTitle(slugIn, title, "series")
	var cnt int64
	q := gdb.WithContext(ctx).Model(&model.Series{}).Where("\"Slug\" = ?", slug)
	if excludeID != "" {
		q = q.Where("\"Id\" != ?", excludeID)
	}
	_ = q.Count(&cnt).Error
	if cnt > 0 {
		errs["slug"] = append(errs["slug"], "Slug is already in use.")
	}

	status := model.SeriesStatusOngoing
	if req.Status != nil && *req.Status != "" {
		parsed, ok := model.ParseSeriesStatus(*req.Status)
		if !ok {
			errs["status"] = append(errs["status"], "Invalid series status.")
		} else {
			status = parsed
		}
	}

	var defCatID *string
	if req.DefaultCategoryId != nil && strings.TrimSpace(*req.DefaultCategoryId) != "" {
		cid := strings.TrimSpace(*req.DefaultCategoryId)
		var catCnt int64
		_ = gdb.WithContext(ctx).Model(&model.Category{}).Where("\"Id\" = ?", cid).Count(&catCnt).Error
		if catCnt == 0 {
			errs["defaultCategoryId"] = append(errs["defaultCategoryId"], "Category does not exist.")
		} else {
			defCatID = &cid
		}
	}
	if len(errs) > 0 {
		return "", "", nil, status, nil, ErrValidation(errs)
	}
	var desc *string
	if req.Description != nil && strings.TrimSpace(*req.Description) != "" {
		d := strings.TrimSpace(*req.Description)
		desc = &d
	}
	return title, slug, desc, status, defCatID, nil
}
