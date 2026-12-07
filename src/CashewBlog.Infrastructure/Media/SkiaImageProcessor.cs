using CashewBlog.Application.Abstractions;
using SkiaSharp;

namespace CashewBlog.Infrastructure.Media;

public sealed class SkiaImageProcessor : IImageProcessor
{
    public Task<ImageProbe?> ProbeAsync(Stream stream, CancellationToken cancellationToken = default)
    {
        cancellationToken.ThrowIfCancellationRequested();

        try
        {
            using var managed = new SKManagedStream(stream, disposeManagedStream: false);
            using var codec = SKCodec.Create(managed);
            if (codec is null)
            {
                return Task.FromResult<ImageProbe?>(null);
            }

            // Full decode (not just header inspection) so truncated/corrupt files are rejected as images.
            using var bitmap = SKBitmap.Decode(codec);
            if (bitmap is null || bitmap.Width <= 0 || bitmap.Height <= 0)
            {
                return Task.FromResult<ImageProbe?>(null);
            }

            var (width, height) = GetOrientedSize(bitmap.Width, bitmap.Height, codec.EncodedOrigin);
            var (mimeType, extension) = MapFormat(codec.EncodedFormat);
            return Task.FromResult<ImageProbe?>(new ImageProbe(width, height, mimeType, extension));
        }
        catch (Exception ex) when (ex is InvalidOperationException or NotSupportedException or ArgumentException)
        {
            return Task.FromResult<ImageProbe?>(null);
        }
    }

    public Task<ImageVariant> CreateWebPAsync(Stream source, int maxEdge, int quality, CancellationToken cancellationToken = default)
    {
        cancellationToken.ThrowIfCancellationRequested();

        using var managed = new SKManagedStream(source, disposeManagedStream: false);
        using var codec = SKCodec.Create(managed)
            ?? throw new InvalidOperationException("Unable to decode image stream.");
        using var decoded = SKBitmap.Decode(codec)
            ?? throw new InvalidOperationException("Unable to decode image bitmap.");

        using var oriented = ApplyOrientation(decoded, codec.EncodedOrigin);
        var (targetWidth, targetHeight) = ComputeTargetSize(oriented.Width, oriented.Height, maxEdge);

        SKBitmap target = oriented;
        SKBitmap? resized = null;
        if (targetWidth != oriented.Width || targetHeight != oriented.Height)
        {
            var info = new SKImageInfo(targetWidth, targetHeight, oriented.ColorType, oriented.AlphaType, oriented.ColorSpace);
            resized = oriented.Resize(info, new SKSamplingOptions(SKFilterMode.Linear, SKMipmapMode.Linear))
                ?? throw new InvalidOperationException("Unable to resize image bitmap.");
            target = resized;
        }

        try
        {
            // Re-encoding bitmap pixels via SKImage drops EXIF/XMP/IPTC metadata (including GPS).
            using var image = SKImage.FromBitmap(target);
            using var encoded = image.Encode(SKEncodedImageFormat.Webp, Math.Clamp(quality, 1, 99))
                ?? throw new InvalidOperationException("Unable to encode WebP image.");

            var output = new MemoryStream();
            encoded.SaveTo(output);
            output.Position = 0;
            return Task.FromResult(new ImageVariant(output, target.Width, target.Height));
        }
        finally
        {
            resized?.Dispose();
        }
    }

    private static (int Width, int Height) GetOrientedSize(int width, int height, SKEncodedOrigin origin) => origin switch
    {
        SKEncodedOrigin.LeftTop or SKEncodedOrigin.RightTop or SKEncodedOrigin.RightBottom or SKEncodedOrigin.LeftBottom => (height, width),
        _ => (width, height),
    };

    private static (int Width, int Height) ComputeTargetSize(int width, int height, int maxEdge)
    {
        if (width <= maxEdge && height <= maxEdge)
        {
            return (width, height);
        }

        var scale = Math.Min((double)maxEdge / width, (double)maxEdge / height);
        return (Math.Max(1, (int)Math.Round(width * scale)), Math.Max(1, (int)Math.Round(height * scale)));
    }

    private static SKBitmap ApplyOrientation(SKBitmap source, SKEncodedOrigin origin)
    {
        var (outW, outH) = GetOrientedSize(source.Width, source.Height, origin);
        var info = new SKImageInfo(outW, outH, source.ColorType, source.AlphaType, source.ColorSpace);
        var result = new SKBitmap(info);

        if (origin is SKEncodedOrigin.TopLeft or SKEncodedOrigin.Default)
        {
            source.CopyTo(result);
            return result;
        }

        float w = source.Width;
        float h = source.Height;
        var matrix = origin switch
        {
            SKEncodedOrigin.TopRight => new SKMatrix(-1, 0, w, 0, 1, 0, 0, 0, 1),
            SKEncodedOrigin.BottomRight => new SKMatrix(-1, 0, w, 0, -1, h, 0, 0, 1),
            SKEncodedOrigin.BottomLeft => new SKMatrix(1, 0, 0, 0, -1, h, 0, 0, 1),
            SKEncodedOrigin.LeftTop => new SKMatrix(0, 1, 0, 1, 0, 0, 0, 0, 1),
            SKEncodedOrigin.RightTop => new SKMatrix(0, -1, h, 1, 0, 0, 0, 0, 1),
            SKEncodedOrigin.RightBottom => new SKMatrix(0, -1, h, -1, 0, w, 0, 0, 1),
            SKEncodedOrigin.LeftBottom => new SKMatrix(0, 1, 0, -1, 0, w, 0, 0, 1),
            _ => SKMatrix.Identity,
        };

        using var canvas = new SKCanvas(result);
        using var srcImage = SKImage.FromBitmap(source);
        canvas.SetMatrix(matrix);
        canvas.DrawImage(srcImage, 0, 0, SKSamplingOptions.Default);
        canvas.Flush();
        return result;
    }

    private static (string MimeType, string Extension) MapFormat(SKEncodedImageFormat format) => format switch
    {
        SKEncodedImageFormat.Jpeg => ("image/jpeg", ".jpg"),
        SKEncodedImageFormat.Png => ("image/png", ".png"),
        SKEncodedImageFormat.Gif => ("image/gif", ".gif"),
        SKEncodedImageFormat.Webp => ("image/webp", ".webp"),
        SKEncodedImageFormat.Bmp => ("image/bmp", ".bmp"),
        SKEncodedImageFormat.Avif => ("image/avif", ".avif"),
        SKEncodedImageFormat.Heif => ("image/heif", ".heif"),
        _ => ("application/octet-stream", ".img"),
    };
}
