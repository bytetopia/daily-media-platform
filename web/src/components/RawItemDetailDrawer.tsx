import {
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
import OpenInNewRoundedIcon from '@mui/icons-material/OpenInNewRounded';
import SaveRoundedIcon from '@mui/icons-material/SaveRounded';
import { useEffect, useRef, useState } from 'react';
import { getRawItem, patchRawItemFavorite } from '../api/client';
import { useSnackbar } from '../context/SnackbarContext';
import type { RawItem } from '../types/api';
import { formatTimestamp, stripHtmlToText } from '../utils/format';

interface RawItemDetailDrawerProps {
  open: boolean;
  rawItemId: string | null;
  initialItem?: RawItem | null;
  onClose: () => void;
  onUpdated?: (updated: RawItem) => void;
}

export function RawItemDetailDrawer({
  open,
  rawItemId,
  initialItem = null,
  onClose,
  onUpdated,
}: RawItemDetailDrawerProps) {
  const theme = useTheme();
  const isMobile = useMediaQuery(theme.breakpoints.down('md'));
  const isDark = theme.palette.mode === 'dark';
  const { showMessage } = useSnackbar();

  const [item, setItem] = useState<RawItem | null>(initialItem);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [noteDraft, setNoteDraft] = useState(initialItem?.user_note ?? '');
  const [savingNote, setSavingNote] = useState(false);
  const [togglingFav, setTogglingFav] = useState(false);
  const initialItemRef = useRef<RawItem | null>(initialItem);
  initialItemRef.current = initialItem;

  useEffect(() => {
    if (!open || !rawItemId) {
      return;
    }
    const seed = initialItemRef.current;
    setItem(seed && seed.id === rawItemId ? seed : null);
    setNoteDraft(seed && seed.id === rawItemId ? (seed.user_note ?? '') : '');
    setError(null);
    setLoading(true);

    const controller = new AbortController();
    getRawItem(rawItemId, controller.signal)
      .then((res) => {
        setItem(res.raw_item);
        setNoteDraft(res.raw_item.user_note ?? '');
      })
      .catch((err) => {
        if (controller.signal.aborted) {
          return;
        }
        setError(err instanceof Error ? err.message : '加载原始素材详情失败');
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });

    return () => controller.abort();
  }, [open, rawItemId]);

  const handleToggleFavorite = async () => {
    if (!item || togglingFav) {
      return;
    }
    const nextState = !item.is_favorited;
    const previous = item;
    setTogglingFav(true);
    setItem({ ...item, is_favorited: nextState });

    try {
      const res = await patchRawItemFavorite(item.id, { is_favorited: nextState });
      setItem(res.raw_item);
      onUpdated?.(res.raw_item);
      showMessage(nextState ? '已收藏原始素材' : '已取消收藏', 'success');
    } catch (err) {
      setItem(previous);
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
      const res = await patchRawItemFavorite(item.id, { user_note: noteDraft });
      setItem(res.raw_item);
      setNoteDraft(res.raw_item.user_note ?? '');
      onUpdated?.(res.raw_item);
      showMessage('素材笔记已保存', 'success');
    } catch (err) {
      showMessage(err instanceof Error ? err.message : '保存笔记失败', 'error');
    } finally {
      setSavingNote(false);
    }
  };

  const noteDirty = item ? noteDraft !== (item.user_note ?? '') : false;
  const externalUrl = item ? item.url || item.canonical_url : '';
  const readableBody = item
    ? item.content?.trim() || stripHtmlToText(item.raw_content ?? '')
    : '';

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
        <Stack direction="row" spacing={0.75} alignItems="center" flexWrap="wrap" useFlexGap>
          {item?.source && (
            <Chip label={item.source} size="small" sx={{ height: 22, fontSize: '0.72rem' }} />
          )}
          {item?.feed && item.feed !== item.source && (
            <Chip
              label={item.feed}
              size="small"
              variant="outlined"
              sx={{ height: 22, fontSize: '0.72rem' }}
            />
          )}
          {item?.day && (
            <Chip
              label={item.day}
              size="small"
              variant="outlined"
              sx={{ height: 22, fontSize: '0.72rem' }}
            />
          )}
        </Stack>
        <IconButton onClick={onClose} size="small" aria-label="关闭素材详情">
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
          <Stack spacing={2.25}>
            <Box>
              <Typography
                variant="h6"
                component="h2"
                sx={{ fontWeight: 700, lineHeight: 1.4, wordBreak: 'break-word' }}
              >
                {item.title || item.id}
              </Typography>
              <Stack
                direction="row"
                spacing={1}
                alignItems="center"
                flexWrap="wrap"
                useFlexGap
                sx={{ mt: 1 }}
              >
                {item.published_at && (
                  <Typography variant="caption" color="text.secondary">
                    发布于 {formatTimestamp(item.published_at)}
                  </Typography>
                )}
                {item.signal && (
                  <Chip
                    label={`信号: ${item.signal}`}
                    size="small"
                    variant="outlined"
                    sx={{ height: 20, fontSize: '0.7rem' }}
                  />
                )}
                {item.innovation_eligible && (
                  <Chip
                    label="可入灵感池"
                    size="small"
                    color="primary"
                    variant="outlined"
                    sx={{ height: 20, fontSize: '0.7rem' }}
                  />
                )}
              </Stack>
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
              {externalUrl && (
                <Button
                  component={Link}
                  href={externalUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  variant="outlined"
                  startIcon={<OpenInNewRoundedIcon />}
                >
                  打开原文
                </Button>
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
                个人备注
              </Typography>
              <TextField
                fullWidth
                multiline
                minRows={2}
                maxRows={5}
                size="small"
                placeholder="记录这条原始素材的摘录或跟进点..."
                value={noteDraft}
                onChange={(event) => setNoteDraft(event.target.value)}
              />
              <Stack direction="row" justifyContent="space-between" alignItems="center" sx={{ mt: 1.25 }}>
                <Typography variant="caption" color={noteDirty ? 'secondary.main' : 'text.secondary'}>
                  {noteDirty ? '有未保存的更改' : '支持随时补充备注'}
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

            <Divider />

            <Box>
              <Stack direction="row" spacing={1} alignItems="center" sx={{ mb: 1 }}>
                <Typography variant="subtitle2" fontWeight={700} color="primary">
                  正文内容
                </Typography>
                {loading && <CircularProgress size={14} />}
              </Stack>
              {readableBody ? (
                <Typography
                  variant="body2"
                  sx={{
                    whiteSpace: 'pre-line',
                    lineHeight: 1.8,
                    fontSize: '0.92rem',
                    wordBreak: 'break-word',
                  }}
                >
                  {readableBody}
                </Typography>
              ) : (
                <Typography variant="body2" color="text.secondary">
                  暂无正文内容，请点击上方“打开原文”查看。
                </Typography>
              )}
            </Box>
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
