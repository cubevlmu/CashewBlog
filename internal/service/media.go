package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/HugoSmits86/nativewebp"
	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/db"
	"github.com/cubevlmu/CashewBlog/internal/model"
	"github.com/google/uuid"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
	"gorm.io/gorm"
)

const (
	DisplayMaxEdge = 2560
	ThumbMaxEdge   = 384
	MaxImageEdge   = 16384
	MaxImagePixels = 64_000_000
)

var (
	uploadUUIDRe   = regexp.MustCompile(`/uploads/\d{4}/\d{2}/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})`)
	safeExtRe      = regexp.MustCompile(`^\.[A-Za-z0-9]{1,10}$`)
	contentTypeRe  = regexp.MustCompile(`^[A-Za-z0-9!#$&^_.+-]+/[A-Za-z0-9!#$&^_.+-]+$`)
)

type MediaAssetDto struct {
	ID               string    `json:"id"`
	Kind             string    `json:"kind"`
	OriginalFileName string    `json:"originalFileName"`
	MimeType         string    `json:"mimeType"`
	SizeBytes        int64     `json:"sizeBytes"`
	Width            *int      `json:"width"`
	Height           *int      `json:"height"`
	AltText          *string   `json:"altText"`
	Sha256           *string   `json:"sha256"`
	CreatedAt        time.Time `json:"createdAt"`
	Url              string    `json:"url"`
	OriginalUrl      string    `json:"originalUrl"`
	DisplayUrl       *string   `json:"displayUrl"`
	ThumbUrl         *string   `json:"thumbUrl"`
	ReferenceCount   int       `json:"referenceCount"`
}

type MediaReferenceDto struct {
	OwnerType string  `json:"ownerType"`
	OwnerId   *string `json:"ownerId"`
	Title     string  `json:"title"`
	Slug      *string `json:"slug"`
	FieldKey  string  `json:"fieldKey"`
	InTrash   bool    `json:"inTrash"`
}

type MediaFieldInput struct {
	FieldKey string
	AssetID  *string
	Text     *string
}

type MediaStorage struct {
	store     *config.Store
	usageMu   sync.Mutex
	cachedAt  time.Time
	usageSize int64
	hasUsage  bool
}

func NewMediaStorage(store *config.Store) *MediaStorage {
	return &MediaStorage{store: store}
}

func (m *MediaStorage) RootPath() string {
	return m.store.StorageRoot()
}

func (m *MediaStorage) ResolveExisting(relPath string) (string, bool) {
	cleaned := strings.ReplaceAll(strings.TrimSpace(relPath), "\\", "/")
	cleaned = strings.TrimLeft(cleaned, "/")
	if cleaned == "" || strings.Contains(cleaned, "..") || strings.Contains(cleaned, ":") {
		return "", false
	}
	root := m.RootPath()
	full := filepath.Clean(filepath.Join(root, filepath.FromSlash(cleaned)))
	if full != root && !strings.HasPrefix(full, root+string(os.PathSeparator)) {
		return "", false
	}
	st, err := os.Stat(full)
	if err != nil || st.IsDir() {
		return "", false
	}
	return full, true
}

func (m *MediaStorage) Save(relPath string, data []byte) error {
	root := m.RootPath()
	full := filepath.Clean(filepath.Join(root, filepath.FromSlash(relPath)))
	if !strings.HasPrefix(full, root+string(os.PathSeparator)) {
		return fmt.Errorf("invalid media path: %s", relPath)
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(full, data, 0o644); err != nil {
		return err
	}
	m.InvalidateUsage()
	return nil
}

func (m *MediaStorage) Delete(relPath string) {
	if full, ok := m.ResolveExisting(relPath); ok {
		_ = os.Remove(full)
		m.InvalidateUsage()
	}
}

func (m *MediaStorage) InvalidateUsage() {
	m.usageMu.Lock()
	m.hasUsage = false
	m.usageMu.Unlock()
}

func (m *MediaStorage) GetUsageBytes() int64 {
	m.usageMu.Lock()
	defer m.usageMu.Unlock()
	if m.hasUsage && time.Since(m.cachedAt) < time.Minute {
		return m.usageSize
	}
	var total int64
	root := m.RootPath()
	_ = filepath.Walk(root, func(_ string, info os.FileInfo, err error) error {
		if err == nil && info != nil && !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	m.usageSize = total
	m.cachedAt = time.Now()
	m.hasUsage = true
	return total
}

func MediaURLFor(rel string) string {
	return "/uploads/" + strings.TrimLeft(rel, "/")
}

func MediaURLOptional(rel *string) *string {
	if rel == nil || *rel == "" {
		return nil
	}
	u := MediaURLFor(*rel)
	return &u
}

func ExtractAssetIDs(text string) []string {
	if text == "" {
		return nil
	}
	matches := uploadUUIDRe.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		id := strings.ToLower(m[1])
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	return out
}

func ReplaceMediaReferences(ctx context.Context, gdb *gorm.DB, ownerType model.MediaOwnerType, ownerID *string, fields []MediaFieldInput) error {
	type refKey struct {
		AssetID  string
		FieldKey string
	}
	wanted := make(map[refKey]struct{})
	candidateSet := make(map[string]struct{})

	for _, f := range fields {
		if f.AssetID != nil && *f.AssetID != "" {
			id := strings.ToLower(strings.TrimSpace(*f.AssetID))
			wanted[refKey{AssetID: id, FieldKey: f.FieldKey}] = struct{}{}
			candidateSet[id] = struct{}{}
		}
		if f.Text != nil && *f.Text != "" {
			for _, id := range ExtractAssetIDs(*f.Text) {
				wanted[refKey{AssetID: id, FieldKey: f.FieldKey}] = struct{}{}
				candidateSet[id] = struct{}{}
			}
		}
	}

	existingAssets := make(map[string]struct{})
	if len(candidateSet) > 0 {
		ids := make([]string, 0, len(candidateSet))
		for id := range candidateSet {
			ids = append(ids, id)
		}
		var foundIDs []string
		if err := gdb.WithContext(ctx).Model(&model.MediaAsset{}).Where("\"Id\" IN ?", ids).Pluck("Id", &foundIDs).Error; err != nil {
			return err
		}
		for _, id := range foundIDs {
			existingAssets[strings.ToLower(id)] = struct{}{}
		}
	}

	delQ := gdb.WithContext(ctx).Where("\"OwnerType\" = ?", ownerType)
	if ownerID == nil {
		delQ = delQ.Where("\"OwnerId\" IS NULL")
	} else {
		delQ = delQ.Where("\"OwnerId\" = ?", *ownerID)
	}
	if err := delQ.Delete(&model.MediaReference{}).Error; err != nil {
		return err
	}

	toInsert := make([]model.MediaReference, 0, len(wanted))
	for wk := range wanted {
		if _, ok := existingAssets[wk.AssetID]; !ok {
			continue
		}
		toInsert = append(toInsert, model.MediaReference{
			ID:           uuid.NewString(),
			MediaAssetID: wk.AssetID,
			OwnerType:    ownerType,
			OwnerID:      ownerID,
			FieldKey:     wk.FieldKey,
		})
	}
	if len(toInsert) > 0 {
		return gdb.WithContext(ctx).Create(&toInsert).Error
	}
	return nil
}

func RemoveMediaOwnerReferences(ctx context.Context, gdb *gorm.DB, ownerType model.MediaOwnerType, ownerID string) error {
	return gdb.WithContext(ctx).Where("\"OwnerType\" = ? AND \"OwnerId\" = ?", ownerType, ownerID).Delete(&model.MediaReference{}).Error
}

type MediaService struct {
	dbm     *db.Manager
	storage *MediaStorage
}

func NewMediaService(dbm *db.Manager, storage *MediaStorage) *MediaService {
	return &MediaService{dbm: dbm, storage: storage}
}

func (s *MediaService) List(ctx context.Context, kind *model.MediaKind, q, sortBy string, page, pageSize int) (PagedResult[MediaAssetDto], error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return PagedResult[MediaAssetDto]{}, ErrSetupRequired()
	}
	p, size := NormalizePaging(page, pageSize, 30, 200)
	query := gdb.WithContext(ctx).Model(&model.MediaAsset{})
	if kind != nil {
		query = query.Where("\"Kind\" = ?", *kind)
	}
	if strings.TrimSpace(q) != "" {
		like := "%" + strings.ToLower(strings.TrimSpace(q)) + "%"
		query = query.Where("LOWER(\"OriginalFileName\") LIKE ? OR LOWER(COALESCE(\"AltText\", '')) LIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return PagedResult[MediaAssetDto]{}, err
	}

	switch sortBy {
	case "createdAt", "oldest":
		query = query.Order("\"CreatedAt\" ASC")
	case "name":
		query = query.Order("\"OriginalFileName\" ASC")
	case "size":
		query = query.Order("\"SizeBytes\" DESC")
	default:
		query = query.Order("\"CreatedAt\" DESC")
	}

	var rows []model.MediaAsset
	if err := query.Offset((p - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return PagedResult[MediaAssetDto]{}, err
	}

	refCounts := s.loadRefCounts(ctx, gdb, rows)
	items := make([]MediaAssetDto, 0, len(rows))
	for _, r := range rows {
		items = append(items, ToMediaAssetDto(r, refCounts[r.ID]))
	}
	return NewPagedResult(items, p, size, int(total)), nil
}

func (s *MediaService) Get(ctx context.Context, id string) (MediaAssetDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return MediaAssetDto{}, ErrSetupRequired()
	}
	var m model.MediaAsset
	if err := gdb.WithContext(ctx).Where("\"Id\" = ?", id).First(&m).Error; err != nil {
		return MediaAssetDto{}, ErrNotFound("Media not found.")
	}
	var count int64
	_ = gdb.WithContext(ctx).Model(&model.MediaReference{}).Where("\"MediaAssetId\" = ?", id).Count(&count).Error
	return ToMediaAssetDto(m, int(count)), nil
}

func (s *MediaService) Upload(ctx context.Context, fileName, contentType, altText string, content []byte) (MediaAssetDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return MediaAssetDto{}, ErrSetupRequired()
	}
	if len(content) == 0 {
		return MediaAssetDto{}, ErrSingleValidation("file", "The file is empty.")
	}

	cleanName := cleanFileName(fileName)
	sum := sha256.Sum256(content)
	shaHex := hex.EncodeToString(sum[:])

	now := time.Now().UTC()
	dir := fmt.Sprintf("%04d/%02d", now.Year(), int(now.Month()))
	id := uuid.NewString()

	var altPtr *string
	if strings.TrimSpace(altText) != "" {
		t := strings.TrimSpace(altText)
		if len([]rune(t)) > 500 {
			return MediaAssetDto{}, ErrSingleValidation("altText", "Max 500 characters.")
		}
		altPtr = &t
	}

	asset := model.MediaAsset{
		ID:               id,
		OriginalFileName: cleanName,
		SizeBytes:        int64(len(content)),
		Sha256:           &shaHex,
		AltText:          altPtr,
		CreatedAt:        now,
	}

	written := make([]string, 0, 3)
	rollbackFiles := func() {
		for _, p := range written {
			s.storage.Delete(p)
		}
	}

	cfg, _, cfgErr := image.DecodeConfig(bytes.NewReader(content))
	if cfgErr == nil && (cfg.Width > MaxImageEdge || cfg.Height > MaxImageEdge || int64(cfg.Width)*int64(cfg.Height) > MaxImagePixels) {
		return MediaAssetDto{}, ErrSingleValidation("file", "Image dimensions exceed the maximum allowed limit.")
	}

	img, formatName, decodeErr := image.Decode(bytes.NewReader(content))
	if decodeErr == nil && img != nil && img.Bounds().Dx() > 0 && img.Bounds().Dy() > 0 {
		w := img.Bounds().Dx()
		h := img.Bounds().Dy()
		mime, ext := mapImageFormat(formatName)
		asset.Kind = model.MediaKindImage
		asset.MimeType = mime
		asset.Width = &w
		asset.Height = &h
		asset.StorageName = id + "-original" + ext
		asset.OriginalPath = dir + "/" + asset.StorageName

		if err := s.storage.Save(asset.OriginalPath, content); err != nil {
			rollbackFiles()
			return MediaAssetDto{}, err
		}
		written = append(written, asset.OriginalPath)

		displayBytes, err := encodeResizedWebP(img, DisplayMaxEdge)
		if err != nil {
			rollbackFiles()
			return MediaAssetDto{}, err
		}
		dispPath := dir + "/" + id + "-display.webp"
		if err := s.storage.Save(dispPath, displayBytes); err != nil {
			rollbackFiles()
			return MediaAssetDto{}, err
		}
		written = append(written, dispPath)
		asset.OptimizedPath = &dispPath

		thumbBytes, err := encodeResizedWebP(img, ThumbMaxEdge)
		if err != nil {
			rollbackFiles()
			return MediaAssetDto{}, err
		}
		thumbPath := dir + "/" + id + "-thumb.webp"
		if err := s.storage.Save(thumbPath, thumbBytes); err != nil {
			rollbackFiles()
			return MediaAssetDto{}, err
		}
		written = append(written, thumbPath)
		asset.ThumbnailPath = &thumbPath
	} else {
		asset.Kind = model.MediaKindAttachment
		asset.MimeType = cleanContentType(contentType)
		asset.StorageName = id + safeExtension(cleanName)
		asset.OriginalPath = dir + "/" + asset.StorageName
		if err := s.storage.Save(asset.OriginalPath, content); err != nil {
			rollbackFiles()
			return MediaAssetDto{}, err
		}
		written = append(written, asset.OriginalPath)
	}

	if err := gdb.WithContext(ctx).Create(&asset).Error; err != nil {
		rollbackFiles()
		return MediaAssetDto{}, err
	}
	return ToMediaAssetDto(asset, 0), nil
}

func (s *MediaService) Update(ctx context.Context, id string, altText *string) (MediaAssetDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return MediaAssetDto{}, ErrSetupRequired()
	}
	var m model.MediaAsset
	if err := gdb.WithContext(ctx).Where("\"Id\" = ?", id).First(&m).Error; err != nil {
		return MediaAssetDto{}, ErrNotFound("Media not found.")
	}
	var nextAlt *string
	if altText != nil && strings.TrimSpace(*altText) != "" {
		t := strings.TrimSpace(*altText)
		if len([]rune(t)) > 500 {
			return MediaAssetDto{}, ErrSingleValidation("altText", "Max 500 characters.")
		}
		nextAlt = &t
	}
	if err := gdb.WithContext(ctx).Model(&m).Update("AltText", nextAlt).Error; err != nil {
		return MediaAssetDto{}, err
	}
	m.AltText = nextAlt
	var count int64
	_ = gdb.WithContext(ctx).Model(&model.MediaReference{}).Where("\"MediaAssetId\" = ?", id).Count(&count).Error
	return ToMediaAssetDto(m, int(count)), nil
}

func (s *MediaService) Delete(ctx context.Context, id string) error {
	gdb := s.dbm.Get()
	if gdb == nil {
		return ErrSetupRequired()
	}
	var m model.MediaAsset
	if err := gdb.WithContext(ctx).Where("\"Id\" = ?", id).First(&m).Error; err != nil {
		return ErrNotFound("Media not found.")
	}
	refs, err := s.GetReferences(ctx, id)
	if err != nil {
		return err
	}
	if len(refs) > 0 {
		return ErrConflict("media_in_use", "The media asset is still referenced.", map[string]any{"references": refs})
	}
	if err := gdb.WithContext(ctx).Delete(&m).Error; err != nil {
		return err
	}
	s.storage.Delete(m.OriginalPath)
	if m.OptimizedPath != nil {
		s.storage.Delete(*m.OptimizedPath)
	}
	if m.ThumbnailPath != nil {
		s.storage.Delete(*m.ThumbnailPath)
	}
	return nil
}

func (s *MediaService) GetReferences(ctx context.Context, id string) ([]MediaReferenceDto, error) {
	gdb := s.dbm.Get()
	if gdb == nil {
		return nil, ErrSetupRequired()
	}
	var exists int64
	if err := gdb.WithContext(ctx).Model(&model.MediaAsset{}).Where("\"Id\" = ?", id).Count(&exists).Error; err != nil || exists == 0 {
		return nil, ErrNotFound("Media not found.")
	}
	var refs []model.MediaReference
	if err := gdb.WithContext(ctx).Where("\"MediaAssetId\" = ?", id).Find(&refs).Error; err != nil {
		return nil, err
	}
	if len(refs) == 0 {
		return []MediaReferenceDto{}, nil
	}

	var postIDs, pageIDs []string
	for _, r := range refs {
		if r.OwnerID == nil {
			continue
		}
		if r.OwnerType == model.MediaOwnerPost {
			postIDs = append(postIDs, *r.OwnerID)
		} else if r.OwnerType == model.MediaOwnerCustomPage {
			pageIDs = append(pageIDs, *r.OwnerID)
		}
	}

	posts := make(map[string]model.Post)
	if len(postIDs) > 0 {
		var ps []model.Post
		_ = gdb.WithContext(ctx).Where("\"Id\" IN ?", postIDs).Find(&ps).Error
		for _, p := range ps {
			posts[p.ID] = p
		}
	}

	pages := make(map[string]model.CustomPage)
	if len(pageIDs) > 0 {
		var gs []model.CustomPage
		_ = gdb.WithContext(ctx).Where("\"Id\" IN ?", pageIDs).Find(&gs).Error
		for _, g := range gs {
			pages[g.ID] = g
		}
	}

	out := make([]MediaReferenceDto, 0, len(refs))
	for _, r := range refs {
		dto := MediaReferenceDto{
			OwnerType: r.OwnerType.String(),
			OwnerId:   r.OwnerID,
			Title:     "(unknown)",
			FieldKey:  r.FieldKey,
		}
		switch r.OwnerType {
		case model.MediaOwnerSiteSettings:
			dto.Title = "Site settings"
		case model.MediaOwnerPost:
			if r.OwnerID != nil {
				if p, ok := posts[*r.OwnerID]; ok {
					dto.Title = p.Title
					slug := p.Slug
					dto.Slug = &slug
					dto.InTrash = p.DeletedAt != nil
				}
			}
		case model.MediaOwnerCustomPage:
			if r.OwnerID != nil {
				if g, ok := pages[*r.OwnerID]; ok {
					dto.Title = g.Title
					slug := g.Slug
					dto.Slug = &slug
				}
			}
		}
		out = append(out, dto)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].OwnerType != out[j].OwnerType {
			return out[i].OwnerType < out[j].OwnerType
		}
		return out[i].Title < out[j].Title
	})
	return out, nil
}

func (s *MediaService) loadRefCounts(ctx context.Context, gdb *gorm.DB, assets []model.MediaAsset) map[string]int {
	counts := make(map[string]int, len(assets))
	if len(assets) == 0 {
		return counts
	}
	ids := make([]string, len(assets))
	for i, a := range assets {
		ids[i] = a.ID
	}
	var rows []struct {
		MediaAssetID string `gorm:"column:MediaAssetId"`
		Cnt          int    `gorm:"column:cnt"`
	}
	_ = gdb.WithContext(ctx).Model(&model.MediaReference{}).
		Select("\"MediaAssetId\", COUNT(*) as cnt").
		Where("\"MediaAssetId\" IN ?", ids).
		Group("MediaAssetId").
		Scan(&rows).Error
	for _, r := range rows {
		counts[r.MediaAssetID] = r.Cnt
	}
	return counts
}

func ToMediaAssetDto(m model.MediaAsset, refCount int) MediaAssetDto {
	mainPath := m.OriginalPath
	if m.OptimizedPath != nil && *m.OptimizedPath != "" {
		mainPath = *m.OptimizedPath
	}
	return MediaAssetDto{
		ID:               m.ID,
		Kind:             m.Kind.String(),
		OriginalFileName: m.OriginalFileName,
		MimeType:         m.MimeType,
		SizeBytes:        m.SizeBytes,
		Width:            m.Width,
		Height:           m.Height,
		AltText:          m.AltText,
		Sha256:           m.Sha256,
		CreatedAt:        m.CreatedAt,
		Url:              MediaURLFor(mainPath),
		OriginalUrl:      MediaURLFor(m.OriginalPath),
		DisplayUrl:       MediaURLOptional(m.OptimizedPath),
		ThumbUrl:         MediaURLOptional(m.ThumbnailPath),
		ReferenceCount:   refCount,
	}
}

func encodeResizedWebP(src image.Image, maxEdge int) ([]byte, error) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	target := src
	if w > maxEdge || h > maxEdge {
		scale := math.Min(float64(maxEdge)/float64(w), float64(maxEdge)/float64(h))
		nw := int(math.Max(1, math.Round(float64(w)*scale)))
		nh := int(math.Max(1, math.Round(float64(h)*scale)))
		dst := image.NewNRGBA(image.Rect(0, 0, nw, nh))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)
		target = dst
	}
	var out bytes.Buffer
	if err := nativewebp.Encode(&out, target, nil); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func mapImageFormat(format string) (mime, ext string) {
	switch strings.ToLower(format) {
	case "jpeg":
		return "image/jpeg", ".jpg"
	case "png":
		return "image/png", ".png"
	case "gif":
		return "image/gif", ".gif"
	case "webp":
		return "image/webp", ".webp"
	default:
		return "image/" + format, "." + format
	}
}

func safeExtension(name string) string {
	ext := filepath.Ext(name)
	if safeExtRe.MatchString(ext) {
		return strings.ToLower(ext)
	}
	return ""
}

func cleanFileName(name string) string {
	cleaned := strings.ReplaceAll(name, "\\", "/")
	parts := strings.Split(cleaned, "/")
	last := strings.TrimSpace(parts[len(parts)-1])
	var b strings.Builder
	for _, r := range last {
		if r >= 32 && r != 127 {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if out == "" {
		return "file"
	}
	runes := []rune(out)
	if len(runes) > 255 {
		return string(runes[len(runes)-255:])
	}
	return out
}

func cleanContentType(ct string) string {
	base := strings.ToLower(strings.TrimSpace(strings.Split(ct, ";")[0]))
	if contentTypeRe.MatchString(base) {
		return base
	}
	return "application/octet-stream"
}

// Unused io import safeguard if refactored later.
var _ = io.Discard
