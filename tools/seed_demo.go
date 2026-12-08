//go:build ignore

// seed_demo populates the configured SQLite database and uploads directory with
// a complete showcase dataset covering all CashewBlog features for manual QA.
//
// Usage:
//   go run tools/seed_demo.go
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/config"
	"github.com/cubevlmu/CashewBlog/internal/db"
	"github.com/cubevlmu/CashewBlog/internal/model"
	"github.com/cubevlmu/CashewBlog/internal/service"
	"gorm.io/gorm"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }
func boolPtr(b bool) *bool    { return &b }

func main() {
	ctx := context.Background()
	opts := config.ResolveRuntimeOptions("0.2.0-seed")
	store, err := config.NewStore(opts)
	if err != nil {
		log.Fatalf("load config store: %v", err)
	}
	if !store.IsInitialized() {
		log.Fatalf("site is not initialized yet; run setup first or create data/config.json")
	}

	dbm := db.NewManager(store)
	if err := dbm.InitFromConfig(); err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer dbm.Close()

	gdb := dbm.Get()
	storage := service.NewMediaStorage(store)
	cache := service.NewPublicCache()
	taxonomySvc := service.NewTaxonomyService(dbm, cache)
	postSvc := service.NewPostService(dbm, taxonomySvc, cache)
	pageSvc := service.NewCustomPageService(dbm, cache)
	mediaSvc := service.NewMediaService(dbm, storage)
	settingsSvc := service.NewSettingsService(dbm, cache)

	fmt.Printf("Seeding SQLite DB (%s) and uploads (%s)...\n", store.Current().Database.Database, storage.RootPath())

	resetWorkspaceData(ctx, gdb, storage.RootPath())
	assets := seedMediaAssets(ctx, mediaSvc)
	seedSiteSettings(ctx, settingsSvc, assets)
	cats, tags, seriesMap := seedTaxonomy(ctx, taxonomySvc)
	pages := seedCustomPages(ctx, pageSvc, assets)
	posts := seedPosts(ctx, gdb, postSvc, cats, seriesMap, assets)
	seedDailyStats(ctx, gdb, posts)
	seedSecurityAlerts(ctx, gdb)

	fmt.Printf("Seed complete:\n")
	fmt.Printf("  Media assets:    %d (images + attachments)\n", len(assets))
	fmt.Printf("  Categories:      %d\n", len(cats))
	fmt.Printf("  Tags:            %d\n", len(tags))
	fmt.Printf("  Series:          %d\n", len(seriesMap))
	fmt.Printf("  Custom pages:    %d\n", len(pages))
	fmt.Printf("  Posts:           %d (pinned, published, working-copy, draft, private, trash)\n", len(posts))
}

func resetWorkspaceData(ctx context.Context, gdb *gorm.DB, uploadsRoot string) {
	tables := []string{
		"PostTags",
		"PostDailyStats",
		"PostViewDedupe",
		"MediaReferences",
		"Posts",
		"Series",
		"Categories",
		"Tags",
		"CustomPages",
		"MediaAssets",
		"SecurityAlerts",
	}
	for _, tbl := range tables {
		if err := gdb.WithContext(ctx).Exec(fmt.Sprintf(`DELETE FROM "%s"`, tbl)).Error; err != nil {
			log.Fatalf("clear table %s: %v", tbl, err)
		}
	}
	_ = gdb.WithContext(ctx).Exec(`DELETE FROM "sqlite_sequence" WHERE name = 'SecurityAlerts'`).Error

	if uploadsRoot != "" && filepath.Clean(uploadsRoot) != "/" {
		if err := os.RemoveAll(uploadsRoot); err != nil {
			log.Fatalf("clear uploads dir: %v", err)
		}
		if err := os.MkdirAll(uploadsRoot, 0o755); err != nil {
			log.Fatalf("recreate uploads dir: %v", err)
		}
	}
}

func seedMediaAssets(ctx context.Context, mediaSvc *service.MediaService) map[string]service.MediaAssetDto {
	out := make(map[string]service.MediaAssetDto)
	upload := func(key, fileName, contentType, alt string, data []byte) {
		dto, err := mediaSvc.Upload(ctx, fileName, contentType, alt, data)
		if err != nil {
			log.Fatalf("upload %s (%s): %v", key, fileName, err)
		}
		out[key] = dto
	}

	// 1. Existing logo PNG -> Favicon & Profile Avatar
	logoBytes, err := os.ReadFile("cashew_logo.png")
	if err == nil && len(logoBytes) > 0 {
		upload("logo", "cashew-logo.png", "image/png", "CashewBlog 站点徽标与博主头像", logoBytes)
	} else {
		upload("logo", "cashew-logo.png", "image/png", "CashewBlog 站点徽标", renderGradientPNG(512, 512, [3]uint8{234, 88, 12}, [3]uint8{251, 146, 60}, "grid"))
	}

	// 2. Banners (PNG & JPEG)
	upload("banner1", "banner-aurora.png", "image/png", "极光青蓝渐变横幅壁纸",
		renderGradientPNG(1600, 900, [3]uint8{15, 23, 42}, [3]uint8{14, 165, 233}, "rings"))
	upload("banner2", "banner-sunset.jpg", "image/jpeg", "暖橙暮色渐变横幅壁纸",
		renderGradientJPEG(1600, 900, [3]uint8{124, 45, 18}, [3]uint8{249, 115, 22}, "grid"))
	upload("banner3", "banner-midnight.png", "image/png", "深靛紫微光网格横幅",
		renderGradientPNG(1600, 900, [3]uint8{30, 27, 75}, [3]uint8{99, 102, 241}, "rings"))

	// 3. Post Covers & Article Inline Images
	upload("coverArch", "cover-architecture.png", "image/png", "CashewBlog 单体静态架构封面图",
		renderGradientPNG(1200, 675, [3]uint8{17, 24, 39}, [3]uint8{56, 189, 248}, "grid"))
	upload("coverUI", "cover-vuetify-ui.png", "image/png", "Vue 3 与 Vuetify 3 设计体系封面",
		renderGradientPNG(1200, 675, [3]uint8{20, 83, 45}, [3]uint8{52, 211, 153}, "rings"))
	upload("coverSQLite", "cover-sqlite-perf.jpg", "image/jpeg", "SQLite WAL 模式性能剖析封面",
		renderGradientJPEG(1200, 675, [3]uint8{88, 28, 135}, [3]uint8{236, 72, 153}, "grid"))
	upload("coverGo", "cover-go-concurrency.png", "image/png", "Go 并发与优雅退出实战封面",
		renderGradientPNG(1200, 675, [3]uint8{15, 118, 110}, [3]uint8{45, 212, 191}, "rings"))
	upload("diagram", "diagram-request-flow.png", "image/png", "HTTP 请求中间件与缓存链路示意图",
		renderGradientPNG(1000, 560, [3]uint8{30, 41, 59}, [3]uint8{245, 158, 11}, "grid"))
	upload("orphanImg", "orphan-sketch.png", "image/png", "未引用草图样例（可用于测试媒体清理）",
		renderGradientPNG(800, 600, [3]uint8{71, 85, 105}, [3]uint8{148, 163, 184}, "rings"))

	// 4. Non-image Attachments across diverse MIME types
	upload("pdfSpec", "cashewblog-architecture.pdf", "application/pdf", "CashewBlog 架构白皮书 PDF",
		buildSimplePDF("CashewBlog Architecture Overview", "Single binary Go + Gin + GORM + Vue 3 + Vuetify 3 CMS."))
	upload("zipBundle", "deploy-configs.zip", "application/zip", "生产环境 Compose 与 Nginx 示例包",
		buildSampleZip())
	upload("csvBench", "benchmark-results.csv", "text/csv", "SQLite WAL 与索引压测基准数据",
		[]byte("scenario,qps,p50_ms,p99_ms,memory_mb\nhome_bootstrap,4820,1.2,3.4,28\npost_detail,3190,1.8,5.1,30\nfull_text_search,1840,3.1,8.7,34\n"))
	upload("jsonPreset", "theme-preset.json", "application/json", "暖橙色调主题配置模板",
		[]byte("{\n  \"themeHue\": 24,\n  \"themeStyle\": \"tonalSpot\",\n  \"defaultMode\": \"system\",\n  \"postList\": { \"layout\": \"list\", \"cover\": \"right\" }\n}\n"))
	upload("svgDiagram", "architecture-diagram.svg", "image/svg+xml", "矢量系统分层拓扑图",
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 240"><rect width="640" height="240" rx="12" fill="#0f172a"/><rect x="40" y="70" width="160" height="100" rx="8" fill="#ea580c"/><text x="120" y="125" fill="#fff" font-size="16" text-anchor="middle" font-family="sans-serif">Vue 3 + Vuetify</text><rect x="240" y="70" width="160" height="100" rx="8" fill="#0284c7"/><text x="320" y="125" fill="#fff" font-size="16" text-anchor="middle" font-family="sans-serif">Go + Gin API</text><rect x="440" y="70" width="160" height="100" rx="8" fill="#059669"/><text x="520" y="125" fill="#fff" font-size="16" text-anchor="middle" font-family="sans-serif">SQLite / PG</text></svg>`))
	upload("mdNotes", "changelog-notes.md", "text/markdown", "CashewBlog 测试数据集发布说明",
		[]byte("# Release Notes\n\n- Go 1.24 + Gin + GORM\n- Vue 3 + Vuetify 3\n- Unified 8px corner radius & responsive admin tables\n"))
	upload("wavAudio", "sample-podcast-intro.wav", "audio/wav", "播客开场音频示例（440Hz）",
		buildSampleWav())
	upload("txtReadme", "hello-cashew.txt", "text/plain", "资源目录说明文本",
		[]byte("CashewBlog 测试资源包：包含图片、PDF、ZIP、CSV、JSON、SVG、Markdown 与 WAV 音频。\n"))

	return out
}

func seedSiteSettings(ctx context.Context, svc *service.SettingsService, assets map[string]service.MediaAssetDto) {
	payload := map[string]any{
		"general": map[string]any{
			"siteName":      "腰果工坊 · CashewBlog",
			"siteUrl":       "http://localhost:8080/",
			"subtitle":      "工程手记、设计系统与单机部署实践",
			"description":   "基于 Go + Gin + GORM 与 Vue 3 + Vuetify 3 构建的单人博客测试站点。",
			"keywords":      []string{"CashewBlog", "Go", "SQLite", "Vue 3", "Vuetify", "工程博客"},
			"timezone":      "Asia/Shanghai",
			"language":      "zh-CN",
			"favicon":       assets["logo"].OriginalUrl,
			"siteStartDate": "2024-06-01",
		},
		"profile": map[string]any{
			"avatar": assets["logo"].Url,
			"name":   "Cashew 工程师",
			"bio":    "折腾 Go 后端、SQLite 性能调优与简洁克制的前端交互设计。",
			"email":  "hello@cashewblog.example",
			"links": []map[string]any{
				{"name": "GitHub", "icon": "mdi:github", "url": "https://github.com/cubevlmu/CashewBlog"},
				{"name": "RSS 订阅", "icon": "mdi:rss", "url": "/rss.xml"},
				{"name": "关于本站", "icon": "mdi:account-circle-outline", "url": "/about"},
			},
		},
		"appearance": map[string]any{
			"themeHue":               24,
			"themeStyle":             "tonalSpot",
			"themeSpec":              "2021",
			"defaultMode":            "system",
			"allowModeSwitch":        true,
			"backgroundMode":         "banner",
			"topAppBarAlign":         "center",
			"progressIndicatorStyle": "dual",
			"texture": map[string]any{
				"preset":      "dots",
				"opacity":     0.08,
				"allowMotion": true,
			},
			"postList": map[string]any{
				"layout":    "list",
				"cover":     "right",
				"cardWidth": "regular",
			},
		},
		"banner": map[string]any{
			"desktop":  []string{assets["banner1"].Url, assets["banner2"].Url, assets["banner3"].Url},
			"mobile":   []string{assets["banner1"].Url, assets["banner2"].Url},
			"position": "center",
			"height":   "default",
			"dim": map[string]any{
				"enable":  true,
				"opacity": 0.32,
			},
			"homeText": map[string]any{
				"enable": true,
				"title":  "腰果工坊 · CashewBlog",
				"subtitles": []string{
					"单一二进制、零外部依赖的个人博客系统",
					"写给自己的工程笔记、架构拆解与日常随笔",
					"Go + SQLite WAL + Vue 3 + Vuetify 3",
				},
				"typewriter": map[string]any{
					"enable":      true,
					"speed":       90,
					"deleteSpeed": 45,
					"pauseTime":   2200,
					"loop":        true,
				},
			},
			"carousel": map[string]any{
				"enable":       true,
				"interval":     6500,
				"fadeDuration": 1200,
				"animation":    "kenBurns",
			},
			"waves": true,
		},
		"navigation": []map[string]any{
			{"id": "home", "label": "首页", "icon": "material-symbols:home-rounded", "type": "home", "target": "", "openInNewTab": false, "children": []any{}},
			{"id": "archive", "label": "归档", "icon": "material-symbols:archive-rounded", "type": "archive", "target": "", "openInNewTab": false, "children": []any{}},
			{"id": "series", "label": "专栏", "icon": "material-symbols:library-books-rounded", "type": "series", "target": "", "openInNewTab": false, "children": []any{}},
			{
				"id": "discover", "label": "索引", "icon": "material-symbols:apps-rounded", "type": "url", "target": "", "openInNewTab": false,
				"children": []map[string]any{
					{"id": "categories", "label": "全部分类", "icon": "material-symbols:folder-rounded", "type": "categories", "target": "", "openInNewTab": false, "children": []any{}},
					{"id": "tags", "label": "标签云", "icon": "material-symbols:sell-rounded", "type": "tags", "target": "", "openInNewTab": false, "children": []any{}},
					{"id": "links", "label": "友情链接", "icon": "material-symbols:link-rounded", "type": "page", "target": "links", "openInNewTab": false, "children": []any{}},
					{"id": "showcase", "label": "功能实验页", "icon": "material-symbols:science-rounded", "type": "page", "target": "showcase", "openInNewTab": false, "children": []any{}},
				},
			},
			{"id": "about", "label": "关于", "icon": "material-symbols:person-rounded", "type": "page", "target": "about", "openInNewTab": false, "children": []any{}},
		},
		"announcement": map[string]any{
			"enable":   true,
			"title":    "测试数据集已就绪",
			"content":  "当前站点已载入全功能 SQLite 测试库与多类型媒体资源，覆盖置顶、专栏、草稿、私密、回收站、自定义页面、统计与安全审计。",
			"closable": true,
			"link": map[string]any{
				"enable":   true,
				"text":     "查看功能实验页",
				"url":      "/showcase",
				"external": false,
			},
		},
		"footer": map[string]any{
			"html": `<a href="/rss.xml" class="cb-link-plain">RSS</a> · <a href="/sitemap.xml" class="cb-link-plain">Sitemap</a> · <a href="/about" class="cb-link-plain">关于</a>`,
		},
		"seo": map[string]any{
			"titleSeparator":     " · ",
			"defaultDescription": "CashewBlog 全功能本地测试站点。",
			"keywords":           []string{"CashewBlog", "Go", "Vue 3", "SQLite"},
			"ogImage":            assets["banner3"].Url,
		},
		"article": map[string]any{
			"pageSize": 8,
			"toc":      map[string]any{"enable": true, "depth": 3},
			"lastUpdated": map[string]any{
				"enable":         true,
				"minimumAgeDays": 30,
			},
			"discovery": map[string]any{
				"enable":       true,
				"relatedCount": 3,
				"randomCount":  2,
			},
			"share": map[string]any{
				"enable":       true,
				"includeCover": true,
			},
			"seriesCardPosition": "bottom",
		},
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		log.Fatalf("marshal settings: %v", err)
	}
	if _, err := svc.Update(ctx, raw); err != nil {
		log.Fatalf("update settings: %v", err)
	}
}

func seedTaxonomy(ctx context.Context, svc *service.TaxonomyService) (
	map[string]service.AdminCategoryDto,
	map[string]service.AdminTagDto,
	map[string]service.AdminSeriesDto,
) {
	cats := make(map[string]service.AdminCategoryDto)
	for _, spec := range []struct{ key, name, slug, desc string }{
		{"arch", "系统架构", "system-architecture", "单体静态部署、请求管线、缓存一致性与工程设计决策"},
		{"fe", "前端工程", "frontend-craft", "Vue 3、Vuetify 3 组件设计、响应式与状态流实践"},
		{"db", "存储与数据库", "database-storage", "SQLite WAL、PostgreSQL 兼容与全文检索调优"},
		{"ops", "运维与安全", "devops-security", "反向代理、备份导出、登录防护与异常审计"},
		{"essay", "随笔杂谈", "reading-essays", "个人工作流、效率工具与季度技术复盘"},
	} {
		dto, err := svc.CreateCategory(ctx, service.UpsertCategoryRequest{
			Name:        strPtr(spec.name),
			Slug:        strPtr(spec.slug),
			Description: strPtr(spec.desc),
		})
		if err != nil {
			log.Fatalf("create category %s: %v", spec.key, err)
		}
		cats[spec.key] = dto
	}

	tags := make(map[string]service.AdminTagDto)
	for _, spec := range []struct{ key, name, slug string }{
		{"go", "Go", "go"},
		{"sqlite", "SQLite", "sqlite"},
		{"vue3", "Vue 3", "vue3"},
		{"vuetify", "Vuetify", "vuetify"},
		{"markdown", "Markdown", "markdown"},
		{"docker", "Docker", "docker"},
		{"perf", "性能优化", "performance"},
		{"security", "安全加固", "security"},
		{"cms", "CMS", "cms"},
		{"tutorial", "实践指南", "tutorial"},
	} {
		dto, err := svc.CreateTag(ctx, service.UpsertTagRequest{
			Name: strPtr(spec.name),
			Slug: strPtr(spec.slug),
		})
		if err != nil {
			log.Fatalf("create tag %s: %v", spec.key, err)
		}
		tags[spec.key] = dto
	}

	seriesMap := make(map[string]service.AdminSeriesDto)
	for _, spec := range []struct{ key, title, slug, desc, status, catKey string }{
		{
			"internals", "CashewBlog 架构手记", "cashewblog-internals",
			"从静态前端嵌入、后端路由中间件到媒资存储索引的完整拆解。", "completed", "arch",
		},
		{
			"sqlite", "SQLite 生产实战", "sqlite-in-production",
			"单机站点如何优雅发挥 SQLite WAL 并发读写与零维护优势。", "ongoing", "db",
		},
	} {
		catID := cats[spec.catKey].ID
		dto, err := svc.CreateSeries(ctx, service.UpsertSeriesRequest{
			Title:             strPtr(spec.title),
			Slug:              strPtr(spec.slug),
			Description:       strPtr(spec.desc),
			Status:            strPtr(spec.status),
			DefaultCategoryId: &catID,
		})
		if err != nil {
			log.Fatalf("create series %s: %v", spec.key, err)
		}
		seriesMap[spec.key] = dto.Series
	}

	return cats, tags, seriesMap
}

func seedCustomPages(ctx context.Context, svc *service.CustomPageService, assets map[string]service.MediaAssetDto) []service.CustomPageDto {
	specs := []struct {
		title, slug, layout, html, css string
	}{
		{
			title:  "关于本站",
			slug:   "about",
			layout: "default",
			html: fmt.Sprintf(`
<h2>你好，欢迎来到腰果工坊</h2>
<p>这是一个用于验证 <strong>CashewBlog</strong> 全链路功能的本地示例站点，展示自定义页面、媒体资源嵌入、全文检索、专栏编排以及响应式管理台。</p>
<figure style="margin: 1.5rem 0;">
  <img src="%s" alt="系统架构示意" style="width:100%%;border-radius:8px;" />
  <figcaption style="margin-top:0.5rem;opacity:0.75;font-size:0.875rem;">静态内嵌前端 + Go 单一二进制 + SQLite/PostgreSQL 双引擎</figcaption>
</figure>
<h3>音频问候示例</h3>
<p>下面这段音频来自资源目录索引中的 <code>sample-podcast-intro.wav</code>：</p>
<audio controls src="%s" style="width:100%%;margin:0.75rem 0;"></audio>
<h3>常用测试下载</h3>
<ul>
  <li><a href="%s">CashewBlog 架构白皮书 (.pdf)</a></li>
  <li><a href="%s">生产环境配置压缩包 (.zip)</a></li>
</ul>
`, assets["diagram"].Url, assets["wavAudio"].OriginalUrl, assets["pdfSpec"].OriginalUrl, assets["zipBundle"].OriginalUrl),
			css: `.cb-custom-page h2 { margin-top: 0; }`,
		},
		{
			title:  "友情链接",
			slug:   "links",
			layout: "wide",
			html: `
<h2>友好站点与常用文档</h2>
<p>演示 <code>wide</code> 宽幅自定义页面布局与局部作用域 CSS。</p>
<div class="links-grid">
  <a class="link-card" href="https://go.dev" target="_blank" rel="noopener">
    <strong>Go 语言官网</strong>
    <span>简洁高效的并发后端运行时与标准库</span>
  </a>
  <a class="link-card" href="https://vuejs.org" target="_blank" rel="noopener">
    <strong>Vue 3</strong>
    <span>渐进式 JavaScript 框架与组合式 API</span>
  </a>
  <a class="link-card" href="https://vuetifyjs.com" target="_blank" rel="noopener">
    <strong>Vuetify 3</strong>
    <span>基于 Material Design 的 Vue 组件体系</span>
  </a>
  <a class="link-card" href="https://www.sqlite.org" target="_blank" rel="noopener">
    <strong>SQLite</strong>
    <span>全球部署最广泛的嵌入式关系型数据库</span>
  </a>
</div>
`,
			css: `
.links-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 14px; margin-top: 1rem; }
.link-card { display: flex; flex-direction: column; gap: 6px; padding: 16px; border-radius: 8px; border: 1px solid rgba(128,128,128,0.25); text-decoration: none; color: inherit; }
.link-card:hover { border-color: #ea580c; }
.link-card span { font-size: 0.875rem; opacity: 0.78; }
`,
		},
		{
			title:  "功能实验页",
			slug:   "showcase",
			layout: "fullWidth",
			html: fmt.Sprintf(`
<section class="showcase-hero">
  <h1>CashewBlog 全宽展示页面</h1>
  <p>演示 <code>fullWidth</code> 布局、矢量 SVG 资源与基准测试数据附件。</p>
  <img src="%s" alt="矢量架构拓扑图" style="max-width:640px;width:100%%;margin:1.25rem auto;display:block;border-radius:8px;" />
  <div class="showcase-actions">
    <a class="showcase-btn" href="%s">下载压测 CSV</a>
    <a class="showcase-btn" href="%s">下载主题 JSON</a>
  </div>
</section>
`, assets["svgDiagram"].OriginalUrl, assets["csvBench"].OriginalUrl, assets["jsonPreset"].OriginalUrl),
			css: `
.showcase-hero { max-width: 960px; margin: 0 auto; padding: 2.5rem 1.5rem; text-align: center; }
.showcase-actions { display: flex; flex-wrap: wrap; justify-content: center; gap: 12px; margin-top: 1rem; }
.showcase-btn { padding: 8px 16px; border-radius: 8px; border: 1px solid rgba(128,128,128,0.35); text-decoration: none; color: inherit; font-weight: 600; }
`,
		},
	}

	out := make([]service.CustomPageDto, 0, len(specs))
	for _, s := range specs {
		dto, err := svc.Create(ctx, service.UpsertCustomPageRequest{
			Title:       strPtr(s.title),
			Slug:        strPtr(s.slug),
			Layout:      strPtr(s.layout),
			ContentHtml: strPtr(s.html),
			CustomCss:   strPtr(s.css),
		})
		if err != nil {
			log.Fatalf("create custom page %s: %v", s.slug, err)
		}
		out = append(out, dto)
	}
	return out
}

type seededPostMeta struct {
	id        string
	published bool
	daysAgo   int
	views     int64
}

func seedPosts(
	ctx context.Context,
	gdb *gorm.DB,
	svc *service.PostService,
	cats map[string]service.AdminCategoryDto,
	seriesMap map[string]service.AdminSeriesDto,
	assets map[string]service.MediaAssetDto,
) []seededPostMeta {
	now := time.Now().UTC()

	type postSpec struct {
		title, slug, desc, md string
		catKey, seriesKey     string
		seriesOrder           *int
		coverKey              string
		tags                  []string
		pinned                bool
		state                 string // "published", "working_copy", "draft", "private", "trash"
		daysAgo               int
		views                 int64
	}

	specs := []postSpec{
		{
			title:     "CashewBlog 单一二进制架构全景拆解",
			slug:      "cashewblog-architecture-overview",
			desc:      "从 Go embed 内嵌前端资源、Gin 安全中间件链到 SQLite/PostgreSQL 双库支持的设计取舍。",
			catKey:    "arch",
			seriesKey: "internals", seriesOrder: intPtr(1),
			coverKey: "coverArch",
			tags:     []string{"Go", "CMS", "SQLite", "架构"},
			pinned:   true,
			state:    "published",
			daysAgo:  2,
			views:    1420,
			md: fmt.Sprintf(`## 为什么选择单一二进制

很多个人博客为了“现代感”引入了消息队列、Redis、独立对象存储与前端 SSR 服务，结果运维成本远远大于写作本身。CashewBlog 将 **Vue 3 + Vuetify 3** 构建产物通过 Go 的 `+"`//go:embed all:dist`"+` 编译进单个静态二进制文件。

![请求链路示意](%s)

## 分层设计

### 1. 中间件流水线

所有请求按固定顺序经过以下三道防线：

1. **SecurityMiddleware**：拦截高频敏感路径探测并聚合记录到安全警报。
2. **SetupGateMiddleware**：未完成初始化前自动引导进入初始化向导。
3. **AdminEntranceMiddleware**：校验隐藏后台入口路径与管理会话。

### 2. 存储与数据索引

| 组件 | 选型 | 说明 |
| --- | --- | --- |
| Web 框架 | Gin | 高性能路由与中间件组合 |
| ORM | GORM (SQLite / PG) | 统一建模与平滑迁移 |
| 图片处理 | nativewebp | 上传时自动派生显示图与缩略图 |

### 3. 附件资源引用

- [下载架构说明文档 PDF](%s)
- [下载示例配置压缩包 ZIP](%s)

> 单人博客的核心诉求永远是低维护成本与长期可读性。
`, assets["diagram"].Url, assets["pdfSpec"].OriginalUrl, assets["zipBundle"].OriginalUrl),
		},
		{
			title:     "Vuetify 3 与统一圆角规范的后台工作台重构",
			slug:      "vuetify3-admin-workbench-craft",
			desc:      "记录如何在保留开发效率的同时消除卡片多层嵌套、修复响应式表格并统一整站视觉语言。",
			catKey:    "fe",
			seriesKey: "internals", seriesOrder: intPtr(2),
			coverKey: "coverUI",
			tags:     []string{"Vue 3", "Vuetify", "性能优化"},
			pinned:   true,
			state:    "published",
			daysAgo:  4,
			views:    1180,
			md: `## 设计约束与组件收敛

在后台界面中，最容易失控的是“圆角不统一”和“卡片套卡片”。通过在 Vuetify 全局默认配置中收敛 ` + "`VCard`" + `、` + "`VBtn`" + `、` + "`VChip`" + ` 与输入框为统一的 ` + "`8px`" + ` 圆角，界面质感会立刻清晰很多。

## 响应式表格策略

- 桌面端保留完整的表头对齐与操作按钮列
- 移动端切换到紧凑卡片条目，避免横向拖拽滚屏
- 长列表内部采用独立细滚动条样式（` + "`.cb-scrollbar`" + `）

### 代码示例

` + "```ts" + `
export const defaults = {
  VCard: { rounded: "lg" },
  VBtn: { rounded: "lg" },
  VChip: { rounded: "lg" },
};
` + "```" + `
`,
		},
		{
			title:     "媒体资源生命周期：WebP 派生与引用计数保护",
			slug:      "media-lifecycle-webp-and-references",
			desc:      "上传图片自动生成原图、展示图与缩略图三份文件，并通过引用表防止误删文章配图。",
			catKey:    "arch",
			seriesKey: "internals", seriesOrder: intPtr(3),
			coverKey: "coverGo",
			tags:     []string{"Go", "CMS", "性能优化"},
			state:    "published",
			daysAgo:  7,
			views:    890,
			md: fmt.Sprintf(`## 三级图片规格

每上传一张位图，服务端会在年月目录中生成：

- `+"`*-original.*`"+`：保留原始像素，供归档或高清下载
- `+"`*-display.webp`"+`：最长边限制 2560px，兼顾画质与体积
- `+"`*-thumb.webp`"+`：最长边限制 384px，专供列表封面与媒体网格

## 非图片附件与拓扑图

系统同样支持直接管理文档与数据集，例如：[查看更新日志 Markdown](%s) 或 [导出主题配置 JSON](%s)。

## 引用追踪闭环

无论是文章封面、正文 Markdown 图片链接、自定义页面 HTML，还是站点设置的 Favicon / Banner，都会写入 `+"`MediaReferences`"+` 表。
`, assets["mdNotes"].OriginalUrl, assets["jsonPreset"].OriginalUrl),
		},
		{
			title:     "SQLite WAL 模式下的并发读写调优笔记",
			slug:      "sqlite-wal-concurrency-tuning",
			desc:      "开启 WAL、合理设置 busy_timeout 与 synchronous=NORMAL 后，单机 SQLite 完全胜任高并发博客阅读。",
			catKey:    "db",
			seriesKey: "sqlite", seriesOrder: intPtr(1),
			coverKey: "coverSQLite",
			tags:     []string{"SQLite", "性能优化", "实践指南"},
			state:    "published",
			daysAgo:  10,
			views:    960,
			md: fmt.Sprintf(`## 核心 Pragma 参数清单

在并发读取同时伴随统计写入的场景下，合理的连接池与 Pragma 配置能彻底消除 `+"`SQLITE_BUSY`"+` 错误。

- `+"`PRAGMA journal_mode=WAL;`"+`
- `+"`PRAGMA synchronous=NORMAL;`"+`
- `+"`PRAGMA busy_timeout=5000;`"+`

## 基准压测结果附件

完整基准数据已导出为 CSV：[点击下载 benchmark-results.csv](%s)。
`, assets["csvBench"].OriginalUrl),
		},
		{
			title:     "无 CGO 纯 Go SQLite 驱动的工程落地实践",
			slug:      "pure-go-sqlite-without-cgo",
			desc:      "对比 glebarez/sqlite 与 cgo sqlite3 在交叉编译、Alpine 静态容器镜像构建中的差异。",
			catKey:    "db",
			seriesKey: "sqlite", seriesOrder: intPtr(2),
			coverKey: "coverGo",
			tags:     []string{"Go", "SQLite", "Docker"},
			state:    "published",
			daysAgo:  14,
			views:    740,
			md: `## 告别交叉编译工具链

使用纯 Go 翻译的 SQLite 驱动之后，` + "`CGO_ENABLED=0 go build`" + ` 可以在任意平台一键产出静态二进制文件，无需 gcc，也不受 glibc 版本掣肘。

## 迁移与表结构设计

尽量避免依赖特定方言的高级扩展语法，让同一套 GORM 模型无缝兼容 SQLite 与 PostgreSQL。
`,
		},
		{
			title:     "Argon2id、隐藏后台入口与探测攻击防护",
			slug:      "argon2id-and-probe-protection",
			desc:      "如何不依赖第三方安全网关，在应用层完成爆破限流、扫描器路径拦截与告警聚合。",
			catKey:    "ops",
			coverKey:  "coverArch",
			tags:      []string{"安全加固", "Go"},
			state:     "published",
			daysAgo:   19,
			views:     680,
			md: `## 多层纵深防御

1. **密码哈希**：全量使用 Argon2id 参数持久化到只读/权限收紧的 ` + "`config.json`" + `。
2. **隐藏管理路径**：登录入口支持自定义随机路径，直接访问默认敏感路径会被记录到 ` + "`SecurityAlerts`" + `。
3. **重复事件聚合**：相同指纹（来源 IP + 路径 + 分类）的扫描请求自动累加 ` + "`Count`" + `，避免告警表膨胀。
`,
		},
		{
			title:    "Markdown 编辑器快捷斜杠命令与快捷键指南",
			slug:     "markdown-slash-commands-guide",
			desc:     "无需离开键盘，在正文中快速插入标题、代码块、表格、提示块与媒体图库资源。",
			catKey:   "fe",
			coverKey: "coverUI",
			tags:     []string{"Markdown", "实践指南", "Vue 3"},
			state:    "published",
			daysAgo:  25,
			views:    530,
			md: fmt.Sprintf(`## 常用编辑技巧

- 输入 `+"`/`"+` 呼出块级元素快速插入菜单
- 支持将本地截图直接粘贴或拖拽上传为 WebP 图片
- 已发布文章支持随时开启预览模式，且编辑草稿不会影响线上展示版本

附带纯文本参考样例：[hello-cashew.txt](%s)
`, assets["txtReadme"].OriginalUrl),
		},
		{
			title:    "Docker 多阶段构建与 20MB Alpine 镜像瘦身",
			slug:     "docker-multistage-minimal-alpine",
			desc:     "在容器构建阶段完成前端 pnpm 打包与 Go 静态编译，最终运行镜像仅保留二进制与 CA 证书。",
			catKey:   "ops",
			coverKey: "coverGo",
			tags:     []string{"Docker", "Go", "实践指南"},
			state:    "published",
			daysAgo:  36,
			views:    495,
			md: `## 核心 Dockerfile 思路

` + "```dockerfile" + `
FROM node:22-alpine AS web-builder
# 构建 web/dist

FROM golang:1.24-alpine AS go-builder
# CGO_ENABLED=0 编译 ./cmd/cashew

FROM alpine:latest
# 仅复制编译产物，体积不足 30MB
` + "```" + `
`,
		},
		{
			title:    "个人博客中的“长期主义”与信息架构整理",
			slug:     "blog-information-architecture-notes",
			desc:     "用“分类-标签-专栏”三层结构区分横向主题、纵向序列与精细索引。",
			catKey:   "essay",
			tags:     []string{"CMS", "Markdown"},
			state:    "published",
			daysAgo:  48,
			views:    410,
			md: `## 分类、标签与专栏怎么分

- **分类（Category）**：互斥的主干学科，一篇文章至多属于一个分类。
- **标签（Tag）**：横向知识点交集，比如“性能优化”同时贯穿前端与数据库文章。
- **专栏（Series）**：有明确先后阅读顺序的长周期连载。

> 这篇刻意保留“已发布且无封面”的样式，用于验证无封面卡片排版以及超过 30 天的“最后更新于 XX 天前”提示条。
`,
		},
		{
			title:    "在线文章热更新工作副本功能验证",
			slug:     "working-copy-live-editing-demo",
			desc:     "演示文章已公开发布后，后台继续自动保存修改副本（HasWorkingCopy = true）但暂不覆盖前台正文。",
			catKey:   "fe",
			coverKey: "coverUI",
			tags:     []string{"Vue 3", "CMS"},
			state:    "working_copy",
			daysAgo:  12,
			views:    325,
			md: `## 线上已发布版本

你现在前台看到的是已经公开发布的稳定内容版本。后台列表中这篇文章会带有“有未发布修改”标记，用于测试工作副本保存与放弃/发布流程。
`,
		},
		{
			title:   "（草稿）下一步的自动化备份与 WebDAV 方案构想",
			slug:    "draft-automated-backup-ideas",
			desc:    "仅在后台文章列表中以“草稿”状态出现，不会出现在前台首页和 RSS 中。",
			catKey:  "ops",
			tags:    []string{"Docker", "SQLite"},
			state:   "draft",
			daysAgo: 3,
			md: `## 灵感草稿

- 定时备份 ` + "`cashewblog.db`" + `（使用 ` + "`VACUUM INTO`" + ` 在线热备）
- 打包 ` + "`uploads/`" + ` 增量校验清单
`,
		},
		{
			title:   "（草稿）Vuetify 字体与暗黑模式细节调校清单",
			slug:    "draft-dark-mode-typography-checklist",
			desc:    "草稿状态的 UI 检查列表。",
			catKey:  "fe",
			tags:    []string{"Vuetify", "Vue 3"},
			state:   "draft",
			daysAgo: 6,
			md:      `## 待验证清单\n\n- 暗色模式代码块对比度\n- 移动端抽屉字体大小\n`,
		},
		{
			title:   "（私密）年度技术复盘与私人备忘录",
			slug:    "private-annual-retrospective-notes",
			desc:    "私密状态文章：仅管理员可在后台查看与预览，公开接口与 Sitemap 不可见。",
			catKey:  "essay",
			tags:    []string{"CMS"},
			state:   "private",
			daysAgo: 8,
			md:      `## 仅自己可见的记录\n\n可在后台点击预览确认私密文章横幅提示：“当前为预览模式（状态：private），仅管理员可见。”\n`,
		},
		{
			title:   "（回收站）已废弃的旧版 API 迁移说明",
			slug:    "trash-legacy-api-migration-old",
			desc:    "位于回收站中，用于测试回收站列表、恢复与永久删除。",
			catKey:  "arch",
			tags:    []string{"Go"},
			state:   "trash",
			daysAgo: 15,
			md:      `## 回收站演示文章 1\n\n可在后台回收站页面执行恢复或彻底清理。\n`,
		},
		{
			title:   "（回收站）临时测试排版草稿",
			slug:    "trash-temp-formatting-test",
			desc:    "另一篇回收站测试数据。",
			catKey:  "essay",
			tags:    []string{"Markdown"},
			state:   "trash",
			daysAgo: 20,
			md:      `## 回收站演示文章 2\n\n测试批量清空或单条还原功能。\n`,
		},
	}

	out := make([]seededPostMeta, 0, len(specs))
	for _, sp := range specs {
		catID := cats[sp.catKey].ID
		req := service.UpsertPostRequest{
			Title:           strPtr(sp.title),
			Slug:            strPtr(sp.slug),
			Description:     strPtr(sp.desc),
			ContentMarkdown: strPtr(sp.md),
			CategoryId:      &catID,
			Tags:            sp.tags,
			IsPinned:        boolPtr(sp.pinned),
			SeoTitle:        strPtr(sp.title + " | 腰果工坊"),
			SeoDescription:  strPtr(sp.desc),
		}
		if sp.coverKey != "" {
			coverID := assets[sp.coverKey].ID
			req.CoverMediaId = &coverID
		}
		if sp.seriesKey != "" {
			sid := seriesMap[sp.seriesKey].ID
			req.SeriesId = &sid
			req.SeriesOrder = sp.seriesOrder
		}

		dto, err := svc.Create(ctx, req)
		if err != nil {
			log.Fatalf("create post %s: %v", sp.slug, err)
		}

		published := false
		switch sp.state {
		case "published":
			dto, err = svc.Publish(ctx, dto.ID, nil)
			if err != nil {
				log.Fatalf("publish post %s: %v", sp.slug, err)
			}
			published = true
		case "working_copy":
			dto, err = svc.Publish(ctx, dto.ID, nil)
			if err != nil {
				log.Fatalf("publish working_copy post %s: %v", sp.slug, err)
			}
			published = true
			if _, err := svc.Autosave(ctx, dto.ID, service.AutosavePostRequest{
				ContentMarkdown: strPtr(sp.md + "\n## 未发布的最新草稿段落\n\n这是自动保存在 `EditingContentMarkdown` 中的修订内容。\n"),
			}); err != nil {
				log.Fatalf("autosave working_copy %s: %v", sp.slug, err)
			}
		case "private":
			if _, err := svc.MakePrivate(ctx, dto.ID, nil); err != nil {
				log.Fatalf("make private post %s: %v", sp.slug, err)
			}
		case "trash":
			if err := svc.SoftDelete(ctx, dto.ID); err != nil {
				log.Fatalf("soft delete post %s: %v", sp.slug, err)
			}
		}

		ts := now.Add(-time.Duration(sp.daysAgo) * 24 * time.Hour)
		updates := map[string]any{
			"CreatedAt": ts,
			"UpdatedAt": ts,
			"ViewCount": sp.views,
		}
		if published {
			updates["PublishedAt"] = ts
		}
		if err := gdb.WithContext(ctx).Model(&model.Post{}).Where(`"Id" = ?`, dto.ID).Updates(updates).Error; err != nil {
			log.Fatalf("update timestamps for %s: %v", sp.slug, err)
		}

		out = append(out, seededPostMeta{id: dto.ID, published: published, daysAgo: sp.daysAgo, views: sp.views})
	}

	return out
}

func seedDailyStats(ctx context.Context, gdb *gorm.DB, posts []seededPostMeta) {
	now := time.Now().UTC()
	var rows []model.PostDailyStat
	for i, p := range posts {
		if !p.published {
			continue
		}
		for d := 0; d < 14; d++ {
			dateStr := now.AddDate(0, 0, -d).Format("2006-01-02")
			base := int64(8 + ((i*7 + d*5) % 38))
			if d == 0 {
				base += 12
			}
			rows = append(rows, model.PostDailyStat{
				PostID: p.id,
				Date:   dateStr,
				Views:  base,
			})
		}
	}
	if len(rows) > 0 {
		if err := gdb.WithContext(ctx).Create(&rows).Error; err != nil {
			log.Fatalf("insert PostDailyStats: %v", err)
		}
	}
}

func seedSecurityAlerts(ctx context.Context, gdb *gorm.DB) {
	now := time.Now().UTC()
	ack := now.Add(-12 * time.Hour)
	alerts := []model.SecurityAlert{
		{
			Fingerprint: "seed-probe-env",
			Category:    "scanner_probe",
			Severity:    "Warning",
			SourceIP:    "203.0.113.42",
			Path:        "/.env",
			Message:     "Blocked suspicious probe request to environment config",
			Count:       14,
			FirstSeenAt: now.Add(-36 * time.Hour),
			LastSeenAt:  now.Add(-15 * time.Minute),
		},
		{
			Fingerprint: "seed-probe-wplogin",
			Category:    "scanner_probe",
			Severity:    "Warning",
			SourceIP:    "198.51.100.88",
			Path:        "/wp-login.php",
			Message:     "Blocked WordPress scanner probe request",
			Count:       29,
			FirstSeenAt: now.Add(-72 * time.Hour),
			LastSeenAt:  now.Add(-40 * time.Minute),
		},
		{
			Fingerprint: "seed-admin-hidden",
			Category:    "hidden_admin_probe",
			Severity:    "Warning",
			SourceIP:    "192.0.2.77",
			Path:        "/admin/login",
			Message:     "Unauthorized direct request to hidden admin route",
			Count:       5,
			FirstSeenAt: now.Add(-18 * time.Hour),
			LastSeenAt:  now.Add(-2 * time.Hour),
		},
		{
			Fingerprint: "seed-login-brute",
			Category:    "login_failed",
			Severity:    "Critical",
			SourceIP:    "203.0.113.199",
			Path:        "/api/auth/login",
			Message:     "Repeated failed administrator login attempts (threshold exceeded)",
			Count:       8,
			FirstSeenAt: now.Add(-6 * time.Hour),
			LastSeenAt:  now.Add(-10 * time.Minute),
		},
		{
			Fingerprint: "seed-turnstile-fail",
			Category:    "login_turnstile_failed",
			Severity:    "Warning",
			SourceIP:    "198.51.100.14",
			Path:        "/api/auth/login",
			Message:     "Turnstile verification failed on login attempt",
			Count:       3,
			FirstSeenAt: now.Add(-9 * time.Hour),
			LastSeenAt:  now.Add(-3 * time.Hour),
		},
		{
			Fingerprint: "seed-git-config",
			Category:    "scanner_probe",
			Severity:    "Critical",
			SourceIP:    "192.0.2.210",
			Path:        "/.git/config",
			Message:     "Blocked attempt to access repository metadata",
			Count:       6,
			FirstSeenAt: now.Add(-24 * time.Hour),
			LastSeenAt:  now.Add(-90 * time.Minute),
		},
		{
			Fingerprint:    "seed-ack-1",
			Category:       "scanner_probe",
			Severity:       "Warning",
			SourceIP:       "198.51.100.33",
			Path:           "/phpmyadmin/",
			Message:        "Blocked database panel probe (acknowledged)",
			Count:          4,
			FirstSeenAt:    now.Add(-96 * time.Hour),
			LastSeenAt:     now.Add(-20 * time.Hour),
			AcknowledgedAt: &ack,
		},
		{
			Fingerprint:    "seed-ack-2",
			Category:       "login_failed",
			Severity:       "Warning",
			SourceIP:       "203.0.113.11",
			Path:           "/api/auth/login",
			Message:        "Single typo login failure (acknowledged)",
			Count:          1,
			FirstSeenAt:    now.Add(-48 * time.Hour),
			LastSeenAt:     now.Add(-16 * time.Hour),
			AcknowledgedAt: &ack,
		},
	}
	if err := gdb.WithContext(ctx).Create(&alerts).Error; err != nil {
		log.Fatalf("insert SecurityAlerts: %v", err)
	}
}

// --- Media asset generators ---

func renderArtImage(w, h int, c1, c2 [3]uint8, motif string) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	fw, fh := float64(w), float64(h)
	cx, cy := fw*0.72, fh*0.36

	for y := 0; y < h; y++ {
		ty := float64(y) / fh
		for x := 0; x < w; x++ {
			tx := float64(x) / fw
			t := math.Min(1, math.Max(0, 0.55*tx+0.45*ty))
			r := float64(c1[0])*(1-t) + float64(c2[0])*t
			g := float64(c1[1])*(1-t) + float64(c2[1])*t
			b := float64(c1[2])*(1-t) + float64(c2[2])*t

			switch motif {
			case "grid":
				if x%48 == 0 || y%48 == 0 {
					r = math.Min(255, r+18)
					g = math.Min(255, g+18)
					b = math.Min(255, b+18)
				}
			case "rings":
				dist := math.Hypot(float64(x)-cx, float64(y)-cy)
				ring := math.Sin(dist / 28.0)
				if ring > 0.85 {
					r = math.Min(255, r+22)
					g = math.Min(255, g+22)
					b = math.Min(255, b+22)
				}
			}

			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(r),
				G: uint8(g),
				B: uint8(b),
				A: 255,
			})
		}
	}
	return img
}

func renderGradientPNG(w, h int, c1, c2 [3]uint8, motif string) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, renderArtImage(w, h, c1, c2, motif)); err != nil {
		log.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func renderGradientJPEG(w, h int, c1, c2 [3]uint8, motif string) []byte {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, renderArtImage(w, h, c1, c2, motif), &jpeg.Options{Quality: 88}); err != nil {
		log.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}

func buildSimplePDF(title, body string) []byte {
	escape := func(s string) string {
		s = strings.ReplaceAll(s, "\\", "\\\\")
		s = strings.ReplaceAll(s, "(", "\\(")
		s = strings.ReplaceAll(s, ")", "\\)")
		return s
	}
	stream := fmt.Sprintf("BT\n/F1 18 Tf\n72 720 Td\n(%s) Tj\n0 -28 Td\n/F1 12 Tf\n(%s) Tj\nET\n", escape(title), escape(body))
	objs := []string{
		"1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n",
		"2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n",
		"3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>\nendobj\n",
		fmt.Sprintf("4 0 obj\n<< /Length %d >>\nstream\n%sendstream\nendobj\n", len(stream), stream),
		"5 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>\nendobj\n",
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs)+1)
	for i, obj := range objs {
		offsets[i+1] = b.Len()
		b.WriteString(obj)
	}
	xrefOffset := b.Len()
	b.WriteString(fmt.Sprintf("xref\n0 %d\n0000000000 65535 f \n", len(objs)+1))
	for i := 1; i <= len(objs); i++ {
		b.WriteString(fmt.Sprintf("%010d 00000 n \n", offsets[i]))
	}
	b.WriteString(fmt.Sprintf("trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xrefOffset))
	return b.Bytes()
}

func buildSampleZip() []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := map[string]string{
		"docker-compose.yml": "services:\n  cashewblog:\n    image: cashewblog:latest\n    ports:\n      - \"8080:8080\"\n    volumes:\n      - ./data:/data\n      - ./uploads:/uploads\n",
		"nginx.conf":         "server {\n  listen 80;\n  location / {\n    proxy_pass http://127.0.0.1:8080;\n  }\n}\n",
		"README.txt":         "CashewBlog sample deployment bundle.\n",
	}
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			log.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			log.Fatalf("zip write %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		log.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func buildSampleWav() []byte {
	const sampleRate = 16000
	const numSamples = 16000 // 1 second 440Hz tone
	dataSize := numSamples * 2
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+dataSize))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // PCM
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // Mono
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sampleRate*2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(dataSize))
	for i := 0; i < numSamples; i++ {
		env := 1.0
		if i < 1600 {
			env = float64(i) / 1600.0
		} else if i > numSamples-1600 {
			env = float64(numSamples-i) / 1600.0
		}
		sample := int16(env * 8000 * math.Sin(2*math.Pi*440*float64(i)/float64(sampleRate)))
		_ = binary.Write(&buf, binary.LittleEndian, sample)
	}
	return buf.Bytes()
}
