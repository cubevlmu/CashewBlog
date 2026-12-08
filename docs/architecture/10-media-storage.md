# 媒体存储与引用生命周期

## 目录结构（`/uploads`）

媒体文件按上传年月分目录保存，文件名统一使用服务端生成的 UUID，原始文件名保存在数据库 `MediaAssets.OriginalFileName`：

```text
/uploads/
└─ 2026/
   └─ 12/
      ├─ <uuid>-original.png
      ├─ <uuid>-display.webp
      ├─ <uuid>-thumb.webp
      └─ <uuid>.pdf
```

## 上传与转码流程（`internal/service/media.go`）

1. **校验与指纹**：拒绝空文件或超出 `Storage.MaxUploadBytes`（默认 100 MiB）的请求；计算 `Sha256`。
2. **位图识别**：尝试 `image.Decode` 解码（支持 PNG/JPEG/GIF/WebP）：
   - 解码成功则归类为 `image`，写入原文件 `-original.<ext>`；
   - 使用 `golang.org/x/image/draw`（CatmullRom 缩放）与 `github.com/HugoSmits86/nativewebp` 派生最长边 `2560px` 的 `-display.webp` 与 `384px` 的 `-thumb.webp`（纯 Go 处理，不依赖外部 C 库，自然剥离 EXIF）。
3. **非图片附件**：保留安全扩展名并存储为 `attachment`（支持 PDF、ZIP、CSV、JSON、SVG、Markdown、音频/视频等常见文件）。

## 静态托管安全响应头

`GET /uploads/*filepath`（`internal/handler/public/handler.go`）禁止相对路径穿越（`..` / `:`），设置 `X-Content-Type-Options: nosniff`、`Cache-Control: public, max-age=31536000, immutable`；图片、音视频、PDF 以 `inline` 展示，其余或 SVG 附件附带沙箱 CSP 或下载头防止脚本执行。

## 引用追踪与防误删

`ReplaceMediaReferences` 在以下位置自动同步 `MediaReferences`：
- 文章封面（`CoverMediaId`）与正文 Markdown 内的 `/uploads/YYYY/MM/<uuid>...` 链接
- 自定义页面 HTML 内的 `/uploads/YYYY/MM/<uuid>...` 链接
- 站点设置中的 `profile.avatar`、`general.favicon`、`seo.ogImage`、`banner.desktop[]`、`banner.mobile[]`

删除资源时若存在任何引用，服务端返回 `409 media_in_use` 并附带引用来源列表，确保文章与页面不会出现断图。
