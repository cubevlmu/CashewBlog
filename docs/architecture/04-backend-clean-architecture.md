# 后端分层架构（Go + Gin + GORM）

CashewBlog 后端由纯 Go 实现，编译为单一静态二进制文件（`CGO_ENABLED=0`），通过清晰的包分层隔离基础设施、领域模型、业务服务与 HTTP 路由，避免过度抽象。

## 核心包职责

### `cmd/cashew`
- 解析运行期环境变量（监听地址、`/data` 与 `/uploads` 路径、速率限制、外部 `CASHEWBLOG_WEB_DIST_DIR` 覆盖等）。
- 初始化 Zap 日志器（控制台彩色分级 + 磁盘轮转日志）。
- 调用 `handler.BuildRouter` 装配全部服务、路由与中间件。
- 启动后台维护协程（每小时清理已过期回收站文章及过期阅读去重记录），处理 `SIGINT`/`SIGTERM`/父进程退出信号并优雅关闭 HTTP 服务。

### `internal/core`
- **日志系统**：基于 `uber-go/zap`，HTTP 静态资源成功请求默认归为 `Debug` 级别避免刷屏；GORM 日志桥接仅输出 `Warn` 与 `Error` 级别 SQL 异常。

### `internal/config`
- 管理启动期选项及 `/data/config.json`（原子临时文件写入替换），保存管理员 Argon2id 哈希、隐藏后台路径、Turnstile 配置、数据库配置与上传目录上限。
- 生成并读取 `/data/app.key`（会话签名 HMAC 密钥）与 `/data/visitor.pepper`（匿名访客 PV 哈希盐）。

### `internal/model`
- 定义与 SQLite/PostgreSQL 双引擎兼容的 GORM 模型：`Post`、`Category`、`Tag`、`PostTag`、`Series`、`CustomPage`、`MediaAsset`、`MediaReference`、`PostDailyStat`、`PostViewDedupe`、`SiteSettingsRecord`、`SecurityAlert`。

### `internal/db`
- `db.Manager` 负责依据配置打开 SQLite（设置 `WAL`、`busy_timeout=5000`、`synchronous=NORMAL`）或 PostgreSQL（检测/创建连接并在初始化时检测 `pg_trgm` 扩展）。
- 启动时自动执行 GORM `AutoMigrate`，提供健康检查探针（`/health/ready`）。

### `internal/service`
- `AuthService` & `LoginThrottle`：Argon2id 密码验证、HMAC-SHA256 签名会话 Cookie、单 IP 失败指数退避锁定、Turnstile Siteverify 校验。
- `PostService` & `PublicPostService`：文章状态机（草稿/发布/私密）、工作副本自动保存、软删除与 30 天清理、上下篇与相关文章推荐。
- `TaxonomyService` & `CustomPageService`：分类/标签/专栏管理与篇序重排；自定义页面 `bluemonday` HTML 净化。
- `MediaService` & `MediaStorage`：位图解码校验、原图保留、`nativewebp` 生成 2560px 展示图与 384px 缩略图、SHA-256 摘要、媒体引用同步与 409 引用保护。
- `SearchService` & `AnalyticsService`：跨数据库多词高亮检索；30 分钟去重 PV 统计与 7/30 天聚合指标。
- `SettingsService` & `PublicCache`：单例站点设置 JSON 读写与 ETag 缓存失效；`SecurityAlertRecorder` 按指纹聚合异常请求日志。

### `internal/middleware` & `internal/handler`
- 前置中间件链顺序：`SecurityMiddleware`（拦截可疑路径探测与非信任 Host/UA，记录安全告警）→ `SetupGateMiddleware`（未初始化前拦截至 `/setup`）→ `AdminEntranceMiddleware`（校验隐藏登录入口权限）→ Gin 路由引擎（含 API 速率限制与管理端 `CsrfMiddleware`）。
- `handler/public`、`handler/admin`：REST 接口实现。
- `handler/spa.go`：非 API 与非静态资源路由统一回退至 `web/dist`，其中公开页面动态注入服务端 SEO `<title>`、`description`、`keywords`、`canonical`、OpenGraph 与 Twitter Card 标签。
