import {
  Accordion,
  AccordionDetails,
  AccordionSummary,
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  FormControl,
  IconButton,
  InputAdornment,
  MenuItem,
  Pagination,
  Paper,
  Select,
  Skeleton,
  Stack,
  TextField,
  Tooltip,
  Typography,
  useTheme,
} from '@mui/material';
import BookmarkBorderRoundedIcon from '@mui/icons-material/BookmarkBorderRounded';
import BookmarkRoundedIcon from '@mui/icons-material/BookmarkRounded';
import CheckCircleOutlineRoundedIcon from '@mui/icons-material/CheckCircleOutlineRounded';
import ChevronLeftRoundedIcon from '@mui/icons-material/ChevronLeftRounded';
import ChevronRightRoundedIcon from '@mui/icons-material/ChevronRightRounded';
import ClearRoundedIcon from '@mui/icons-material/ClearRounded';
import EditNoteRoundedIcon from '@mui/icons-material/EditNoteRounded';
import ErrorOutlineRoundedIcon from '@mui/icons-material/ErrorOutlineRounded';
import ExpandMoreRoundedIcon from '@mui/icons-material/ExpandMoreRounded';
import OpenInNewRoundedIcon from '@mui/icons-material/OpenInNewRounded';
import SearchRoundedIcon from '@mui/icons-material/SearchRounded';
import { useCallback, useEffect, useMemo, useState, type MouseEvent } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import {
  ApiError,
  getCollectionByDate,
  getCollectionDates,
  patchRawItemFavorite,
} from '../api/client';
import { RawItemDetailDrawer } from '../components/RawItemDetailDrawer';
import { useSnackbar } from '../context/SnackbarContext';
import type { CollectionDateSummary, CollectionDetail, RawItem } from '../types/api';
import { formatTimestamp, parseSourceHealthList } from '../utils/format';

const PAGE_SIZE = 30;

export function RawMaterialsPage() {
  const { date } = useParams<{ date?: string }>();
  const navigate = useNavigate();
  const theme = useTheme();
  const isDark = theme.palette.mode === 'dark';
  const { showMessage } = useSnackbar();

  const [dates, setDates] = useState<CollectionDateSummary[]>([]);
  const [datesLoading, setDatesLoading] = useState(true);
  const [datesError, setDatesError] = useState<string | null>(null);

  const [detail, setDetail] = useState<CollectionDetail | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notFound, setNotFound] = useState(false);

  const [sourceFilter, setSourceFilter] = useState('');
  const [searchInput, setSearchInput] = useState('');
  const [debouncedQuery, setDebouncedQuery] = useState('');
  const [page, setPage] = useState(1);

  const [pendingIds, setPendingIds] = useState<Record<string, boolean>>({});
  const [selectedRaw, setSelectedRaw] = useState<RawItem | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    setDatesLoading(true);
    getCollectionDates(controller.signal)
      .then((res) => {
        const list = Array.isArray(res.dates) ? res.dates : [];
        setDates(list);
        setDatesError(null);
        if (!date && list.length > 0) {
          navigate(`/raw/${list[0].day}`, { replace: true });
        }
      })
      .catch((err) => {
        if (controller.signal.aborted) {
          return;
        }
        setDatesError(err instanceof Error ? err.message : '加载采集日期失败');
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setDatesLoading(false);
        }
      });
    return () => controller.abort();
  }, [date, navigate]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setDebouncedQuery(searchInput.trim());
      setPage(1);
    }, 260);
    return () => window.clearTimeout(timer);
  }, [searchInput]);

  useEffect(() => {
    setSourceFilter('');
    setSearchInput('');
    setDebouncedQuery('');
    setPage(1);
  }, [date]);

  const loadCollection = useCallback(
    (signal?: AbortSignal) => {
      if (!date) {
        return;
      }
      setLoading(true);
      setError(null);
      setNotFound(false);
      getCollectionByDate(
        date,
        {
          source: sourceFilter,
          q: debouncedQuery,
          page,
          limit: PAGE_SIZE,
        },
        signal,
      )
        .then((res) => {
          setDetail(res);
        })
        .catch((err) => {
          if (signal?.aborted) {
            return;
          }
          if (err instanceof ApiError && err.status === 404) {
            setNotFound(true);
            setDetail(null);
          } else {
            setError(err instanceof Error ? err.message : '加载原始素材失败');
          }
        })
        .finally(() => {
          if (!signal?.aborted) {
            setLoading(false);
          }
        });
    },
    [date, sourceFilter, debouncedQuery, page],
  );

  useEffect(() => {
    if (!date) {
      return;
    }
    const controller = new AbortController();
    loadCollection(controller.signal);
    return () => controller.abort();
  }, [date, loadCollection]);

  const currentDateIndex = useMemo(
    () => dates.findIndex((item) => item.day === date),
    [dates, date],
  );
  const prevDate =
    currentDateIndex >= 0 && currentDateIndex < dates.length - 1
      ? dates[currentDateIndex + 1].day
      : null;
  const nextDate =
    currentDateIndex > 0 ? dates[currentDateIndex - 1].day : null;

  const sourceHealthList = useMemo(
    () => parseSourceHealthList(detail?.sources, detail?.health_alerts),
    [detail?.sources, detail?.health_alerts],
  );

  const okSourceCount = useMemo(
    () => sourceHealthList.filter((item) => item.ok).length,
    [sourceHealthList],
  );
  const failedSourceCount = useMemo(
    () => sourceHealthList.filter((item) => !item.ok).length,
    [sourceHealthList],
  );

  const handleToggleFavorite = async (
    event: MouseEvent<HTMLButtonElement>,
    target: RawItem,
  ) => {
    event.stopPropagation();
    if (pendingIds[target.id]) {
      return;
    }
    const nextFav = !target.is_favorited;
    setPendingIds((prev) => ({ ...prev, [target.id]: true }));
    setDetail((prev) =>
      prev
        ? {
            ...prev,
            items: prev.items.map((item) =>
              item.id === target.id ? { ...item, is_favorited: nextFav } : item,
            ),
          }
        : prev,
    );

    try {
      const res = await patchRawItemFavorite(target.id, { is_favorited: nextFav });
      setDetail((prev) =>
        prev
          ? {
              ...prev,
              items: prev.items.map((item) =>
                item.id === target.id ? res.raw_item : item,
              ),
            }
          : prev,
      );
      showMessage(nextFav ? '已收藏原始素材' : '已取消收藏', 'success');
    } catch (err) {
      setDetail((prev) =>
        prev
          ? {
              ...prev,
              items: prev.items.map((item) =>
                item.id === target.id ? target : item,
              ),
            }
          : prev,
      );
      showMessage(err instanceof Error ? err.message : '更新收藏状态失败', 'error');
    } finally {
      setPendingIds((prev) => {
        const next = { ...prev };
        delete next[target.id];
        return next;
      });
    }
  };

  const handleRawUpdated = (updated: RawItem) => {
    setDetail((prev) =>
      prev
        ? {
            ...prev,
            items: prev.items.map((item) => (item.id === updated.id ? updated : item)),
          }
        : prev,
    );
    setSelectedRaw(updated);
  };

  if (datesError) {
    return <Alert severity="error">{datesError}</Alert>;
  }

  if (!datesLoading && dates.length === 0 && !date) {
    return (
      <Paper variant="outlined" sx={{ p: 4, textAlign: 'center', borderRadius: 3 }}>
        <Typography variant="h6" gutterBottom>
          暂无原始采集素材
        </Typography>
        <Typography variant="body2" color="text.secondary">
          尚未导入任何每日采集批次。
        </Typography>
      </Paper>
    );
  }

  const dateSelectValue = date && dates.some((item) => item.day === date) ? date : '';
  const items = detail?.items ?? [];
  const sourceCounts = detail?.source_counts ?? [];

  return (
    <Stack spacing={2.25}>
      <Paper variant="outlined" sx={{ p: { xs: 1.5, sm: 2 }, borderRadius: 3 }}>
        <Stack spacing={1.5}>
          <Stack direction="row" alignItems="center" justifyContent="space-between" spacing={1}>
            <Tooltip title={prevDate ? `前一天 (${prevDate})` : '没有更早的采集'}>
              <span>
                <IconButton
                  size="small"
                  disabled={!prevDate}
                  onClick={() => prevDate && navigate(`/raw/${prevDate}`)}
                  aria-label="前一天"
                  sx={{ border: `1px solid ${theme.palette.divider}` }}
                >
                  <ChevronLeftRoundedIcon fontSize="small" />
                </IconButton>
              </span>
            </Tooltip>

            <FormControl size="small" sx={{ flexGrow: 1, maxWidth: 380 }}>
              <Select
                value={dateSelectValue}
                displayEmpty
                onChange={(event) => {
                  const next = event.target.value;
                  if (next) {
                    navigate(`/raw/${next}`);
                  }
                }}
                renderValue={(selected) => {
                  const matched = dates.find((entry) => entry.day === selected);
                  if (!matched) {
                    return date || '选择采集日期';
                  }
                  return `${matched.day} · ${matched.entry_count} 条`;
                }}
              >
                {dates.map((entry) => (
                  <MenuItem key={entry.day} value={entry.day}>
                    <Stack
                      direction="row"
                      justifyContent="space-between"
                      alignItems="center"
                      spacing={1.5}
                      sx={{ width: '100%' }}
                    >
                      <Typography variant="body2" fontWeight={600}>
                        {entry.day}
                      </Typography>
                      <Stack direction="row" spacing={0.75} alignItems="center">
                        <Chip
                          label={`${entry.entry_count} 条`}
                          size="small"
                          sx={{ height: 20, fontSize: '0.72rem' }}
                        />
                        {entry.failed_sources > 0 && (
                          <Chip
                            label={`异常 ${entry.failed_sources}`}
                            size="small"
                            color="error"
                            variant="outlined"
                            sx={{ height: 20, fontSize: '0.72rem' }}
                          />
                        )}
                      </Stack>
                    </Stack>
                  </MenuItem>
                ))}
              </Select>
            </FormControl>

            <Tooltip title={nextDate ? `后一天 (${nextDate})` : '已是最新采集'}>
              <span>
                <IconButton
                  size="small"
                  disabled={!nextDate}
                  onClick={() => nextDate && navigate(`/raw/${nextDate}`)}
                  aria-label="后一天"
                  sx={{ border: `1px solid ${theme.palette.divider}` }}
                >
                  <ChevronRightRoundedIcon fontSize="small" />
                </IconButton>
              </span>
            </Tooltip>
          </Stack>

          {detail && (
            <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap alignItems="center">
              <Chip
                label={`总素材 ${detail.batch.entry_count} 条`}
                size="small"
                color="primary"
                variant="outlined"
                sx={{ fontSize: '0.75rem' }}
              />
              {detail.total !== detail.batch.entry_count && (
                <Chip
                  label={`筛选结果 ${detail.total} 条`}
                  size="small"
                  sx={{ fontSize: '0.75rem' }}
                />
              )}
              {detail.batch.collected_at && (
                <Typography variant="caption" color="text.secondary">
                  采集于 {formatTimestamp(detail.batch.collected_at)}
                </Typography>
              )}
            </Stack>
          )}

          <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1.25}>
            <FormControl size="small" sx={{ minWidth: { xs: '100%', sm: 220 } }}>
              <Select
                value={sourceFilter}
                displayEmpty
                onChange={(event) => {
                  setSourceFilter(event.target.value);
                  setPage(1);
                }}
              >
                <MenuItem value="">
                  全部来源{detail ? ` (${detail.batch.entry_count})` : ''}
                </MenuItem>
                {sourceCounts.map((entry) => (
                  <MenuItem key={entry.source} value={entry.source}>
                    {entry.source} ({entry.count})
                  </MenuItem>
                ))}
              </Select>
            </FormControl>

            <TextField
              size="small"
              fullWidth
              placeholder="搜索标题、正文、来源或 feed..."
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
          </Stack>
        </Stack>
      </Paper>

      {sourceHealthList.length > 0 && (
        <Accordion
          disableGutters
          elevation={0}
          defaultExpanded={failedSourceCount > 0}
          sx={{
            border: `1px solid ${theme.palette.divider}`,
            borderRadius: '12px !important',
            '&:before': { display: 'none' },
            bgcolor: 'background.paper',
          }}
        >
          <AccordionSummary expandIcon={<ExpandMoreRoundedIcon />}>
            <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap" useFlexGap>
              <Typography variant="subtitle2" fontWeight={700}>
                数据源健康状态
              </Typography>
              <Chip
                label={`正常 ${okSourceCount}`}
                size="small"
                color="success"
                variant="outlined"
                sx={{ height: 22, fontSize: '0.72rem' }}
              />
              {failedSourceCount > 0 && (
                <Chip
                  label={`异常 ${failedSourceCount}`}
                  size="small"
                  color="error"
                  sx={{ height: 22, fontSize: '0.72rem' }}
                />
              )}
            </Stack>
          </AccordionSummary>
          <AccordionDetails sx={{ pt: 0 }}>
            <Stack spacing={1}>
              {sourceHealthList.map((src) => (
                <Stack
                  key={src.name}
                  direction={{ xs: 'column', sm: 'row' }}
                  justifyContent="space-between"
                  alignItems={{ xs: 'flex-start', sm: 'center' }}
                  spacing={0.75}
                  sx={{
                    px: 1.5,
                    py: 1,
                    borderRadius: 2,
                    bgcolor: src.ok
                      ? isDark
                        ? 'rgba(110, 196, 152, 0.08)'
                        : 'rgba(44, 122, 91, 0.06)'
                      : isDark
                        ? 'rgba(244, 113, 116, 0.12)'
                        : 'rgba(211, 47, 47, 0.07)',
                  }}
                >
                  <Stack direction="row" spacing={1} alignItems="center">
                    {src.ok ? (
                      <CheckCircleOutlineRoundedIcon fontSize="small" color="success" />
                    ) : (
                      <ErrorOutlineRoundedIcon fontSize="small" color="error" />
                    )}
                    <Typography variant="body2" fontWeight={600}>
                      {src.name}
                    </Typography>
                    {src.count !== null && (
                      <Chip
                        label={`${src.count} 条`}
                        size="small"
                        variant="outlined"
                        sx={{ height: 20, fontSize: '0.7rem' }}
                      />
                    )}
                  </Stack>
                  {src.reason && (
                    <Typography
                      variant="caption"
                      color={src.ok ? 'text.secondary' : 'error.main'}
                      sx={{ wordBreak: 'break-word' }}
                    >
                      {src.reason}
                    </Typography>
                  )}
                </Stack>
              ))}
            </Stack>
          </AccordionDetails>
        </Accordion>
      )}

      {loading || (datesLoading && !detail) ? (
        <Stack spacing={1.25}>
          {[1, 2, 3, 4].map((placeholder) => (
            <Paper key={placeholder} variant="outlined" sx={{ p: 2, borderRadius: 3 }}>
              <Skeleton variant="text" width="30%" height={20} />
              <Skeleton variant="text" width="80%" height={26} sx={{ mt: 0.5 }} />
              <Skeleton variant="text" width="100%" height={18} sx={{ mt: 0.5 }} />
            </Paper>
          ))}
        </Stack>
      ) : notFound ? (
        <Paper variant="outlined" sx={{ p: 4, textAlign: 'center', borderRadius: 3 }}>
          <Typography variant="h6" gutterBottom>
            {date} 暂无原始素材
          </Typography>
          {dates.length > 0 && (
            <Button
              variant="contained"
              sx={{ mt: 1 }}
              onClick={() => navigate(`/raw/${dates[0].day}`)}
            >
              查看最新采集 ({dates[0].day})
            </Button>
          )}
        </Paper>
      ) : error ? (
        <Alert
          severity="error"
          action={
            <Button color="inherit" size="small" onClick={() => loadCollection()}>
              重试
            </Button>
          }
        >
          {error}
        </Alert>
      ) : items.length === 0 ? (
        <Paper variant="outlined" sx={{ p: 4, textAlign: 'center', borderRadius: 3 }}>
          <Typography variant="subtitle1" gutterBottom>
            没有匹配的原始素材
          </Typography>
          <Typography variant="body2" color="text.secondary">
            尝试切换来源或更换搜索关键词。
          </Typography>
        </Paper>
      ) : (
        <Stack spacing={1.25}>
          {items.map((item) => {
            const externalUrl = item.url || item.canonical_url;
            return (
              <Card
                key={item.id}
                onClick={() => setSelectedRaw(item)}
                sx={{
                  cursor: 'pointer',
                  borderColor: item.is_favorited
                    ? isDark
                      ? 'rgba(224, 169, 109, 0.38)'
                      : 'rgba(200, 109, 59, 0.35)'
                    : theme.palette.divider,
                  '&:hover': { borderColor: theme.palette.primary.main },
                }}
              >
                <CardContent sx={{ p: { xs: 1.75, sm: 2.25 }, '&:last-child': { pb: { xs: 1.75, sm: 2.25 } } }}>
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
                        {item.feed && (
                          <Chip
                            label={item.feed}
                            size="small"
                            sx={{ height: 21, fontSize: '0.72rem' }}
                          />
                        )}
                        {item.source && item.source !== item.feed && (
                          <Chip
                            label={item.source}
                            size="small"
                            variant="outlined"
                            sx={{ height: 21, fontSize: '0.72rem' }}
                          />
                        )}
                        {item.published_at && (
                          <Typography variant="caption" color="text.secondary">
                            {formatTimestamp(item.published_at)}
                          </Typography>
                        )}
                      </Stack>

                      <Typography
                        variant="subtitle1"
                        fontWeight={700}
                        sx={{ fontSize: { xs: '0.96rem', sm: '1rem' }, wordBreak: 'break-word' }}
                      >
                        {item.title || item.id}
                      </Typography>

                      {item.content && (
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
                          {item.content}
                        </Typography>
                      )}
                    </Box>

                    <Stack direction="row" spacing={0.25} sx={{ flexShrink: 0 }}>
                      {externalUrl && (
                        <Tooltip title="打开原文">
                          <IconButton
                            size="small"
                            component="a"
                            href={externalUrl}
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
                      <Tooltip title={item.is_favorited ? '取消收藏' : '收藏'}>
                        <span>
                          <IconButton
                            size="small"
                            disabled={Boolean(pendingIds[item.id])}
                            onClick={(event) => handleToggleFavorite(event, item)}
                            aria-label={item.is_favorited ? '取消收藏' : '收藏'}
                            sx={{
                              color: item.is_favorited ? 'secondary.main' : 'text.secondary',
                            }}
                          >
                            {item.is_favorited ? (
                              <BookmarkRoundedIcon fontSize="small" />
                            ) : (
                              <BookmarkBorderRoundedIcon fontSize="small" />
                            )}
                          </IconButton>
                        </span>
                      </Tooltip>
                    </Stack>
                  </Stack>

                  {item.user_note && (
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
                        {item.user_note}
                      </Typography>
                    </Box>
                  )}
                </CardContent>
              </Card>
            );
          })}
        </Stack>
      )}

      {detail && detail.total_pages > 1 && (
        <Box sx={{ display: 'flex', justifyContent: 'center', pt: 1 }}>
          <Pagination
            count={detail.total_pages}
            page={page}
            color="primary"
            shape="rounded"
            onChange={(_event, nextPage) => {
              setPage(nextPage);
              window.scrollTo({ top: 0, behavior: 'smooth' });
            }}
          />
        </Box>
      )}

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
