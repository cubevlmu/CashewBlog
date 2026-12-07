using CashewBlog.Application.Common;
using CashewBlog.Application.Posts;
using CashewBlog.Application.Search;
using CashewBlog.Domain.Entities;
using CashewBlog.Infrastructure.Persistence;
using Microsoft.EntityFrameworkCore;

namespace CashewBlog.Infrastructure.Search;

/// <summary>
/// SQLite-compatible search over Published posts. Uses EF Core LIKE to filter candidates,
/// then ranks in memory with the same tier weights as PgSearchService.
/// </summary>
public sealed class SqliteSearchService(AppDbContext db) : ISearchService
{
    public async Task<SearchResultDto> SearchAsync(string? query, int? page, int? pageSize, CancellationToken ct)
    {
        var (p, size) = Paging.Normalize(page, pageSize, 10, 50);
        var terms = SearchTerms.Parse(query);
        var normalizedQuery = string.Join(' ', terms);
        if (terms.Count == 0)
        {
            return new SearchResultDto("", [], p, size, 0);
        }

        IQueryable<Post> candidates = db.Posts.AsNoTracking()
            .Where(x => x.Status == PostStatus.Published);

        foreach (var term in terms)
        {
            var pattern = $"%{SearchTerms.EscapeLike(term)}%";
            candidates = candidates.Where(x => EF.Functions.Like(x.SearchText, pattern, "\\"));
        }

        var rawRows = await candidates
            .Select(x => new
            {
                x.Id,
                x.Title,
                x.SearchText,
                x.PublishedAt,
                TagNames = x.PostTags.Select(pt => pt.Tag.Name).ToList(),
            })
            .ToListAsync(ct);

        if (rawRows.Count == 0)
        {
            return new SearchResultDto(normalizedQuery, [], p, size, 0);
        }

        var ranked = rawRows
            .Select(r =>
            {
                double score = 0;
                if (string.Equals(r.Title, normalizedQuery, StringComparison.OrdinalIgnoreCase))
                {
                    score += 100.0;
                }
                else if (r.Title.StartsWith(normalizedQuery, StringComparison.OrdinalIgnoreCase))
                {
                    score += 60.0;
                }
                else if (terms.All(t => r.Title.Contains(t, StringComparison.OrdinalIgnoreCase)))
                {
                    score += 40.0;
                }

                if (r.TagNames.Any(tag => terms.Any(t => tag.Contains(t, StringComparison.OrdinalIgnoreCase))))
                {
                    score += 20.0;
                }

                score += 10.0;
                if (r.PublishedAt is { } pub)
                {
                    score += pub.ToUnixTimeSeconds() / 1e11;
                }

                return (r.Id, r.SearchText, r.PublishedAt, Score: score);
            })
            .OrderByDescending(x => x.Score)
            .ThenByDescending(x => x.PublishedAt)
            .ToList();

        var total = ranked.Count;
        var pageHits = ranked.Skip((p - 1) * size).Take(size).ToList();
        if (pageHits.Count == 0)
        {
            return new SearchResultDto(normalizedQuery, [], p, size, total);
        }

        var ids = pageHits.Select(h => h.Id).ToList();
        var rows = await db.Posts.AsNoTracking()
            .Where(x => ids.Contains(x.Id) && x.Status == PostStatus.Published)
            .Select(PostProjections.Row)
            .ToListAsync(ct);

        var textById = pageHits.ToDictionary(h => h.Id, h => h.SearchText);
        var items = new List<SearchResultItem>(pageHits.Count);
        foreach (var hit in pageHits)
        {
            var row = rows.FirstOrDefault(r => r.Id == hit.Id);
            if (row is null)
            {
                continue;
            }

            var summary = row.ToSummary();
            var body = PostContentProcessor.BodyOf(textById.GetValueOrDefault(hit.Id, ""));
            var matchedTags = summary.Tags
                .Where(t => terms.Any(term => t.Name.Contains(term, StringComparison.OrdinalIgnoreCase)))
                .Select(t => t.Name)
                .ToList();
            items.Add(new SearchResultItem(
                summary.Id,
                summary.Slug,
                $"/posts/{Uri.EscapeDataString(summary.Slug)}",
                summary.Title,
                SnippetBuilder.Highlight(summary.Title, terms),
                SnippetBuilder.Build(body.Length > 0 ? body : summary.Description, terms),
                matchedTags,
                summary.Tags,
                summary.Category,
                summary.Cover,
                summary.PublishedAt,
                Math.Round(hit.Score, 4)));
        }

        return new SearchResultDto(normalizedQuery, items, p, size, total);
    }
}
