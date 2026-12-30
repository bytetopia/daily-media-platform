import {
  Accordion,
  AccordionDetails,
  AccordionSummary,
  Alert,
  Box,
  Button,
  Chip,
  CircularProgress,
  Dialog,
  Divider,
  Drawer,
  IconButton,
  Link,
  Paper,
  Stack,
  TextField,
  Typography,
  useMediaQuery,
  useTheme,
} from '@mui/material';
import BookmarkBorderRoundedIcon from '@mui/icons-material/BookmarkBorderRounded';
import BookmarkRoundedIcon from '@mui/icons-material/BookmarkRounded';
import CloseRoundedIcon from '@mui/icons-material/CloseRounded';
import ExpandMoreRoundedIcon from '@mui/icons-material/ExpandMoreRounded';
import OpenInNewRoundedIcon from '@mui/icons-material/OpenInNewRounded';
import SaveRoundedIcon from '@mui/icons-material/SaveRounded';
import WarningAmberRoundedIcon from '@mui/icons-material/WarningAmberRounded';
import { useEffect, useRef, useState } from 'react';
import { getRecommendation, patchRecommendationFavorite } from '../api/client';
import { usePlatforms } from '../context/PlatformContext';
import { useSnackbar } from '../context/SnackbarContext';
import type { RawItem, Recommendation } from '../types/api';
import {
  formatTimestamp,
  getPrimaryTitle,
  getSecondaryTitle,
  resolveRecommendationSources,
  stripHtmlToText,
} from '../utils/format';
import { CategoryChip, PlatformChip } from './CategoryChip';

interface RecommendationDetailDrawerProps {
  open: boolean;
  recommendationId: number | null;
  initialItem?: Recommendation | null;
  onClose: () => void;
  onUpdated?: (updated: Recommendation) => void;
  onJumpToReport?: (platform: string, reportDate: string) => void;
}

export function RecommendationDetailDrawer({
  open,
  recommendationId,
  initialItem = null,
  onClose,
  onUpdated,
  onJumpToReport,
}: RecommendationDetailDrawerProps) {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('md'));
  const isDark = theme.palette.mode === 'dark';
  const { showMessage } = useSnackbar();
  const { adjustFavoriteCount } = usePlatforms();

  const [item, setItem] = useState<Recommendation | null>(initialItem);
  const [rawItems, setRawItems] = useState<RawItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [noteDraft, setNoteDraft] = useState(initialItem?.user_note ?? '');
  const [savingNote, setSavingNote] = useState(false);
  const [togglingFav, setTogglingFav] = useState(false);
  const initialItemRef = useRef<Recommendation | null>(initialItem);
  initialItemRef.current = initialItem;

  useEffect(() => {
    if (!open || !recommendationId) {
      return;
    }
    const seed = initialItemRef.current;
    setItem(seed && seed.id === recommendationId ? seed : null);
    setNoteDraft(seed && seed.id === recommendationId ? (seed.user_note ?? '') : '');
    setRawItems([]);
    setError(null);
    setLoading(true);

    const controller = new AbortController();
    getRecommendation(recommendationId, controller.signal)
      .then((detail) => {
        setItem(detail.recommendation);
        setNoteDraft(detail.recommendation.user_note ?? '');
        setRawItems(Array.isArray(detail.raw_items) ? detail.raw_items : []);
      })
      .catch((err) => {
        if (controller.signal.aborted) {
          return;
        }
        setError(err instanceof Error ? err.message : '加载详情失败');
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });

    return () => controller.abort();
  }, [open, recommendationId]);

  const handleToggleFavorite = async () => {
    if (!item || togglingFav) {
      return;
    }
    const nextState = !item.is_favorited;
    const previousItem = item;
    setTogglingFav(true);
    setItem({ ...item, is_favorited: nextState });
    adjustFavoriteCount(item.platform, nextState ? 1 : -1);

    try {
      const response = await patchRecommendationFavorite(item.id, { is_favorited: nextState });
      setItem(response.recommendation);
      onUpdated?.(response.recommendation);
      showMessage(nextState ? '已加入收藏' : '已取消收藏', 'success');
    } catch (err) {
      setItem(previousItem);
      adjustFavoriteCount(item.platform, nextState ? -1 : 1);
      showMessage(err instanceof Error ? err.message : '更新收藏状态失败', 'error');
    } finally {
      setTogglingFav(false);
    }
  };

  const handleSaveNote = async () => {
    if (!item || savingNote) {
      return;
    }
    setSavingNote(true);
    try {
      const response = await patchRecommendationFavorite(item.id, { user_note: noteDraft });
      setItem(response.recommendation);
      setNoteDraft(response.recommendation.user_note ?? '');
      onUpdated?.(response.recommendation);
      showMessage('笔记已保存', 'success');
    } catch (err) {
      showMessage(err instanceof Error ? err.message : '保存笔记失败', 'error');
    } finally {
      setSavingNote(false);
    }
  };

  const noteDirty = item ? noteDraft !== (item.user_note ?? '') : false;
  const primaryTitle = item ? getPrimaryTitle(item) : '';
  const secondaryTitle = item ? getSecondaryTitle(item) : null;
  const sources = item ? resolveRecommendationSources(item) : [];

  const content = (
    <Box
      sx={{
        display: 'flex',
        flexDirection: 'column',
        height: '100%',
        bgcolor: 'background.paper',
      }}
    >
      <Box
        sx={{
          px: { xs: 2, sm: 3 },
          py: 1.5,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          borderBottom: `1px solid ${theme.palette.divider}`,
          position: 'sticky',
          top: 0,
          zIndex: 2,
          bgcolor: 'background.paper',
        }}
      >
        <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap" useFlexGap>
          {item?.number ? (
            <Chip
              label={`#${item.number}`}
              size="small"
              sx={{ height: 22, fontWeight: 700, fontSize: '0.72rem' }}
            />
          ) : null}
          {item?.platform && <PlatformChip platform={item.platform} />}
          {item?.category && <CategoryChip category={item.category} />}
          {item?.report_date && (
            <Chip
              label={item.report_date}
              size="small"
              variant="outlined"
              onClick={
                onJumpToReport
                  ? () => {
                      onClose();
                      onJumpToReport(item.platform, item.report_date);
                    }
                  : undefined
              }
              sx={{
                height: 22,
                fontSize: '0.72rem',
                cursor: onJumpToReport ? 'pointer' : 'default',
              }}
            />
          )}
        </Stack>
        <IconButton onClick={onClose} size="small" aria-label="关闭详情">
          <CloseRoundedIcon fontSize="small" />
        </IconButton>
      </Box>

      <Box sx={{ flexGrow: 1, overflowY: 'auto', px: { xs: 2, sm: 3 }, py: 2.5 }}>
        {error && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {error}
          </Alert>
        )}

        {!item && loading ? (
          <Box sx={{ py: 8, display: 'flex', justifyContent: 'center' }}>
            <CircularProgress size={28} />
          </Box>
        ) : item ? (
          <Stack spacing={2.5}>
            <Box>
              <Typography
                variant="h6"
                component="h2"
                sx={{ fontWeight: 700, lineHeight: 1.4, wordBreak: 'break-word' }}
              >
                {primaryTitle}
              </Typography>
              {secondaryTitle && (
                <Typography
                  variant="body2"
                  color="text.secondary"
                  sx={{ mt: 0.75, wordBreak: 'break-word' }}
                >
                  原标题：{secondaryTitle}
                </Typography>
              )}
            </Box>

            <Stack direction="row" spacing={1.25} alignItems="center" flexWrap="wrap" useFlexGap>
              <Button
                variant={item.is_favorited ? 'contained' : 'outlined'}
                color={item.is_favorited ? 'secondary' : 'primary'}
                startIcon={
                  item.is_favorited ? <BookmarkRoundedIcon /> : <BookmarkBorderRoundedIcon />
                }
                onClick={handleToggleFavorite}
                disabled={togglingFav}
              >
                {item.is_favorited ? '已收藏' : '收藏'}
              </Button>
              {item.is_favorited && item.favorited_at && (
                <Typography variant="caption" color="text.secondary">
                  收藏于 {formatTimestamp(item.favorited_at)}
                </Typography>
              )}
            </Stack>

            <Paper
              variant="outlined"
              sx={{
                p: 2,
                borderRadius: 2,
                bgcolor: isDark ? 'rgba(255,255,255,0.02)' : 'rgba(29,36,43,0.015)',
              }}
            >
              <Typography variant="subtitle2" fontWeight={700} sx={{ mb: 1 }}>
                个人备注 / 选题笔记
              </Typography>
              <TextField
                fullWidth
                multiline
                minRows={2}
                maxRows={6}
                size="small"
                placeholder="记录选题思路、切入点、待补充素材..."
                value={noteDraft}
                onChange={(event) => setNoteDraft(event.target.value)}
              />
              <Stack direction="row" justifyContent="space-between" alignItems="center" sx={{ mt: 1.25 }}>
                <Typography variant="caption" color={noteDirty ? 'secondary.main' : 'text.secondary'}>
                  {noteDirty ? '有未保存的更改' : '笔记会自动随选题保存'}
                </Typography>
                <Button
                  size="small"
                  variant="contained"
                  startIcon={<SaveRoundedIcon />}
                  disabled={!noteDirty || savingNote}
                  onClick={handleSaveNote}
                >
                  {savingNote ? '保存中...' : '保存笔记'}
                </Button>
              </Stack>
            </Paper>

            {item.summary && (
              <DetailBlock title="摘要" content={item.summary} />
            )}

            {item.why_now && (
              <DetailBlock title="为什么现在" content={item.why_now} />
            )}

            {item.angle && (
              <DetailBlock title="切口 / 角度" content={item.angle} />
            )}

            {item.caveat && (
              <Paper
                variant="outlined"
                sx={{
                  p: 2,
                  borderRadius: 2,
                  borderColor: isDark
                    ? 'rgba(229, 181, 103, 0.35)'
                    : 'rgba(183, 110, 29, 0.32)',
                  bgcolor: isDark
                    ? 'rgba(229, 181, 103, 0.09)'
                    : 'rgba(245, 196, 110, 0.14)',
                }}
              >
                <Stack direction="row" spacing={0.75} alignItems="center" sx={{ mb: 0.75 }}>
                  <WarningAmberRoundedIcon fontSize="small" color="warning" />
                  <Typography variant="subtitle2" fontWeight={700} color="warning.main">
                    注意 / 待核实
                  </Typography>
                </Stack>
                <Typography
                  variant="body2"
                  sx={{ whiteSpace: 'pre-line', color: 'text.primary' }}
                >
                  {item.caveat}
                </Typography>
              </Paper>
            )}

            {sources.length > 0 && (
              <Box>
                <Typography variant="subtitle2" fontWeight={700} sx={{ mb: 1 }}>
                  参考来源
                </Typography>
                <Stack spacing={0.85}>
                  {sources.map((src, idx) =>
                    src.url ? (
                      <Link
                        key={`${src.url}-${idx}`}
                        href={src.url}
                        target="_blank"
                        rel="noopener noreferrer"
                        underline="hover"
                        sx={{
                          display: 'inline-flex',
                          alignItems: 'center',
                          gap: 0.6,
                          fontSize: '0.88rem',
                          wordBreak: 'break-all',
                        }}
                      >
                        <OpenInNewRoundedIcon sx={{ fontSize: 15, flexShrink: 0 }} />
                        <span>
                          {src.label}
                          {src.label !== src.url ? ` — ${src.url}` : ''}
                        </span>
                      </Link>
                    ) : (
                      <Typography key={`${src.label}-${idx}`} variant="body2" color="text.secondary">
                        {src.label}
                      </Typography>
                    ),
                  )}
                </Stack>
              </Box>
            )}

            <Divider />

            <Accordion
              disableGutters
              elevation={0}
              sx={{
                border: `1px solid ${theme.palette.divider}`,
                borderRadius: '10px !important',
                '&:before': { display: 'none' },
              }}
            >
              <AccordionSummary expandIcon={<ExpandMoreRoundedIcon />}>
                <Stack direction="row" spacing={1} alignItems="center">
                  <Typography variant="subtitle2" fontWeight={700}>
                    关联原始素材
                  </Typography>
                  {loading ? (
                    <CircularProgress size={14} />
                  ) : (
                    <Chip label={rawItems.length} size="small" sx={{ height: 20, fontSize: '0.72rem' }} />
                  )}
                </Stack>
              </AccordionSummary>
              <AccordionDetails sx={{ pt: 0 }}>
                {rawItems.length === 0 ? (
                  <Typography variant="body2" color="text.secondary">
                    暂无关联的原始采集素材。
                  </Typography>
                ) : (
                  <Stack spacing={1.5}>
                    {rawItems.map((raw) => {
                      const text = raw.content?.trim() || stripHtmlToText(raw.raw_content ?? '');
                      const targetUrl = raw.url || raw.canonical_url;
                      return (
                        <Paper
                          key={raw.id}
                          variant="outlined"
                          sx={{ p: 1.5, borderRadius: 2 }}
                        >
                          <Stack
                            direction="row"
                            spacing={0.75}
                            alignItems="center"
                            flexWrap="wrap"
                            useFlexGap
                            sx={{ mb: 0.75 }}
                          >
                            {raw.feed && (
                              <Chip label={raw.feed} size="small" sx={{ height: 20, fontSize: '0.7rem' }} />
                            )}
                            {raw.source && raw.source !== raw.feed && (
                              <Chip
                                label={raw.source}
                                size="small"
                                variant="outlined"
                                sx={{ height: 20, fontSize: '0.7rem' }}
                              />
                            )}
                            {raw.published_at && (
                              <Typography variant="caption" color="text.secondary">
                                {formatTimestamp(raw.published_at)}
                              </Typography>
                            )}
                          </Stack>
                          <Typography variant="subtitle2" fontWeight={700} sx={{ mb: 0.5 }}>
                            {raw.title || raw.id}
                          </Typography>
                          {text && (
                            <Typography
                              variant="body2"
                              color="text.secondary"
                              sx={{
                                fontSize: '0.82rem',
                                whiteSpace: 'pre-line',
                                display: '-webkit-box',
                                WebkitLineClamp: 5,
                                WebkitBoxOrient: 'vertical',
                                overflow: 'hidden',
                                mb: targetUrl ? 0.75 : 0,
                              }}
                            >
                              {text}
                            </Typography>
                          )}
                          {targetUrl && (
                            <Link
                              href={targetUrl}
                              target="_blank"
                              rel="noopener noreferrer"
                              underline="hover"
                              sx={{
                                display: 'inline-flex',
                                alignItems: 'center',
                                gap: 0.5,
                                fontSize: '0.78rem',
                              }}
                            >
                              <OpenInNewRoundedIcon sx={{ fontSize: 13 }} />
                              查看原文
                            </Link>
                          )}
                        </Paper>
                      );
                    })}
                  </Stack>
                )}
              </AccordionDetails>
            </Accordion>
          </Stack>
        ) : null}
      </Box>
    </Box>
  );

  if (isMobile) {
    return (
      <Dialog fullScreen open={open} onClose={onClose}>
        {content}
      </Dialog>
    );
  }

  return (
    <Drawer
      anchor="right"
      open={open}
      onClose={onClose}
      PaperProps={{
        sx: {
          width: '100%',
          maxWidth: 600,
        },
      }}
    >
      {content}
    </Drawer>
  );
}

function DetailBlock({ title, content }: { title: string; content: string }) {
  return (
    <Box>
      <Typography
        variant="subtitle2"
        fontWeight={700}
        color="primary"
        sx={{ mb: 0.6, letterSpacing: '0.01em' }}
      >
        {title}
      </Typography>
      <Typography
        variant="body2"
        color="text.primary"
        sx={{ whiteSpace: 'pre-line', lineHeight: 1.75, fontSize: '0.92rem' }}
      >
        {content}
      </Typography>
    </Box>
  );
}
