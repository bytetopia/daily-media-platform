import { Box, CircularProgress } from '@mui/material';
import { Navigate } from 'react-router-dom';
import { usePlatforms } from '../context/PlatformContext';

export function HomeRedirect() {
  const { platforms, loading } = usePlatforms();

  if (loading) {
    return (
      <Box sx={{ py: 12, display: 'flex', justifyContent: 'center' }}>
        <CircularProgress size={28} />
      </Box>
    );
  }

  const redbook = platforms.find((item) => item.platform === 'redbook');
  if (redbook && redbook.latest_date) {
    return <Navigate to={`/p/redbook/${redbook.latest_date}`} replace />;
  }

  const firstWithData = platforms.find((item) => item.latest_date || item.total_reports > 0);
  if (firstWithData) {
    return (
      <Navigate
        to={
          firstWithData.latest_date
            ? `/p/${firstWithData.platform}/${firstWithData.latest_date}`
            : `/p/${firstWithData.platform}`
        }
        replace
      />
    );
  }

  return <Navigate to="/p/redbook" replace />;
}
