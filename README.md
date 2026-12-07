# CashewBlog

CashewBlog 是一个**单管理员、数据库驱动的个人博客 CMS**：保留 [Shirone](https://github.com/LyraVoid/Shirone)
的 Material 3 Expressive 前台视觉与阅读体验，把静态主题改造成可在后台编辑、单镜像部署的动态站点。

![CashewBlog 项目 Logo](cashew_logo.png)

- **前端**：Vue 3 + Vuetify 3（MIT）双入口静态应用（`apps/frontend`：`index.html` 公开前台 + `admin.html` 管理后台/初始化）
- **后端**：ASP.NET Core 10 + EF Core（支持 **SQLite** 单文件与 **PostgreSQL**），Clean Architecture（`src/`）
- **图片处理**：SkiaSharp（MIT，支持 WebP 展示图/缩略图与 EXIF 剥离）
- **部署**：单一精简应用镜像（仅 ASP.NET Runtime + 静态 `wwwroot/`，运行期无 Node 进程与 `node_modules`）

## 功能概览

文章（草稿 / 发布 / 私密，发布后的工作副本与自动保存）、分类 / 标签 / 系列、自定义页面（HTML + 作用域 CSS，
支持嵌套 slug）、本地媒体库（WebP 展示图与缩略图、引用保护）、PostgreSQL 全文搜索（pg_trgm，高亮片段）、
阅读量统计（30 分钟去重）、RSS / Sitemap / robots / OpenGraph、后台可配置的导航、双侧栏、横幅、主题色与页脚、
可拖拽的仪表盘、回收站（30 天自动清理）、设置与文章导出。访客端只保留明暗模式切换。

设计与决策见 [`docs/architecture/`](docs/architecture/00-README.md)，已实现的 REST 契约见 [`docs/api.md`](docs/api.md)。

## 部署（Docker）

```bash
docker build -t cashewblog .
docker run -d -p 8080:8080 -v ./data:/data -v ./uploads:/uploads cashewblog
```

首次访问 `http://localhost:8080/setup`，按向导填写站点信息、管理员密码、数据库（可选内置 **SQLite** 单文件或外部 **PostgreSQL**）与上传目录。初始化后配置写入 `/data/config.json`（管理员密码以 Argon2id 哈希保存）。

`docker-compose.example.yml` 提供了一个附带 PostgreSQL 的示例编排；若使用 SQLite，无需额外数据库容器。

## 本地开发

需要 .NET SDK 10、Node.js ≥ 22.12、pnpm 10（如使用 SQLite 则无需本地安装 PostgreSQL）。

```bash
pnpm install
pnpm dev
```

统一入口是 **http://127.0.0.1:8080**：前台 `/`，后台 `/admin`，首次初始化 `/setup`。

检查与测试：

```bash
dotnet build CashewBlog.slnx && dotnet test tests/CashewBlog.UnitTests/CashewBlog.UnitTests.csproj
pnpm --filter @cashewblog/frontend test && pnpm --filter @cashewblog/frontend build
```

## 致谢与许可

前台视觉参考 [Shirone](https://github.com/LyraVoid/Shirone)（MIT，© matsuzaka-yuki，基于 saicaca 的 Fuwari）。
CashewBlog 以 MIT 许可发布，见 [`LICENSE`](LICENSE)，前后台组件与依赖均采用 MIT/Apache-2.0 等开源许可，无需额外商业授权密钥。
