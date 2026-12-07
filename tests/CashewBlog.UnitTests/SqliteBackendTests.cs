using CashewBlog.Application.Analytics;
using CashewBlog.Application.Search;
using CashewBlog.Domain.Entities;
using CashewBlog.Infrastructure.Analytics;
using CashewBlog.Infrastructure.Persistence;
using CashewBlog.Infrastructure.Search;
using Microsoft.Data.Sqlite;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Logging.Abstractions;

namespace CashewBlog.UnitTests;

public class SqliteBackendTests : IAsyncLifetime
{
    private readonly string _dbPath = Path.Combine(Path.GetTempPath(), $"cashew-sqlite-{Guid.NewGuid():N}.db");
    private string ConnectionString => new SqliteConnectionStringBuilder { DataSource = _dbPath, ForeignKeys = true }.ConnectionString;

    public ValueTask InitializeAsync() => ValueTask.CompletedTask;

    public ValueTask DisposeAsync()
    {
        SqliteConnection.ClearAllPools();
        foreach (var suffix in new[] { "", "-wal", "-shm" })
        {
            var p = _dbPath + suffix;
            if (File.Exists(p))
            {
                File.Delete(p);
            }
        }
        return ValueTask.CompletedTask;
    }

    [Fact]
    public async Task Sqlite_migration_search_and_view_recorder_work_end_to_end()
    {
        await MigrationRunner.MigrateAsync(ConnectionString, isSqlite: true, NullLogger.Instance);

        var options = new DbContextOptionsBuilder<AppDbContext>().UseSqlite(ConnectionString).Options;
        await using var db = new AppDbContext(options);

        var now = DateTimeOffset.UtcNow;
        var post = new Post
        {
            Title = "SQLite 轻量部署指南",
            Slug = "sqlite-guide",
            ContentMarkdown = "使用 SQLite 无需外部 PostgreSQL 服务。",
            SearchText = "SQLite 轻量部署指南 使用 SQLite 无需外部 PostgreSQL 服务。",
            Excerpt = "使用 SQLite 无需外部 PostgreSQL 服务。",
            CreatedAt = now.AddMinutes(-5),
            UpdatedAt = now.AddMinutes(-5),
        };
        post.Publish(now.AddMinutes(-5));
        db.Posts.Add(post);
        await db.SaveChangesAsync();

        ISearchService search = new SqliteSearchService(db);
        var result = await search.SearchAsync("SQLite", 1, 10, CancellationToken.None);
        Assert.Equal(1, result.TotalItems);
        Assert.Single(result.Items);
        Assert.Equal(post.Id, result.Items[0].Id);

        IViewRecorder recorder = new SqliteViewRecorder(db);
        var today = DateOnly.FromDateTime(now.UtcDateTime);
        var first = await recorder.RecordAsync(post.Id, "visitor-1", today, now, TimeSpan.FromHours(1), CancellationToken.None);
        Assert.True(first.Counted);
        Assert.Equal(1, first.ViewCount);

        var duplicate = await recorder.RecordAsync(post.Id, "visitor-1", today, now.AddMinutes(10), TimeSpan.FromHours(1), CancellationToken.None);
        Assert.False(duplicate.Counted);
        Assert.Equal(1, duplicate.ViewCount);

        var afterWindow = await recorder.RecordAsync(post.Id, "visitor-1", today, now.AddHours(2), TimeSpan.FromHours(1), CancellationToken.None);
        Assert.True(afterWindow.Counted);
        Assert.Equal(2, afterWindow.ViewCount);
    }
}
