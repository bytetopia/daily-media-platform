package store_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytetopia/daily-media-platform/internal/store"
)

func openTestStore(t *testing.T) *store.Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test-daily-media.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open test store: %v", err)
	}
	t.Cleanup(func() {
		_ = st.Close()
	})
	return st
}

func TestSQLitePragmas(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()

	var journalMode string
	if err := st.DB().QueryRowContext(ctx, "PRAGMA journal_mode;").Scan(&journalMode); err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if strings.ToLower(journalMode) != "wal" {
		t.Fatalf("expected WAL journal_mode, got %q", journalMode)
	}

	var foreignKeys int
	if err := st.DB().QueryRowContext(ctx, "PRAGMA foreign_keys;").Scan(&foreignKeys); err != nil {
		t.Fatalf("query foreign_keys: %v", err)
	}
	if foreignKeys != 1 {
		t.Fatalf("expected foreign_keys=1, got %d", foreignKeys)
	}

	var busyTimeout int
	if err := st.DB().QueryRowContext(ctx, "PRAGMA busy_timeout;").Scan(&busyTimeout); err != nil {
		t.Fatalf("query busy_timeout: %v", err)
	}
	if busyTimeout != 5000 {
		t.Fatalf("expected busy_timeout=5000, got %d", busyTimeout)
	}
}

func TestCollectionUpsertQueryAndFavoritePreservation(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()

	minifluxID := int64(14813)
	batch1 := &store.CollectionIngestPayload{
		BatchID:     "batch-2026-12-29",
		Day:         "2026-12-29",
		ReviewDate:  "2026-12-28",
		CollectedAt: "2026-12-29T09:30:00+08:00",
		Status:      "partial",
		Sources: json.RawMessage(`[
			{"source":"miniflux:news","ok":true,"count":1},
			{"source":"sspai:热门文章","ok":true,"count":1},
			{"source":"ifanr:feed","ok":false,"error":"human_verification"}
		]`),
		HealthAlerts: json.RawMessage(`[{"source":"ifanr:feed","reason":"human_verification"}]`),
		Entries: []store.CollectionEntryInput{
			{
				ID:                 "miniflux:news:14813",
				MinifluxEntryID:    &minifluxID,
				Source:             "miniflux:news",
				Feed:               "少数派",
				Title:              "LightLog Film Photography App",
				URL:                "https://sspai.com/post/120982",
				CanonicalURL:       "https://sspai.com/post/120982",
				PublishedAt:        "2026-12-29T01:00:00Z",
				Content:            "Offline film photography logger for iOS",
				RawContent:         "<p>Full HTML content for LightLog</p>",
				Signal:             "rss",
				StatusAtCollection: "unread",
				InnovationEligible: true,
			},
			{
				ID:                 "sspai:热门文章:sspai:118799",
				Source:             "sspai:热门文章",
				Feed:               "sspai",
				Title:              "Multi-day Hot Article",
				URL:                "https://sspai.com/post/118799",
				CanonicalURL:       "https://sspai.com/post/118799",
				PublishedAt:        "2026-12-28T10:00:00Z",
				Content:            "Appears on both Dec 29 and Dec 30",
				RawContent:         "<div>Hot article HTML</div>",
				StatusAtCollection: "collected",
			},
		},
	}

	res1, err := st.UpsertCollection(ctx, batch1)
	if err != nil {
		t.Fatalf("upsert batch1: %v", err)
	}
	if res1.EntryCount != 2 {
		t.Fatalf("expected entry_count 2, got %d", res1.EntryCount)
	}

	// Favorite a raw item with a user note.
	favTrue := true
	note := "Reference for local-first UX"
	updatedRaw, err := st.UpdateRawItemFavorite(ctx, "miniflux:news:14813", store.FavoriteUpdate{
		IsFavorited: &favTrue,
		UserNote:    &note,
	})
	if err != nil {
		t.Fatalf("favorite raw item: %v", err)
	}
	if !updatedRaw.IsFavorited || updatedRaw.UserNote != note || updatedRaw.FavoritedAt == "" {
		t.Fatalf("unexpected favorited raw item: %+v", updatedRaw)
	}

	// Update favorite without providing user_note -> keeps existing note.
	updatedRaw2, err := st.UpdateRawItemFavorite(ctx, "miniflux:news:14813", store.FavoriteUpdate{
		IsFavorited: &favTrue,
	})
	if err != nil {
		t.Fatalf("update raw item favorite omitting note: %v", err)
	}
	if updatedRaw2.UserNote != note {
		t.Fatalf("expected note %q to be preserved, got %q", note, updatedRaw2.UserNote)
	}

	// Ingest a second day containing the overlapping hot article and re-ingesting updated LightLog.
	batch2 := &store.CollectionIngestPayload{
		BatchID:     "batch-2026-12-30",
		Day:         "2026-12-30",
		ReviewDate:  "2026-12-29",
		CollectedAt: "2026-12-30T09:30:00+08:00",
		Status:      "ok",
		Sources:     json.RawMessage(`[{"source":"sspai:热门文章","ok":true,"count":1}]`),
		Entries: []store.CollectionEntryInput{
			{
				ID:           "sspai:热门文章:sspai:118799",
				Source:       "sspai:热门文章",
				Feed:         "sspai",
				Title:        "Multi-day Hot Article",
				URL:          "https://sspai.com/post/118799",
				CanonicalURL: "https://sspai.com/post/118799",
				PublishedAt:  "2026-12-28T10:00:00Z",
				Content:      "Appears on both Dec 29 and Dec 30",
			},
			{
				ID:           "theverge:feed:https://www.theverge.com/?p=1051747",
				Source:       "theverge:feed",
				Feed:         "The Verge",
				Title:        "Slash and Query ID Test",
				URL:          "https://www.theverge.com/?p=1051747",
				CanonicalURL: "https://www.theverge.com/?p=1051747",
				PublishedAt:  "2026-12-30T02:00:00Z",
				Content:      "Verge article body",
			},
		},
	}
	if _, err := st.UpsertCollection(ctx, batch2); err != nil {
		t.Fatalf("upsert batch2: %v", err)
	}

	// Re-ingest batch1 with updated title -> must preserve favorite & note!
	batch1.Entries[0].Title = "LightLog Film Photography App (Updated)"
	if _, err := st.UpsertCollection(ctx, batch1); err != nil {
		t.Fatalf("re-upsert batch1: %v", err)
	}

	rawDetail, err := st.GetRawItem(ctx, "miniflux:news:14813")
	if err != nil {
		t.Fatalf("get raw item: %v", err)
	}
	if rawDetail.Title != "LightLog Film Photography App (Updated)" {
		t.Fatalf("expected updated title, got %q", rawDetail.Title)
	}
	if !rawDetail.IsFavorited || rawDetail.UserNote != note || rawDetail.FavoritedAt != updatedRaw.FavoritedAt {
		t.Fatalf("expected favorite state preserved after re-ingest, got %+v", rawDetail)
	}
	if rawDetail.RawContent != "<p>Full HTML content for LightLog</p>" {
		t.Fatalf("expected raw_content returned by GetRawItem, got %q", rawDetail.RawContent)
	}

	// Collection dates sorted newest first with ok/failed source counts.
	dates, err := st.GetCollectionDates(ctx)
	if err != nil {
		t.Fatalf("get collection dates: %v", err)
	}
	if len(dates) != 2 || dates[0].Day != "2026-12-30" || dates[1].Day != "2026-12-29" {
		t.Fatalf("unexpected collection dates: %+v", dates)
	}
	if dates[1].OKSources != 2 || dates[1].FailedSources != 1 {
		t.Fatalf("expected 2 ok and 1 failed sources on 2026-12-29, got ok=%d failed=%d", dates[1].OKSources, dates[1].FailedSources)
	}

	// Dec 29 collection MUST still contain the multi-day article even after Dec 30 was ingested.
	col29, err := st.GetCollectionByDate(ctx, "2026-12-29", store.CollectionItemsQuery{Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("get collection 2026-12-29: %v", err)
	}
	if col29.Total != 2 || len(col29.Items) != 2 {
		t.Fatalf("expected 2 items for 2026-12-29, got total=%d len=%d", col29.Total, len(col29.Items))
	}
	if len(col29.SourceCounts) != 2 {
		t.Fatalf("expected 2 source_counts, got %+v", col29.SourceCounts)
	}

	// Filtering & pagination on Dec 29.
	filtered, err := st.GetCollectionByDate(ctx, "2026-12-29", store.CollectionItemsQuery{
		Source: "miniflux:news",
		Query:  "lightlog",
		Page:   1,
		Limit:  1,
	})
	if err != nil {
		t.Fatalf("filter collection: %v", err)
	}
	if filtered.Total != 1 || filtered.TotalPages != 1 || len(filtered.Items) != 1 || filtered.Items[0].ID != "miniflux:news:14813" {
		t.Fatalf("unexpected filtered collection result: %+v", filtered)
	}
}

func TestReportUpsertPreservesFavoritesAndLinksRawItems(t *testing.T) {
	st := openTestStore(t)
	ctx := context.Background()

	minifluxID := int64(14813)
	_, err := st.UpsertCollection(ctx, &store.CollectionIngestPayload{
		BatchID: "batch-2026-12-29",
		Day:     "2026-12-29",
		Entries: []store.CollectionEntryInput{
			{
				ID:              "miniflux:news:14813",
				MinifluxEntryID: &minifluxID,
				Source:          "miniflux:news",
				Title:           "LightLog Post",
				URL:             "https://sspai.com/post/120982",
				CanonicalURL:    "https://sspai.com/post/120982",
				Content:         "Detailed article body",
			},
			{
				ID:           "v2ex:hot:1268436",
				Source:       "v2ex:hot",
				Title:        "WeChat 4.2.1 Remote Desktop Issue",
				URL:          "https://www.v2ex.com/t/1268436#reply27",
				CanonicalURL: "https://www.v2ex.com/t/1268436",
				Content:      "V2EX thread content",
			},
		},
	})
	if err != nil {
		t.Fatalf("seed collection: %v", err)
	}

	// 1. Innovation report with mapping object + integer candidate_ids + review decisions + access_blocked + snapshot sources.
	innovationPayload := &store.ReportIngestPayload{
		ReportEnvelope: store.ReportEnvelope{
			ReportID:          "innovation:2026-12-29:run1",
			Lane:              "innovation",
			ReportDate:        "2026-12-29",
			ReviewDate:        "2026-12-29",
			RunID:             "run1",
			CollectionDate:    "2026-12-30",
			CollectionBatchID: "batch-2026-12-29",
			Mapping: json.RawMessage(`{
				"1": {
					"number": 1,
					"title": "LightLog Offline Film App",
					"topic_key": "lightlog-film-exif",
					"summary": "Offline iOS app for film photography",
					"why_now": "Featured on sspai",
					"angle": "Tiered input design",
					"caveat": "Niche audience",
					"url": "https://sspai.com/post/120982",
					"candidate_ids": [14813],
					"sources": [{"source": "少数派", "url": "https://sspai.com/post/120982"}]
				},
				"2": {
					"number": 2,
					"title": "visiongrep Local CLIP",
					"topic_key": "visiongrep-clip",
					"summary": "Local image search for coding agents",
					"url": "https://github.com/example/visiongrep",
					"candidate_ids": [14814]
				}
			}`),
		},
		Review: &store.ReviewPayload{
			ScopeIDs: []store.FlexibleString{"14813", "14814", "14815"},
			Decisions: []store.ReviewDecisionInput{
				{ID: "14813", Decision: "keep"},
				{ID: "14814", Decision: "defer"},
				{ID: "14815", Decision: "read"},
			},
			AccessBlocked: json.RawMessage(`[{"id":14824,"title":"NotClass","blocker":"API mismatch"}]`),
		},
		Snapshot: &store.SnapshotPayload{
			Sources: json.RawMessage(`[{"source":"miniflux:news","ok":true,"count":63}]`),
		},
	}

	rep, err := st.UpsertReport(ctx, innovationPayload)
	if err != nil {
		t.Fatalf("upsert innovation report: %v", err)
	}
	if rep.ItemCount != 2 || rep.ScopeCount != 3 || rep.DeferredCount != 1 || rep.ReadCount != 1 {
		t.Fatalf("unexpected report counts: %+v", rep)
	}

	detail, err := st.GetReport(ctx, "innovation", "2026-12-29")
	if err != nil {
		t.Fatalf("get innovation report: %v", err)
	}
	if len(detail.Recommendations) != 2 || len(detail.AccessBlocked) != 1 || len(detail.Sources) != 1 {
		t.Fatalf("unexpected report detail: recs=%d blocked=%d sources=%d",
			len(detail.Recommendations), len(detail.AccessBlocked), len(detail.Sources))
	}

	rec1 := detail.Recommendations[0]
	// Favorite recommendation #1 with a user note.
	favTrue := true
	note := "Great UX pattern for Keepory"
	favRec, err := st.UpdateRecommendationFavorite(ctx, rec1.ID, store.FavoriteUpdate{
		IsFavorited: &favTrue,
		UserNote:    &note,
	})
	if err != nil {
		t.Fatalf("favorite recommendation: %v", err)
	}
	if !favRec.IsFavorited || favRec.UserNote != note || favRec.FavoritedAt == "" {
		t.Fatalf("unexpected favorited recommendation: %+v", favRec)
	}

	// CRITICAL: Re-ingest the SAME (platform, report_date) with a NEW run_id/report_id and updated title/summary!
	innovationPayload.ReportID = "innovation:2026-12-29:run2"
	innovationPayload.RunID = "run2"
	innovationPayload.Mapping = json.RawMessage(`[
		{
			"number": 1,
			"title": "LightLog Offline Film App v2",
			"topic_key": "lightlog-film-exif",
			"summary": "Updated summary after re-run",
			"url": "https://sspai.com/post/120982",
			"candidate_ids": [14813],
			"sources": [{"source": "少数派", "url": "https://sspai.com/post/120982"}]
		},
		{
			"number": 2,
			"title": "visiongrep Local CLIP",
			"topic_key": "visiongrep-clip",
			"summary": "Local image search for coding agents",
			"url": "https://github.com/example/visiongrep",
			"candidate_ids": [14814]
		}
	]`)

	if _, err := st.UpsertReport(ctx, innovationPayload); err != nil {
		t.Fatalf("re-upsert innovation report with new run_id: %v", err)
	}

	recDetail, err := st.GetRecommendation(ctx, rec1.ID)
	if err != nil {
		t.Fatalf("get recommendation after re-ingest: %v", err)
	}
	if recDetail.Recommendation.Title != "LightLog Offline Film App v2" {
		t.Fatalf("expected updated title, got %q", recDetail.Recommendation.Title)
	}
	if !recDetail.Recommendation.IsFavorited || recDetail.Recommendation.UserNote != note || recDetail.Recommendation.FavoritedAt != favRec.FavoritedAt {
		t.Fatalf("expected favorite/note/favorited_at preserved after re-ingest, got %+v", recDetail.Recommendation)
	}
	if recDetail.Recommendation.ReportID != "innovation:2026-12-29:run2" {
		t.Fatalf("expected cascaded report_id run2, got %q", recDetail.Recommendation.ReportID)
	}
	if len(recDetail.RawItems) != 1 || recDetail.RawItems[0].ID != "miniflux:news:14813" {
		t.Fatalf("expected linked raw item miniflux:news:14813, got %+v", recDetail.RawItems)
	}

	// 2. Redbook report without top-level url (must fallback to sources[0].url) and link raw item by URL.
	redbookPayload := &store.ReportIngestPayload{
		ReportEnvelope: store.ReportEnvelope{
			Lane:       "redbook",
			ReportDate: "2026-12-30",
			RunID:      "rb-run1",
			Mapping: json.RawMessage(`{
				"1": {
					"number": 1,
					"title": "WeChat macOS 4.2.1 Remote Desktop Tip",
					"proposed_title": "Don't upgrade WeChat 4.2.1 if you use remote desktop",
					"category": "tip",
					"summary": "Window turns transparent on screen sharing",
					"candidate_ids": ["nonexistent:id"],
					"sources": [{"source": "miniflux:news", "url": "https://www.v2ex.com/t/1268436#reply27"}]
				}
			}`),
		},
	}
	if _, err := st.UpsertReport(ctx, redbookPayload); err != nil {
		t.Fatalf("upsert redbook report: %v", err)
	}
	rbDetail, err := st.GetReport(ctx, "redbook", "2026-12-30")
	if err != nil {
		t.Fatalf("get redbook report: %v", err)
	}
	rbRec := rbDetail.Recommendations[0]
	if rbRec.URL != "https://www.v2ex.com/t/1268436#reply27" {
		t.Fatalf("expected url fallback from sources[0].url, got %q", rbRec.URL)
	}
	rbRecDetail, err := st.GetRecommendation(ctx, rbRec.ID)
	if err != nil {
		t.Fatalf("get redbook recommendation: %v", err)
	}
	if len(rbRecDetail.RawItems) != 1 || rbRecDetail.RawItems[0].ID != "v2ex:hot:1268436" {
		t.Fatalf("expected raw item linked by URL, got %+v", rbRecDetail.RawItems)
	}

	// Favorite redbook rec slightly later so favorited_at ordering is distinct.
	time.Sleep(10 * time.Millisecond)
	// Force distinct RFC3339 timestamps by setting an earlier favorited_at on innovation rec.
	_, err = st.DB().ExecContext(ctx, `UPDATE recommendations SET favorited_at = '2026-12-29T10:00:00Z' WHERE id = ?`, rec1.ID)
	if err != nil {
		t.Fatalf("adjust favorited_at: %v", err)
	}
	rbNote := "Short carousel idea"
	if _, err := st.UpdateRecommendationFavorite(ctx, rbRec.ID, store.FavoriteUpdate{
		IsFavorited: &favTrue,
		UserNote:    &rbNote,
	}); err != nil {
		t.Fatalf("favorite redbook rec: %v", err)
	}

	// Test GetPlatforms summary.
	platforms, err := st.GetPlatforms(ctx)
	if err != nil {
		t.Fatalf("get platforms: %v", err)
	}
	if len(platforms) != 3 {
		t.Fatalf("expected 3 platforms, got %d", len(platforms))
	}
	if platforms[0].Platform != "redbook" || platforms[0].DisplayName != "小红书短图文" || platforms[0].FavoriteCount != 1 {
		t.Fatalf("unexpected redbook summary: %+v", platforms[0])
	}
	if platforms[1].Platform != "wechat" || platforms[1].DisplayName != "一只技术宅公众号" || platforms[1].TotalReports != 0 {
		t.Fatalf("unexpected wechat summary: %+v", platforms[1])
	}
	if platforms[2].Platform != "innovation" || platforms[2].DisplayName != "产品创新灵感" || platforms[2].TotalRecommendations != 2 || platforms[2].FavoriteCount != 1 {
		t.Fatalf("unexpected innovation summary: %+v", platforms[2])
	}

	// Test GetFavorites search, platform filter, sorting, pagination.
	allFavs, err := st.GetFavorites(ctx, store.FavoritesQuery{Sort: "favorited_at", Limit: 10})
	if err != nil {
		t.Fatalf("get all favorites: %v", err)
	}
	if allFavs.Total != 2 || len(allFavs.Items) != 2 || allFavs.Items[0].Platform != "redbook" {
		t.Fatalf("unexpected favorites order by favorited_at: %+v", allFavs)
	}

	searchFavs, err := st.GetFavorites(ctx, store.FavoritesQuery{Query: "Keepory"})
	if err != nil {
		t.Fatalf("search favorites by note: %v", err)
	}
	if searchFavs.Total != 1 || searchFavs.Items[0].ID != rec1.ID {
		t.Fatalf("expected Keepory note match, got %+v", searchFavs)
	}

	platFavs, err := st.GetFavorites(ctx, store.FavoritesQuery{Platform: "innovation", Sort: "report_date"})
	if err != nil {
		t.Fatalf("filter favorites by platform: %v", err)
	}
	if platFavs.Total != 1 || platFavs.Items[0].Platform != "innovation" {
		t.Fatalf("unexpected platform favorites: %+v", platFavs)
	}

	// Unfavorite clears favorited_at while keeping note when user_note is omitted.
	favFalse := false
	unfav, err := st.UpdateRecommendationFavorite(ctx, rec1.ID, store.FavoriteUpdate{IsFavorited: &favFalse})
	if err != nil {
		t.Fatalf("unfavorite recommendation: %v", err)
	}
	if unfav.IsFavorited || unfav.FavoritedAt != "" || unfav.UserNote != note {
		t.Fatalf("unexpected unfavorite state: %+v", unfav)
	}
}
