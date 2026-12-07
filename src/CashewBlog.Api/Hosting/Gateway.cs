using CashewBlog.Application.Abstractions;
using Microsoft.AspNetCore.StaticFiles;
using Microsoft.Extensions.FileProviders;
using Microsoft.Net.Http.Headers;

namespace CashewBlog.Api.Hosting;

/// <summary>
/// Single public entry point: unified frontend static files + dual-entry SPA fallbacks
/// (index.html for public site, admin.html for /admin and /setup) and /uploads.
/// </summary>
public static class Gateway
{
    private static readonly FileExtensionContentTypeProvider ContentTypes = new();

    /// <summary>Types served inline from /uploads; everything else is sent as an attachment.</summary>
    private static readonly HashSet<string> InlineTypes = new(StringComparer.OrdinalIgnoreCase)
    {
        "image/png", "image/jpeg", "image/gif", "image/webp", "image/avif", "image/bmp", "image/x-icon",
        "image/vnd.microsoft.icon", "image/tiff", "video/mp4", "video/webm", "video/ogg", "audio/mpeg",
        "audio/ogg", "audio/wav", "audio/webm", "audio/aac", "audio/flac", "application/pdf",
    };

    public static string FrontendRoot(IWebHostEnvironment env) => Path.Combine(env.ContentRootPath, "wwwroot");

    /// <summary>Serves built frontend static assets from wwwroot (excluding .html entry files).</summary>
    public static void UseFrontendStaticFiles(this WebApplication app)
    {
        var root = FrontendRoot(app.Environment);
        if (!Directory.Exists(root))
        {
            app.Logger.LogInformation("Frontend build not found at {Path}; SPA routes will return 404 until it is built", root);
            return;
        }

        app.Use(async (context, next) =>
        {
            var path = context.Request.Path.Value;
            // Entry HTML files are served explicitly via MapAdminSpa / MapPublicSpa so CSP, cache headers,
            // and AdminEntranceMiddleware are never bypassed.
            if (!string.IsNullOrEmpty(path) && path.EndsWith(".html", StringComparison.OrdinalIgnoreCase))
            {
                context.Response.StatusCode = StatusCodes.Status404NotFound;
                return;
            }
            await next(context);
        });

        app.UseStaticFiles(new StaticFileOptions
        {
            FileProvider = new PhysicalFileProvider(root),
            RequestPath = "",
            OnPrepareResponse = ctx =>
            {
                // Vite emits content-hashed file names under /assets.
                ctx.Context.Response.Headers.CacheControl = ctx.Context.Request.Path.StartsWithSegments("/assets")
                    ? "public, max-age=31536000, immutable"
                    : "no-cache";
            },
        });
    }

    public static void MapAdminSpa(this WebApplication app)
    {
        app.MapGet("/browser-cache-worker.js", (HttpContext context) =>
        {
            context.Response.Headers.CacheControl = "no-cache";
            context.Response.Headers["Service-Worker-Allowed"] = "/";
            return Results.File(Path.Combine(AppContext.BaseDirectory, "browser-cache-worker.js"), "text/javascript");
        }).ExcludeFromDescription();

        var adminIndex = Path.Combine(FrontendRoot(app.Environment), "admin.html");

        IResult ServeAdminIndex(HttpContext context)
        {
            var path = context.Request.Path;
            if (path.StartsWithSegments("/admin/assets")
                || (Path.HasExtension(path.Value) && !path.Value!.EndsWith(".html", StringComparison.OrdinalIgnoreCase)))
            {
                return Results.NotFound();
            }

            if (!File.Exists(adminIndex))
            {
                return Results.Text("CashewBlog admin UI is not built (expected wwwroot/admin.html).", "text/plain", statusCode: 404);
            }

            if (string.IsNullOrEmpty(context.Response.Headers.CacheControl))
            {
                context.Response.Headers.CacheControl = "no-store";
            }

            context.Response.Headers.ContentSecurityPolicy = AdminCsp.Value;
            return Results.File(adminIndex, "text/html; charset=utf-8");
        }

        app.MapMethods("/admin", ["GET", "HEAD"], ServeAdminIndex).ExcludeFromDescription();
        app.MapMethods("/admin/{**path}", ["GET", "HEAD"], ServeAdminIndex).ExcludeFromDescription();
        app.MapMethods("/setup", ["GET", "HEAD"], ServeAdminIndex).ExcludeFromDescription();
        app.MapMethods("/setup/{**path}", ["GET", "HEAD"], ServeAdminIndex).ExcludeFromDescription();
    }

    /// <summary>
    /// /uploads/** from the storage root, with path normalization, nosniff, long-lived caching
    /// (names are unique and immutable) and attachment disposition for non-media types.
    /// </summary>
    public static void MapUploads(this WebApplication app)
    {
        app.MapMethods("/uploads/{**path}", ["GET", "HEAD"], (string? path, HttpContext context, IMediaStorage storage) =>
        {
            var full = path is null ? null : storage.ResolveExisting(path);
            if (full is null)
            {
                return Results.NotFound();
            }

            if (!ContentTypes.TryGetContentType(full, out var contentType))
            {
                contentType = "application/octet-stream";
            }

            var headers = context.Response.Headers;
            headers.XContentTypeOptions = "nosniff";
            headers.CacheControl = "public, max-age=31536000, immutable";
            if (contentType != "application/pdf")
            {
                headers.ContentSecurityPolicy = "default-src 'none'; img-src 'self'; media-src 'self'; style-src 'unsafe-inline'; sandbox";
            }

            var info = new FileInfo(full);
            var etag = new EntityTagHeaderValue($"\"{info.Length:x}-{info.LastWriteTimeUtc.Ticks:x}\"");
            var inline = InlineTypes.Contains(contentType);
            return Results.File(full, contentType,
                fileDownloadName: inline ? null : Path.GetFileName(full),
                lastModified: info.LastWriteTimeUtc,
                entityTag: etag,
                enableRangeProcessing: true);
        }).ExcludeFromDescription();
    }

    /// <summary>Serves the public Vue SPA fallback (index.html) for all remaining routes.</summary>
    public static void MapPublicSpa(this WebApplication app)
    {
        var publicIndex = Path.Combine(FrontendRoot(app.Environment), "index.html");

        app.MapMethods("/__cashewblog_admin_hidden", ["GET", "HEAD"], async (HttpContext context) =>
        {
            context.Response.StatusCode = StatusCodes.Status404NotFound;
            context.Response.Headers.CacheControl = "no-store";
            if (File.Exists(publicIndex) && HttpMethods.IsGet(context.Request.Method))
            {
                context.Response.ContentType = "text/html; charset=utf-8";
                await context.Response.SendFileAsync(publicIndex, context.RequestAborted);
            }
        }).ExcludeFromDescription();

        app.MapMethods("/{**catchAll}", ["GET", "HEAD"], (HttpContext context) =>
        {
            var path = context.Request.Path;
            if (path.StartsWithSegments("/assets")
                || (Path.HasExtension(path.Value) && !path.Value!.EndsWith(".html", StringComparison.OrdinalIgnoreCase)))
            {
                return Results.NotFound();
            }

            if (!File.Exists(publicIndex))
            {
                return Results.Text("CashewBlog public UI is not built (expected wwwroot/index.html).", "text/plain", statusCode: 404);
            }

            if (string.IsNullOrEmpty(context.Response.Headers.CacheControl))
            {
                context.Response.Headers.CacheControl = "no-cache";
            }

            return Results.File(publicIndex, "text/html; charset=utf-8");
        }).ExcludeFromDescription();
    }
}
