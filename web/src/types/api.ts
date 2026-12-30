export type PlatformKey = 'redbook' | 'wechat' | 'innovation';

export interface PlatformSummary {
  platform: PlatformKey | string;
  display_name: string;
  latest_date: string;
  total_reports: number;
  total_recommendations: number;
  favorite_count: number;
  unreviewed_count: number;
}

export interface PlatformsResponse {
  platforms: PlatformSummary[];
}

export interface ReportDateSummary {
  report_date: string;
  review_date: string;
  report_id: string;
  run_id: string;
  item_count: number;
  favorite_count: number;
  scope_count: number;
  is_reviewed: boolean;
  reviewed_at: string;
}

export interface PlatformDatesResponse {
  platform: string;
  display_name: string;
  dates: ReportDateSummary[];
}

export interface SourceRef {
  source: string;
  url: string;
  aliases?: string[];
}

export type AccessBlockedItem = Record<string, unknown>;
export type SourceHealthRecord = Record<string, unknown>;
export type HealthAlertRecord = Record<string, unknown>;

export interface Report {
  report_id: string;
  platform: PlatformKey | string;
  display_name: string;
  report_date: string;
  review_date: string;
  run_id: string;
  collection_date: string;
  collection_batch_id: string;
  item_count: number;
  scope_count: number;
  deferred_count: number;
  read_count: number;
  access_blocked: AccessBlockedItem[];
  sources: SourceHealthRecord[];
  is_reviewed: boolean;
  reviewed_at: string;
  created_at: string;
}

export interface ReportReviewResponse {
  platform: string;
  report_date: string;
  is_reviewed: boolean;
  reviewed_at: string;
}

export interface Recommendation {
  id: number;
  report_id: string;
  platform: PlatformKey | string;
  display_name: string;
  report_date: string;
  number: number;
  title: string;
  proposed_title: string;
  category: string;
  topic_key: string;
  summary: string;
  why_now: string;
  angle: string;
  caveat: string;
  url: string;
  sources: SourceRef[];
  candidate_ids: string[];
  is_favorited: boolean;
  favorited_at: string;
  user_note: string;
  created_at: string;
}

export interface ReportDetail {
  report: Report;
  recommendations: Recommendation[];
  access_blocked: AccessBlockedItem[];
  sources: SourceHealthRecord[];
}

export interface RawItem {
  id: string;
  batch_id: string;
  day: string;
  source: string;
  feed: string;
  title: string;
  url: string;
  canonical_url: string;
  published_at: string;
  content: string;
  raw_content?: string;
  signal: string;
  status_at_collection: string;
  innovation_eligible: boolean;
  miniflux_entry_id?: number | null;
  is_favorited: boolean;
  favorited_at: string;
  user_note: string;
}

export interface RecommendationDetail {
  recommendation: Recommendation;
  raw_items: RawItem[];
}

export interface RecommendationFavoriteResponse {
  recommendation: Recommendation;
}

export interface RawItemResponse {
  raw_item: RawItem;
}

export interface FavoriteUpdatePayload {
  is_favorited?: boolean;
  user_note?: string;
}

export type FavoritesSort = 'favorited_at' | 'report_date';
export type FavoritesPlatformFilter = '' | PlatformKey | 'raw';

export interface FavoritesResult {
  items: Recommendation[];
  total: number;
  limit: number;
  offset: number;
  raw_items: RawItem[];
  raw_total: number;
}

export interface CollectionBatch {
  batch_id: string;
  day: string;
  review_date: string;
  collected_at: string;
  status: string;
  entry_count: number;
  sources: SourceHealthRecord[];
  health_alerts: HealthAlertRecord[];
  created_at: string;
}

export interface CollectionDateSummary {
  day: string;
  review_date: string;
  batch_id: string;
  collected_at: string;
  status: string;
  entry_count: number;
  ok_sources: number;
  failed_sources: number;
}

export interface CollectionDatesResponse {
  dates: CollectionDateSummary[];
}

export interface SourceCount {
  source: string;
  count: number;
}

export interface CollectionDetail {
  batch: CollectionBatch;
  sources: SourceHealthRecord[];
  health_alerts: HealthAlertRecord[];
  source_counts: SourceCount[];
  items: RawItem[];
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}
