import {
  AppBar,
  Badge,
  BottomNavigation,
  BottomNavigationAction,
  Box,
  Chip,
  Divider,
  Drawer,
  IconButton,
  List,
  ListItemButton,
  ListItemIcon,
  ListItemText,
  Paper,
  Toolbar,
  Tooltip,
  Typography,
  useMediaQuery,
  useTheme,
} from '@mui/material';
import AutoAwesomeOutlinedIcon from '@mui/icons-material/AutoAwesomeOutlined';
import BookmarkBorderRoundedIcon from '@mui/icons-material/BookmarkBorderRounded';
import BookmarkRoundedIcon from '@mui/icons-material/BookmarkRounded';
import ChatBubbleOutlineRoundedIcon from '@mui/icons-material/ChatBubbleOutlineRounded';
import DarkModeOutlinedIcon from '@mui/icons-material/DarkModeOutlined';
import FeedOutlinedIcon from '@mui/icons-material/FeedOutlined';
import LightModeOutlinedIcon from '@mui/icons-material/LightModeOutlined';
import LocalFireDepartmentOutlinedIcon from '@mui/icons-material/LocalFireDepartmentOutlined';
import NewspaperRoundedIcon from '@mui/icons-material/NewspaperRounded';
import { Outlet, useLocation, useNavigate } from 'react-router-dom';
import { usePlatforms } from '../context/PlatformContext';
import { useThemeMode } from '../theme/ThemeContext';

const DRAWER_WIDTH = 248;

interface NavItem {
  key: string;
  label: string;
  mobileLabel: string;
  path: string;
  platformKey?: string;
}

const NAV_ITEMS: NavItem[] = [
  { key: 'redbook', label: '小红书短图文', mobileLabel: '小红书', path: '/p/redbook', platformKey: 'redbook' },
  { key: 'wechat', label: '技术宅公众号', mobileLabel: '公众号', path: '/p/wechat', platformKey: 'wechat' },
  { key: 'innovation', label: '产品创新灵感', mobileLabel: '灵感', path: '/p/innovation', platformKey: 'innovation' },
  { key: 'favorites', label: '我的收藏', mobileLabel: '收藏', path: '/favorites' },
  { key: 'raw', label: '每日原始素材', mobileLabel: '素材', path: '/raw' },
];

function resolveActiveKey(pathname: string): string {
  if (pathname.startsWith('/p/redbook')) {
    return 'redbook';
  }
  if (pathname.startsWith('/p/wechat')) {
    return 'wechat';
  }
  if (pathname.startsWith('/p/innovation')) {
    return 'innovation';
  }
  if (pathname.startsWith('/favorites')) {
    return 'favorites';
  }
  if (pathname.startsWith('/raw')) {
    return 'raw';
  }
  return 'redbook';
}

function resolvePageTitle(pathname: string): string {
  if (pathname.startsWith('/p/redbook')) {
    return '小红书短图文';
  }
  if (pathname.startsWith('/p/wechat')) {
    return '一只技术宅公众号';
  }
  if (pathname.startsWith('/p/innovation')) {
    return '产品创新灵感';
  }
  if (pathname.startsWith('/favorites')) {
    return '收藏夹';
  }
  if (pathname.startsWith('/raw')) {
    return '每日原始素材';
  }
  return 'Daily Media Platform';
}

function renderNavIcon(key: string, active: boolean) {
  switch (key) {
    case 'redbook':
      return <LocalFireDepartmentOutlinedIcon fontSize="small" />;
    case 'wechat':
      return <ChatBubbleOutlineRoundedIcon fontSize="small" />;
    case 'innovation':
      return <AutoAwesomeOutlinedIcon fontSize="small" />;
    case 'favorites':
      return active ? (
        <BookmarkRoundedIcon fontSize="small" />
      ) : (
        <BookmarkBorderRoundedIcon fontSize="small" />
      );
    case 'raw':
      return <FeedOutlinedIcon fontSize="small" />;
    default:
      return <NewspaperRoundedIcon fontSize="small" />;
  }
}

export function Layout() {
  const theme = useTheme();
  const isDesktop = useMediaQuery(theme.breakpoints.up('md'));
  const { mode, toggleMode } = useThemeMode();
  const { platforms, totalFavorites } = usePlatforms();
  const location = useLocation();
  const navigate = useNavigate();

  const activeKey = resolveActiveKey(location.pathname);
  const pageTitle = resolvePageTitle(location.pathname);

  const platformMap = new Map(platforms.map((item) => [item.platform, item]));

  const handleNavigate = (item: NavItem) => {
    if (item.platformKey) {
      const summary = platformMap.get(item.platformKey);
      if (summary?.latest_date) {
        navigate(`/p/${item.platformKey}/${summary.latest_date}`);
        return;
      }
    }
    navigate(item.path);
  };

  return (
    <Box sx={{ display: 'flex', minHeight: '100vh', bgcolor: 'background.default' }}>
      {isDesktop && (
        <Drawer
          variant="permanent"
          sx={{
            width: DRAWER_WIDTH,
            flexShrink: 0,
            '& .MuiDrawer-paper': {
              width: DRAWER_WIDTH,
              boxSizing: 'border-box',
              borderRight: `1px solid ${theme.palette.divider}`,
              bgcolor: 'background.paper',
            },
          }}
        >
          <Box sx={{ px: 2.5, py: 2.25, display: 'flex', alignItems: 'center', gap: 1.25 }}>
            <Box
              sx={{
                width: 34,
                height: 34,
                borderRadius: 2,
                bgcolor: 'primary.main',
                color: 'primary.contrastText',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                flexShrink: 0,
              }}
            >
              <NewspaperRoundedIcon fontSize="small" />
            </Box>
            <Box sx={{ minWidth: 0 }}>
              <Typography variant="subtitle2" fontWeight={700} noWrap>
                Daily Media
              </Typography>
              <Typography variant="caption" color="text.secondary" noWrap display="block">
                每日选题与素材台
              </Typography>
            </Box>
          </Box>

          <Divider />

          <Box sx={{ px: 1.5, pt: 1.5, pb: 0.5 }}>
            <Typography
              variant="caption"
              color="text.secondary"
              sx={{ px: 1.25, fontWeight: 600, letterSpacing: '0.04em' }}
            >
              每日选题渠道
            </Typography>
          </Box>
          <List sx={{ px: 1.25, py: 0.5 }}>
            {NAV_ITEMS.filter((item) => Boolean(item.platformKey)).map((item) => {
              const summary = item.platformKey ? platformMap.get(item.platformKey) : undefined;
              const selected = activeKey === item.key;
              return (
                <ListItemButton
                  key={item.key}
                  selected={selected}
                  onClick={() => handleNavigate(item)}
                  sx={{
                    borderRadius: 2,
                    mb: 0.5,
                    py: 1,
                    '&.Mui-selected': {
                      bgcolor:
                        mode === 'dark' ? 'rgba(122, 162, 247, 0.14)' : 'rgba(38, 70, 83, 0.09)',
                      color: 'primary.main',
                      '& .MuiListItemIcon-root': { color: 'primary.main' },
                    },
                  }}
                >
                  <ListItemIcon sx={{ minWidth: 34, color: 'text.secondary' }}>
                    {renderNavIcon(item.key, selected)}
                  </ListItemIcon>
                  <ListItemText
                    primary={item.label}
                    secondary={summary?.latest_date ? summary.latest_date : '暂无日报'}
                    primaryTypographyProps={{ variant: 'body2', fontWeight: selected ? 700 : 500 }}
                    secondaryTypographyProps={{ variant: 'caption', fontSize: '0.7rem' }}
                  />
                  {summary && summary.total_reports > 0 && (
                    <Chip
                      label={summary.total_reports}
                      size="small"
                      sx={{
                        height: 20,
                        minWidth: 24,
                        fontSize: '0.7rem',
                        bgcolor:
                          mode === 'dark' ? 'rgba(255,255,255,0.07)' : 'rgba(29,36,43,0.06)',
                      }}
                    />
                  )}
                </ListItemButton>
              );
            })}
          </List>

          <Divider sx={{ my: 1 }} />

          <Box sx={{ px: 1.5, pt: 0.75, pb: 0.5 }}>
            <Typography
              variant="caption"
              color="text.secondary"
              sx={{ px: 1.25, fontWeight: 600, letterSpacing: '0.04em' }}
            >
              工作台
            </Typography>
          </Box>
          <List sx={{ px: 1.25, py: 0.5 }}>
            {NAV_ITEMS.filter((item) => !item.platformKey).map((item) => {
              const selected = activeKey === item.key;
              return (
                <ListItemButton
                  key={item.key}
                  selected={selected}
                  onClick={() => handleNavigate(item)}
                  sx={{
                    borderRadius: 2,
                    mb: 0.5,
                    py: 1,
                    '&.Mui-selected': {
                      bgcolor:
                        mode === 'dark' ? 'rgba(122, 162, 247, 0.14)' : 'rgba(38, 70, 83, 0.09)',
                      color: 'primary.main',
                      '& .MuiListItemIcon-root': { color: 'primary.main' },
                    },
                  }}
                >
                  <ListItemIcon sx={{ minWidth: 34, color: 'text.secondary' }}>
                    {renderNavIcon(item.key, selected)}
                  </ListItemIcon>
                  <ListItemText
                    primary={item.label}
                    primaryTypographyProps={{ variant: 'body2', fontWeight: selected ? 700 : 500 }}
                  />
                  {item.key === 'favorites' && totalFavorites > 0 && (
                    <Chip
                      label={totalFavorites}
                      size="small"
                      color="secondary"
                      sx={{ height: 20, minWidth: 24, fontSize: '0.7rem' }}
                    />
                  )}
                </ListItemButton>
              );
            })}
          </List>
        </Drawer>
      )}

      <Box sx={{ flexGrow: 1, display: 'flex', flexDirection: 'column', minWidth: 0 }}>
        <AppBar
          position="sticky"
          color="inherit"
          sx={{
            bgcolor:
              mode === 'dark' ? 'rgba(24, 28, 35, 0.88)' : 'rgba(255, 255, 255, 0.9)',
            backdropFilter: 'blur(10px)',
            borderBottom: `1px solid ${theme.palette.divider}`,
          }}
        >
          <Toolbar sx={{ minHeight: { xs: 54, md: 60 }, px: { xs: 2, md: 3 } }}>
            <Typography variant="h6" component="h1" noWrap sx={{ flexGrow: 1, fontSize: { xs: '1.05rem', md: '1.15rem' } }}>
              {pageTitle}
            </Typography>
            <Tooltip title={mode === 'dark' ? '切换浅色模式' : '切换深色模式'}>
              <IconButton onClick={toggleMode} color="inherit" aria-label="切换主题">
                {mode === 'dark' ? (
                  <LightModeOutlinedIcon fontSize="small" />
                ) : (
                  <DarkModeOutlinedIcon fontSize="small" />
                )}
              </IconButton>
            </Tooltip>
          </Toolbar>
        </AppBar>

        <Box
          component="main"
          sx={{
            flexGrow: 1,
            width: '100%',
            maxWidth: 1080,
            mx: 'auto',
            px: { xs: 1.5, sm: 2.5, md: 3.5 },
            pt: { xs: 2, md: 3 },
            pb: isDesktop ? 5 : 'calc(84px + env(safe-area-inset-bottom))',
          }}
        >
          <Outlet />
        </Box>
      </Box>

      {!isDesktop && (
        <Paper
          elevation={4}
          sx={{
            position: 'fixed',
            bottom: 0,
            left: 0,
            right: 0,
            zIndex: theme.zIndex.appBar,
            borderTop: `1px solid ${theme.palette.divider}`,
            pb: 'env(safe-area-inset-bottom)',
          }}
        >
          <BottomNavigation
            showLabels
            value={activeKey}
            onChange={(_event, nextValue: string) => {
              const target = NAV_ITEMS.find((item) => item.key === nextValue);
              if (target) {
                handleNavigate(target);
              }
            }}
            sx={{
              height: 60,
              '& .MuiBottomNavigationAction-root': {
                minWidth: 0,
                px: 0.5,
              },
              '& .MuiBottomNavigationAction-label': {
                fontSize: '0.7rem',
                mt: 0.25,
              },
            }}
          >
            {NAV_ITEMS.map((item) => {
              const isSelected = activeKey === item.key;
              const icon = renderNavIcon(item.key, isSelected);
              return (
                <BottomNavigationAction
                  key={item.key}
                  value={item.key}
                  label={item.mobileLabel}
                  icon={
                    item.key === 'favorites' && totalFavorites > 0 ? (
                      <Badge
                        badgeContent={totalFavorites > 99 ? '99+' : totalFavorites}
                        color="secondary"
                        sx={{ '& .MuiBadge-badge': { fontSize: '0.62rem', height: 16, minWidth: 16 } }}
                      >
                        {icon}
                      </Badge>
                    ) : (
                      icon
                    )
                  }
                />
              );
            })}
          </BottomNavigation>
        </Paper>
      )}
    </Box>
  );
}
