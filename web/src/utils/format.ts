import type {
  AccessBlockedItem,
  HealthAlertRecord,
  PlatformKey,
  Recommendation,
  SourceHealthRecord,
  SourceRef,
} from '../types/api';

export const PLATFORM_SHORT_LABELS: Record<PlatformKey, string> = {
  redbook: '小红书',
  wechat: '公众号',
  innovation: '创新灵感',
};

export const PLATFORM_FULL_LABELS: Record<PlatformKey, string> = {
  redbook: '小红书短图文',
  wechat: '一只技术宅公众号',
  innovation: '产品创新灵感',
};

export function isValidPlatform(value: string | undefined): value is PlatformKey {
  return value === 'redbook' || value === 'wechat' || value === 'innovation';
}

export function getPlatformShortLabel(platform: string): string {
  if (isValidPlatform(platform)) {
    return PLATFORM_SHORT_LABELS[platform];
  }
  if (platform === 'raw') {
    return '原始素材';
  }
  return platform;
}

export function getPlatformFullLabel(platform: string, fallback?: string): string {
  if (fallback && fallback.trim()) {
    return fallback;
  }
  if (isValidPlatform(platform)) {
    return PLATFORM_FULL_LABELS[platform];
  }
  return platform;
}

export function getPrimaryTitle(rec: Pick<Recommendation, 'proposed_title' | 'title'>): string {
  return rec.proposed_title?.trim() || rec.title?.trim() || '未命名选题';
}

export function getSecondaryTitle(rec: Pick<Recommendation, 'proposed_title' | 'title'>): string | null {
  const proposed = rec.proposed_title?.trim() ?? '';
  const original = rec.title?.trim() ?? '';
  if (proposed && original && proposed !== original) {
    return original;
  }
  return null;
}

export function extractDomain(rawUrl: string): string {
  try {
    const parsed = new URL(rawUrl);
    return parsed.hostname.replace(/^www\./, '');
  } catch {
    return rawUrl;
  }
}

export interface ResolvedSourceLink {
  label: string;
  url: string;
}

export function resolveRecommendationSources(
  rec: Pick<Recommendation, 'sources' | 'url'>,
): ResolvedSourceLink[] {
  const seenUrls = new Set<string>();
  const result: ResolvedSourceLink[] = [];

  const appendLink = (rawLabel: string | undefined, rawUrl: string | undefined) => {
    const trimmedUrl = (rawUrl ?? '').trim();
    const trimmedLabel = (rawLabel ?? '').trim();
    if (!trimmedUrl && !trimmedLabel) {
      return;
    }
    if (trimmedUrl) {
      if (seenUrls.has(trimmedUrl)) {
        return;
      }
      seenUrls.add(trimmedUrl);
    }
    result.push({
      label: trimmedLabel || (trimmedUrl ? extractDomain(trimmedUrl) : '来源'),
      url: trimmedUrl,
    });
  };

  const sources: SourceRef[] = Array.isArray(rec.sources) ? rec.sources : [];
  for (const src of sources) {
    appendLink(src.source, src.url);
  }
  if (rec.url && !seenUrls.has(rec.url.trim())) {
    appendLink('', rec.url);
  }

  return result;
}

export function formatTimestamp(value: string): string {
  if (!value) {
    return '';
  }
  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) {
    return value;
  }
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(parsed);
}

export function stripHtmlToText(html: string): string {
  if (!html) {
    return '';
  }
  return html
    .replace(/<br\s*\/?>/gi, '\n')
    .replace(/<\/(p|div|li|h[1-6]|blockquote)>/gi, '\n\n')
    .replace(/<[^>]+>/g, '')
    .replace(/&nbsp;/gi, ' ')
    .replace(/&amp;/gi, '&')
    .replace(/&lt;/gi, '<')
    .replace(/&gt;/gi, '>')
    .replace(/&quot;/gi, '"')
    .replace(/&#39;/gi, "'")
    .replace(/\n{3,}/g, '\n\n')
    .trim();
}

function readStringField(record: Record<string, unknown>, keys: string[]): string {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === 'string' && value.trim()) {
      return value.trim();
    }
    if (typeof value === 'number') {
      return String(value);
    }
  }
  return '';
}

export interface ParsedBlockedItem {
  id: string;
  title: string;
  link: string;
  blocker: string;
  rssSummary: string;
  source: string;
}

export function parseAccessBlockedItem(item: AccessBlockedItem, index: number): ParsedBlockedItem {
  return {
    id: readStringField(item, ['id', 'entry_id']) || `blocked-${index}`,
    title: readStringField(item, ['title', 'name']) || '未命名线索',
    link: readStringField(item, ['url', 'link', 'canonical_url']),
    blocker: readStringField(item, ['blocker', 'reason', 'error', 'status']),
    rssSummary: readStringField(item, ['rss_summary', 'summary', 'excerpt', 'snippet']),
    source: readStringField(item, ['source', 'feed']),
  };
}

export interface ParsedSourceHealth {
  name: string;
  ok: boolean;
  count: number | null;
  reason: string;
}

export function parseSourceHealthList(
  sources: SourceHealthRecord[] | undefined,
  alerts: HealthAlertRecord[] | undefined,
): ParsedSourceHealth[] {
  const alertReasons = new Map<string, string>();
  for (const alert of alerts ?? []) {
    const sourceName = readStringField(alert, ['source', 'name', 'feed']);
    const reason = readStringField(alert, ['reason', 'error', 'message', 'detail']);
    if (sourceName && reason) {
      alertReasons.set(sourceName, reason);
    }
  }

  const items: ParsedSourceHealth[] = [];
  const seen = new Set<string>();

  for (const record of sources ?? []) {
    const name = readStringField(record, ['source', 'name', 'feed']) || '未知来源';
    const okValue = record.ok;
    const ok = typeof okValue === 'boolean' ? okValue : record.status !== 'error' && record.status !== 'failed';
    const countValue = record.count ?? record.entry_count ?? record.items;
    const count = typeof countValue === 'number' ? countValue : null;
    const reason =
      readStringField(record, ['error', 'reason', 'message', 'blocker']) ||
      alertReasons.get(name) ||
      '';
    items.push({ name, ok, count, reason });
    seen.add(name);
  }

  for (const [name, reason] of alertReasons.entries()) {
    if (!seen.has(name)) {
      items.push({ name, ok: false, count: null, reason });
    }
  }

  return items.sort((left, right) => {
    if (left.ok !== right.ok) {
      return left.ok ? 1 : -1;
    }
    return left.name.localeCompare(right.name);
  });
}
