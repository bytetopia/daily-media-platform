package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytetopia/daily-media-platform/internal/api"
	"github.com/bytetopia/daily-media-platform/internal/store"
)

func newTestServer(t *testing.T, apiToken string) (*httptest.Server, *store.Store) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "api-test.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open test store: %v", err)
	}
	t.Cleanup(func() {
		_ = st.Close()
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := api.NewServer(st, api.Config{
		PublicBaseURL: "http://192.168.6.176:8780",
		APIToken:      apiToken,
		Logger:        logger,
	})
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	return ts, st
}

func doJSON(t *testing.T, method, endpoint string, body any, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, endpoint, reader)
	if err != nil {
		t.Fatalf("new request %s %s: %v", method, endpoint, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, val := range headers {
		req.Header.Set(key, val)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("execute %s %s: %v", method, endpoint, err)
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	return resp, respBytes
}

func TestAPIHealthAndAuth(t *testing.T) {
	ts, _ := newTestServer(t, "secret-token-123")

	resp, body := doJSON(t, http.MethodGet, ts.URL+"/api/health", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on health, got %d: %s", resp.StatusCode, body)
	}
	var health map[string]any
	if err := json.Unmarshal(body, &health); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if health["status"] != "ok" || health["db"] != "ok" {
		t.Fatalf("unexpected health payload: %+v", health)
	}

	colPayload := map[string]any{
		"batch_id": "b1",
		"day":      "2026-12-30",
		"entries":  []any{},
	}

	// Missing token -> 401
	resp, _ = doJSON(t, http.MethodPost, ts.URL+"/api/ingest/collection", colPayload, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", resp.StatusCode)
	}

	// Wrong token -> 401
	resp, _ = doJSON(t, http.MethodPost, ts.URL+"/api/ingest/collection", colPayload, map[string]string{
		"Authorization": "Bearer wrong-token",
	})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 with wrong token, got %d", resp.StatusCode)
	}

	// Valid Bearer token -> 200
	resp, body = doJSON(t, http.MethodPost, ts.URL+"/api/ingest/collection", colPayload, map[string]string{
		"Authorization": "Bearer secret-token-123",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 with bearer token, got %d: %s", resp.StatusCode, body)
	}

	// Valid X-API-Token -> 200
	resp, body = doJSON(t, http.MethodPost, ts.URL+"/api/ingest/collection", colPayload, map[string]string{
		"X-API-Token": "secret-token-123",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 with X-API-Token, got %d: %s", resp.StatusCode, body)
	}
}

func TestEndToEndIngestQueryFavoritesRawItemsAndSPA(t *testing.T) {
	ts, _ := newTestServer(t, "")

	slashItemID := "theverge:feed:theverge:feed:https://www.theverge.com/?p=1051747"

	// 1. Ingest collection
	colPayload := map[string]any{
		"batch_id":     "8998576f0e4d4bec99f4453b75a792a4",
		"day":          "2026-12-30",
		"review_date":  "2026-12-29",
		"collected_at": "2026-12-30T09:30:31+08:00",
		"status":       "partial",
		"sources": []map[string]any{
			{"source": "miniflux:news", "ok": true, "count": 2},
			{"source": "theverge:feed", "ok": true, "count": 1},
			{"source": "ifanr:feed", "ok": false, "error": "human_verification"},
		},
		"health_alerts": []map[string]any{
			{"source": "ifanr:feed", "reason": "human_verification"},
		},
		"entries": []map[string]any{
			{
				"id":                  "miniflux:news:14833",
				"miniflux_entry_id":   14833,
				"source":              "miniflux:news",
				"feed":                "小众软件",
				"title":               "Winc 0.4.0 Rust Editor",
				"url":                 "https://www.appinn.com/winc/",
				"canonical_url":       "https://www.appinn.com/winc/",
				"published_at":        "2026-12-29T12:00:00Z",
				"content":             "Fast Rust editor opens 3.9GB files",
				"raw_content":         "<article><p>Fast Rust editor opens 3.9GB files</p></article>",
				"innovation_eligible": true,
			},
			{
				"id":                "miniflux:news:14810",
				"miniflux_entry_id": 14810,
				"source":            "miniflux:news",
				"feed":              "V2EX",
				"title":             "WeChat 4.2.1 transparent window",
				"url":               "https://www.v2ex.com/t/1268436#reply27",
				"canonical_url":     "https://www.v2ex.com/t/1268436",
				"published_at":      "2026-12-29T10:00:00Z",
				"content":           "setSharingType hides main window",
				"raw_content":       "<p>setSharingType hides main window</p>",
			},
			{
				"id":            slashItemID,
				"source":        "theverge:feed",
				"feed":          "The Verge",
				"title":         "AI Hardware Review",
				"url":           "https://www.theverge.com/?p=1051747",
				"canonical_url": "https://www.theverge.com/?p=1051747",
				"published_at":  "2026-12-30T01:00:00Z",
				"content":       "Hands on with new wearable",
				"raw_content":   "<div>Full Verge HTML</div>",
			},
		},
	}

	resp, body := doJSON(t, http.MethodPost, ts.URL+"/api/ingest/collection", colPayload, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ingest collection failed (%d): %s", resp.StatusCode, body)
	}

	// 2. Ingest wechat report (mapping as object) & redbook report (mapping as list)
	wechatReport := map[string]any{
		"report_id":           "wechat:2026-12-30:run-w1",
		"lane":                "wechat",
		"report_date":         "2026-12-30",
		"review_date":         "2026-12-30",
		"run_id":              "run-w1",
		"collection_date":     "2026-12-30",
		"collection_batch_id": "8998576f0e4d4bec99f4453b75a792a4",
		"mapping": map[string]any{
			"1": map[string]any{
				"number":         1,
				"title":          "Winc 0.4.0 轻量开源编辑器",
				"proposed_title": "不到 15MB 的开源编辑器连 3.9GB 文件都能秒开",
				"summary":        "Rust 开发的免费开源编辑器，冷启动 95ms",
				"why_now":        "0.4.0 新增插件与 WSL 支持",
				"angle":          "对比记事本和 VS Code 内存占用",
				"caveat":         "Windows 实测待验证",
				"candidate_ids":  []any{"miniflux:news:14833"},
				"sources": []map[string]any{
					{"source": "miniflux:news", "url": "https://www.appinn.com/winc/"},
				},
			},
			"2": map[string]any{
				"number":        2,
				"title":         "Second WeChat Topic",
				"summary":       "Another tech deep dive",
				"url":           "https://example.com/second",
				"candidate_ids": []any{"miniflux:news:99999"},
			},
		},
		"review": map[string]any{
			"access_blocked": []map[string]any{
				{"id": 999, "title": "Blocked Source", "blocker": "403"},
			},
			"decisions": []map[string]any{
				{"id": "miniflux:news:14833", "decision": "keep"},
				{"id": "miniflux:news:14810", "decision": "read"},
				{"id": "x1", "decision": "defer"},
			},
		},
		"snapshot": map[string]any{
			"sources": []map[string]any{
				{"source": "miniflux:news", "ok": true, "count": 2},
			},
		},
	}

	resp, body = doJSON(t, http.MethodPost, ts.URL+"/api/ingest/report", wechatReport, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ingest wechat report failed (%d): %s", resp.StatusCode, body)
	}

	redbookReport := map[string]any{
		"platform":    "redbook",
		"report_date": "2026-12-30",
		"run_id":      "run-r1",
		"mapping": []map[string]any{
			{
				"number":         1,
				"title":          "微信 macOS 4.2.1 远程桌面避坑",
				"proposed_title": "用远程桌面连 Mac 先别升微信 4.2.1",
				"category":       "tip",
				"summary":        "主窗口在远程桌面里变透明",
				"candidate_ids":  []any{14810},
				"sources": []map[string]any{
					{"source": "miniflux:news", "url": "https://www.v2ex.com/t/1268436#reply27"},
				},
			},
		},
	}

	resp, body = doJSON(t, http.MethodPost, ts.URL+"/api/ingest/report", redbookReport, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ingest redbook report failed (%d): %s", resp.StatusCode, body)
	}

	// 3. GET /api/platforms
	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/platforms", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/platforms failed (%d): %s", resp.StatusCode, body)
	}
	var platformsResp struct {
		Platforms []store.PlatformSummary `json:"platforms"`
	}
	if err := json.Unmarshal(body, &platformsResp); err != nil {
		t.Fatalf("decode platforms: %v", err)
	}
	if len(platformsResp.Platforms) != 3 {
		t.Fatalf("expected 3 platforms, got %d", len(platformsResp.Platforms))
	}
	if platformsResp.Platforms[0].DisplayName != "小红书短图文" || platformsResp.Platforms[1].DisplayName != "一只技术宅公众号" || platformsResp.Platforms[2].DisplayName != "产品创新灵感" {
		t.Fatalf("unexpected platform display names: %+v", platformsResp.Platforms)
	}
	if platformsResp.Platforms[0].UnreviewedCount != 1 || platformsResp.Platforms[1].UnreviewedCount != 1 || platformsResp.Platforms[2].UnreviewedCount != 0 {
		t.Fatalf("unexpected initial unreviewed counts: %+v", platformsResp.Platforms)
	}

	// 4. GET /api/platforms/{platform}/dates & invalid platform
	resp, _ = doJSON(t, http.MethodGet, ts.URL+"/api/platforms/invalid/dates", nil, nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid platform, got %d", resp.StatusCode)
	}
	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/platforms/wechat/dates", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET wechat dates failed (%d): %s", resp.StatusCode, body)
	}
	var datesResp struct {
		Dates []store.ReportDateSummary `json:"dates"`
	}
	if err := json.Unmarshal(body, &datesResp); err != nil {
		t.Fatalf("decode wechat dates: %v", err)
	}
	if len(datesResp.Dates) != 1 || datesResp.Dates[0].ReportDate != "2026-12-30" || datesResp.Dates[0].ItemCount != 2 {
		t.Fatalf("unexpected wechat dates: %+v", datesResp.Dates)
	}
	if datesResp.Dates[0].IsReviewed || datesResp.Dates[0].ReviewedAt != "" {
		t.Fatalf("expected wechat date initially unreviewed, got %+v", datesResp.Dates[0])
	}

	// 5. GET /api/platforms/{platform}/reports/{date}
	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/platforms/wechat/reports/2026-12-30", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET wechat report failed (%d): %s", resp.StatusCode, body)
	}
	var reportResp store.ReportDetail
	if err := json.Unmarshal(body, &reportResp); err != nil {
		t.Fatalf("decode report detail: %v", err)
	}
	if len(reportResp.Recommendations) != 2 || len(reportResp.AccessBlocked) != 1 || len(reportResp.Sources) != 1 {
		t.Fatalf("unexpected report detail: %+v", reportResp)
	}
	if reportResp.Report.DeferredCount != 1 || reportResp.Report.ReadCount != 1 || reportResp.Report.ScopeCount != 3 {
		t.Fatalf("unexpected decision counts: %+v", reportResp.Report)
	}
	if reportResp.Report.IsReviewed || reportResp.Report.ReviewedAt != "" {
		t.Fatalf("expected wechat report initially unreviewed, got %+v", reportResp.Report)
	}
	rec1ID := reportResp.Recommendations[0].ID

	// 6. GET /api/recommendations/{id} with linked raw items
	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/recommendations/"+strconvInt64(rec1ID), nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET recommendation detail failed (%d): %s", resp.StatusCode, body)
	}
	var recDetailResp store.RecommendationDetail
	if err := json.Unmarshal(body, &recDetailResp); err != nil {
		t.Fatalf("decode rec detail: %v", err)
	}
	if len(recDetailResp.RawItems) != 1 || recDetailResp.RawItems[0].ID != "miniflux:news:14833" {
		t.Fatalf("expected linked raw item miniflux:news:14833, got %+v", recDetailResp.RawItems)
	}

	// 7. PATCH /api/recommendations/{id}/favorite + omit note keeps existing note + re-ingest preserves favorite & note
	resp, body = doJSON(t, http.MethodPatch, ts.URL+"/api/recommendations/"+strconvInt64(rec1ID)+"/favorite", map[string]any{
		"is_favorited": true,
		"user_note":    "Write weekend article about Winc",
	}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH favorite failed (%d): %s", resp.StatusCode, body)
	}

	// Omit user_note -> keeps existing note
	resp, body = doJSON(t, http.MethodPatch, ts.URL+"/api/recommendations/"+strconvInt64(rec1ID)+"/favorite", map[string]any{
		"is_favorited": true,
	}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH favorite omit note failed (%d): %s", resp.StatusCode, body)
	}
	var favPatchResp struct {
		Recommendation store.Recommendation `json:"recommendation"`
	}
	if err := json.Unmarshal(body, &favPatchResp); err != nil {
		t.Fatalf("decode fav patch resp: %v", err)
	}
	if !favPatchResp.Recommendation.IsFavorited || favPatchResp.Recommendation.UserNote != "Write weekend article about Winc" {
		t.Fatalf("expected preserved note, got %+v", favPatchResp.Recommendation)
	}

	// Re-ingest report -> favorite & note MUST survive!
	resp, body = doJSON(t, http.MethodPost, ts.URL+"/api/ingest/report", wechatReport, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("re-ingest report failed (%d): %s", resp.StatusCode, body)
	}
	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/favorites?platform=wechat&q=Winc&sort=report_date&limit=10&offset=0", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET favorites failed (%d): %s", resp.StatusCode, body)
	}
	var favsResp store.FavoritesResult
	if err := json.Unmarshal(body, &favsResp); err != nil {
		t.Fatalf("decode favorites: %v", err)
	}
	if favsResp.Total != 1 || len(favsResp.Items) != 1 || favsResp.Items[0].UserNote != "Write weekend article about Winc" {
		t.Fatalf("expected favorite preserved after re-ingest, got %+v", favsResp)
	}

	// 7b. PATCH /api/platforms/{platform}/reports/{date}/review toggle on, preserve across re-ingest, toggle off, 404/400 checks
	resp, _ = doJSON(t, http.MethodPatch, ts.URL+"/api/platforms/wechat/reports/2026-12-01/review", map[string]any{
		"is_reviewed": true,
	}, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for nonexistent report review PATCH, got %d", resp.StatusCode)
	}

	resp, _ = doJSON(t, http.MethodPatch, ts.URL+"/api/platforms/wechat/reports/2026-12-30/review", map[string]any{}, nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 when is_reviewed is missing, got %d", resp.StatusCode)
	}

	resp, body = doJSON(t, http.MethodPatch, ts.URL+"/api/platforms/wechat/reports/2026-12-30/review", map[string]any{
		"is_reviewed": true,
	}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH report review true failed (%d): %s", resp.StatusCode, body)
	}
	var reviewResp store.ReportReviewResult
	if err := json.Unmarshal(body, &reviewResp); err != nil {
		t.Fatalf("decode review response: %v", err)
	}
	if reviewResp.Platform != "wechat" || reviewResp.ReportDate != "2026-12-30" || !reviewResp.IsReviewed || reviewResp.ReviewedAt == "" {
		t.Fatalf("unexpected review response: %+v", reviewResp)
	}
	if _, err := time.Parse(time.RFC3339, reviewResp.ReviewedAt); err != nil {
		t.Fatalf("expected RFC3339 reviewed_at, got %q: %v", reviewResp.ReviewedAt, err)
	}

	// Check unreviewed_count dropped for wechat.
	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/platforms", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/platforms after review failed (%d): %s", resp.StatusCode, body)
	}
	if err := json.Unmarshal(body, &platformsResp); err != nil {
		t.Fatalf("decode platforms after review: %v", err)
	}
	if platformsResp.Platforms[0].UnreviewedCount != 1 || platformsResp.Platforms[1].UnreviewedCount != 0 {
		t.Fatalf("expected redbook=1 and wechat=0 unreviewed_count, got %+v", platformsResp.Platforms)
	}

	// Re-ingest wechat report -> is_reviewed and reviewed_at MUST survive!
	wechatReport["report_id"] = "wechat:2026-12-30:run-w2"
	wechatReport["run_id"] = "run-w2"
	resp, body = doJSON(t, http.MethodPost, ts.URL+"/api/ingest/report", wechatReport, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("re-ingest wechat report after review failed (%d): %s", resp.StatusCode, body)
	}

	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/platforms/wechat/reports/2026-12-30", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET wechat report after re-ingest failed (%d): %s", resp.StatusCode, body)
	}
	if err := json.Unmarshal(body, &reportResp); err != nil {
		t.Fatalf("decode wechat report after re-ingest: %v", err)
	}
	if !reportResp.Report.IsReviewed || reportResp.Report.ReviewedAt != reviewResp.ReviewedAt {
		t.Fatalf("expected review state preserved across re-ingest, got %+v", reportResp.Report)
	}

	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/platforms/wechat/dates", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET wechat dates after re-ingest failed (%d): %s", resp.StatusCode, body)
	}
	if err := json.Unmarshal(body, &datesResp); err != nil {
		t.Fatalf("decode wechat dates after re-ingest: %v", err)
	}
	if len(datesResp.Dates) != 1 || !datesResp.Dates[0].IsReviewed || datesResp.Dates[0].ReviewedAt != reviewResp.ReviewedAt {
		t.Fatalf("expected dates review state preserved across re-ingest, got %+v", datesResp.Dates)
	}

	// Toggle review off.
	resp, body = doJSON(t, http.MethodPatch, ts.URL+"/api/platforms/wechat/reports/2026-12-30/review", map[string]any{
		"is_reviewed": false,
	}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH report review false failed (%d): %s", resp.StatusCode, body)
	}
	if err := json.Unmarshal(body, &reviewResp); err != nil {
		t.Fatalf("decode unreview response: %v", err)
	}
	if reviewResp.IsReviewed || reviewResp.ReviewedAt != "" {
		t.Fatalf("expected unreview response cleared, got %+v", reviewResp)
	}

	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/platforms", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/platforms after unreview failed (%d): %s", resp.StatusCode, body)
	}
	if err := json.Unmarshal(body, &platformsResp); err != nil {
		t.Fatalf("decode platforms after unreview: %v", err)
	}
	if platformsResp.Platforms[1].UnreviewedCount != 1 {
		t.Fatalf("expected wechat unreviewed_count=1 after unreview, got %+v", platformsResp.Platforms[1])
	}

	// 8. Collections endpoints: dates + filter + pagination
	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/collections/dates", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET collection dates failed (%d): %s", resp.StatusCode, body)
	}
	var colDatesResp struct {
		Dates []store.CollectionDateSummary `json:"dates"`
	}
	if err := json.Unmarshal(body, &colDatesResp); err != nil {
		t.Fatalf("decode col dates: %v", err)
	}
	if len(colDatesResp.Dates) != 1 || colDatesResp.Dates[0].OKSources != 2 || colDatesResp.Dates[0].FailedSources != 1 {
		t.Fatalf("unexpected collection dates: %+v", colDatesResp.Dates)
	}

	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/collections/2026-12-30?source=miniflux:news&q=Rust&page=1&limit=1", nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET collection detail failed (%d): %s", resp.StatusCode, body)
	}
	var colDetail store.CollectionDetail
	if err := json.Unmarshal(body, &colDetail); err != nil {
		t.Fatalf("decode col detail: %v", err)
	}
	if colDetail.Total != 1 || len(colDetail.Items) != 1 || colDetail.Items[0].ID != "miniflux:news:14833" || len(colDetail.SourceCounts) != 2 {
		t.Fatalf("unexpected collection detail: %+v", colDetail)
	}

	// 9. Raw item GET & PATCH favorite with slashes and '?' in ID!
	encodedSlashID := url.PathEscape(slashItemID)
	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/raw-items/"+encodedSlashID, nil, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET raw item with slashes failed (%d): %s", resp.StatusCode, body)
	}
	var rawGetResp struct {
		RawItem store.RawItem `json:"raw_item"`
	}
	if err := json.Unmarshal(body, &rawGetResp); err != nil {
		t.Fatalf("decode raw item: %v", err)
	}
	if rawGetResp.RawItem.ID != slashItemID || rawGetResp.RawItem.RawContent != "<div>Full Verge HTML</div>" {
		t.Fatalf("unexpected raw item with slashes: %+v", rawGetResp.RawItem)
	}

	resp, body = doJSON(t, http.MethodPatch, ts.URL+"/api/raw-items/"+encodedSlashID+"/favorite", map[string]any{
		"is_favorited": true,
		"user_note":    "Hardware teardown ref",
	}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH raw item favorite with slashes failed (%d): %s", resp.StatusCode, body)
	}
	if err := json.Unmarshal(body, &rawGetResp); err != nil {
		t.Fatalf("decode patched raw item: %v", err)
	}
	if !rawGetResp.RawItem.IsFavorited || rawGetResp.RawItem.UserNote != "Hardware teardown ref" {
		t.Fatalf("unexpected patched raw item: %+v", rawGetResp.RawItem)
	}

	// 10. Unknown /api/ route returns JSON 404 (not HTML)
	resp, body = doJSON(t, http.MethodGet, ts.URL+"/api/nonexistent", nil, nil)
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("expected JSON 404 for unknown /api route, got status=%d ct=%q body=%s",
			resp.StatusCode, resp.Header.Get("Content-Type"), body)
	}

	// 11. SPA fallback routes return HTML 200
	for _, spaPath := range []string{"/", "/p/redbook/2026-12-30", "/favorites", "/raw", "/raw/2026-12-30"} {
		resp, body = doJSON(t, http.MethodGet, ts.URL+spaPath, nil, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 for SPA route %q, got %d", spaPath, resp.StatusCode)
		}
		if !strings.Contains(resp.Header.Get("Content-Type"), "text/html") || !strings.Contains(string(body), "Daily Media Platform") {
			t.Fatalf("unexpected SPA response for %q: ct=%q body=%s", spaPath, resp.Header.Get("Content-Type"), body)
		}
	}
}

func strconvInt64(val int64) string {
	return strings.TrimSpace(json.Number(string(mustMarshal(val))).String())
}

func mustMarshal(val any) []byte {
	raw, err := json.Marshal(val)
	if err != nil {
		panic(err)
	}
	return raw
}
