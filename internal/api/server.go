package api

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/bytetopia/daily-media-platform/internal/store"
	"github.com/bytetopia/daily-media-platform/internal/webui"
)

const (
	maxIngestBodyBytes = 64 << 20 // 64 MiB
	maxJSONBodyBytes   = 1 << 20  // 1 MiB
)

type Config struct {
	PublicBaseURL string
	APIToken      string
	Logger        *slog.Logger
}

type Server struct {
	store   *store.Store
	cfg     Config
	logger  *slog.Logger
	mux     *http.ServeMux
	handler http.Handler
}

func NewServer(st *store.Store, cfg Config) *Server {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	srv := &Server{
		store:  st,
		cfg:    cfg,
		logger: logger,
		mux:    http.NewServeMux(),
	}
	srv.registerRoutes()
	srv.handler = srv.withMiddleware(http.HandlerFunc(srv.dispatch))
	return srv
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/platforms", s.handleGetPlatforms)
	s.mux.HandleFunc("GET /api/platforms/{platform}/dates", s.handleGetPlatformDates)
	s.mux.HandleFunc("GET /api/platforms/{platform}/reports/{date}", s.handleGetReport)
	s.mux.HandleFunc("PATCH /api/platforms/{platform}/reports/{date}/review", s.handlePatchReportReview)
	s.mux.HandleFunc("GET /api/recommendations/{id}", s.handleGetRecommendation)
	s.mux.HandleFunc("PATCH /api/recommendations/{id}/favorite", s.handlePatchRecommendationFavorite)
	s.mux.HandleFunc("GET /api/favorites", s.handleGetFavorites)
	s.mux.HandleFunc("GET /api/collections/dates", s.handleGetCollectionDates)
	s.mux.HandleFunc("GET /api/collections/{date}", s.handleGetCollectionByDate)
	s.mux.HandleFunc("GET /api/raw-items/{id}", s.handleGetRawItem)
	s.mux.HandleFunc("PATCH /api/raw-items/{id}/favorite", s.handlePatchRawItemFavorite)
	s.mux.HandleFunc("POST /api/ingest/collection", s.requireToken(s.handleIngestCollection))
	s.mux.HandleFunc("POST /api/ingest/report", s.requireToken(s.handleIngestReport))

	s.mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "api route not found")
	})
	s.mux.Handle("/", webui.Handler())
}

func (s *Server) dispatch(w http.ResponseWriter, r *http.Request) {
	if rawID, isFavorite, ok := parseEncodedRawItemRoute(r); ok {
		if isFavorite && r.Method == http.MethodPatch {
			s.handlePatchRawItemFavoriteByID(w, r, rawID)
			return
		}
		if !isFavorite && r.Method == http.MethodGet {
			s.handleGetRawItemByID(w, r, rawID)
			return
		}
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	s.mux.ServeHTTP(w, r)
}

func parseEncodedRawItemRoute(r *http.Request) (rawID string, isFavorite bool, matched bool) {
	if r.URL == nil || r.URL.RawPath == "" {
		return "", false, false
	}
	const prefix = "/api/raw-items/"
	if !strings.HasPrefix(r.URL.RawPath, prefix) {
		return "", false, false
	}
	rest := strings.TrimPrefix(r.URL.RawPath, prefix)
	if rest == "" {
		return "", false, false
	}
	if strings.HasSuffix(rest, "/favorite") {
		encodedID := strings.TrimSuffix(rest, "/favorite")
		if encodedID == "" || strings.Contains(encodedID, "/") {
			return "", false, false
		}
		decoded, err := url.PathUnescape(encodedID)
		if err != nil {
			return "", false, false
		}
		return decoded, true, true
	}
	if strings.Contains(rest, "/") {
		return "", false, false
	}
	decoded, err := url.PathUnescape(rest)
	if err != nil {
		return "", false, false
	}
	return decoded, false, true
}

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Token")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			if recovered := recover(); recovered != nil {
				s.logger.Error("panic recovered in http handler",
					"method", r.Method,
					"path", r.URL.Path,
					"panic", recovered,
				)
				writeError(recorder, http.StatusInternalServerError, "internal server error")
			}
			s.logger.Debug("http request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", recorder.status,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		}()

		next.ServeHTTP(recorder, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func (s *Server) requireToken(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		expected := strings.TrimSpace(s.cfg.APIToken)
		if expected == "" {
			next(w, r)
			return
		}
		provided := extractToken(r)
		if provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next(w, r)
	}
}

func extractToken(r *http.Request) string {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "Bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	return strings.TrimSpace(r.Header.Get("X-API-Token"))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status": "degraded",
			"db":     "error",
			"error":  err.Error(),
			"time":   time.Now().UTC().Format(time.RFC3339),
		})
		return
	}
	resp := map[string]any{
		"status": "ok",
		"db":     "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	}
	if strings.TrimSpace(s.cfg.PublicBaseURL) != "" {
		resp["public_base_url"] = strings.TrimSpace(s.cfg.PublicBaseURL)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleGetPlatforms(w http.ResponseWriter, r *http.Request) {
	platforms, err := s.store.GetPlatforms(r.Context())
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"platforms": platforms,
	})
}

func (s *Server) handleGetPlatformDates(w http.ResponseWriter, r *http.Request) {
	platform := store.NormalizePlatform(r.PathValue("platform"))
	dates, err := s.store.GetPlatformDates(r.Context(), platform)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"platform":     platform,
		"display_name": store.PlatformDisplayName(platform),
		"dates":        dates,
	})
}

func (s *Server) handleGetReport(w http.ResponseWriter, r *http.Request) {
	platform := store.NormalizePlatform(r.PathValue("platform"))
	date := strings.TrimSpace(r.PathValue("date"))
	detail, err := s.store.GetReport(r.Context(), platform, date)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handlePatchReportReview(w http.ResponseWriter, r *http.Request) {
	platform := store.NormalizePlatform(r.PathValue("platform"))
	date := strings.TrimSpace(r.PathValue("date"))
	var req store.ReportReviewUpdate
	if err := decodeJSONBody(w, r, maxJSONBodyBytes, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.IsReviewed == nil {
		writeError(w, http.StatusBadRequest, "is_reviewed is required")
		return
	}
	result, err := s.store.UpdateReportReview(r.Context(), platform, date, *req.IsReviewed)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleGetRecommendation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(strings.TrimSpace(r.PathValue("id")), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid recommendation id")
		return
	}
	detail, err := s.store.GetRecommendation(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handlePatchRecommendationFavorite(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(strings.TrimSpace(r.PathValue("id")), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid recommendation id")
		return
	}
	var req store.FavoriteUpdate
	if err := decodeJSONBody(w, r, maxJSONBodyBytes, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := s.store.UpdateRecommendationFavorite(r.Context(), id, req)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"recommendation": updated,
	})
}

func (s *Server) handleGetFavorites(w http.ResponseWriter, r *http.Request) {
	queryValues := r.URL.Query()
	limit, err := parseOptionalInt(queryValues.Get("limit"), 50)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid limit")
		return
	}
	offset, err := parseOptionalInt(queryValues.Get("offset"), 0)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid offset")
		return
	}

	result, err := s.store.GetFavorites(r.Context(), store.FavoritesQuery{
		Platform: queryValues.Get("platform"),
		Query:    queryValues.Get("q"),
		Sort:     queryValues.Get("sort"),
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleGetCollectionDates(w http.ResponseWriter, r *http.Request) {
	dates, err := s.store.GetCollectionDates(r.Context())
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"dates": dates,
	})
}

func (s *Server) handleGetCollectionByDate(w http.ResponseWriter, r *http.Request) {
	date := strings.TrimSpace(r.PathValue("date"))
	queryValues := r.URL.Query()
	page, err := parseOptionalInt(queryValues.Get("page"), 1)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page")
		return
	}
	limit, err := parseOptionalInt(queryValues.Get("limit"), 50)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid limit")
		return
	}

	detail, err := s.store.GetCollectionByDate(r.Context(), date, store.CollectionItemsQuery{
		Source: queryValues.Get("source"),
		Query:  queryValues.Get("q"),
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleGetRawItem(w http.ResponseWriter, r *http.Request) {
	s.handleGetRawItemByID(w, r, r.PathValue("id"))
}

func (s *Server) handleGetRawItemByID(w http.ResponseWriter, r *http.Request, id string) {
	if strings.TrimSpace(id) == "" {
		writeError(w, http.StatusBadRequest, "raw item id is required")
		return
	}
	item, err := s.store.GetRawItem(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"raw_item": item,
	})
}

func (s *Server) handlePatchRawItemFavorite(w http.ResponseWriter, r *http.Request) {
	s.handlePatchRawItemFavoriteByID(w, r, r.PathValue("id"))
}

func (s *Server) handlePatchRawItemFavoriteByID(w http.ResponseWriter, r *http.Request, id string) {
	if strings.TrimSpace(id) == "" {
		writeError(w, http.StatusBadRequest, "raw item id is required")
		return
	}
	var req store.FavoriteUpdate
	if err := decodeJSONBody(w, r, maxJSONBodyBytes, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := s.store.UpdateRawItemFavorite(r.Context(), id, req)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"raw_item": updated,
	})
}

func (s *Server) handleIngestCollection(w http.ResponseWriter, r *http.Request) {
	var payload store.CollectionIngestPayload
	if err := decodeJSONBody(w, r, maxIngestBodyBytes, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	batch, err := s.store.UpsertCollection(r.Context(), &payload)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "ok",
		"batch_id":    batch.BatchID,
		"day":         batch.Day,
		"entry_count": batch.EntryCount,
	})
}

func (s *Server) handleIngestReport(w http.ResponseWriter, r *http.Request) {
	var payload store.ReportIngestPayload
	if err := decodeJSONBody(w, r, maxIngestBodyBytes, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	report, err := s.store.UpsertReport(r.Context(), &payload)
	if err != nil {
		s.writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "ok",
		"report_id":   report.ReportID,
		"platform":    report.Platform,
		"report_date": report.ReportDate,
		"item_count":  report.ItemCount,
	})
}

func (s *Server) writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		s.logger.Error("store operation failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func decodeJSONBody(w http.ResponseWriter, r *http.Request, maxBytes int64, dst any) error {
	if r.Body == nil {
		return fmt.Errorf("request body is empty")
	}
	limited := http.MaxBytesReader(w, r.Body, maxBytes)
	defer limited.Close()

	data, err := io.ReadAll(limited)
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return fmt.Errorf("request body is empty")
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("invalid json: %w", err)
	}
	return nil
}

func parseOptionalInt(raw string, defaultVal int) (int, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return defaultVal, nil
	}
	val, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, err
	}
	return val, nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{
		"error": message,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(payload)
}
