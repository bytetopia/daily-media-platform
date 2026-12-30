import { Alert, Box, Button, CircularProgress, Paper, Stack, Typography } from '@mui/material';
import { useEffect, useState } from 'react';
import { Navigate, useNavigate, useParams } from 'react-router-dom';
import { getPlatformDates } from '../api/client';
import { getPlatformFullLabel, isValidPlatform } from '../utils/format';

export function PlatformLatestRedirect() {
  const { platform } = useParams<{ platform: string }>();
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [empty, setEmpty] = useState(false);

  const valid = isValidPlatform(platform);

  useEffect(() => {
    if (!valid || !platform) {
      return;
    }
    setLoading(true);
    setError(null);
    setEmpty(false);

    const controller = new AbortController();
    getPlatformDates(platform, controller.signal)
      .then((res) => {
        const dates = Array.isArray(res.dates) ? res.dates : [];
        if (dates.length > 0) {
          navigate(`/p/${platform}/${dates[0].report_date}`, { replace: true });
        } else {
          setEmpty(true);
        }
      })
      .catch((err) => {
        if (controller.signal.aborted) {
          return;
        }
        setError(err instanceof Error ? err.message : '加载日报日期失败');
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });

    return () => controller.abort();
  }, [platform, valid, navigate]);

  if (!valid || !platform) {
    return <Navigate to="/p/redbook" replace />;
  }

  if (loading) {
    return (
      <Box sx={{ py: 12, display: 'flex', justifyContent: 'center' }}>
        <CircularProgress size={28} />
      </Box>
    );
  }

  if (error) {
    return (
      <Alert
        severity="error"
        action={
          <Button color="inherit" size="small" onClick={() => window.location.reload()}>
            重试
          </Button>
        }
      >
        {error}
      </Alert>
    );
  }

  if (empty) {
    return (
      <Paper variant="outlined" sx={{ p: 4, textAlign: 'center', borderRadius: 3 }}>
        <Stack spacing={1.5} alignItems="center">
          <Typography variant="h6">{getPlatformFullLabel(platform)} 暂无日报</Typography>
          <Typography variant="body2" color="text.secondary">
            尚无该渠道的推荐记录，请先通过采集/回填导入数据。
          </Typography>
          <Button variant="outlined" onClick={() => navigate('/raw')}>
            查看每日原始素材
          </Button>
        </Stack>
      </Paper>
    );
  }

  return null;
}
