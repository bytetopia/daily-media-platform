import {
  createContext,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react';
import { CssBaseline, ThemeProvider, createTheme, type PaletteMode } from '@mui/material';

const STORAGE_KEY = 'dmp-theme-mode';

interface ThemeContextValue {
  mode: PaletteMode;
  toggleMode: () => void;
}

const ThemeModeContext = createContext<ThemeContextValue>({
  mode: 'light',
  toggleMode: () => {},
});

function resolveInitialMode(): PaletteMode {
  if (typeof window === 'undefined') {
    return 'light';
  }
  const stored = window.localStorage.getItem(STORAGE_KEY);
  if (stored === 'light' || stored === 'dark') {
    return stored;
  }
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

export function AppThemeProvider({ children }: { children: ReactNode }) {
  const [mode, setMode] = useState<PaletteMode>(resolveInitialMode);

  useEffect(() => {
    const media = window.matchMedia('(prefers-color-scheme: dark)');
    const handleChange = (event: MediaQueryListEvent) => {
      const stored = window.localStorage.getItem(STORAGE_KEY);
      if (stored !== 'light' && stored !== 'dark') {
        setMode(event.matches ? 'dark' : 'light');
      }
    };
    media.addEventListener('change', handleChange);
    return () => media.removeEventListener('change', handleChange);
  }, []);

  useEffect(() => {
    const metaTheme = document.querySelector('meta[name="theme-color"]');
    if (metaTheme) {
      metaTheme.setAttribute('content', mode === 'dark' ? '#111318' : '#f7f7f4');
    }
  }, [mode]);

  const toggleMode = () => {
    setMode((prev) => {
      const next: PaletteMode = prev === 'light' ? 'dark' : 'light';
      window.localStorage.setItem(STORAGE_KEY, next);
      return next;
    });
  };

  const theme = useMemo(() => {
    const isDark = mode === 'dark';
    return createTheme({
      palette: {
        mode,
        primary: {
          main: isDark ? '#7aa2f7' : '#264653',
          light: isDark ? '#9ec0ff' : '#3d6b7d',
          dark: isDark ? '#5b82d6' : '#1b333d',
        },
        secondary: {
          main: isDark ? '#e0a96d' : '#c86d3b',
        },
        warning: {
          main: isDark ? '#e5b567' : '#b76e1d',
        },
        success: {
          main: isDark ? '#6ec498' : '#2c7a5b',
        },
        background: {
          default: isDark ? '#111318' : '#f6f6f2',
          paper: isDark ? '#181c23' : '#ffffff',
        },
        text: {
          primary: isDark ? '#eceff4' : '#1d242b',
          secondary: isDark ? '#9aa5b5' : '#596573',
        },
        divider: isDark ? 'rgba(255, 255, 255, 0.08)' : 'rgba(29, 36, 43, 0.09)',
      },
      shape: {
        borderRadius: 12,
      },
      typography: {
        fontFamily:
          '"Inter", "Noto Sans SC", "PingFang SC", "Hiragino Sans GB", "Microsoft YaHei", system-ui, -apple-system, sans-serif',
        h5: {
          fontWeight: 700,
          letterSpacing: '-0.02em',
        },
        h6: {
          fontWeight: 700,
          letterSpacing: '-0.015em',
        },
        subtitle1: {
          fontWeight: 600,
          lineHeight: 1.45,
        },
        body1: {
          lineHeight: 1.7,
        },
        body2: {
          lineHeight: 1.6,
        },
      },
      components: {
        MuiCssBaseline: {
          styleOverrides: {
            body: {
              WebkitFontSmoothing: 'antialiased',
              MozOsxFontSmoothing: 'grayscale',
            },
          },
        },
        MuiPaper: {
          styleOverrides: {
            root: {
              backgroundImage: 'none',
            },
          },
        },
        MuiCard: {
          defaultProps: {
            elevation: 0,
          },
          styleOverrides: {
            root: ({ theme: currentTheme }) => ({
              border: `1px solid ${currentTheme.palette.divider}`,
              transition: 'border-color 160ms ease, box-shadow 160ms ease, transform 160ms ease',
            }),
          },
        },
        MuiButton: {
          styleOverrides: {
            root: {
              textTransform: 'none',
              fontWeight: 600,
            },
          },
        },
        MuiChip: {
          styleOverrides: {
            root: {
              fontWeight: 500,
            },
          },
        },
        MuiAppBar: {
          defaultProps: {
            elevation: 0,
          },
        },
      },
    });
  }, [mode]);

  return (
    <ThemeModeContext.Provider value={{ mode, toggleMode }}>
      <ThemeProvider theme={theme}>
        <CssBaseline />
        {children}
      </ThemeProvider>
    </ThemeModeContext.Provider>
  );
}

export function useThemeMode() {
  return useContext(ThemeModeContext);
}
