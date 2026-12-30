import { Chip, useTheme, type ChipProps } from '@mui/material';
import { getPlatformShortLabel } from '../utils/format';

interface CategoryStyle {
  label: string;
  lightBg: string;
  lightText: string;
  darkBg: string;
  darkText: string;
}

const CATEGORY_STYLES: Record<string, CategoryStyle> = {
  tip: {
    label: 'tip',
    lightBg: '#e8f5ee',
    lightText: '#1e6b48',
    darkBg: 'rgba(110, 196, 152, 0.16)',
    darkText: '#7ad5a6',
  },
  tool: {
    label: 'tool',
    lightBg: '#e7f1fa',
    lightText: '#1b5a8a',
    darkBg: 'rgba(116, 182, 240, 0.16)',
    darkText: '#84c2f8',
  },
  ai: {
    label: 'AI',
    lightBg: '#f2ebfb',
    lightText: '#6236a8',
    darkBg: 'rgba(181, 146, 247, 0.18)',
    darkText: '#c8a8ff',
  },
  news: {
    label: 'news',
    lightBg: '#fdf2e3',
    lightText: '#9c5612',
    darkBg: 'rgba(229, 181, 103, 0.18)',
    darkText: '#f0c479',
  },
  fun: {
    label: 'fun',
    lightBg: '#fcebf1',
    lightText: '#a12f5e',
    darkBg: 'rgba(240, 134, 174, 0.18)',
    darkText: '#f7a1c1',
  },
};

export function CategoryChip({
  category,
  size = 'small',
}: {
  category: string;
  size?: ChipProps['size'];
}) {
  const theme = useTheme();
  const trimmed = category.trim();
  if (!trimmed) {
    return null;
  }

  const style = CATEGORY_STYLES[trimmed.toLowerCase()];
  const isDark = theme.palette.mode === 'dark';

  return (
    <Chip
      label={style ? style.label : trimmed}
      size={size}
      sx={{
        height: size === 'small' ? 22 : 26,
        fontSize: '0.72rem',
        fontWeight: 600,
        letterSpacing: '0.01em',
        bgcolor: style
          ? isDark
            ? style.darkBg
            : style.lightBg
          : isDark
            ? 'rgba(255,255,255,0.08)'
            : 'rgba(29,36,43,0.07)',
        color: style
          ? isDark
            ? style.darkText
            : style.lightText
          : theme.palette.text.secondary,
      }}
    />
  );
}

const PLATFORM_STYLES: Record<
  string,
  { lightBg: string; lightText: string; darkBg: string; darkText: string }
> = {
  redbook: {
    lightBg: '#fdecef',
    lightText: '#b52b45',
    darkBg: 'rgba(242, 114, 138, 0.18)',
    darkText: '#f795a8',
  },
  wechat: {
    lightBg: '#e7f6ec',
    lightText: '#1e7145',
    darkBg: 'rgba(104, 204, 146, 0.18)',
    darkText: '#7cd9a2',
  },
  innovation: {
    lightBg: '#eef0fd',
    lightText: '#3b4ca8',
    darkBg: 'rgba(130, 152, 245, 0.18)',
    darkText: '#9cb0ff',
  },
  raw: {
    lightBg: '#eef2f5',
    lightText: '#445463',
    darkBg: 'rgba(166, 182, 198, 0.16)',
    darkText: '#b6c5d4',
  },
};

export function PlatformChip({
  platform,
  size = 'small',
}: {
  platform: string;
  size?: ChipProps['size'];
}) {
  const theme = useTheme();
  const isDark = theme.palette.mode === 'dark';
  const style = PLATFORM_STYLES[platform] ?? PLATFORM_STYLES.raw;

  return (
    <Chip
      label={getPlatformShortLabel(platform)}
      size={size}
      sx={{
        height: size === 'small' ? 22 : 26,
        fontSize: '0.72rem',
        fontWeight: 600,
        bgcolor: isDark ? style.darkBg : style.lightBg,
        color: isDark ? style.darkText : style.lightText,
      }}
    />
  );
}
