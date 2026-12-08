package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/middleware"
	"github.com/cubevlmu/CashewBlog/internal/model"
	"github.com/cubevlmu/CashewBlog/internal/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	store     *config.Store
	setup     *service.SetupService
	auth      *service.AuthService
	throttle  *service.LoginThrottle
	alerts    *service.SecurityAlertRecorder
	posts     *service.PostService
	taxonomy  *service.TaxonomyService
	pages     *service.CustomPageService
	media     *service.MediaService
	settings  *service.SettingsService
	analytics *service.AnalyticsService
	sys       *service.SystemInfoService
	export    *service.ExportService
	loginRL   *middleware.FixedWindowRateLimiter
}

func NewHandler(
	opts config.RuntimeOptions,
	store *config.Store,
	setup *service.SetupService,
	auth *service.AuthService,
	throttle *service.LoginThrottle,
	alerts *service.SecurityAlertRecorder,
	posts *service.PostService,
	taxonomy *service.TaxonomyService,
	pages *service.CustomPageService,
	media *service.MediaService,
	settings *service.SettingsService,
	analytics *service.AnalyticsService,
	sys *service.SystemInfoService,
	export *service.ExportService,
) *Handler {
	loginLimit := opts.LoginPermitsPerMin
	if loginLimit <= 0 {
		loginLimit = 10
	}
	return &Handler{
		store:     store,
		setup:     setup,
		auth:      auth,
		throttle:  throttle,
		alerts:    alerts,
		posts:     posts,
		taxonomy:  taxonomy,
		pages:     pages,
		media:     media,
		settings:  settings,
		analytics: analytics,
		sys:       sys,
		export:    export,
		loginRL:   middleware.NewRateLimiter(loginLimit, time.Minute),
	}
}

func (h *Handler) Register(r *gin.Engine) {
	setupGroup := r.Group("/api/setup")
	{
		setupGroup.GET("/status", h.setupStatus)
		setupGroup.POST("/database/test", h.setupDatabaseTest)
		setupGroup.POST("/initialize", h.setupInitialize)
	}

	adminGroup := r.Group("/api/admin")
	adminGroup.Use(middleware.CsrfMiddleware())
	{
		adminGroup.GET("/csrf", h.csrf)
		adminGroup.GET("/session", h.session)
		adminGroup.GET("/login/options", h.loginOptions)
		adminGroup.POST("/login", h.loginRL.Middleware(), h.login)
		adminGroup.POST("/logout", h.logout)

		secured := adminGroup.Group("")
		secured.Use(middleware.RequireAdminAuth(h.store))
		{
			secured.POST("/password", h.changePassword)
			secured.GET("/security", h.getSecurity)
			secured.PUT("/security", h.updateSecurity)

			secured.GET("/posts", h.listPosts)
			secured.GET("/posts/:id", h.getPost)
			secured.POST("/posts", h.createPost)
			secured.PUT("/posts/:id", h.updatePost)
			secured.POST("/posts/:id/publish", h.publishPost)
			secured.POST("/posts/:id/private", h.privatePost)
			secured.POST("/posts/:id/draft", h.draftPost)
			secured.PATCH("/posts/:id/autosave", h.autosavePost)
			secured.POST("/posts/:id/autosave", h.autosavePost)
			secured.DELETE("/posts/:id", h.softDeletePost)
			secured.POST("/posts/bulk-delete", h.bulkDeletePosts)
			secured.POST("/posts/:id/restore", h.restorePost)
			secured.DELETE("/posts/:id/permanent", h.permanentDeletePost)

			secured.GET("/categories", h.listCategories)
			secured.POST("/categories", h.createCategory)
			secured.PUT("/categories/:id", h.updateCategory)
			secured.DELETE("/categories/:id", h.deleteCategory)

			secured.GET("/tags", h.listTags)
			secured.POST("/tags", h.createTag)
			secured.PUT("/tags/:id", h.updateTag)
			secured.DELETE("/tags/:id", h.deleteTag)

			secured.GET("/series", h.listSeries)
			secured.GET("/series/:id", h.getSeries)
			secured.POST("/series", h.createSeries)
			secured.PUT("/series/:id", h.updateSeries)
			secured.PUT("/series/:id/order", h.reorderSeries)
			secured.DELETE("/series/:id", h.deleteSeries)

			secured.GET("/pages", h.listPages)
			secured.GET("/pages/:id", h.getPage)
			secured.POST("/pages", h.createPage)
			secured.PUT("/pages/:id", h.updatePage)
			secured.DELETE("/pages/:id", h.deletePage)

			secured.GET("/media", h.listMedia)
			secured.GET("/media/:id", h.getMedia)
			secured.POST("/media", h.uploadMedia)
			secured.PATCH("/media/:id", h.updateMedia)
			secured.DELETE("/media/:id", h.deleteMedia)
			secured.GET("/media/:id/references", h.mediaReferences)

			secured.GET("/settings", h.getSettings)
			secured.PUT("/settings", h.updateSettings)
			secured.POST("/settings/reset/:section", h.resetSettings)

			secured.GET("/analytics/overview", h.analyticsOverview)
			secured.GET("/analytics/posts", h.analyticsPosts)

			secured.GET("/system/info", h.systemInfo)
			secured.GET("/system/health", h.systemHealth)

			secured.GET("/export/settings", h.exportSettings)
			secured.GET("/export/posts", h.exportPosts)

			secured.GET("/security-alerts", h.listSecurityAlerts)
			secured.POST("/security-alerts/:id/acknowledge", h.acknowledgeSecurityAlert)
			secured.POST("/security-alerts/acknowledge-all", h.acknowledgeAllSecurityAlerts)
			secured.DELETE("/security-alerts/:id", h.deleteSecurityAlert)
		}
	}
}

// --- Setup ---

func (h *Handler) setupStatus(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, h.setup.GetStatus())
}

func (h *Handler) setupDatabaseTest(c *gin.Context) {
	if h.store.IsInitialized() {
		service.HandleError(c, service.ErrNotFound("Site is already initialized."))
		return
	}
	var req service.DatabaseTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid database configuration payload."))
		return
	}
	c.JSON(http.StatusOK, h.setup.TestDatabase(c.Request.Context(), req))
}

func (h *Handler) setupInitialize(c *gin.Context) {
	if h.store.IsInitialized() {
		service.HandleError(c, service.ErrNotFound("Site is already initialized."))
		return
	}
	var req service.InitializeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid setup payload."))
		return
	}
	res, err := h.setup.Initialize(c.Request.Context(), req, middleware.ClientIP(c.Request))
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// --- Auth ---

func (h *Handler) csrf(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	tok := service.IssueCSRFCookies(c.Writer, c.Request)
	c.JSON(http.StatusOK, gin.H{"token": tok})
}

func (h *Handler) session(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if !h.store.IsInitialized() {
		c.JSON(http.StatusOK, service.SessionDto{Authenticated: false})
		return
	}
	cookie, err := c.Cookie(service.AuthCookieName)
	if err != nil || strings.TrimSpace(cookie) == "" {
		c.JSON(http.StatusOK, service.SessionDto{Authenticated: false})
		return
	}
	exp, ok := service.VerifySessionToken(h.store, cookie, time.Now().UTC())
	if !ok {
		c.JSON(http.StatusOK, service.SessionDto{Authenticated: false})
		return
	}
	c.JSON(http.StatusOK, service.SessionDto{
		Authenticated: true,
		ExpiresAt:     &exp,
	})
}

func (h *Handler) loginOptions(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	ts := h.auth.Turnstile()
	var siteKey *string
	if ts.Enabled() {
		sk := ts.SiteKey
		siteKey = &sk
	}
	c.JSON(http.StatusOK, service.LoginOptionsDto{
		TurnstileSiteKey: siteKey,
	})
}

func (h *Handler) login(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16*1024)
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid login payload."))
		return
	}

	now := time.Now().UTC()
	ip := middleware.ClientIP(c.Request)
	if rem, locked := h.throttle.LockedFor(ip, now); locked {
		secs := int(rem.Seconds())
		if secs < 1 {
			secs = 1
		}
		c.Header("Retry-After", strconv.Itoa(secs))
		service.WriteProblem(c, http.StatusTooManyRequests, "login_locked", "Too many failed login attempts. Try again later.", map[string]any{
			"retryAfterSeconds": secs,
		})
		return
	}

	if !h.auth.VerifyTurnstile(c.Request.Context(), req.TurnstileToken, ip) {
		if h.alerts != nil {
			go h.alerts.Record(context.Background(), "login_turnstile_failed", "Warning", ip, c.Request.URL.Path, "Turnstile verification failed on login attempt")
		}
		service.WriteProblem(c, http.StatusBadRequest, "turnstile_failed", "Human verification failed. Please complete the challenge again.", nil)
		return
	}

	if !h.auth.VerifyPassword(req.Password) {
		lockout := h.throttle.RecordFailure(ip, now)
		if h.alerts != nil {
			sev := "Warning"
			msg := "Failed admin login attempt"
			if lockout != nil {
				sev = "Critical"
				msg = fmt.Sprintf("Failed admin login attempts triggered %s lockout", lockout.String())
			}
			go h.alerts.Record(context.Background(), "login_failed", sev, ip, c.Request.URL.Path, msg)
		}
		service.WriteProblem(c, http.StatusUnauthorized, "invalid_credentials", "Invalid password.", nil)
		return
	}

	h.throttle.Reset(ip)
	tok, exp, err := service.SignSessionToken(h.store, now)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     service.AuthCookieName,
		Value:    tok,
		Path:     "/",
		MaxAge:   int(service.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   service.IsHTTPS(c.Request),
		SameSite: http.SameSiteLaxMode,
	})
	service.IssueCSRFCookies(c.Writer, c.Request)
	c.JSON(http.StatusOK, service.SessionDto{
		Authenticated: true,
		ExpiresAt:     &exp,
	})
}

func (h *Handler) logout(c *gin.Context) {
	secure := service.IsHTTPS(c.Request)
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     service.AuthCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     service.EntranceCookieName,
		Value:    "",
		Path:     "/admin",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	c.Status(http.StatusNoContent)
}

func (h *Handler) changePassword(c *gin.Context) {
	var req service.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid password change payload."))
		return
	}
	if err := h.auth.ChangePassword(req); err != nil {
		service.HandleError(c, err)
		return
	}
	// Refresh the caller's cookie with the new PasswordStamp so this session stays active.
	if tok, _, err := service.SignSessionToken(h.store, time.Now().UTC()); err == nil {
		http.SetCookie(c.Writer, &http.Cookie{
			Name:     service.AuthCookieName,
			Value:    tok,
			Path:     "/",
			MaxAge:   int(service.SessionTTL.Seconds()),
			HttpOnly: true,
			Secure:   service.IsHTTPS(c.Request),
			SameSite: http.SameSiteLaxMode,
		})
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) getSecurity(c *gin.Context) {
	c.JSON(http.StatusOK, h.auth.GetSecuritySettings())
}

func (h *Handler) updateSecurity(c *gin.Context) {
	var req service.UpdateSecuritySettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid security settings payload."))
		return
	}
	res, err := h.auth.UpdateSecuritySettings(c.Request.Context(), req, middleware.ClientIP(c.Request))
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// --- Posts ---

func (h *Handler) listPosts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	var statusPtr *model.PostStatus
	if rawStatus := strings.TrimSpace(c.Query("status")); rawStatus != "" {
		if st, ok := model.ParsePostStatus(rawStatus); ok {
			statusPtr = &st
		}
	}
	res, err := h.posts.List(c.Request.Context(), service.AdminPostQuery{
		Status:     statusPtr,
		CategoryID: c.Query("categoryId"),
		TagID:      c.Query("tagId"),
		SeriesID:   c.Query("seriesId"),
		Q:          c.Query("q"),
		Trash:      strings.EqualFold(c.Query("trash"), "true"),
		Sort:       c.DefaultQuery("sort", "updated_desc"),
		Order:      c.Query("order"),
		Page:       page,
		PageSize:   pageSize,
	})
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) getPost(c *gin.Context) {
	dto, err := h.posts.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) createPost(c *gin.Context) {
	var req service.UpsertPostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid post payload."))
		return
	}
	dto, err := h.posts.Create(c.Request.Context(), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.Header("Location", "/api/admin/posts/"+dto.ID)
	c.JSON(http.StatusCreated, dto)
}

func (h *Handler) updatePost(c *gin.Context) {
	var req service.UpsertPostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid post payload."))
		return
	}
	dto, err := h.posts.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) publishPost(c *gin.Context) {
	req, err := bindOptionalUpsertPost(c)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	dto, err := h.posts.Publish(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) privatePost(c *gin.Context) {
	req, err := bindOptionalUpsertPost(c)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	dto, err := h.posts.MakePrivate(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) draftPost(c *gin.Context) {
	req, err := bindOptionalUpsertPost(c)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	dto, err := h.posts.MakeDraft(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) autosavePost(c *gin.Context) {
	var req service.AutosavePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid autosave payload."))
		return
	}
	res, err := h.posts.Autosave(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) softDeletePost(c *gin.Context) {
	if err := h.posts.SoftDelete(c.Request.Context(), c.Param("id")); err != nil {
		service.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) bulkDeletePosts(c *gin.Context) {
	var req service.BulkDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid bulk delete payload."))
		return
	}
	res, err := h.posts.BulkSoftDelete(c.Request.Context(), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) restorePost(c *gin.Context) {
	dto, err := h.posts.Restore(c.Request.Context(), c.Param("id"))
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) permanentDeletePost(c *gin.Context) {
	if err := h.posts.PermanentDelete(c.Request.Context(), c.Param("id")); err != nil {
		service.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func bindOptionalUpsertPost(c *gin.Context) (*service.UpsertPostRequest, error) {
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 4*1024*1024))
	if err != nil {
		return nil, service.ErrBadRequest("Failed to read request body.")
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var req service.UpsertPostRequest
	if err := json.Unmarshal(trimmed, &req); err != nil {
		return nil, service.ErrBadRequest("Invalid post payload.")
	}
	return &req, nil
}

// --- Taxonomy & Pages ---

func (h *Handler) listCategories(c *gin.Context) {
	items, err := h.taxonomy.ListCategories(c.Request.Context())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) createCategory(c *gin.Context) {
	var req service.UpsertCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid category payload."))
		return
	}
	dto, err := h.taxonomy.CreateCategory(c.Request.Context(), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.Header("Location", "/api/admin/categories/"+dto.ID)
	c.JSON(http.StatusCreated, dto)
}

func (h *Handler) updateCategory(c *gin.Context) {
	var req service.UpsertCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid category payload."))
		return
	}
	dto, err := h.taxonomy.UpdateCategory(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) deleteCategory(c *gin.Context) {
	if err := h.taxonomy.DeleteCategory(c.Request.Context(), c.Param("id")); err != nil {
		service.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) listTags(c *gin.Context) {
	items, err := h.taxonomy.ListTags(c.Request.Context())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) createTag(c *gin.Context) {
	var req service.UpsertTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid tag payload."))
		return
	}
	dto, err := h.taxonomy.CreateTag(c.Request.Context(), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.Header("Location", "/api/admin/tags/"+dto.ID)
	c.JSON(http.StatusCreated, dto)
}

func (h *Handler) updateTag(c *gin.Context) {
	var req service.UpsertTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid tag payload."))
		return
	}
	dto, err := h.taxonomy.UpdateTag(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) deleteTag(c *gin.Context) {
	if err := h.taxonomy.DeleteTag(c.Request.Context(), c.Param("id")); err != nil {
		service.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) listSeries(c *gin.Context) {
	items, err := h.taxonomy.ListSeries(c.Request.Context())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) getSeries(c *gin.Context) {
	dto, err := h.taxonomy.GetSeries(c.Request.Context(), c.Param("id"))
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) createSeries(c *gin.Context) {
	var req service.UpsertSeriesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid series payload."))
		return
	}
	dto, err := h.taxonomy.CreateSeries(c.Request.Context(), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.Header("Location", "/api/admin/series/"+dto.Series.ID)
	c.JSON(http.StatusCreated, dto)
}

func (h *Handler) updateSeries(c *gin.Context) {
	var req service.UpsertSeriesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid series payload."))
		return
	}
	dto, err := h.taxonomy.UpdateSeries(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) reorderSeries(c *gin.Context) {
	var req service.ReorderSeriesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid reorder payload."))
		return
	}
	dto, err := h.taxonomy.ReorderSeries(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) deleteSeries(c *gin.Context) {
	if err := h.taxonomy.DeleteSeries(c.Request.Context(), c.Param("id")); err != nil {
		service.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) listPages(c *gin.Context) {
	items, err := h.pages.List(c.Request.Context())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) getPage(c *gin.Context) {
	dto, err := h.pages.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) createPage(c *gin.Context) {
	var req service.UpsertCustomPageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid page payload."))
		return
	}
	dto, err := h.pages.Create(c.Request.Context(), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.Header("Location", "/api/admin/pages/"+dto.ID)
	c.JSON(http.StatusCreated, dto)
}

func (h *Handler) updatePage(c *gin.Context) {
	var req service.UpsertCustomPageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid page payload."))
		return
	}
	dto, err := h.pages.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) deletePage(c *gin.Context) {
	if err := h.pages.Delete(c.Request.Context(), c.Param("id")); err != nil {
		service.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// --- Media ---

func (h *Handler) listMedia(c *gin.Context) {
	var kindPtr *model.MediaKind
	if rawKind := strings.TrimSpace(c.Query("kind")); rawKind != "" {
		if k, ok := model.ParseMediaKind(rawKind); ok {
			kindPtr = &k
		} else {
			service.HandleError(c, service.ErrSingleValidation("kind", "Invalid media kind."))
			return
		}
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "24"))
	res, err := h.media.List(c.Request.Context(), kindPtr, c.Query("q"), c.DefaultQuery("sort", "newest"), page, pageSize)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) getMedia(c *gin.Context) {
	dto, err := h.media.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) uploadMedia(c *gin.Context) {
	maxBytes := h.store.MaxUploadBytes()
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+1024*1024)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			service.WriteProblem(c, http.StatusRequestEntityTooLarge, "payload_too_large", "Uploaded file exceeds maximum upload limit.", map[string]any{
				"maxUploadBytes": maxBytes,
			})
			return
		}
		service.HandleError(c, service.ErrBadRequest("Multipart form with a 'file' field is required."))
		return
	}

	if fileHeader.Size > maxBytes {
		service.WriteProblem(c, http.StatusRequestEntityTooLarge, "payload_too_large", "Uploaded file exceeds maximum upload limit.", map[string]any{
			"maxUploadBytes": maxBytes,
		})
		return
	}

	f, err := fileHeader.Open()
	if err != nil {
		service.HandleError(c, service.ErrBadRequest("Failed to open uploaded file."))
		return
	}
	defer f.Close()

	content, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		service.HandleError(c, service.ErrBadRequest("Failed to read uploaded file."))
		return
	}
	if int64(len(content)) > maxBytes {
		service.WriteProblem(c, http.StatusRequestEntityTooLarge, "payload_too_large", "Uploaded file exceeds maximum upload limit.", map[string]any{
			"maxUploadBytes": maxBytes,
		})
		return
	}

	altText := c.PostForm("altText")
	contentType := fileHeader.Header.Get("Content-Type")
	if contentType == "" {
		contentType = http.DetectContentType(content)
	}

	dto, err := h.media.Upload(c.Request.Context(), fileHeader.Filename, contentType, altText, content)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.Header("Location", "/api/admin/media/"+dto.ID)
	c.JSON(http.StatusCreated, dto)
}

type updateMediaRequest struct {
	AltText *string `json:"altText"`
}

func (h *Handler) updateMedia(c *gin.Context) {
	var req updateMediaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		service.HandleError(c, service.ErrBadRequest("Invalid media payload."))
		return
	}
	dto, err := h.media.Update(c.Request.Context(), c.Param("id"), req.AltText)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) deleteMedia(c *gin.Context) {
	if err := h.media.Delete(c.Request.Context(), c.Param("id")); err != nil {
		service.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) mediaReferences(c *gin.Context) {
	refs, err := h.media.GetReferences(c.Request.Context(), c.Param("id"))
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, refs)
}

// --- Settings, Analytics, System, Export, Alerts ---

func (h *Handler) getSettings(c *gin.Context) {
	res, err := h.settings.Get(c.Request.Context())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) updateSettings(c *gin.Context) {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 2*1024*1024))
	if err != nil {
		service.HandleError(c, service.ErrBadRequest("Failed to read settings payload."))
		return
	}
	res, err := h.settings.Update(c.Request.Context(), raw)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) resetSettings(c *gin.Context) {
	res, err := h.settings.ResetSection(c.Request.Context(), c.Param("section"))
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) analyticsOverview(c *gin.Context) {
	res, err := h.analytics.Overview(c.Request.Context(), c.DefaultQuery("range", "30d"))
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) analyticsPosts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	res, err := h.analytics.Posts(c.Request.Context(), c.DefaultQuery("sort", "views_desc"), page, pageSize)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) systemInfo(c *gin.Context) {
	c.JSON(http.StatusOK, h.sys.GetInfo(c.Request.Context()))
}

func (h *Handler) systemHealth(c *gin.Context) {
	c.JSON(http.StatusOK, h.sys.GetHealth(c.Request.Context()))
}

func (h *Handler) exportSettings(c *gin.Context) {
	s, err := h.settings.Get(c.Request.Context())
	if err != nil {
		service.HandleError(c, err)
		return
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(s); err != nil {
		service.HandleError(c, err)
		return
	}
	name := fmt.Sprintf("cashewblog-settings-%s.json", time.Now().UTC().Format("20060102"))
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.Data(http.StatusOK, "application/json; charset=utf-8", buf.Bytes())
}

func (h *Handler) exportPosts(c *gin.Context) {
	var buf bytes.Buffer
	if err := h.export.WritePostsZip(c.Request.Context(), &buf); err != nil {
		service.HandleError(c, err)
		return
	}
	name := fmt.Sprintf("cashewblog-posts-%s.zip", time.Now().UTC().Format("20060102"))
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.Data(http.StatusOK, "application/zip", buf.Bytes())
}

func (h *Handler) listSecurityAlerts(c *gin.Context) {
	includeAck := strings.EqualFold(c.Query("includeAcknowledged"), "true")
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	res, err := h.alerts.List(c.Request.Context(), includeAck, c.Query("severity"), c.Query("category"), offset, limit)
	if err != nil {
		service.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) acknowledgeSecurityAlert(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		service.HandleError(c, service.ErrNotFound("Security alert not found."))
		return
	}
	if err := h.alerts.Acknowledge(c.Request.Context(), id); err != nil {
		service.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) acknowledgeAllSecurityAlerts(c *gin.Context) {
	if err := h.alerts.AcknowledgeAll(c.Request.Context()); err != nil {
		service.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) deleteSecurityAlert(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		service.HandleError(c, service.ErrNotFound("Security alert not found."))
		return
	}
	if err := h.alerts.Delete(c.Request.Context(), id); err != nil {
		service.HandleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
