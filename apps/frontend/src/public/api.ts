import type {
  BootstrapDto,
  CategorySummaryDto,
  Paged,
  PostDetailDto,
  PostSummaryDto,
  PublicCustomPageDto,
  SearchResponseDto,
  SeriesDetailDto,
  SeriesSummaryDto,
  TagSummaryDto,
  ViewResult,
} from "../api/types";

export class PublicApiError extends Error {
  constructor(
    readonly status: number,
    readonly path: string,
    readonly code?: string,
  ) {
    super(`API ${path} responded ${status}`);
    this.name = "PublicApiError";
  }
}

export interface PublicPostQuery {
  page?: number;
  pageSize?: number;
  category?: string;
  tag?: string;
  series?: string;
}

function queryString(params: Record<string, string | number | boolean | undefined>): string {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== "") search.set(key, String(value));
  }
  const text = search.toString();
  return text ? `?${text}` : "";
}

function encodeSegments(slug: string): string {
  return slug
    .replace(/^\/+|\/+$/g, "")
    .split("/")
    .map(encodeURIComponent)
    .join("/");
}

async function requestJson<T>(
  path: string,
  init: { method?: string; allowNotFound?: boolean } = {},
): Promise<T | null> {
  const res = await fetch(`/api${path}`, {
    method: init.method ?? "GET",
    headers: { Accept: "application/json" },
    credentials: "same-origin",
  });
  if (res.status === 404 && init.allowNotFound) return null;
  if (!res.ok) {
    const problem = await res.json().catch(() => null);
    const code =
      problem && typeof problem.error === "string" ? problem.error : undefined;
    throw new PublicApiError(res.status, path, code);
  }
  return (await res.json()) as T;
}

export const publicApi = {
  getBootstrap: () => requestJson<BootstrapDto>("/site/bootstrap") as Promise<BootstrapDto>,

  getPosts: (q: PublicPostQuery = {}) =>
    requestJson<Paged<PostSummaryDto>>(`/posts${queryString({ ...q })}`) as Promise<
      Paged<PostSummaryDto>
    >,

  getPost: (slug: string, preview = false) =>
    requestJson<PostDetailDto>(
      `/posts/${encodeSegments(slug)}${preview ? "?preview=true" : ""}`,
      { allowNotFound: true },
    ),

  recordView: (slug: string) =>
    requestJson<ViewResult>(`/posts/${encodeSegments(slug)}/view`, {
      method: "POST",
      allowNotFound: true,
    }),

  getArchive: () =>
    requestJson<PostSummaryDto[]>("/archive") as Promise<PostSummaryDto[]>,

  getCategories: () =>
    requestJson<CategorySummaryDto[]>("/categories") as Promise<CategorySummaryDto[]>,

  getTags: () =>
    requestJson<TagSummaryDto[]>("/tags") as Promise<TagSummaryDto[]>,

  getSeries: () =>
    requestJson<SeriesSummaryDto[]>("/series") as Promise<SeriesSummaryDto[]>,

  getSeriesBySlug: (slug: string) =>
    requestJson<SeriesDetailDto>(`/series/${encodeSegments(slug)}`, {
      allowNotFound: true,
    }),

  getCustomPage: (slug: string) =>
    requestJson<PublicCustomPageDto>(`/pages/${encodeSegments(slug)}`, {
      allowNotFound: true,
    }),

  search: (q: string, page = 1, pageSize = 10) =>
    requestJson<SearchResponseDto>(
      `/search${queryString({ q, page, pageSize })}`,
    ) as Promise<SearchResponseDto>,
};
