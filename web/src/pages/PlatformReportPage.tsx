import {
  Accordion,
  AccordionDetails,
  AccordionSummary,
  Alert,
  Box,
  Button,
  Chip,
  IconButton,
  InputAdornment,
  Link,
  Paper,
  Skeleton,
  Stack,
  TextField,
  Tooltip,
  Typography,
  useTheme,
} from '@mui/material';
import BookmarkBorderRoundedIcon from '@mui/icons-material/BookmarkBorderRounded';
import BookmarkRoundedIcon from '@mui/icons-material/BookmarkRounded';
import CalendarMonthRoundedIcon from '@mui/icons-material/CalendarMonthRounded';
import CheckCircleOutlineRoundedIcon from '@mui/icons-material/CheckCircleOutlineRounded';
import CheckCircleRoundedIcon from '@mui/icons-material/CheckCircleRounded';
import ChevronLeftRoundedIcon from '@mui/icons-material/ChevronLeftRounded';
import ChevronRightRoundedIcon from '@mui/icons-material/ChevronRightRounded';
import ClearRoundedIcon from '@mui/icons-material/ClearRounded';
import ExpandMoreRoundedIcon from '@mui/icons-material/ExpandMoreRounded';
import OpenInNewRoundedIcon from '@mui/icons-material/OpenInNewRounded';
import SearchRoundedIcon from '@mui/icons-material/SearchRounded';
import { useCallback, useEffect, useMemo, useState, type MouseEvent } from 'react';
import { Navigate, useNavigate, useParams } from 'react-router-dom';
import {
  ApiError,
  getPlatformDates,
  getReport,
  patchRecommendationFavorite,
  updateReportReview,
} from '../api/client';
import { RecommendationCard } from '../components/RecommendationCard';
import { RecommendationDetailDrawer } from '../components/RecommendationDetailDrawer';
import { ReportCalendarPicker } from '../components/ReportCalendarPicker';
import { usePlatforms } from '../context/PlatformContext';
import { useSnackbar } from '../context/SnackbarContext';
import type { Recommendation, ReportDateSummary, ReportDetail } from '../types/api';
import {
  getPlatformFullLabel,
  isValidPlatform,
  parseAccessBlockedItem,
} from '../utils/format';

export function PlatformReportPage() {
  const { platform, date } = useParams<{ platform: string; date: string }>();
  const navigate = useNavigate();
  const theme = useTheme();
  const { showMessage } = useSnackbar();
  const { adjustFavoriteCount, adjustUnreviewedCount } = usePlatforms();

  const [dates, setDates] = useState<ReportDateSummary[]>([]);
  const [reportDetail, setReportDetail] = useState<ReportDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [notFound, setNotFound] = useState(false);

  const [onlyFavorited, setOnlyFavorited] = useState(false);
  const [keyword, setKeyword] = useState('');
  const [pendingIds, setPendingIds] = useState<Record<number, boolean>>({});
  const [reviewPending, setReviewPending] = useState(false);
  const [calendarAnchorEl, setCalendarAnchorEl] = useState<HTMLElement | null>(null);
  const [selectedRec, setSelectedRec] = useState<Recommendation | null>(null);

  const validPlatform = isValidPlatform(platform);

  useEffect(() => {
    if (!validPlatform || !platform) {
      return;
    }
    const controller = new AbortController();
    getPlatformDates(platform, controller.signal)
      .then((res) => {
        setDates(Array.isArray(res.dates) ? res.dates : []);
      })
      .catch(() => {
        if (!controller.signal.aborted) {
          setDates([]);
        }
      });
    return () => controller.abort();
  }, [platform, validPlatform]);

  const fetchReport = useCallback(
    (signal?: AbortSignal) => {
      if (!validPlatform || !platform || !date) {
        return;
      }
      setLoading(true);
      setError(null);
      setNotFound(false);
      getReport(platform, date, signal)
        .then((detail) => {
          setReportDetail(detail);
          setDates((prev) =>
            prev.map((entry) =>
              entry.report_date === detail.report.report_date
                ? {
                    ...entry,
                    is_reviewed: detail.report.is_reviewed,
                    reviewed_at: detail.report.reviewed_at,
                  }
                : entry,
            ),
          );
        })
        .catch((err) => {
          if (signal?.aborted) {
            return;
          }
          if (err instanceof ApiError && err.status === 404) {
            setNotFound(true);
            setReportDetail(null);
          } else {
            setError(err instanceof Error ? err.message : '加载日报失败');
          }
        })
        .finally(() => {
          if (!signal?.aborted) {
            setLoading(false);
          }
        });
    },
    [platform, date, validPlatform],
  );

  useEffect(() => {
    setOnlyFavorited(false);
    setKeyword('');
    setCalendarAnchorEl(null);
    const controller = new AbortController();
    fetchReport(controller.signal);
    return () => controller.abort();
  }, [fetchReport]);

  const currentDateIndex = useMemo(
    () => dates.findIndex((item) => item.report_date === date),
    [dates, date],
  );

  const prevDate =
    currentDateIndex >= 0 && currentDateIndex < dates.length - 1
      ? dates[currentDateIndex + 1].report_date
      : null;
  const nextDate =
    currentDateIndex > 0 ? dates[currentDateIndex - 1].report_date : null;

  const recommendations = reportDetail?.recommendations ?? [];

  const favoritedCount = useMemo(
    () => recommendations.filter((item) => item.is_favorited).length,
    [recommendations],
  );

  const filteredRecommendations = useMemo(() => {
    const query = keyword.trim().toLowerCase();
    return recommendations.filter((item) => {
      if (onlyFavorited && !item.is_favorited) {
        return false;
      }
      if (!query) {
        return true;
      }
      const haystacks = [
        item.proposed_title,
        item.title,
        item.summary,
        item.why_now,
        item.angle,
        item.caveat,
        item.category,
        item.user_note,
        ...(item.sources ?? []).map((src) => `${src.source} ${src.url}`),
      ];
      return haystacks.some((field) => field && field.toLowerCase().includes(query));
    });
  }, [recommendations, onlyFavorited, keyword]);

  const accessBlockedList = useMemo(() => {
    const raw =
      reportDetail?.access_blocked?.length
        ? reportDetail.access_blocked
        : reportDetail?.report.access_blocked ?? [];
    return raw.map((item, idx) => parseAccessBlockedItem(item, idx));
  }, [reportDetail]);

  const syncDateFavoriteDelta = useCallback((reportDate: string, delta: number) => {
    setDates((prev) =>
      prev.map((entry) =>
        entry.report_date === reportDate
          ? { ...entry, favorite_count: Math.max(0, entry.favorite_count + delta) }
          : entry,
      ),
    );
  }, []);

  const currentDateEntry = useMemo(
    () => dates.find((entry) => entry.report_date === date) ?? null,
    [dates, date],
  );

  const hasCurrentReport = Boolean(reportDetail?.report || (!notFound && currentDateEntry));
  const isCurrentReviewed = reportDetail?.report
    ? reportDetail.report.is_reviewed
    : (currentDateEntry?.is_reviewed ?? false);
  const showHeaderUnreviewedDot = hasCurrentReport && !isCurrentReviewed;

  const handleOpenCalendar = (event: MouseEvent<HTMLButtonElement>) => {
    setCalendarAnchorEl(event.currentTarget);
  };

  const handleToggleReview = async () => {
    if (!platform || !date || !reportDetail?.report || reviewPending) {
      return;
    }
    const previousReviewed = reportDetail.report.is_reviewed;
    const previousReviewedAt = reportDetail.report.reviewed_at;
    const nextReviewed = !previousReviewed;
    const unreviewedDelta = nextReviewed ? -1 : 1;

    setReviewPending(true);
    setReportDetail((prev) =>
      prev
        ? {
            ...prev,
            report: {
              ...prev.report,
              is_reviewed: nextReviewed,
              reviewed_at: nextReviewed ? prev.report.reviewed_at : '',
            },
          }
        : prev,
    );
    setDates((prev) =>
      prev.map((entry) =>
        entry.report_date === date
          ? {
              ...entry,
              is_reviewed: nextReviewed,
              reviewed_at: nextReviewed ? entry.reviewed_at : '',
            }
          : entry,
      ),
    );
    adjustUnreviewedCount(platform, unreviewedDelta);

    try {
      const res = await updateReportReview(platform, date, nextReviewed);
      setReportDetail((prev) =>
        prev
          ? {
              ...prev,
              report: {
                ...prev.report,
                is_reviewed: res.is_reviewed,
                reviewed_at: res.reviewed_at,
              },
            }
          : prev,
      );
      setDates((prev) =>
        prev.map((entry) =>
          entry.report_date === res.report_date
            ? {
                ...entry,
                is_reviewed: res.is_reviewed,
                reviewed_at: res.reviewed_at,
              }
            : entry,
        ),
      );
      showMessage(
        res.is_reviewed ? '已标记为已审阅' : '已标记为未审阅',
        res.is_reviewed ? 'success' : 'info',
      );
    } catch (err) {
      setReportDetail((prev) =>
        prev
          ? {
              ...prev,
              report: {
                ...prev.report,
                is_reviewed: previousReviewed,
                reviewed_at: previousReviewedAt,
              },
            }
          : prev,
      );
      setDates((prev) =>
        prev.map((entry) =>
          entry.report_date === date
            ? {
                ...entry,
                is_reviewed: previousReviewed,
                reviewed_at: previousReviewedAt,
              }
            : entry,
        ),
      );
      adjustUnreviewedCount(platform, -unreviewedDelta);
      showMessage(err instanceof Error ? err.message : '审阅状态更新失败', 'error');
    } finally {
      setReviewPending(false);
    }
  };

  const handleToggleFavorite = async (target: Recommendation) => {
    if (pendingIds[target.id]) {
      return;
    }
    const nextFav = !target.is_favorited;
    const delta = nextFav ? 1 : -1;
    setPendingIds((prev) => ({ ...prev, [target.id]: true }));

    setReportDetail((prev) =>
      prev
        ? {
            ...prev,
            recommendations: prev.recommendations.map((rec) =>
              rec.id === target.id ? { ...rec, is_favorited: nextFav } : rec,
            ),
          }
        : prev,
    );
    adjustFavoriteCount(target.platform, delta);
    syncDateFavoriteDelta(target.report_date, delta);

    try {
      const res = await patchRecommendationFavorite(target.id, { is_favorited: nextFav });
      setReportDetail((prev) =>
        prev
          ? {
              ...prev,
              recommendations: prev.recommendations.map((rec) =>
                rec.id === target.id ? res.recommendation : rec,
              ),
            }
          : prev,
      );
      showMessage(nextFav ? '已加入收藏' : '已取消收藏', 'success');
    } catch (err) {
      setReportDetail((prev) =>
        prev
          ? {
              ...prev,
              recommendations: prev.recommendations.map((rec) =>
                rec.id === target.id ? target : rec,
              ),
            }
          : prev,
      );
      adjustFavoriteCount(target.platform, -delta);
      syncDateFavoriteDelta(target.report_date, -delta);
      showMessage(err instanceof Error ? err.message : '收藏状态更新失败', 'error');
    } finally {
      setPendingIds((prev) => {
        const next = { ...prev };
        delete next[target.id];
        return next;
      });
    }
  };

  const handleDetailUpdated = (updated: Recommendation) => {
    setReportDetail((prev) => {
      if (!prev) {
        return prev;
      }
      const existing = prev.recommendations.find((rec) => rec.id === updated.id);
      if (existing && existing.is_favorited !== updated.is_favorited) {
        syncDateFavoriteDelta(updated.report_date, updated.is_favorited ? 1 : -1);
      }
      return {
        ...prev,
        recommendations: prev.recommendations.map((rec) =>
          rec.id === updated.id ? updated : rec,
        ),
      };
    });
    setSelectedRec(updated);
  };

  if (!validPlatform || !platform) {
    return <Navigate to="/p/redbook" replace />;
  }

  if (!date) {
    return <Navigate to={`/p/${platform}`} replace />;
  }

  const report = reportDetail?.report;
  const isInnovation = platform === 'innovation';
  const innovationJudged = report
    ? report.scope_count > 0
      ? Math.max(0, report.scope_count - report.deferred_count)
      : report.item_count + report.read_count
    : 0;

  return (
    <Stack spacing={2.25}>
      <Paper
        variant="outlined"
        sx={{
          p: { xs: 1.5, sm: 2 },
          borderRadius: 3,
          bgcolor: 'background.paper',
        }}
      >
        <Stack spacing={1.5}>
          <Stack
            direction="row"
            alignItems="center"
            justifyContent="space-between"
            flexWrap="wrap"
            useFlexGap
            spacing={1}
          >
            <Stack direction="row" alignItems="center" spacing={0.75}>
              <Tooltip title={prevDate ? `前一天 (${prevDate})` : '没有更早的日报'}>
                <span>
                  <IconButton
                    size="small"
                    disabled={!prevDate}
                    onClick={() => prevDate && navigate(`/p/${platform}/${prevDate}`)}
                    aria-label="前一天"
                    sx={{ border: `1px solid ${theme.palette.divider}` }}
                  >
                    <ChevronLeftRoundedIcon fontSize="small" />
                  </IconButton>
                </span>
              </Tooltip>

              <Button
                variant="outlined"
                color="inherit"
                size="small"
                onClick={handleOpenCalendar}
                startIcon={<CalendarMonthRoundedIcon fontSize="small" />}
                aria-label="打开日历选择日期"
                aria-haspopup="dialog"
                aria-expanded={Boolean(calendarAnchorEl)}
                sx={{
                  height: 36,
                  px: 1.5,
                  borderColor: 'divider',
                  borderRadius: 2,
                  fontVariantNumeric: 'tabular-nums',
                  fontWeight: 600,
                  color: 'text.primary',
                  '&:hover': {
                    borderColor: 'primary.main',
                    bgcolor: 'action.hover',
                  },
                }}
              >
                <Stack direction="row" alignItems="center" spacing={0.75}>
                  <span>{date}</span>
                  {showHeaderUnreviewedDot && (
                    <Box
                      component="span"
                      aria-label="当日未审阅"
                      sx={{
                        width: 6,
                        height: 6,
                        borderRadius: '50%',
                        bgcolor: 'error.main',
                        display: 'inline-block',
                        flexShrink: 0,
                      }}
                    />
                  )}
                </Stack>
              </Button>

              <Tooltip title={nextDate ? `后一天 (${nextDate})` : '已是最新日报'}>
                <span>
                  <IconButton
                    size="small"
                    disabled={!nextDate}
                    onClick={() => nextDate && navigate(`/p/${platform}/${nextDate}`)}
                    aria-label="后一天"
                    sx={{ border: `1px solid ${theme.palette.divider}` }}
                  >
                    <ChevronRightRoundedIcon fontSize="small" />
                  </IconButton>
                </span>
              </Tooltip>
            </Stack>

            {hasCurrentReport && (
              <Tooltip title={isCurrentReviewed ? '点击标记为未审阅' : '点击标记当日已审阅'}>
                <span>
                  <Button
                    size="small"
                    variant={isCurrentReviewed ? 'contained' : 'outlined'}
                    color={isCurrentReviewed ? 'success' : 'primary'}
                    disableElevation
                    disabled={loading || reviewPending || !report}
                    onClick={() => void handleToggleReview()}
                    startIcon={
                      isCurrentReviewed ? (
                        <CheckCircleRoundedIcon fontSize="small" />
                      ) : (
                        <CheckCircleOutlineRoundedIcon fontSize="small" />
                      )
                    }
                    sx={{
                      height: 36,
                      px: 1.5,
                      borderRadius: 2,
                      whiteSpace: 'nowrap',
                    }}
                  >
                    {isCurrentReviewed ? '已审阅' : '标记已审阅'}
                  </Button>
                </span>
              </Tooltip>
            )}
          </Stack>

          <ReportCalendarPicker
            open={Boolean(calendarAnchorEl)}
            anchorEl={calendarAnchorEl}
            onClose={() => setCalendarAnchorEl(null)}
            selectedDate={date}
            dates={dates}
            onSelectDate={(nextDateStr) => navigate(`/p/${platform}/${nextDateStr}`)}
          />

          {report && (
            <Stack
              direction="row"
              spacing={1}
              flexWrap="wrap"
              useFlexGap
              alignItems="center"
            >
              <Chip
                label={`日期 ${report.report_date}`}
                size="small"
                variant="outlined"
                sx={{ fontSize: '0.75rem' }}
              />
              <Chip
                label={`推荐 ${recommendations.length} 条`}
                size="small"
                color="primary"
                variant="outlined"
                sx={{ fontSize: '0.75rem' }}
              />
              <Chip
                label={`已收藏 ${favoritedCount}`}
                size="small"
                color={favoritedCount > 0 ? 'secondary' : 'default'}
                variant={favoritedCount > 0 ? 'filled' : 'outlined'}
                sx={{ fontSize: '0.75rem' }}
              />
              {isInnovation &&
                (report.scope_count > 0 ||
                  report.deferred_count > 0 ||
                  report.read_count > 0) && (
                  <>
                    <Chip
                      label={`范围 ${report.scope_count}`}
                      size="small"
                      variant="outlined"
                      sx={{ fontSize: '0.75rem' }}
                    />
                    <Chip
                      label={`已判 ${innovationJudged}`}
                      size="small"
                      variant="outlined"
                      sx={{ fontSize: '0.75rem' }}
                    />
                    <Chip
                      label={`延后 ${report.deferred_count}`}
                      size="small"
                      variant="outlined"
                      sx={{ fontSize: '0.75rem' }}
                    />
                  </>
                )}
            </Stack>
          )}

          <Stack
            direction={{ xs: 'column', sm: 'row' }}
            spacing={1.25}
            alignItems={{ xs: 'stretch', sm: 'center' }}
          >
            <TextField
              size="small"
              fullWidth
              placeholder="在当日选题中搜索标题、摘要、来源或笔记..."
              value={keyword}
              onChange={(event) => setKeyword(event.target.value)}
              slotProps={{
                input: {
                  startAdornment: (
                    <InputAdornment position="start">
                      <SearchRoundedIcon fontSize="small" color="action" />
                    </InputAdornment>
                  ),
                  endAdornment: keyword ? (
                    <InputAdornment position="end">
                      <IconButton
                        size="small"
                        onClick={() => setKeyword('')}
                        aria-label="清空搜索"
                      >
                        <ClearRoundedIcon fontSize="small" />
                      </IconButton>
                    </InputAdornment>
                  ) : undefined,
                },
              }}
            />
            <Chip
              icon={
                onlyFavorited ? (
                  <BookmarkRoundedIcon fontSize="small" />
                ) : (
                  <BookmarkBorderRoundedIcon fontSize="small" />
                )
              }
              label="仅看已收藏"
              clickable
              color={onlyFavorited ? 'secondary' : 'default'}
              variant={onlyFavorited ? 'filled' : 'outlined'}
              onClick={() => setOnlyFavorited((prev) => !prev)}
              sx={{ height: 36, px: 0.75, alignSelf: { xs: 'flex-start', sm: 'center' } }}
            />
          </Stack>
        </Stack>
      </Paper>

      {loading ? (
        <Stack spacing={1.5}>
          {[1, 2, 3, 4].map((placeholder) => (
            <Paper key={placeholder} variant="outlined" sx={{ p: 2.5, borderRadius: 3 }}>
              <Skeleton variant="text" width="32%" height={24} />
              <Skeleton variant="text" width="85%" height={30} sx={{ mt: 0.5 }} />
              <Skeleton variant="text" width="100%" height={20} sx={{ mt: 0.75 }} />
              <Skeleton variant="text" width="75%" height={20} />
            </Paper>
          ))}
        </Stack>
      ) : notFound ? (
        <Paper variant="outlined" sx={{ p: 4, textAlign: 'center', borderRadius: 3 }}>
          <Stack spacing={1.5} alignItems="center">
            <Typography variant="h6">
              {getPlatformFullLabel(platform)} · {date} 暂无日报
            </Typography>
            <Typography variant="body2" color="text.secondary">
              这一天没有生成该渠道的推荐日报。
            </Typography>
            {dates.length > 0 && (
              <Button
                variant="contained"
                onClick={() => navigate(`/p/${platform}/${dates[0].report_date}`)}
              >
                查看最新日报 ({dates[0].report_date})
              </Button>
            )}
          </Stack>
        </Paper>
      ) : error ? (
        <Alert
          severity="error"
          action={
            <Button color="inherit" size="small" onClick={() => fetchReport()}>
              重试
            </Button>
          }
        >
          {error}
        </Alert>
      ) : filteredRecommendations.length === 0 ? (
        <Paper variant="outlined" sx={{ p: 4, textAlign: 'center', borderRadius: 3 }}>
          <Typography variant="subtitle1" gutterBottom>
            没有匹配的选题
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {onlyFavorited || keyword
              ? '尝试取消“仅看已收藏”或更换关键词。'
              : '当日报告暂无推荐条目。'}
          </Typography>
        </Paper>
      ) : (
        <Stack spacing={1.5}>
          {filteredRecommendations.map((item) => (
            <RecommendationCard
              key={item.id}
              item={item}
              onOpen={(rec) => setSelectedRec(rec)}
              onToggleFavorite={handleToggleFavorite}
              favoritePending={Boolean(pendingIds[item.id])}
            />
          ))}
        </Stack>
      )}

      {!loading && isInnovation && accessBlockedList.length > 0 && (
        <Accordion
          disableGutters
          elevation={0}
          sx={{
            border: `1px solid ${theme.palette.divider}`,
            borderRadius: '12px !important',
            '&:before': { display: 'none' },
            bgcolor: 'background.paper',
          }}
        >
          <AccordionSummary expandIcon={<ExpandMoreRoundedIcon />}>
            <Stack direction="row" spacing={1} alignItems="center">
              <Typography variant="subtitle2" fontWeight={700}>
                原文未核验｜RSS 线索 ({accessBlockedList.length})
              </Typography>
            </Stack>
          </AccordionSummary>
          <AccordionDetails sx={{ pt: 0 }}>
            <Stack spacing={1.25}>
              {accessBlockedList.map((blocked) => (
                <Paper key={blocked.id} variant="outlined" sx={{ p: 1.5, borderRadius: 2 }}>
                  <Stack
                    direction="row"
                    justifyContent="space-between"
                    alignItems="flex-start"
                    spacing={1}
                  >
                    <Box sx={{ minWidth: 0, flexGrow: 1 }}>
                      {blocked.link ? (
                        <Link
                          href={blocked.link}
                          target="_blank"
                          rel="noopener noreferrer"
                          underline="hover"
                          sx={{
                            fontWeight: 600,
                            fontSize: '0.92rem',
                            display: 'inline-flex',
                            alignItems: 'center',
                            gap: 0.5,
                            wordBreak: 'break-word',
                          }}
                        >
                          <span>{blocked.title}</span>
                          <OpenInNewRoundedIcon sx={{ fontSize: 14, flexShrink: 0 }} />
                        </Link>
                      ) : (
                        <Typography variant="subtitle2" fontWeight={600}>
                          {blocked.title}
                        </Typography>
                      )}
                      {blocked.rssSummary && (
                        <Typography
                          variant="body2"
                          color="text.secondary"
                          sx={{ mt: 0.5, fontSize: '0.84rem', whiteSpace: 'pre-line' }}
                        >
                          {blocked.rssSummary}
                        </Typography>
                      )}
                    </Box>
                    {blocked.blocker && (
                      <Chip
                        label={blocked.blocker}
                        size="small"
                        color="warning"
                        variant="outlined"
                        sx={{ height: 22, fontSize: '0.72rem', flexShrink: 0 }}
                      />
                    )}
                  </Stack>
                </Paper>
              ))}
            </Stack>
          </AccordionDetails>
        </Accordion>
      )}

      <RecommendationDetailDrawer
        open={Boolean(selectedRec)}
        recommendationId={selectedRec?.id ?? null}
        initialItem={selectedRec}
        onClose={() => setSelectedRec(null)}
        onUpdated={handleDetailUpdated}
      />
    </Stack>
  );
}
