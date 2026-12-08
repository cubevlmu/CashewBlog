# 仓库结构

CashewBlog 采用单体单一二进制仓库结构，前端产物直接内嵌进 Go 后端。

```text
CashewBlog/
├─ cmd/
│  └─ cashew/                  # 主程序入口（嵌入 web/dist，装配路由与后台维护协程）
├─ internal/
│  ├─ core/                    # Zap 结构化日志、GORM Warn/Error 桥接、Gin 请求日志中间件
│  ├─ config/                  # 运行期配置选项、/data/config.json 原子读写、密钥管理
│  ├─ model/                   # GORM 实体模型与枚举（同时兼容 SQLite 与 PostgreSQL）
│  ├─ db/                      # 数据库连接管理、SQLite Pragma、AutoMigrate 与健康检查
│  ├─ service/                 # 核心业务逻辑、Argon2id/HMAC 认证、Markdown/HTML 净化、WebP 处理
│  ├─ middleware/              # 安全探测拦截、Setup 门禁、隐藏后台入口、CSRF 与限流
│  └─ handler/
│     ├─ public/               # 公开 API、RSS、Sitemap、robots.txt 与 /uploads 静态服务
│     ├─ admin/                # 管理后台与初始化 API（受 CSRF 与会话认证保护）
│     ├─ spa.go                # SPA 回退路由与服务端 SEO / OpenGraph / Twitter 元数据注入
│     └─ router.go             # Gin 引擎装配与中间件流水线串联
├─ web/                        # Vue 3 + Vuetify 3 + Tailwind CSS v4 双入口前端
│  ├─ index.html               # 公开前台入口
│  ├─ admin.html               # 管理后台与 /setup 入口
│  ├─ embed.go                 # //go:embed all:dist
│  ├─ public/                  # 公开静态资源（含 Service Worker 静态资源缓存脚本）
│  ├─ src/
│  │  ├─ public/               # 前台视图、布局组件（BannerStage、CategoryBar、FloatingControls、SidebarWidgets）
│  │  ├─ views/                # 管理后台视图（仪表盘、文章/页面编辑器、媒体库、分类/专栏、统计、设置、安全审计）
│  │  ├─ components/           # 通用后台组件与块级 Markdown 编辑器（MarkdownEditor、EditorToolbar 等）
│  │  ├─ editor/               # Markdown 块文档与行内格式双向解析/序列化引擎
│  │  ├─ shared/               # 统一 Vuetify 主题与圆角预设、图标映射、确认弹窗宿主
│  │  └─ utilities.css         # Tailwind v4 引入与公共滚动条/基础排版工具类
│  └─ tests/                   # Vitest 单元测试
├─ tests/
│  └─ scripts/                 # Playwright 浏览器端到端验收脚本
├─ tools/
│  ├─ dev.mjs                  # 一键开发监护进程（Vite --watch + Go 后端）
│  └─ seed_demo.go             # 本地全功能 SQLite 测试库与多类型媒体资源填充脚本
├─ docs/                       # 架构文档、API 契约与验收记录
├─ start_dev.sh / start_dev.bat
├─ Dockerfile
├─ docker-compose.example.yml
└─ README.md
```

## 包依赖与边界原则

- `internal/model` 仅定义实体模型与状态枚举，不依赖具体业务服务或 HTTP 框架。
- `internal/service` 承载业务规则（文章发布状态机、工作副本合并、有效分类推导、媒体引用追踪、Markdown 净化与检索），不直接读取 Gin 上下文。
- `internal/handler` 仅负责参数绑定、鉴权边界检查、HTTP 状态映射及 RFC 7807 错误序列化。
- `web/` 不在工作区根目录生成 `node_modules/`，所有前端依赖收敛在 `web/node_modules/` 中；前端仅通过同源 `/api/*` 与后端通信。
