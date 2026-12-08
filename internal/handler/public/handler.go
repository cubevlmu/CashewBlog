package public

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/db"
	"github.com/cubevlmu/CashewBlog/internal/middleware"
	"github.com/cubevlmu/CashewBlog/internal/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	opts        config.RuntimeOptions
	store       *config.Store
	dbm         *db.Manager
	settings    *service.SettingsService
	taxonomy    *service.TaxonomyService
	publicPosts *service.PublicPostService
	pages       *service.CustomPageService
	search      *service.SearchService
	analytics   *service.AnalyticsService
	storage     *service.MediaStorage
}

func NewHandler(
	opts config.RuntimeOptions,
	store *config.Store,
	dbm *db.Manager,
	settings *service.SettingsService,
	taxonomy *service.TaxonomyService,
	publicPosts *service.PublicPostService,
	pages *service.CustomPageService,
	search *service.SearchService,
	analytics *service.AnalyticsService,
	storage *service.MediaStorage,
) *Handler {
	return &Handler{
		opts:        opts,
		store:       store,
		dbm:         dbm,
		settings:    settings,
		taxonomy:    taxonomy,
		publicPosts: publicPosts,
		pages:       pages,
		search:      search,
		analytics:   analytics,
		storage:     storage,
	}
}

func (h *Handler) Register(r *gin.Engine) {
	r.GET("/health/live", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/health/ready", func(c *gin.Context) {
		if !h.store.IsInitialized() {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "setup_required"})
			return
		}
		healthy, _, _, errMsg := h.dbm.HealthCheck(c.Request.Context())
		if !healthy {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": errMsg})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/uploads/*filepath", h.serveUpload)
	r.GET("/rss.xml", h.serveRSS)
	r.GET("/sitemap.xml", h.serveSitemap)
	r.GET("/robots.txt", h.serveRobots)

	api := r.Group("/api")
	{
		api.GET("/site/bootstrap", h.getBootstrap)
		api.GET("/posts", h.listPosts)
		api.GET("/posts/:slug", h.getPost)
		api.POST("/posts/:slug/view", h.recordView)
		api.GET("/archive", h.archive)
		api.GET("/feed", h.feed)
		api.GET("/sitemap", h.sitemapJSON)
		api.GET("/categories", h.listCategories)
		api.GET("/categories/:slug/posts", h.categoryPosts)
		api.GET("/tags", h.listTags)
		api.GET("/tags/:slug/posts", h.tagPosts)
		api.GET("/series", h.listSeries)
		api.GET("/series/:slug", h.getSeries)
		api.GET("/pages/*slug", h.getPage)
		api.GET("/search", h.searchPosts)
	}
}

func (h *Handler) getBootstrap(c *gin.Context) {
	payload, etag, err := h.settings.GetBootstrapCached(c.Request.Context(), h.taxonomy, h.opts.Version)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	if etag == "" {
		sum := sha256.Sum256(payload)
		etag = `"` + hex.EncodeToString(sum[:16]) + `"`
	}
	c.Header("ETag", etag)
	c.Header("Cache-Control", "no-cache")
	if match := strings.TrimSpace(c.GetHeader("If-None-Match")); match != "" && (match == etag || match == strings.TrimPrefix(etag, "W/")) {
		c.Status(http.StatusNotModified)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", payload)
}

func (h *Handler) listPosts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	res, err := h.publicPosts.List(c.Request.Context(), page, pageSize, c.Query("category"), c.Query("tag"), c.Query("series"))
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) getPost(c *gin.Context) {
	slug := c.Param("slug")
	preview := strings.EqualFold(c.Query("preview"), "true")
	isAdmin := middleware.IsAdminAuthenticated(c, h.store)
	if isAdmin && preview {
		c.Header("Cache-Control", "no-store")
	}
	dto, err := h.publicPosts.Get(c.Request.Context(), slug, isAdmin, preview)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	if dto == nil {
		service.HandleError(c, service.ErrNotFound("Post not found."))
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) recordView(c *gin.Context) {
	slug := c.Param("slug")
	res, err := h.analytics.RecordView(c.Request.Context(), slug, middleware.ClientIP(c.Request), c.Request.UserAgent())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	if res == nil {
		service.HandleError(c, service.ErrNotFound("Post not found."))
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) archive(c *gin.Context) {
	items, err := h.publicPosts.Archive(c.Request.Context())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) feed(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	items, err := h.publicPosts.Feed(c.Request.Context(), limit)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) sitemapJSON(c *gin.Context) {
	dto, err := h.publicPosts.Sitemap(c.Request.Context(), h.taxonomy)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) listCategories(c *gin.Context) {
	items, err := h.taxonomy.PublicCategories(c.Request.Context())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) categoryPosts(c *gin.Context) {
	slug := c.Param("slug")
	if _, err := h.taxonomy.PublicCategory(c.Request.Context(), slug); err != nil {
		service.HandleError(c, err)
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	res, err := h.publicPosts.List(c.Request.Context(), page, pageSize, slug, "", "")
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) listTags(c *gin.Context) {
	items, err := h.taxonomy.PublicTags(c.Request.Context())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) tagPosts(c *gin.Context) {
	slug := c.Param("slug")
	if _, err := h.taxonomy.PublicTag(c.Request.Context(), slug); err != nil {
		service.HandleError(c, err)
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	res, err := h.publicPosts.List(c.Request.Context(), page, pageSize, "", slug, "")
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) listSeries(c *gin.Context) {
	items, err := h.taxonomy.PublicSeries(c.Request.Context())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) getSeries(c *gin.Context) {
	dto, err := h.publicPosts.GetSeries(c.Request.Context(), c.Param("slug"))
	if err != nil {
		service.HandleError(c, err)
		return
	}
	if dto == nil {
		service.HandleError(c, service.ErrNotFound("Series not found."))
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) getPage(c *gin.Context) {
	slug := strings.Trim(c.Param("slug"), "/")
	dto, err := h.pages.GetPublic(c.Request.Context(), slug)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	if dto == nil {
		service.HandleError(c, service.ErrNotFound("Page not found."))
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) searchPosts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	res, err := h.search.Search(c.Request.Context(), c.Query("q"), page, pageSize)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) serveUpload(c *gin.Context) {
	rel := strings.TrimPrefix(c.Param("filepath"), "/")
	fullPath, ok := h.storage.ResolveExisting(rel)
	if !ok {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	if isActiveUploadExt(filepath.Ext(fullPath)) {
		c.Header("Content-Disposition", "attachment")
		c.Header("Content-Type", "application/octet-stream")
	}
	c.File(fullPath)
}

func isActiveUploadExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".html", ".htm", ".xhtml", ".shtml", ".xml", ".js", ".mjs", ".css", ".swf":
		return true
	default:
		return false
	}
}

type rssDoc struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Atom    string     `xml:"xmlns:atom,attr"`
	Content string     `xml:"xmlns:content,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Description string    `xml:"description"`
	Link        string    `xml:"link"`
	Language    string    `xml:"language,omitempty"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string   `xml:"title"`
	Link        string   `xml:"link"`
	GUID        string   `xml:"guid"`
	PubDate     string   `xml:"pubDate"`
	Description string   `xml:"description"`
	Categories  []string `xml:"category,omitempty"`
	Encoded     string   `xml:"content:encoded"`
}

func (h *Handler) serveRSS(c *gin.Context) {
	settings, err := h.settings.Get(c.Request.Context())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	items, err := h.publicPosts.Feed(c.Request.Context(), 20)
	if err != nil {
		service.HandleError(c, err)
		return
	}

	origin := resolveSiteOrigin(c.Request, settings.General.SiteUrl)
	desc := settings.General.Subtitle
	if desc == "" {
		desc = settings.General.Description
	}
	if desc == "" {
		desc = settings.General.SiteName
	}

	rssItems := make([]rssItem, 0, len(items))
	for _, it := range items {
		link := resolveAbsoluteURL(origin, "/posts/"+url.PathEscape(it.Slug))
		var cats []string
		if it.Category != nil && it.Category.Name != "" {
			cats = append(cats, it.Category.Name)
		}
		for _, t := range it.Tags {
			if t.Name != "" {
				cats = append(cats, t.Name)
			}
		}
		pubDate := it.UpdatedAt.UTC()
		if it.PublishedAt != nil {
			pubDate = it.PublishedAt.UTC()
		}
		rssItems = append(rssItems, rssItem{
			Title:       it.Title,
			Link:        link,
			GUID:        link,
			PubDate:     pubDate.Format(time.RFC1123Z),
			Description: it.Description,
			Categories:  cats,
			Encoded:     service.RenderMarkdownHTML(it.ContentMarkdown),
		})
	}

	doc := rssDoc{
		Version: "2.0",
		Atom:    "http://www.w3.org/2005/Atom",
		Content: "http://purl.org/rss/1.0/modules/content/",
		Channel: rssChannel{
			Title:       settings.General.SiteName,
			Description: desc,
			Link:        origin,
			Language:    settings.General.Language,
			Items:       rssItems,
		},
	}

	raw, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		service.HandleError(c, err)
		return
	}
	out := append([]byte(xml.Header), raw...)
	c.Data(http.StatusOK, "application/rss+xml; charset=utf-8", out)
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

func (h *Handler) serveSitemap(c *gin.Context) {
	settings, err := h.settings.Get(c.Request.Context())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	data, err := h.publicPosts.Sitemap(c.Request.Context(), h.taxonomy)
	if err != nil {
		service.HandleError(c, err)
		return
	}

	origin := resolveSiteOrigin(c.Request, settings.General.SiteUrl)
	urls := []sitemapURL{
		{Loc: resolveAbsoluteURL(origin, "/")},
		{Loc: resolveAbsoluteURL(origin, "/archive")},
		{Loc: resolveAbsoluteURL(origin, "/categories")},
		{Loc: resolveAbsoluteURL(origin, "/tags")},
		{Loc: resolveAbsoluteURL(origin, "/series")},
	}
	for _, p := range data.Posts {
		urls = append(urls, sitemapURL{
			Loc:     resolveAbsoluteURL(origin, "/posts/"+url.PathEscape(p.Slug)),
			LastMod: p.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}
	for _, pg := range data.Pages {
		urls = append(urls, sitemapURL{
			Loc:     resolveAbsoluteURL(origin, "/"+strings.TrimLeft(pg.Slug, "/")),
			LastMod: pg.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}
	for _, s := range data.Series {
		urls = append(urls, sitemapURL{Loc: resolveAbsoluteURL(origin, "/series/"+url.PathEscape(s))})
	}
	for _, cat := range data.Categories {
		urls = append(urls, sitemapURL{Loc: resolveAbsoluteURL(origin, "/categories?category="+url.QueryEscape(cat))})
	}
	for _, tag := range data.Tags {
		urls = append(urls, sitemapURL{Loc: resolveAbsoluteURL(origin, "/tags?tag="+url.QueryEscape(tag))})
	}

	doc := sitemapURLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	}
	raw, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		service.HandleError(c, err)
		return
	}
	out := append([]byte(xml.Header), raw...)
	c.Data(http.StatusOK, "application/xml; charset=utf-8", out)
}

func (h *Handler) serveRobots(c *gin.Context) {
	siteURL := ""
	extra := ""
	if h.store.IsInitialized() {
		if settings, err := h.settings.Get(c.Request.Context()); err == nil {
			siteURL = settings.General.SiteUrl
			extra = strings.TrimSpace(settings.Seo.ExtraRobots)
		}
	}
	origin := resolveSiteOrigin(c.Request, siteURL)
	lines := []string{
		"User-agent: *",
		"Disallow: /admin/",
		"Disallow: /api/",
		"Disallow: /setup",
	}
	if extra != "" {
		lines = append(lines, extra)
	}
	lines = append(lines, "", "Sitemap: "+resolveAbsoluteURL(origin, "/sitemap.xml"))
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(strings.Join(lines, "\n")+"\n"))
}

func resolveSiteOrigin(r *http.Request, configured string) string {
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

func resolveAbsoluteURL(origin, pathAndQuery string) string {
	base, err := url.Parse(origin)
	if err != nil {
		return pathAndQuery
	}
	ref, err := url.Parse(pathAndQuery)
	if err != nil {
		return origin + pathAndQuery
	}
	return base.ResolveReference(ref).String()
}
