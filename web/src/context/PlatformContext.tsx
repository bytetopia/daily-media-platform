import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from 'react';
import { getPlatforms } from '../api/client';
import type { PlatformSummary } from '../types/api';

interface PlatformContextValue {
  platforms: PlatformSummary[];
  loading: boolean;
  error: string | null;
  totalFavorites: number;
  refreshPlatforms: () => Promise<void>;
  adjustFavoriteCount: (platform: string, delta: number) => void;
  adjustUnreviewedCount: (platform: string, delta: number) => void;
}

const PlatformContext = createContext<PlatformContextValue>({
  platforms: [],
  loading: true,
  error: null,
  totalFavorites: 0,
  refreshPlatforms: async () => {},
  adjustFavoriteCount: () => {},
  adjustUnreviewedCount: () => {},
});

export function PlatformProvider({ children }: { children: ReactNode }) {
  const [platforms, setPlatforms] = useState<PlatformSummary[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadPlatforms = useCallback(async (signal?: AbortSignal) => {
    try {
      const data = await getPlatforms(signal);
      setPlatforms(Array.isArray(data.platforms) ? data.platforms : []);
      setError(null);
    } catch (err) {
      if (signal?.aborted) {
        return;
      }
      setError(err instanceof Error ? err.message : '加载平台信息失败');
    } finally {
      if (!signal?.aborted) {
        setLoading(false);
      }
    }
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    void loadPlatforms(controller.signal);
    return () => controller.abort();
  }, [loadPlatforms]);

  const refreshPlatforms = useCallback(async () => {
    await loadPlatforms();
  }, [loadPlatforms]);

  const adjustFavoriteCount = useCallback((platform: string, delta: number) => {
    setPlatforms((prev) =>
      prev.map((item) =>
        item.platform === platform
          ? { ...item, favorite_count: Math.max(0, item.favorite_count + delta) }
          : item,
      ),
    );
  }, []);

  const adjustUnreviewedCount = useCallback((platform: string, delta: number) => {
    setPlatforms((prev) =>
      prev.map((item) =>
        item.platform === platform
          ? { ...item, unreviewed_count: Math.max(0, item.unreviewed_count + delta) }
          : item,
      ),
    );
  }, []);

  const totalFavorites = platforms.reduce((sum, item) => sum + item.favorite_count, 0);

  return (
    <PlatformContext.Provider
      value={{
        platforms,
        loading,
        error,
        totalFavorites,
        refreshPlatforms,
        adjustFavoriteCount,
        adjustUnreviewedCount,
      }}
    >
      {children}
    </PlatformContext.Provider>
  );
}

export function usePlatforms() {
  return useContext(PlatformContext);
}
