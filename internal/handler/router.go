package handler

import (
	"net/http"
	"os"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/core"
	"github.com/cubevlmu/CashewBlog/internal/db"
	adminhandler "github.com/cubevlmu/CashewBlog/internal/handler/admin"
	publichandler "github.com/cubevlmu/CashewBlog/internal/handler/public"
	"github.com/cubevlmu/CashewBlog/internal/middleware"
	"github.com/cubevlmu/CashewBlog/internal/service"
	"github.com/gin-gonic/gin"
)

type AppContainer struct {
	Store     *config.Store
	DB        *db.Manager
	Alerts    *service.SecurityAlertRecorder
	Analytics *service.AnalyticsService
	Handler   http.Handler
}

func BuildRouter(opts config.RuntimeOptions) (*AppContainer, error) {
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	store, err := config.NewStore(opts)
	if err != nil {
		return nil, err
	}

	dbm := db.NewManager(store)
	if store.IsInitialized() {
		if err := dbm.InitFromConfig(); err != nil {
			return nil, err
		}
	}

	cache := service.NewPublicCache()
	storage := service.NewMediaStorage(store)
	turnstile := service.NewTurnstileVerifier()
	throttle := service.NewLoginThrottle()
	alerts := service.NewSecurityAlertRecorder(dbm)

	authSvc := service.NewAuthService(store, dbm, turnstile)
	settingsSvc := service.NewSettingsService(dbm, cache)
	taxonomySvc := service.NewTaxonomyService(dbm, cache)
	postSvc := service.NewPostService(dbm, taxonomySvc, cache)
	publicPostSvc := service.NewPublicPostService(dbm, settingsSvc)
	pageSvc := service.NewCustomPageService(dbm, cache)
	mediaSvc := service.NewMediaService(dbm, storage)
	searchSvc := service.NewSearchService(dbm)
	analyticsSvc := service.NewAnalyticsService(dbm, store, settingsSvc)
	sysSvc := service.NewSystemInfoService(opts, store, dbm, storage)
	exportSvc := service.NewExportService(dbm)
	setupSvc := service.NewSetupService(store, dbm, turnstile, cache)

	gin.DebugPrintRouteFunc = func(httpMethod, absolutePath, handlerName string, nuHandlers int) {
		core.LogDebug("route %-6s %-32s (%d handlers)", httpMethod, absolutePath, nuHandlers)
	}

	r := gin.New()
	r.Use(core.GinRecovery())
	if gin.Mode() != gin.TestMode {
		r.Use(core.GinLogger())
	}
	if len(opts.TrustedProxies) > 0 {
		_ = r.SetTrustedProxies(opts.TrustedProxies)
	} else {
		_ = r.SetTrustedProxies(nil)
	}
	middleware.SetTrustedProxies(opts.TrustedProxies)

	apiLimit := opts.ApiPermitsPerMin
	if apiLimit > 0 {
		apiLimiter := middleware.NewRateLimiter(apiLimit, time.Minute)
		r.Use(func(c *gin.Context) {
			p := c.Request.URL.Path
			if p == "/api" || (len(p) > 4 && p[:5] == "/api/") {
				apiLimiter.Middleware()(c)
				return
			}
			c.Next()
		})
	}

	pub := publichandler.NewHandler(opts, store, dbm, settingsSvc, taxonomySvc, publicPostSvc, pageSvc, searchSvc, analyticsSvc, storage)
	pub.Register(r)

	adm := adminhandler.NewHandler(opts, store, setupSvc, authSvc, throttle, alerts, postSvc, taxonomySvc, pageSvc, mediaSvc, settingsSvc, analyticsSvc, sysSvc, exportSvc)
	adm.Register(r)

	spa := NewSPAHandler(opts.WebDistDir, store, settingsSvc, publicPostSvc, pageSvc)
	r.NoRoute(spa.HandleNoRoute)

	// Pre-routing middleware pipeline mirrors ASP.NET Core ordering:
	// Security (scanner probes + base headers) -> SetupGate -> AdminEntrance -> Gin router.
	var h http.Handler = r
	h = middleware.AdminEntranceMiddleware(store, alerts)(h)
	h = middleware.SetupGateMiddleware(store)(h)
	h = middleware.SecurityMiddleware(alerts)(h)

	return &AppContainer{
		Store:     store,
		DB:        dbm,
		Alerts:    alerts,
		Analytics: analyticsSvc,
		Handler:   h,
	}, nil
}
