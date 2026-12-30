import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  Divider,
  FormControl,
  IconButton,
  InputAdornment,
  MenuItem,
  Paper,
  Select,
  Skeleton,
  Stack,
  TextField,
  Tooltip,
  Typography,
  useTheme,
} from '@mui/material';
import BookmarkRoundedIcon from '@mui/icons-material/BookmarkRounded';
import ClearRoundedIcon from '@mui/icons-material/ClearRounded';
import EditNoteRoundedIcon from '@mui/icons-material/EditNoteRounded';
import OpenInNewRoundedIcon from '@mui/icons-material/OpenInNewRounded';
import SearchRoundedIcon from '@mui/icons-material/SearchRounded';
import { useCallback, useEffect, useState, type MouseEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  getFavorites,
  patchRawItemFavorite,
  patchRecommendationFavorite,
} from '../api/client';
import { PlatformChip } from '../components/CategoryChip';
import { RawItemDetailDrawer } from '../components/RawItemDetailDrawer';
import { RecommendationCard } from '../components/RecommendationCard';
import { RecommendationDetailDrawer } from '../components/RecommendationDetailDrawer';
import { usePlatforms } from '../context/PlatformContext';
import { useSnackbar } from '../context/SnackbarContext';
import type {
  FavoritesPlatformFilter,
  FavoritesSort,
  RawItem,
  Recommendation,
} from '../types/api';

const PLATFORM_FILTERS: Array<{ value: FavoritesPlatformFilter; label: string }> = [
  { value: '', label: '全部' },
  { value: 'redbook', label: '小红书' },
  { value: 'wechat', label: '公众号' },
  { value: 'innovation', label: '创新灵感' },
  { value: 'raw', label: '原始素材' },
];

export function FavoritesPage() {
  const navigate = useNavigate();
  const theme = useTheme();
  const isDark = theme.palette.mode === 'dark';
  const { showMessage } = useSnackbar();
  const { adjustFavoriteCount } = usePlatforms();

  const [platformFilter, setPlatformFilter] = useState<FavoritesPlatformFilter>('');
  const [sortBy, setSortBy] = useState<FavoritesSort>('favorited_at');
  const [searchInput, setSearchInput] = useState('');
  const [debouncedQuery, setDebouncedQuery] = useState('');

  const [items, setItems] = useState<Recommendation[]>([]);
  const [rawItems, setRawItems] = useState<RawItem[]>([]);
  const [total, setTotal] = useState(0);
  const [rawTotal, setRawTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [pendingRecIds, setPendingRecIds] = useState<Record<number, boolean>>({});
  const [pendingRawIds, setPendingRawIds] = useState<Record<string, boolean>>({});
  const [selectedRec, setSelectedRec] = useState<Recommendation | null>(null);
  const [selectedRaw, setSelectedRaw] = useState<RawItem | null>(null);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setDebouncedQuery(searchInput.trim());
    }, 260);
    return () => window.clearTimeout(timer);
  }, [searchInput]);

  const loadFavorites = useCallback(
    (signal?: AbortSignal) => {
      setLoading(true);
      setError(null);
      getFavorites(
        {
          platform: platformFilter,
          q: debouncedQuery,
          sort: sortBy,
          limit: 100,
          offset: 0,
        },
        signal,
      )
        .then((res) => {
          setItems(Array.isArray(res.items) ? res.items : []);
          setRawItems(Array.isArray(res.raw_items) ? res.raw_items : []);
          setTotal(res.total ?? 0);
          setRawTotal(res.raw_total ?? 0);
        })
        .catch((err) => {
          if (signal?.aborted) {
            return;
          }
          setError(err instanceof Error ? err.message : '加载收藏列表失败');
        })
        .finally(() => {
          if (!signal?.aborted) {
            setLoading(false);
          }
        });
    },
    [platformFilter, debouncedQuery, sortBy],
  );

  useEffect(() => {
    const controller = new AbortController();
    loadFavorites(controller.signal);
    return () => controller.abort();
  }, [loadFavorites]);

  const handleUnstarRecommendation = async (target: Recommendation) => {
    if (pendingRecIds[target.id]) {
      return;
    }
    const previousItems = items;
    setPendingRecIds((prev) => ({ ...prev, [target.id]: true }));
    setItems((prev) => prev.filter((item) => item.id !== target.id));
    setTotal((prev) => Math.max(0, prev - 1));
    adjustFavoriteCount(target.platform, -1);

    try {
      await patchRecommendationFavorite(target.id, { is_favorited: false });
      showMessage('已取消收藏', 'success');
    } catch (err) {
      setItems(previousItems);
      setTotal((prev) => prev + 1);
      adjustFavoriteCount(target.platform, 1);
      showMessage(err instanceof Error ? err.message : '取消收藏失败', 'error');
    } finally {
      setPendingRecIds((prev) => {
        const next = { ...prev };
        delete next[target.id];
        return next;
      });
    }
  };

  const handleUnstarRawItem = async (
    event: MouseEvent<HTMLButtonElement>,
    target: RawItem,
  ) => {
    event.stopPropagation();
    if (pendingRawIds[target.id]) {
      return;
    }
    const previousRaw = rawItems;
    setPendingRawIds((prev) => ({ ...prev, [target.id]: true }));
    setRawItems((prev) => prev.filter((item) => item.id !== target.id));
    setRawTotal((prev) => Math.max(0, prev - 1));

    try {
      await patchRawItemFavorite(target.id, { is_favorited: false });
      showMessage('已取消收藏原始素材', 'success');
    } catch (err) {
      setRawItems(previousRaw);
      setRawTotal((prev) => prev + 1);
      showMessage(err instanceof Error ? err.message : '取消收藏失败', 'error');
    } finally {
      setPendingRawIds((prev) => {
        const next = { ...prev };
        delete next[target.id];
        return next;
      });
    }
  };

  const handleRecUpdated = (updated: Recommendation) => {
    if (!updated.is_favorited) {
      setItems((prev) => prev.filter((item) => item.id !== updated.id));
      setTotal((prev) => Math.max(0, prev - 1));
      setSelectedRec(null);
      return;
    }
    setItems((prev) => prev.map((item) => (item.id === updated.id ? updated : item)));
    setSelectedRec(updated);
  };

  const handleRawUpdated = (updated: RawItem) => {
    if (!updated.is_favorited) {
      setRawItems((prev) => prev.filter((item) => item.id !== updated.id));
      setRawTotal((prev) => Math.max(0, prev - 1));
      setSelectedRaw(null);
      return;
    }
    setRawItems((prev) => prev.map((item) => (item.id === updated.id ? updated : item)));
    setSelectedRaw(updated);
  };

  const showingRawOnly = platformFilter === 'raw';
  const showingRecommendations = !showingRawOnly;
  const hasAnyResults =
    (showingRecommendations && items.length > 0) || rawItems.length > 0;

  return (
    <Stack spacing={2.25}>
      <Paper variant="outlined" sx={{ p: { xs: 1.5, sm: 2 }, borderRadius: 3 }}>
        <Stack spacing={1.5}>
          <Stack direction="row" spacing={0.85} flexWrap="wrap" useFlexGap>
            {PLATFORM_FILTERS.map((opt) => {
              const active = platformFilter === opt.value;
              return (
                <Chip
                  key={opt.value || 'all'}
                  label={opt.label}
                  clickable
                  color={active ? 'primary' : 'default'}
                  variant={active ? 'filled' : 'outlined'}
                  onClick={() => setPlatformFilter(opt.value)}
                />
              );
            })}
          </Stack>

          <Stack
            direction={{ xs: 'column', sm: 'row' }}
            spacing={1.25}
            alignItems={{ xs: 'stretch', sm: 'center' }}
          >
            <TextField
              size="small"
              fullWidth
              placeholder="搜索已收藏的标题、摘要、笔记..."
              value={searchInput}
              onChange={(event) => setSearchInput(event.target.value)}
              slotProps={{
                input: {
                  startAdornment: (
                    <InputAdornment position="start">
                      <SearchRoundedIcon fontSize="small" color="action" />
                    </InputAdornment>
                  ),
                  endAdornment: searchInput ? (
                    <InputAdornment position="end">
                      <IconButton
                        size="small"
                        onClick={() => setSearchInput('')}
                        aria-label="清空搜索"
                      >
                        <ClearRoundedIcon fontSize="small" />
                      </IconButton>
                    </InputAdornment>
                  ) : undefined,
                },
              }}
            />

            <FormControl size="small" sx={{ minWidth: 155 }}>
              <Select
                value={sortBy}
                onChange={(event) => setSortBy(event.target.value as FavoritesSort)}
              >
                <MenuItem value="favorited_at">按收藏时间</MenuItem>
                <MenuItem value="report_date">按报告日期</MenuItem>
              </Select>
            </FormControl>
          </Stack>

          {!loading && (
            <Stack direction="row" spacing={1} alignItems="center">
              {showingRecommendations && (
                <Typography variant="caption" color="text.secondary">
                  选题收藏 {total} 条
                </Typography>
              )}
              {(platformFilter === '' || showingRawOnly) && rawTotal > 0 && (
                <Typography variant="caption" color="text.secondary">
                  {showingRecommendations ? '· ' : ''}原始素材收藏 {rawTotal} 条
                </Typography>
              )}
            </Stack>
          )}
        </Stack>
      </Paper>

      {loading ? (
        <Stack spacing={1.5}>
          {[1, 2, 3].map((placeholder) => (
            <Paper key={placeholder} variant="outlined" sx={{ p: 2.5, borderRadius: 3 }}>
              <Skeleton variant="text" width="35%" height={24} />
              <Skeleton variant="text" width="80%" height={28} sx={{ mt: 0.5 }} />
              <Skeleton variant="text" width="100%" height={20} sx={{ mt: 0.5 }} />
            </Paper>
          ))}
        </Stack>
      ) : error ? (
        <Alert
          severity="error"
          action={
            <Button color="inherit" size="small" onClick={() => loadFavorites()}>
              重试
            </Button>
          }
        >
          {error}
        </Alert>
      ) : !hasAnyResults ? (
        <Paper variant="outlined" sx={{ p: 4, textAlign: 'center', borderRadius: 3 }}>
          <Typography variant="subtitle1" gutterBottom>
            暂无收藏内容
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {debouncedQuery
              ? '没有找到匹配该关键词的收藏记录。'
              : '在每日选题或原始素材中点击收藏按钮，即可在这里统一整理和写笔记。'}
          </Typography>
        </Paper>
      ) : (
        <Stack spacing={2.5}>
          {showingRecommendations && items.length > 0 && (
            <Stack spacing={1.5}>
              {items.map((item) => (
                <RecommendationCard
                  key={item.id}
                  item={item}
                  showPlatformMeta
                  onJumpToReport={(platform, reportDate) =>
                    navigate(`/p/${platform}/${reportDate}`)
                  }
                  onOpen={(rec) => setSelectedRec(rec)}
                  onToggleFavorite={handleUnstarRecommendation}
                  favoritePending={Boolean(pendingRecIds[item.id])}
                />
              ))}
            </Stack>
          )}

          {(platformFilter === '' || showingRawOnly) && rawItems.length > 0 && (
            <Stack spacing={1.5}>
              {showingRecommendations && items.length > 0 && <Divider />}
              <Typography variant="subtitle2" fontWeight={700} color="text.secondary">
                收藏的原始素材 ({rawTotal})
              </Typography>
              {rawItems.map((raw) => {
                const targetUrl = raw.url || raw.canonical_url;
                return (
                  <Card
                    key={raw.id}
                    onClick={() => setSelectedRaw(raw)}
                    sx={{
                      cursor: 'pointer',
                      '&:hover': { borderColor: theme.palette.primary.main },
                    }}
                  >
                    <CardContent sx={{ p: { xs: 2, sm: 2.25 }, '&:last-child': { pb: { xs: 2, sm: 2.25 } } }}>
                      <Stack
                        direction="row"
                        justifyContent="space-between"
                        alignItems="flex-start"
                        spacing={1.25}
                      >
                        <Box sx={{ minWidth: 0, flexGrow: 1 }}>
                          <Stack
                            direction="row"
                            spacing={0.75}
                            alignItems="center"
                            flexWrap="wrap"
                            useFlexGap
                            sx={{ mb: 0.75 }}
                          >
                            <PlatformChip platform="raw" />
                            {raw.day && (
                              <Chip
                                label={raw.day}
                                size="small"
                                variant="outlined"
                                onClick={(event) => {
                                  event.stopPropagation();
                                  navigate(`/raw/${raw.day}`);
                                }}
                                sx={{ height: 22, fontSize: '0.72rem' }}
                              />
                            )}
                            {raw.feed && (
                              <Chip
                                label={raw.feed}
                                size="small"
                                variant="outlined"
                                sx={{ height: 22, fontSize: '0.72rem' }}
                              />
                            )}
                          </Stack>
                          <Typography variant="subtitle1" fontWeight={700} sx={{ wordBreak: 'break-word' }}>
                            {raw.title || raw.id}
                          </Typography>
                          {raw.content && (
                            <Typography
                              variant="body2"
                              color="text.secondary"
                              sx={{
                                mt: 0.5,
                                display: '-webkit-box',
                                WebkitLineClamp: 2,
                                WebkitBoxOrient: 'vertical',
                                overflow: 'hidden',
                              }}
                            >
                              {raw.content}
                            </Typography>
                          )}
                        </Box>

                        <Stack direction="row" spacing={0.25}>
                          {targetUrl && (
                            <Tooltip title="打开原文">
                              <IconButton
                                size="small"
                                component="a"
                                href={targetUrl}
                                target="_blank"
                                rel="noopener noreferrer"
                                onClick={(event: MouseEvent<HTMLAnchorElement>) =>
                                  event.stopPropagation()
                                }
                              >
                                <OpenInNewRoundedIcon fontSize="small" />
                              </IconButton>
                            </Tooltip>
                          )}
                          <Tooltip title="取消收藏">
                            <span>
                              <IconButton
                                size="small"
                                color="secondary"
                                disabled={Boolean(pendingRawIds[raw.id])}
                                onClick={(event) => handleUnstarRawItem(event, raw)}
                                aria-label="取消收藏"
                              >
                                <BookmarkRoundedIcon fontSize="small" />
                              </IconButton>
                            </span>
                          </Tooltip>
                        </Stack>
                      </Stack>

                      {raw.user_note && (
                        <Box
                          sx={{
                            mt: 1.25,
                            px: 1.5,
                            py: 0.85,
                            borderRadius: 1.5,
                            bgcolor: isDark
                              ? 'rgba(224, 169, 109, 0.1)'
                              : 'rgba(200, 109, 59, 0.08)',
                            borderLeft: `3px solid ${theme.palette.secondary.main}`,
                            display: 'flex',
                            alignItems: 'flex-start',
                            gap: 0.75,
                          }}
                        >
                          <EditNoteRoundedIcon
                            sx={{ fontSize: 18, color: 'secondary.main', mt: '1px', flexShrink: 0 }}
                          />
                          <Typography variant="body2" sx={{ fontSize: '0.82rem', whiteSpace: 'pre-line' }}>
                            {raw.user_note}
                          </Typography>
                        </Box>
                      )}
                    </CardContent>
                  </Card>
                );
              })}
            </Stack>
          )}
        </Stack>
      )}

      <RecommendationDetailDrawer
        open={Boolean(selectedRec)}
        recommendationId={selectedRec?.id ?? null}
        initialItem={selectedRec}
        onClose={() => setSelectedRec(null)}
        onUpdated={handleRecUpdated}
        onJumpToReport={(platform, reportDate) => navigate(`/p/${platform}/${reportDate}`)}
      />

      <RawItemDetailDrawer
        open={Boolean(selectedRaw)}
        rawItemId={selectedRaw?.id ?? null}
        initialItem={selectedRaw}
        onClose={() => setSelectedRaw(null)}
        onUpdated={handleRawUpdated}
      />
    </Stack>
  );
}
