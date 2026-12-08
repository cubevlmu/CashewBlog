package handler

import (
	"bytes"
	"context"
	"html"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/middleware"
	"github.com/cubevlmu/CashewBlog/internal/service"
	"github.com/cubevlmu/CashewBlog/web"
	"github.com/gin-gonic/gin"
)

type SPAHandler struct {
	store       *config.Store
	settings    *service.SettingsService
	publicPosts *service.PublicPostService
	pages       *service.CustomPageService
	distFS      fs.FS
	dynamicDisk bool
	mu          sync.RWMutex
	indexHTML   []byte
	adminHTML   []byte
}

func NewSPAHandler(
	webDistDir string,
	store *config.Store,
	settings *service.SettingsService,
	publicPosts *service.PublicPostService,
	pages *service.CustomPageService,
) *SPAHandler {
	embedSub, err := fs.Sub(web.DistFS, "dist")
	if err != nil {
		embedSub = web.DistFS
	}
	indexHTML, _ := fs.ReadFile(embedSub, "index.html")
	adminHTML, _ := fs.ReadFile(embedSub, "admin.html")

	distFS := embedSub
	dynamicDisk := false
	if webDistDir != "" {
		distFS = os.DirFS(webDistDir)
		dynamicDisk = true
		if diskIdx, err := fs.ReadFile(distFS, "index.html"); err == nil && len(diskIdx) > 0 {
			indexHTML = diskIdx
		}
		if diskAdm, err := fs.ReadFile(distFS, "admin.html"); err == nil && len(diskAdm) > 0 {
			adminHTML = diskAdm
		}
	}

	return &SPAHandler{
		store:       store,
		settings:    settings,
		publicPosts: publicPosts,
		pages:       pages,
		distFS:      distFS,
		dynamicDisk: dynamicDisk,
		indexHTML:   indexHTML,
		adminHTML:   adminHTML,
	}
}

func (h *SPAHandler) readIndexHTML() []byte {
	if h.dynamicDisk {
		if data, err := fs.ReadFile(h.distFS, "index.html"); err == nil && len(data) > 0 {
			h.mu.Lock()
			h.indexHTML = data
			h.mu.Unlock()
			return data
		}
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.indexHTML
}

func (h *SPAHandler) readAdminHTML() []byte {
	if h.dynamicDisk {
		if data, err := fs.ReadFile(h.distFS, "admin.html"); err == nil && len(data) > 0 {
			h.mu.Lock()
			h.adminHTML = data
			h.mu.Unlock()
			return data
		}
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.adminHTML
}

func (h *SPAHandler) HandleNoRoute(c *gin.Context) {
	reqPath := c.Request.URL.Path

	// Unknown API endpoints return JSON 404 instead of SPA HTML.
	if reqPath == "/api" || strings.HasPrefix(reqPath, "/api/") {
		service.WriteProblem(c, http.StatusNotFound, "not_found", "API endpoint not found.", nil)
		return
	}

	// Only GET/HEAD serve static assets and HTML shells.
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
		c.Status(http.StatusNotFound)
		return
	}

	// Never serve direct .html files from dist root (e.g. /admin.html or /index.html).
	cleanPath := strings.TrimPrefix(path.Clean("/"+reqPath), "/")
	if cleanPath != "" && !strings.HasSuffix(strings.ToLower(cleanPath), ".html") {
		if h.tryServeStatic(c, cleanPath) {
			return
		}
	}

	// Hidden admin entrance returns a masked 404 page rendered with index.html.
	if reqPath == middleware.HiddenAdminPlaceholderPath {
		c.Header("Cache-Control", "no-store")
		c.Header("Content-Security-Policy", middleware.PublicCSP)
		c.Data(http.StatusNotFound, "text/html; charset=utf-8", h.injectPublicMeta(c.Request, reqPath, http.StatusNotFound))
		return
	}

	// Admin & Setup SPA entry.
	if reqPath == "/admin" || strings.HasPrefix(reqPath, "/admin/") || reqPath == "/setup" || strings.HasPrefix(reqPath, "/setup/") {
		if hasNonHTMLFileExt(reqPath) || strings.HasPrefix(reqPath, "/admin/assets/") {
			c.Status(http.StatusNotFound)
			return
		}
		middleware.ApplyAdminSecurityHeaders(c.Writer)
		c.Data(http.StatusOK, "text/html; charset=utf-8", h.readAdminHTML())
		return
	}

	// Missing static file extensions return clean 404.
	if hasNonHTMLFileExt(reqPath) {
		c.Status(http.StatusNotFound)
		return
	}

	// Public SPA shell with server-side SEO & OpenGraph metadata.
	htmlBytes := h.injectPublicMeta(c.Request, reqPath, http.StatusOK)
	c.Header("Cache-Control", "no-cache")
	c.Header("Content-Security-Policy", middleware.PublicCSP)
	c.Data(http.StatusOK, "text/html; charset=utf-8", htmlBytes)
}

func (h *SPAHandler) tryServeStatic(c *gin.Context, relPath string) bool {
	info, err := fs.Stat(h.distFS, relPath)
	if err != nil || info.IsDir() {
		return false
	}
	data, err := fs.ReadFile(h.distFS, relPath)
	if err != nil {
		return false
	}

	ctype := mime.TypeByExtension(path.Ext(relPath))
	if ctype == "" {
		ctype = http.DetectContentType(data)
	}
	if strings.HasPrefix(relPath, "assets/") {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		c.Header("Cache-Control", "no-cache")
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, ctype, data)
	return true
}

func hasNonHTMLFileExt(p string) bool {
	ext := strings.ToLower(path.Ext(p))
	return ext != "" && ext != ".html"
}

type seoMeta struct {
	Title       string
	Description string
	Keywords    string
	Type        string
	URL         string
	SiteName    string
	Image       string
	Favicon     string
	Lang        string
	Canonical   string
	PublishedAt string
	ModifiedAt  string
}

func (h *SPAHandler) injectPublicMeta(r *http.Request, reqPath string, statusCode int) []byte {
	baseHTML := h.readIndexHTML()
	if len(baseHTML) == 0 {
		return []byte("<!doctype html><html><body>CashewBlog frontend bundle not found.</body></html>")
	}
	if !h.store.IsInitialized() {
		return baseHTML
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	settings, err := h.settings.Get(ctx)
	if err != nil {
		return baseHTML
	}

	origin := resolveOrigin(r, settings.General.SiteUrl)
	sep := settings.Seo.TitleSeparator
	if sep == "" {
		sep = " - "
	}
	desc := strings.TrimSpace(settings.General.Description)
	if desc == "" {
		desc = strings.TrimSpace(settings.Seo.DefaultDescription)
	}
	if desc == "" {
		desc = strings.TrimSpace(settings.General.Subtitle)
	}
	keywords := settings.General.Keywords
	if len(keywords) == 0 {
		keywords = settings.Seo.Keywords
	}
	meta := seoMeta{
		Title:       settings.General.SiteName,
		Description: desc,
		Keywords:    strings.Join(keywords, ", "),
		Type:        "website",
		URL:         resolveFullURL(origin, reqPath),
		SiteName:    settings.General.SiteName,
		Lang:        settings.General.Language,
		Canonical:   resolveFullURL(origin, reqPath),
	}
	if settings.Seo.OgImage != nil && *settings.Seo.OgImage != "" {
		meta.Image = resolveFullURL(origin, *settings.Seo.OgImage)
	}
	if settings.General.Favicon != nil && *settings.General.Favicon != "" {
		meta.Favicon = *settings.General.Favicon
	}

	switch {
	case statusCode == http.StatusNotFound || reqPath == "/404":
		meta.Title = "404" + sep + settings.General.SiteName
	case reqPath == "/archive":
		meta.Title = "归档" + sep + settings.General.SiteName
	case reqPath == "/categories":
		meta.Title = "分类" + sep + settings.General.SiteName
	case reqPath == "/tags":
		meta.Title = "标签" + sep + settings.General.SiteName
	case reqPath == "/series":
		meta.Title = "专栏" + sep + settings.General.SiteName
	case strings.HasPrefix(reqPath, "/series/"):
		slug := strings.Trim(strings.TrimPrefix(reqPath, "/series/"), "/")
		if slug != "" {
			if ser, err := h.publicPosts.GetSeries(ctx, slug); err == nil && ser != nil {
				meta.Title = ser.Title + sep + settings.General.SiteName
				if ser.Description != nil && *ser.Description != "" {
					meta.Description = *ser.Description
				}
			}
		}
	case strings.HasPrefix(reqPath, "/posts/"):
		slug := strings.Trim(strings.TrimPrefix(reqPath, "/posts/"), "/")
		if decoded, err := url.PathUnescape(slug); err == nil && decoded != "" {
			slug = decoded
		}
		if slug != "" {
			if post, err := h.publicPosts.Get(ctx, slug, false, false); err == nil && post != nil {
				postTitle := post.Title
				if post.SeoTitle != "" {
					postTitle = post.SeoTitle
				}
				meta.Title = postTitle + sep + settings.General.SiteName
				meta.Type = "article"
				if post.SeoDescription != "" {
					meta.Description = post.SeoDescription
				} else if post.Description != "" {
					meta.Description = post.Description
				}
				if len(post.Tags) > 0 {
					tagNames := make([]string, 0, len(post.Tags))
					for _, t := range post.Tags {
						if t.Name != "" {
							tagNames = append(tagNames, t.Name)
						}
					}
					if len(tagNames) > 0 {
						meta.Keywords = strings.Join(tagNames, ", ")
					}
				}
				if post.Cover != nil && post.Cover.Url != "" {
					meta.Image = resolveFullURL(origin, post.Cover.Url)
				}
				if post.PublishedAt != nil {
					meta.PublishedAt = post.PublishedAt.UTC().Format(time.RFC3339)
				}
				meta.ModifiedAt = post.UpdatedAt.UTC().Format(time.RFC3339)
			}
		}
	case reqPath != "/" && !strings.HasPrefix(reqPath, "/page/"):
		slug := strings.Trim(reqPath, "/")
		if page, err := h.pages.GetPublic(ctx, slug); err == nil && page != nil {
			meta.Title = page.Title + sep + settings.General.SiteName
		}
	}

	out := baseHTML
	if meta.Lang != "" {
		out = bytes.Replace(out, []byte(`<html lang="zh-CN">`), []byte(`<html lang="`+html.EscapeString(meta.Lang)+`">`), 1)
	}
	if meta.Favicon != "" {
		out = bytes.Replace(out,
			[]byte(`<link rel="icon" href="/cashew_logo.png" type="image/png" />`),
			[]byte(`<link rel="icon" href="`+html.EscapeString(meta.Favicon)+`" />`),
			1,
		)
	}

	var headTags strings.Builder
	headTags.WriteString("<title>")
	headTags.WriteString(html.EscapeString(meta.Title))
	headTags.WriteString("</title>\n")
	if meta.Description != "" {
		headTags.WriteString(`    <meta name="description" content="`)
		headTags.WriteString(html.EscapeString(meta.Description))
		headTags.WriteString("\" />\n")
	}
	if meta.Keywords != "" {
		headTags.WriteString(`    <meta name="keywords" content="`)
		headTags.WriteString(html.EscapeString(meta.Keywords))
		headTags.WriteString("\" />\n")
	}
	headTags.WriteString(`    <link rel="canonical" href="`)
	headTags.WriteString(html.EscapeString(meta.Canonical))
	headTags.WriteString("\" />\n")
	writeMetaProp(&headTags, "og:type", meta.Type)
	writeMetaProp(&headTags, "og:title", meta.Title)
	writeMetaProp(&headTags, "og:site_name", meta.SiteName)
	writeMetaProp(&headTags, "og:url", meta.URL)
	if meta.Description != "" {
		writeMetaProp(&headTags, "og:description", meta.Description)
	}
	if meta.Image != "" {
		writeMetaProp(&headTags, "og:image", meta.Image)
	}
	if meta.PublishedAt != "" {
		writeMetaProp(&headTags, "article:published_time", meta.PublishedAt)
	}
	if meta.ModifiedAt != "" {
		writeMetaProp(&headTags, "article:modified_time", meta.ModifiedAt)
	}
	twitterCard := "summary"
	if meta.Image != "" {
		twitterCard = "summary_large_image"
	}
	writeMetaName(&headTags, "twitter:card", twitterCard)
	writeMetaName(&headTags, "twitter:title", meta.Title)
	if meta.Description != "" {
		writeMetaName(&headTags, "twitter:description", meta.Description)
	}
	if meta.Image != "" {
		writeMetaName(&headTags, "twitter:image", meta.Image)
	}
	if handle := strings.TrimSpace(settings.Seo.TwitterHandle); handle != "" {
		if !strings.HasPrefix(handle, "@") {
			handle = "@" + handle
		}
		writeMetaName(&headTags, "twitter:site", handle)
	}

	out = bytes.Replace(out, []byte("<title>CashewBlog</title>"), []byte(strings.TrimSuffix(headTags.String(), "\n")), 1)
	return out
}

func writeMetaName(sb *strings.Builder, name, val string) {
	sb.WriteString(`    <meta name="`)
	sb.WriteString(html.EscapeString(name))
	sb.WriteString(`" content="`)
	sb.WriteString(html.EscapeString(val))
	sb.WriteString("\" />\n")
}

func writeMetaProp(sb *strings.Builder, prop, val string) {
	sb.WriteString(`    <meta property="`)
	sb.WriteString(html.EscapeString(prop))
	sb.WriteString(`" content="`)
	sb.WriteString(html.EscapeString(val))
	sb.WriteString("\" />\n")
}

func resolveOrigin(r *http.Request, configured string) string {
	if u, err := url.Parse(strings.TrimSpace(configured)); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		return strings.TrimRight(u.Scheme+"://"+u.Host+u.Path, "/")
	}
	scheme := "http"
	if service.IsHTTPS(r) {
		scheme = "https"
	}
	if r != nil && r.Host != "" {
		return scheme + "://" + r.Host
	}
	return "http://localhost:8080"
}

func resolveFullURL(origin, p string) string {
	base, err := url.Parse(origin)
	if err != nil {
		return p
	}
	ref, err := url.Parse(p)
	if err != nil {
		return origin + p
	}
	return base.ResolveReference(ref).String()
}
