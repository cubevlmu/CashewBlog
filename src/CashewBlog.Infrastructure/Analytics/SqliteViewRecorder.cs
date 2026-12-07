using CashewBlog.Application.Analytics;
using CashewBlog.Domain.Entities;
using CashewBlog.Infrastructure.Persistence;
using Microsoft.EntityFrameworkCore;

namespace CashewBlog.Infrastructure.Analytics;

/// <summary>
/// SQLite view recorder using an explicit transaction to deduplicate views and update
/// both the total post counter and the daily bucket atomically.
/// </summary>
public sealed class SqliteViewRecorder(AppDbContext db) : IViewRecorder
{
    public async Task<(bool Counted, long ViewCount)> RecordAsync(
        Guid postId, string visitorHash, DateOnly date, DateTimeOffset now, TimeSpan window, CancellationToken ct)
    {
        await using var tx = await db.Database.BeginTransactionAsync(ct);

        var dedupe = await db.PostViewDedupes
            .FirstOrDefaultAsync(d => d.PostId == postId && d.VisitorHash == visitorHash, ct);

        var counted = false;
        if (dedupe is null)
        {
            db.PostViewDedupes.Add(new PostViewDedupe
            {
                PostId = postId,
                VisitorHash = visitorHash,
                ExpiresAt = now + window,
            });
            counted = true;
        }
        else if (dedupe.ExpiresAt <= now)
        {
            dedupe.ExpiresAt = now + window;
            counted = true;
        }

        if (counted)
        {
            await db.Posts
                .Where(p => p.Id == postId)
                .ExecuteUpdateAsync(s => s.SetProperty(p => p.ViewCount, p => p.ViewCount + 1), ct);

            var updated = await db.PostDailyStats
                .Where(s => s.PostId == postId && s.Date == date)
                .ExecuteUpdateAsync(s => s.SetProperty(x => x.Views, x => x.Views + 1), ct);

            if (updated == 0)
            {
                db.PostDailyStats.Add(new PostDailyStat
                {
                    PostId = postId,
                    Date = date,
                    Views = 1,
                });
            }
        }

        await db.SaveChangesAsync(ct);
        var viewCount = await db.Posts
            .AsNoTracking()
            .Where(p => p.Id == postId)
            .Select(p => p.ViewCount)
            .FirstOrDefaultAsync(ct);

        await tx.CommitAsync(ct);
        return (counted, viewCount);
    }

    public Task<int> PruneExpiredAsync(DateTimeOffset now, CancellationToken ct) =>
        db.PostViewDedupes.Where(d => d.ExpiresAt <= now).ExecuteDeleteAsync(ct);
}
