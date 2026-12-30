package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/bytetopia/daily-media-platform/internal/api"
	"github.com/bytetopia/daily-media-platform/internal/backfill"
	"github.com/bytetopia/daily-media-platform/internal/store"
)

func main() {
	defaultDBPath := "~/.hermes/data/daily-media-platform/daily-media.db"
	addr := flag.String("addr", envOrDefault("ADDR", ":8780"), "HTTP listen address")
	dbPath := flag.String("db-path", envOrDefault("DB_PATH", defaultDBPath), "SQLite database file path")
	publicBaseURL := flag.String("public-base-url", envOrDefault("PUBLIC_BASE_URL", "http://192.168.6.176:8780"), "Public base URL for deep links")
	apiToken := flag.String("api-token", os.Getenv("API_TOKEN"), "Optional API token for POST /api/ingest/* endpoints")
	backfillDir := flag.String("backfill-dir", "", "Import historical collections/ and reports/ from Hermes data directory and exit")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	resolvedDBPath := expandHome(*dbPath)
	st, err := store.Open(resolvedDBPath)
	if err != nil {
		logger.Error("failed to open sqlite store", "db_path", resolvedDBPath, "error", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := st.Close(); closeErr != nil {
			logger.Error("failed to close sqlite store", "error", closeErr)
		}
	}()

	if strings.TrimSpace(*backfillDir) != "" {
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()

		summary, err := backfill.Run(ctx, st, expandHome(*backfillDir))
		if err != nil {
			logger.Error("backfill failed", "dir", *backfillDir, "error", err)
			os.Exit(1)
		}
		summary.Print(os.Stdout)
		return
	}

	apiServer := api.NewServer(st, api.Config{
		PublicBaseURL: strings.TrimSpace(*publicBaseURL),
		APIToken:      strings.TrimSpace(*apiToken),
		Logger:        logger,
	})

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           apiServer,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("starting daily-media-platform server",
			"addr", *addr,
			"db_path", resolvedDBPath,
			"public_base_url", strings.TrimSpace(*publicBaseURL),
			"auth_enabled", strings.TrimSpace(*apiToken) != "",
		)
		if serveErr := httpServer.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if shutdownErr := httpServer.Shutdown(shutdownCtx); shutdownErr != nil {
			logger.Error("graceful shutdown failed", "error", shutdownErr)
			os.Exit(1)
		}
	case serveErr := <-errCh:
		if serveErr != nil {
			logger.Error("server exited with error", "error", serveErr)
			os.Exit(1)
		}
	}
}

func envOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func expandHome(path string) string {
	trimmed := strings.TrimSpace(path)
	if trimmed == "~" || strings.HasPrefix(trimmed, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			if trimmed == "~" {
				return home
			}
			return filepath.Join(home, strings.TrimPrefix(trimmed, "~/"))
		}
	}
	if trimmed == "" {
		return fmt.Sprintf("%s", trimmed)
	}
	return trimmed
}
