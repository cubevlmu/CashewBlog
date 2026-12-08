package service

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/db"
	"github.com/cubevlmu/CashewBlog/internal/model"
)

type ExportService struct {
	dbm *db.Manager
}

func NewExportService(dbm *db.Manager) *ExportService {
	return &ExportService{dbm: dbm}
}

func (s *ExportService) WritePostsZip(ctx context.Context, out io.Writer) error {
	gdb := s.dbm.Get()
	if gdb == nil {
		return ErrSetupRequired()
	}

	var posts []model.Post
	if err := gdb.WithContext(ctx).
		Where("\"DeletedAt\" IS NULL").
		Preload("Category").
		Preload("Series").
		Preload("CoverMedia").
		Preload("PostTags.Tag").
		Order("\"CreatedAt\" ASC").
		Find(&posts).Error; err != nil {
		return err
	}

	var pages []model.CustomPage
	if err := gdb.WithContext(ctx).
		Order("\"Slug\" ASC").
		Find(&pages).Error; err != nil {
		return err
	}

	zw := zip.NewWriter(out)
	for _, p := range posts {
		var sb strings.Builder
		sb.WriteString("---\n")
		writeYamlField(&sb, "title", &p.Title)
		writeYamlField(&sb, "slug", &p.Slug)
		statusStr := p.Status.String()
		writeYamlField(&sb, "status", &statusStr)
		writeYamlField(&sb, "description", p.Description)
		if p.Category != nil {
			writeYamlField(&sb, "category", &p.Category.Name)
		}
		sb.WriteString("tags: [")
		for i, pt := range p.PostTags {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(yamlQuote(pt.Tag.Name))
		}
		sb.WriteString("]\n")
		if p.Series != nil {
			writeYamlField(&sb, "series", &p.Series.Title)
		}
		if p.SeriesOrder != nil {
			sb.WriteString("seriesOrder: ")
			sb.WriteString(strconv.Itoa(*p.SeriesOrder))
			sb.WriteByte('\n')
		}
		if p.IsPinned {
			sb.WriteString("pinned: true\n")
		} else {
			sb.WriteString("pinned: false\n")
		}
		if p.CoverMedia != nil {
			rel := p.CoverMedia.OriginalPath
			if p.CoverMedia.OptimizedPath != nil && *p.CoverMedia.OptimizedPath != "" {
				rel = *p.CoverMedia.OptimizedPath
			}
			coverURL := MediaURLFor(rel)
			writeYamlField(&sb, "cover", &coverURL)
		}
		writeYamlField(&sb, "seoTitle", p.SeoTitle)
		writeYamlField(&sb, "seoDescription", p.SeoDescription)
		createdStr := p.CreatedAt.UTC().Format(time.RFC3339Nano)
		updatedStr := p.UpdatedAt.UTC().Format(time.RFC3339Nano)
		writeYamlField(&sb, "createdAt", &createdStr)
		writeYamlField(&sb, "updatedAt", &updatedStr)
		if p.PublishedAt != nil {
			pubStr := p.PublishedAt.UTC().Format(time.RFC3339Nano)
			writeYamlField(&sb, "publishedAt", &pubStr)
		}
		sb.WriteString("views: ")
		sb.WriteString(strconv.FormatInt(p.ViewCount, 10))
		sb.WriteString("\n---\n\n")
		sb.WriteString(p.ContentMarkdown)
		if !strings.HasSuffix(p.ContentMarkdown, "\n") {
			sb.WriteByte('\n')
		}

		entry, err := zw.Create("posts/" + safeExportFileName(p.Slug) + ".md")
		if err != nil {
			return err
		}
		if _, err := io.WriteString(entry, sb.String()); err != nil {
			return err
		}
	}

	for _, page := range pages {
		var sb strings.Builder
		sb.WriteString("<!-- title: ")
		sb.WriteString(strings.ReplaceAll(page.Title, "--", "- -"))
		sb.WriteString(" -->\n")
		sb.WriteString("<!-- layout: ")
		sb.WriteString(page.Layout.String())
		sb.WriteString(" -->\n")
		if page.CustomCss != nil && *page.CustomCss != "" {
			sb.WriteString("<style>\n")
			sb.WriteString(*page.CustomCss)
			sb.WriteString("\n</style>\n")
		}
		sb.WriteString(page.ContentHtml)

		name := strings.ReplaceAll(page.Slug, "/", "_")
		entry, err := zw.Create("pages/" + safeExportFileName(name) + ".html")
		if err != nil {
			return err
		}
		if _, err := io.WriteString(entry, sb.String()); err != nil {
			return err
		}
	}

	return zw.Close()
}

func writeYamlField(sb *strings.Builder, key string, value *string) {
	if value == nil {
		return
	}
	sb.WriteString(key)
	sb.WriteString(": ")
	sb.WriteString(yamlQuote(*value))
	sb.WriteByte('\n')
}

func yamlQuote(value string) string {
	var sb strings.Builder
	sb.Grow(len(value) + 2)
	sb.WriteByte('"')
	for _, r := range value {
		switch r {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				sb.WriteString(fmt.Sprintf(`\u%04x`, r))
			} else {
				sb.WriteRune(r)
			}
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

func safeExportFileName(slug string) string {
	var sb strings.Builder
	for _, r := range slug {
		if r == '/' || r == '\\' || r == 0 || r < 0x20 {
			sb.WriteByte('_')
		} else {
			sb.WriteRune(r)
		}
	}
	if sb.Len() == 0 {
		return "untitled"
	}
	return sb.String()
}
