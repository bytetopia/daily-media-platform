import {
  Box,
  Card,
  CardContent,
  Chip,
  IconButton,
  Stack,
  Tooltip,
  Typography,
  useTheme,
} from '@mui/material';
import BookmarkBorderRoundedIcon from '@mui/icons-material/BookmarkBorderRounded';
import BookmarkRoundedIcon from '@mui/icons-material/BookmarkRounded';
import EditNoteRoundedIcon from '@mui/icons-material/EditNoteRounded';
import LaunchRoundedIcon from '@mui/icons-material/LaunchRounded';
import type { MouseEvent } from 'react';
import type { Recommendation } from '../types/api';
import { getPrimaryTitle, resolveRecommendationSources } from '../utils/format';
import { CategoryChip, PlatformChip } from './CategoryChip';

interface RecommendationCardProps {
  item: Recommendation;
  onOpen: (item: Recommendation) => void;
  onToggleFavorite: (item: Recommendation) => void;
  favoritePending?: boolean;
  showPlatformMeta?: boolean;
  onJumpToReport?: (platform: string, reportDate: string) => void;
}

export function RecommendationCard({
  item,
  onOpen,
  onToggleFavorite,
  favoritePending = false,
  showPlatformMeta = false,
  onJumpToReport,
}: RecommendationCardProps) {
  const theme = useTheme();
  const isDark = theme.palette.mode === 'dark';
  const primaryTitle = getPrimaryTitle(item);
  const sources = resolveRecommendationSources(item);
  const visibleSources = sources.slice(0, 4);
  const overflowSources = sources.length - visibleSources.length;

  const handleStarClick = (event: MouseEvent<HTMLButtonElement>) => {
    event.stopPropagation();
    onToggleFavorite(item);
  };

  const handleDateClick = (event: MouseEvent<HTMLDivElement>) => {
    event.stopPropagation();
    if (onJumpToReport && item.platform && item.report_date) {
      onJumpToReport(item.platform, item.report_date);
    }
  };

  return (
    <Card
      onClick={() => onOpen(item)}
      sx={{
        cursor: 'pointer',
        position: 'relative',
        borderColor: item.is_favorited
          ? isDark
            ? 'rgba(224, 169, 109, 0.38)'
            : 'rgba(200, 109, 59, 0.35)'
          : theme.palette.divider,
        '&:hover': {
          borderColor: theme.palette.primary.main,
          boxShadow: isDark
            ? '0 4px 18px rgba(0, 0, 0, 0.32)'
            : '0 4px 16px rgba(29, 36, 43, 0.06)',
        },
      }}
    >
      <CardContent sx={{ p: { xs: 2, sm: 2.5 }, '&:last-child': { pb: { xs: 2, sm: 2.5 } } }}>
        <Stack direction="row" alignItems="flex-start" justifyContent="space-between" spacing={1.5}>
          <Box sx={{ minWidth: 0, flexGrow: 1 }}>
            <Stack
              direction="row"
              alignItems="center"
              spacing={0.75}
              flexWrap="wrap"
              useFlexGap
              sx={{ mb: 1 }}
            >
              {item.number > 0 && (
                <Chip
                  label={`#${item.number}`}
                  size="small"
                  sx={{
                    height: 22,
                    fontSize: '0.72rem',
                    fontWeight: 700,
                    bgcolor: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(29,36,43,0.07)',
                    color: 'text.primary',
                  }}
                />
              )}
              {showPlatformMeta && <PlatformChip platform={item.platform} />}
              {showPlatformMeta && item.report_date && (
                <Chip
                  label={item.report_date}
                  size="small"
                  variant="outlined"
                  onClick={onJumpToReport ? handleDateClick : undefined}
                  icon={onJumpToReport ? <LaunchRoundedIcon sx={{ fontSize: '0.8rem !important' }} /> : undefined}
                  sx={{
                    height: 22,
                    fontSize: '0.72rem',
                    cursor: onJumpToReport ? 'pointer' : 'default',
                  }}
                />
              )}
              {item.category && <CategoryChip category={item.category} />}
            </Stack>

            <Typography
              variant="subtitle1"
              component="h2"
              sx={{
                fontWeight: 700,
                fontSize: { xs: '1rem', sm: '1.05rem' },
                color: 'text.primary',
                mb: item.summary ? 0.85 : 0,
                wordBreak: 'break-word',
              }}
            >
              {primaryTitle}
            </Typography>

            {item.summary && (
              <Typography
                variant="body2"
                color="text.secondary"
                sx={{
                  display: '-webkit-box',
                  WebkitLineClamp: 3,
                  WebkitBoxOrient: 'vertical',
                  overflow: 'hidden',
                  wordBreak: 'break-word',
                }}
              >
                {item.summary}
              </Typography>
            )}
          </Box>

          <Tooltip title={item.is_favorited ? '取消收藏' : '加入收藏'}>
            <span>
              <IconButton
                onClick={handleStarClick}
                disabled={favoritePending}
                size="small"
                aria-label={item.is_favorited ? '取消收藏' : '收藏'}
                sx={{
                  mt: -0.5,
                  mr: -0.5,
                  color: item.is_favorited ? 'secondary.main' : 'text.secondary',
                  bgcolor: item.is_favorited
                    ? isDark
                      ? 'rgba(224, 169, 109, 0.14)'
                      : 'rgba(200, 109, 59, 0.1)'
                    : 'transparent',
                  '&:hover': {
                    bgcolor: isDark
                      ? 'rgba(224, 169, 109, 0.22)'
                      : 'rgba(200, 109, 59, 0.16)',
                  },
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

        {item.user_note && (
          <Box
            sx={{
              mt: 1.5,
              px: 1.5,
              py: 1,
              borderRadius: 1.5,
              bgcolor: isDark ? 'rgba(224, 169, 109, 0.1)' : 'rgba(200, 109, 59, 0.08)',
              borderLeft: `3px solid ${theme.palette.secondary.main}`,
              display: 'flex',
              alignItems: 'flex-start',
              gap: 0.75,
            }}
          >
            <EditNoteRoundedIcon
              sx={{ fontSize: 18, color: 'secondary.main', mt: '1px', flexShrink: 0 }}
            />
            <Typography
              variant="body2"
              sx={{
                fontSize: '0.82rem',
                color: 'text.primary',
                display: '-webkit-box',
                WebkitLineClamp: 2,
                WebkitBoxOrient: 'vertical',
                overflow: 'hidden',
                whiteSpace: 'pre-line',
              }}
            >
              {item.user_note}
            </Typography>
          </Box>
        )}

        {visibleSources.length > 0 && (
          <Stack direction="row" spacing={0.75} flexWrap="wrap" useFlexGap sx={{ mt: 1.5 }}>
            {visibleSources.map((src, idx) => (
              <Chip
                key={`${src.url || src.label}-${idx}`}
                label={src.label}
                size="small"
                variant="outlined"
                sx={{
                  height: 22,
                  maxWidth: 220,
                  fontSize: '0.72rem',
                  color: 'text.secondary',
                  borderColor: theme.palette.divider,
                }}
              />
            ))}
            {overflowSources > 0 && (
              <Chip
                label={`+${overflowSources}`}
                size="small"
                variant="outlined"
                sx={{
                  height: 22,
                  fontSize: '0.72rem',
                  color: 'text.secondary',
                  borderColor: theme.palette.divider,
                }}
              />
            )}
          </Stack>
        )}
      </CardContent>
    </Card>
  );
}
