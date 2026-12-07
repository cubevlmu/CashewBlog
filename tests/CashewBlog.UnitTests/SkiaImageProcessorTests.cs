using CashewBlog.Infrastructure.Media;
using SkiaSharp;

namespace CashewBlog.UnitTests;

public class SkiaImageProcessorTests
{
    private static byte[] CreatePng(int width, int height)
    {
        using var bitmap = new SKBitmap(width, height);
        bitmap.Erase(new SKColor(180, 90, 45));
        using var image = SKImage.FromBitmap(bitmap);
        using var encoded = image.Encode(SKEncodedImageFormat.Png, 100);
        return encoded.ToArray();
    }

    [Fact]
    public async Task ProbeAsync_returns_dimensions_mime_and_extension_for_valid_png()
    {
        var processor = new SkiaImageProcessor();
        await using var stream = new MemoryStream(CreatePng(320, 160));

        var probe = await processor.ProbeAsync(stream);

        Assert.NotNull(probe);
        Assert.Equal(320, probe.Width);
        Assert.Equal(160, probe.Height);
        Assert.Equal("image/png", probe.MimeType);
        Assert.Equal(".png", probe.Extension);
    }

    [Fact]
    public async Task ProbeAsync_returns_null_for_non_image_or_corrupt_bytes()
    {
        var processor = new SkiaImageProcessor();
        await using var stream = new MemoryStream("not-an-image"u8.ToArray());

        var probe = await processor.ProbeAsync(stream);

        Assert.Null(probe);
    }

    [Fact]
    public async Task CreateWebPAsync_resizes_proportionally_and_encodes_webp()
    {
        var processor = new SkiaImageProcessor();
        await using var stream = new MemoryStream(CreatePng(3000, 1500));

        var variant = await processor.CreateWebPAsync(stream, maxEdge: 2560, quality: 82);
        await using (variant.Content)
        {
            Assert.Equal(2560, variant.Width);
            Assert.Equal(1280, variant.Height);

            using var probeStream = new MemoryStream();
            await variant.Content.CopyToAsync(probeStream);
            probeStream.Position = 0;
            var probe = await processor.ProbeAsync(probeStream);
            Assert.NotNull(probe);
            Assert.Equal("image/webp", probe.MimeType);
            Assert.Equal(".webp", probe.Extension);
            Assert.Equal(2560, probe.Width);
            Assert.Equal(1280, probe.Height);
        }
    }
}
