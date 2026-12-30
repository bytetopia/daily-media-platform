import type {
  CollectionDatesResponse,
  CollectionDetail,
  FavoritesPlatformFilter,
  FavoritesResult,
  FavoritesSort,
  FavoriteUpdatePayload,
  PlatformDatesResponse,
  PlatformsResponse,
  RawItemResponse,
  RecommendationDetail,
  RecommendationFavoriteResponse,
  ReportDetail,
  ReportReviewResponse,
} from '../types/api';

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

async function requestJSON<T>(url: string, init?: RequestInit): Promise<T> {
  const response = await fetch(url, {
    ...init,
    headers: {
      Accept: 'application/json',
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
      ...init?.headers,
    },
  });

  let body: unknown = null;
  const contentType = response.headers.get('content-type') ?? '';
  if (contentType.includes('application/json')) {
    body = await response.json();
  } else {
    const text = await response.text();
    body = text ? { error: text } : null;
  }

  if (!response.ok) {
    const message =
      typeof body === 'object' &&
      body !== null &&
      'error' in body &&
      typeof (body as { error?: unknown }).error === 'string'
        ? (body as { error: string }).error
        : `请求失败 (${response.status})`;
    throw new ApiError(response.status, message);
  }

  return body as T;
}

export function getPlatforms(signal?: AbortSignal): Promise<PlatformsResponse> {
  return requestJSON<PlatformsResponse>('/api/platforms', { signal });
}

export function getPlatformDates(
  platform: string,
  signal?: AbortSignal,
): Promise<PlatformDatesResponse> {
  return requestJSON<PlatformDatesResponse>(
    `/api/platforms/${encodeURIComponent(platform)}/dates`,
    { signal },
  );
}

export function getReport(
  platform: string,
  date: string,
  signal?: AbortSignal,
): Promise<ReportDetail> {
  return requestJSON<ReportDetail>(
    `/api/platforms/${encodeURIComponent(platform)}/reports/${encodeURIComponent(date)}`,
    { signal },
  );
}

export function updateReportReview(
  platform: string,
  date: string,
  isReviewed: boolean,
): Promise<ReportReviewResponse> {
  return requestJSON<ReportReviewResponse>(
    `/api/platforms/${encodeURIComponent(platform)}/reports/${encodeURIComponent(date)}/review`,
    {
      method: 'PATCH',
      body: JSON.stringify({ is_reviewed: isReviewed }),
    },
  );
}

export function getRecommendation(
  id: number,
  signal?: AbortSignal,
): Promise<RecommendationDetail> {
  return requestJSON<RecommendationDetail>(`/api/recommendations/${id}`, { signal });
}

export function patchRecommendationFavorite(
  id: number,
  payload: FavoriteUpdatePayload,
): Promise<RecommendationFavoriteResponse> {
  return requestJSON<RecommendationFavoriteResponse>(`/api/recommendations/${id}/favorite`, {
    method: 'PATCH',
    body: JSON.stringify(payload),
  });
}

export interface FavoritesQueryParams {
  platform?: FavoritesPlatformFilter;
  q?: string;
  sort?: FavoritesSort;
  limit?: number;
  offset?: number;
}

export function getFavorites(
  params: FavoritesQueryParams,
  signal?: AbortSignal,
): Promise<FavoritesResult> {
  const search = new URLSearchParams();
  if (params.platform) {
    search.set('platform', params.platform);
  }
  if (params.q && params.q.trim()) {
    search.set('q', params.q.trim());
  }
  if (params.sort) {
    search.set('sort', params.sort);
  }
  if (typeof params.limit === 'number') {
    search.set('limit', String(params.limit));
  }
  if (typeof params.offset === 'number') {
    search.set('offset', String(params.offset));
  }
  const qs = search.toString();
  return requestJSON<FavoritesResult>(`/api/favorites${qs ? `?${qs}` : ''}`, { signal });
}

export function getCollectionDates(signal?: AbortSignal): Promise<CollectionDatesResponse> {
  return requestJSON<CollectionDatesResponse>('/api/collections/dates', { signal });
}

export interface CollectionQueryParams {
  source?: string;
  q?: string;
  page?: number;
  limit?: number;
}

export function getCollectionByDate(
  date: string,
  params: CollectionQueryParams = {},
  signal?: AbortSignal,
): Promise<CollectionDetail> {
  const search = new URLSearchParams();
  if (params.source) {
    search.set('source', params.source);
  }
  if (params.q && params.q.trim()) {
    search.set('q', params.q.trim());
  }
  if (typeof params.page === 'number') {
    search.set('page', String(params.page));
  }
  if (typeof params.limit === 'number') {
    search.set('limit', String(params.limit));
  }
  const qs = search.toString();
  return requestJSON<CollectionDetail>(
    `/api/collections/${encodeURIComponent(date)}${qs ? `?${qs}` : ''}`,
    { signal },
  );
}

export function getRawItem(id: string, signal?: AbortSignal): Promise<RawItemResponse> {
  return requestJSON<RawItemResponse>(`/api/raw-items/${encodeURIComponent(id)}`, { signal });
}

export function patchRawItemFavorite(
  id: string,
  payload: FavoriteUpdatePayload,
): Promise<RawItemResponse> {
  return requestJSON<RawItemResponse>(`/api/raw-items/${encodeURIComponent(id)}/favorite`, {
    method: 'PATCH',
    body: JSON.stringify(payload),
  });
}
