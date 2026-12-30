package backfill_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytetopia/daily-media-platform/internal/backfill"
	"github.com/bytetopia/daily-media-platform/internal/store"
)

func writeJSONFile(t *testing.T, path string, payload any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestBackfillIdempotentAndPreservesFavorites(t *testing.T) {
	hermesDataDir := t.TempDir()
	drRoot := filepath.Join(hermesDataDir, "daily-recommendations")

	// Collection 2026-12-29 using current.json -> manifest.json -> snapshot.json
	batch1Dir := filepath.Join(drRoot, "collections", "2026-12-29", "batch-dec29")
	snap1Path := filepath.Join(batch1Dir, "snapshot.json")
	manifest1Path := filepath.Join(batch1Dir, "manifest.json")
	writeJSONFile(t, snap1Path, map[string]any{
		"batch_id":     "batch-dec29",
		"day":          "2026-12-29",
		"review_date":  "2026-12-28",
		"collected_at": "2026-12-29T09:30:00+08:00",
		"status":       "ok",
		"sources": []map[string]any{
			{"source": "miniflux:news", "ok": true, "count": 1},
		},
		"entries": []map[string]any{
			{
				"id":                "miniflux:news:14813",
				"miniflux_entry_id": 14813,
				"source":            "miniflux:news",
				"feed":              "少数派",
				"title":             "LightLog",
				"url":               "https://sspai.com/post/120982",
				"content":           "Film app",
				"raw_content":       "<p>Film app</p>",
			},
		},
	})
	writeJSONFile(t, manifest1Path, map[string]any{
		"batch_id":      "batch-dec29",
		"day":           "2026-12-29",
		"snapshot_path": snap1Path,
	})
	writeJSONFile(t, filepath.Join(drRoot, "collections", "2026-12-29", "current.json"), map[string]any{
		"manifest_path": manifest1Path,
	})

	// Collection 2026-12-30 without current.json -> fallback to batch snapshot.json
	snap2Path := filepath.Join(drRoot, "collections", "2026-12-30", "batch-dec30", "snapshot.json")
	writeJSONFile(t, snap2Path, map[string]any{
		"batch_id":     "batch-dec30",
		"day":          "2026-12-30",
		"collected_at": "2026-12-30T09:30:00+08:00",
		"status":       "partial",
		"sources": []map[string]any{
			{"source": "miniflux:news", "ok": true, "count": 1},
			{"source": "ifanr:feed", "ok": false},
		},
		"entries": []map[string]any{
			{
				"id":                "miniflux:news:14833",
				"miniflux_entry_id": 14833,
				"source":            "miniflux:news",
				"feed":              "Appinn",
				"title":             "Winc 0.4.0",
				"url":               "https://www.appinn.com/winc/",
				"content":           "Rust editor",
			},
		},
	})

	// Innovation report referencing external review.json and snapshot.json
	extReviewPath := filepath.Join(hermesDataDir, "miniflux-reviews", "2026-12-29", "run-inn1", "review.json")
	extSnapPath := filepath.Join(hermesDataDir, "miniflux-reviews", "2026-12-29", "run-inn1", "snapshot.json")
	writeJSONFile(t, extReviewPath, map[string]any{
		"scope_ids": []int{14813, 14814, 14815},
		"decisions": []map[string]any{
			{"id": 14813, "decision": "keep"},
			{"id": 14814, "decision": "defer"},
			{"id": 14815, "decision": "read"},
		},
		"access_blocked": []map[string]any{
			{"id": 14824, "title": "NotClass", "blocker": "API mismatch"},
		},
	})
	writeJSONFile(t, extSnapPath, map[string]any{
		"sources": []map[string]any{
			{"source": "miniflux:news", "ok": true, "count": 63},
		},
	})
	writeJSONFile(t, filepath.Join(drRoot, "reports", "innovation", "2026-12-29", "run-inn1", "report.json"), map[string]any{
		"report_id":     "innovation:2026-12-29:run-inn1",
		"lane":          "innovation",
		"report_date":   "2026-12-29",
		"review_date":   "2026-12-29",
		"run_id":        "run-inn1",
		"review_path":   extReviewPath,
		"snapshot_path": extSnapPath,
		"mapping": map[string]any{
			"1": map[string]any{
				"number":        1,
				"title":         "LightLog Film App",
				"summary":       "Offline film log",
				"url":           "https://sspai.com/post/120982",
				"candidate_ids": []int{14813},
				"sources":       []map[string]any{{"source": "少数派", "url": "https://sspai.com/post/120982"}},
			},
		},
	})

	// WeChat report with sibling snapshot.json
	wechatRunDir := filepath.Join(drRoot, "reports", "wechat", "2026-12-30", "run-wc1")
	writeJSONFile(t, filepath.Join(wechatRunDir, "snapshot.json"), map[string]any{
		"sources": []map[string]any{{"source": "miniflux:news", "ok": true, "count": 10}},
	})
	writeJSONFile(t, filepath.Join(wechatRunDir, "report.json"), map[string]any{
		"report_id":   "wechat:2026-12-30:run-wc1",
		"lane":        "wechat",
		"report_date": "2026-12-30",
		"run_id":      "run-wc1",
		"mapping": map[string]any{
			"1": map[string]any{
				"number":         1,
				"title":          "Winc 0.4.0",
				"proposed_title": "Fast Rust editor",
				"candidate_ids":  []string{"miniflux:news:14833"},
				"sources":        []map[string]any{{"source": "miniflux:news", "url": "https://www.appinn.com/winc/"}},
			},
		},
	})

	// Redbook report
	writeJSONFile(t, filepath.Join(drRoot, "reports", "redbook", "2026-12-30", "run-rb1", "report.json"), map[string]any{
		"report_id":   "redbook:2026-12-30:run-rb1",
		"lane":        "redbook",
		"report_date": "2026-12-30",
		"run_id":      "run-rb1",
		"mapping": map[string]any{
			"1": map[string]any{
				"number":        1,
				"title":         "WeChat Tip",
				"category":      "tip",
				"candidate_ids": []string{"miniflux:news:14833"},
				"sources":       []map[string]any{{"source": "miniflux:news", "url": "https://www.appinn.com/winc/"}},
			},
		},
	})

	dbPath := filepath.Join(t.TempDir(), "backfill-test.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	sum1, err := backfill.Run(ctx, st, hermesDataDir)
	if err != nil {
		t.Fatalf("first backfill run: %v", err)
	}
	if sum1.CollectionsImported != 2 || sum1.RawItemsImported != 2 || sum1.ReportsImported != 3 || sum1.RecommendationsImported != 3 {
		t.Fatalf("unexpected backfill summary: %+v", sum1)
	}
	if len(sum1.Warnings) != 0 {
		t.Fatalf("expected 0 warnings, got %+v", sum1.Warnings)
	}

	var outBuf bytes.Buffer
	sum1.Print(&outBuf)
	if !strings.Contains(outBuf.String(), "Collections imported:") || !strings.Contains(outBuf.String(), "Reports imported:") {
		t.Fatalf("unexpected printed summary:\n%s", outBuf.String())
	}

	// Verify innovation report captured access_blocked, decisions counts, and sources.
	innRep, err := st.GetReport(ctx, "innovation", "2026-12-29")
	if err != nil {
		t.Fatalf("get innovation report: %v", err)
	}
	if innRep.Report.ScopeCount != 3 || innRep.Report.DeferredCount != 1 || innRep.Report.ReadCount != 1 {
		t.Fatalf("unexpected innovation counts: %+v", innRep.Report)
	}
	if len(innRep.AccessBlocked) != 1 || len(innRep.Sources) != 1 {
		t.Fatalf("expected access_blocked and sources loaded, got blocked=%d sources=%d", len(innRep.AccessBlocked), len(innRep.Sources))
	}

	// Favorite recommendation and raw item before running backfill a second time.
	favTrue := true
	recNote := "Keep this insight"
	rawNote := "Original article"
	recID := innRep.Recommendations[0].ID
	if _, err := st.UpdateRecommendationFavorite(ctx, recID, store.FavoriteUpdate{
		IsFavorited: &favTrue,
		UserNote:    &recNote,
	}); err != nil {
		t.Fatalf("favorite rec: %v", err)
	}
	if _, err := st.UpdateRawItemFavorite(ctx, "miniflux:news:14813", store.FavoriteUpdate{
		IsFavorited: &favTrue,
		UserNote:    &rawNote,
	}); err != nil {
		t.Fatalf("favorite raw item: %v", err)
	}

	// Second run MUST be idempotent and preserve favorites/notes!
	sum2, err := backfill.Run(ctx, st, hermesDataDir)
	if err != nil {
		t.Fatalf("second backfill run: %v", err)
	}
	if sum2.CollectionsImported != 2 || sum2.ReportsImported != 3 {
		t.Fatalf("unexpected second backfill summary: %+v", sum2)
	}

	recAfter, err := st.GetRecommendation(ctx, recID)
	if err != nil {
		t.Fatalf("get rec after re-backfill: %v", err)
	}
	if !recAfter.Recommendation.IsFavorited || recAfter.Recommendation.UserNote != recNote {
		t.Fatalf("expected rec favorite/note preserved, got %+v", recAfter.Recommendation)
	}

	rawAfter, err := st.GetRawItem(ctx, "miniflux:news:14813")
	if err != nil {
		t.Fatalf("get raw item after re-backfill: %v", err)
	}
	if !rawAfter.IsFavorited || rawAfter.UserNote != rawNote {
		t.Fatalf("expected raw item favorite/note preserved, got %+v", rawAfter)
	}
}
