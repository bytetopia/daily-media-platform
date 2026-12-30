import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { Layout } from './components/Layout';
import { PlatformProvider } from './context/PlatformContext';
import { SnackbarProvider } from './context/SnackbarContext';
import { FavoritesPage } from './pages/FavoritesPage';
import { HomeRedirect } from './pages/HomeRedirect';
import { PlatformLatestRedirect } from './pages/PlatformLatestRedirect';
import { PlatformReportPage } from './pages/PlatformReportPage';
import { RawMaterialsPage } from './pages/RawMaterialsPage';
import { AppThemeProvider } from './theme/ThemeContext';

export function App() {
  return (
    <AppThemeProvider>
      <SnackbarProvider>
        <PlatformProvider>
          <BrowserRouter>
            <Routes>
              <Route element={<Layout />}>
                <Route path="/" element={<HomeRedirect />} />
                <Route path="/p/:platform" element={<PlatformLatestRedirect />} />
                <Route path="/p/:platform/:date" element={<PlatformReportPage />} />
                <Route path="/favorites" element={<FavoritesPage />} />
                <Route path="/raw" element={<RawMaterialsPage />} />
                <Route path="/raw/:date" element={<RawMaterialsPage />} />
                <Route path="*" element={<Navigate to="/" replace />} />
              </Route>
            </Routes>
          </BrowserRouter>
        </PlatformProvider>
      </SnackbarProvider>
    </AppThemeProvider>
  );
}

export default App;
