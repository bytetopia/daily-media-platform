package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(dbPath string) (*Store, error) {
	if dbPath == "" {
		return nil, fmt.Errorf("%w: db path is required", ErrInvalidInput)
	}

	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file:") {
		parentDir := filepath.Dir(dbPath)
		if parentDir != "" && parentDir != "." {
			if err := os.MkdirAll(parentDir, 0o755); err != nil {
				return nil, fmt.Errorf("create db directory %q: %w", parentDir, err)
			}
		}
	}

	dsn := buildSQLiteDSN(dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", dbPath, err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA synchronous = NORMAL;",
	}
	for _, stmt := range pragmas {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("apply pragma %q: %w", stmt, err)
		}
	}

	storeInstance := &Store{db: db}
	if err := storeInstance.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return storeInstance, nil
}

func buildSQLiteDSN(dbPath string) string {
	if strings.HasPrefix(dbPath, "file:") {
		return dbPath
	}
	params := url.Values{}
	params.Add("_pragma", "journal_mode(WAL)")
	params.Add("_pragma", "busy_timeout(5000)")
	params.Add("_pragma", "foreign_keys(ON)")
	params.Add("_pragma", "synchronous(NORMAL)")
	return fmt.Sprintf("file:%s?%s", dbPath, params.Encode())
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *Store) DB() *sql.DB {
	return s.db
}

func (s *Store) migrate(ctx context.Context) error {
	schema := `
CREATE TABLE IF NOT EXISTS collection_batches (
    batch_id TEXT PRIMARY KEY,
    day TEXT NOT NULL,
    review_date TEXT NOT NULL DEFAULT '',
    collected_at TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT '',
    entry_count INTEGER NOT NULL DEFAULT 0,
    sources_json TEXT NOT NULL DEFAULT '[]',
    health_alerts_json TEXT NOT NULL DEFAULT '[]',
    created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_collection_batches_day
    ON collection_batches(day DESC, collected_at DESC);

CREATE TABLE IF NOT EXISTS raw_items (
    id TEXT PRIMARY KEY,
    batch_id TEXT NOT NULL,
    day TEXT NOT NULL,
    source TEXT NOT NULL DEFAULT '',
    feed TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    canonical_url TEXT NOT NULL DEFAULT '',
    published_at TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL DEFAULT '',
    raw_content TEXT NOT NULL DEFAULT '',
    signal TEXT NOT NULL DEFAULT '',
    status_at_collection TEXT NOT NULL DEFAULT '',
    innovation_eligible INTEGER NOT NULL DEFAULT 0,
    miniflux_entry_id INTEGER,
    is_favorited INTEGER NOT NULL DEFAULT 0,
    favorited_at TEXT NOT NULL DEFAULT '',
    user_note TEXT NOT NULL DEFAULT '',
    FOREIGN KEY (batch_id) REFERENCES collection_batches(batch_id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_raw_items_day_source ON raw_items(day, source);
CREATE INDEX IF NOT EXISTS idx_raw_items_url ON raw_items(url);
CREATE INDEX IF NOT EXISTS idx_raw_items_canonical_url ON raw_items(canonical_url);
CREATE INDEX IF NOT EXISTS idx_raw_items_miniflux_id ON raw_items(miniflux_entry_id);
CREATE INDEX IF NOT EXISTS idx_raw_items_favorited ON raw_items(is_favorited, favorited_at DESC);

CREATE TABLE IF NOT EXISTS collection_batch_items (
    batch_id TEXT NOT NULL,
    day TEXT NOT NULL,
    raw_item_id TEXT NOT NULL,
    PRIMARY KEY (batch_id, raw_item_id),
    FOREIGN KEY (batch_id) REFERENCES collection_batches(batch_id) ON DELETE CASCADE,
    FOREIGN KEY (raw_item_id) REFERENCES raw_items(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_collection_batch_items_day
    ON collection_batch_items(day, raw_item_id);

CREATE TABLE IF NOT EXISTS reports (
    report_id TEXT PRIMARY KEY,
    platform TEXT NOT NULL,
    report_date TEXT NOT NULL,
    review_date TEXT NOT NULL DEFAULT '',
    run_id TEXT NOT NULL DEFAULT '',
    collection_date TEXT NOT NULL DEFAULT '',
    collection_batch_id TEXT NOT NULL DEFAULT '',
    item_count INTEGER NOT NULL DEFAULT 0,
    scope_count INTEGER NOT NULL DEFAULT 0,
    deferred_count INTEGER NOT NULL DEFAULT 0,
    read_count INTEGER NOT NULL DEFAULT 0,
    access_blocked_json TEXT NOT NULL DEFAULT '[]',
    sources_json TEXT NOT NULL DEFAULT '[]',
    is_reviewed INTEGER NOT NULL DEFAULT 0,
    reviewed_at TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    UNIQUE(platform, report_date)
);
CREATE INDEX IF NOT EXISTS idx_reports_platform_date
    ON reports(platform, report_date DESC);

CREATE TABLE IF NOT EXISTS recommendations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    report_id TEXT NOT NULL,
    platform TEXT NOT NULL,
    report_date TEXT NOT NULL,
    number INTEGER NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    proposed_title TEXT NOT NULL DEFAULT '',
    category TEXT NOT NULL DEFAULT '',
    topic_key TEXT NOT NULL DEFAULT '',
    summary TEXT NOT NULL DEFAULT '',
    why_now TEXT NOT NULL DEFAULT '',
    angle TEXT NOT NULL DEFAULT '',
    caveat TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    sources_json TEXT NOT NULL DEFAULT '[]',
    candidate_ids_json TEXT NOT NULL DEFAULT '[]',
    is_favorited INTEGER NOT NULL DEFAULT 0,
    favorited_at TEXT NOT NULL DEFAULT '',
    user_note TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    UNIQUE(platform, report_date, number),
    FOREIGN KEY (report_id) REFERENCES reports(report_id) ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_recommendations_report
    ON recommendations(report_id, number ASC);
CREATE INDEX IF NOT EXISTS idx_recommendations_platform_date
    ON recommendations(platform, report_date DESC, number ASC);
CREATE INDEX IF NOT EXISTS idx_recommendations_favorited
    ON recommendations(is_favorited, favorited_at DESC);
`
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	if err := s.ensureReportsReviewColumns(ctx); err != nil {
		return err
	}
	return nil
}

func (s *Store) ensureReportsReviewColumns(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `PRAGMA table_info(reports)`)
	if err != nil {
		return fmt.Errorf("inspect reports table info: %w", err)
	}
	defer rows.Close()

	columns := make(map[string]struct{})
	for rows.Next() {
		var (
			cid          int
			name         string
			colType      string
			notNull      int
			defaultValue sql.NullString
			primaryKey   int
		)
		if err := rows.Scan(&cid, &name, &colType, &notNull, &defaultValue, &primaryKey); err != nil {
			return fmt.Errorf("scan reports table info: %w", err)
		}
		columns[strings.ToLower(strings.TrimSpace(name))] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate reports table info: %w", err)
	}

	if _, exists := columns["is_reviewed"]; !exists {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE reports ADD COLUMN is_reviewed INTEGER NOT NULL DEFAULT 0`); err != nil {
			return fmt.Errorf("add reports.is_reviewed column: %w", err)
		}
	}
	if _, exists := columns["reviewed_at"]; !exists {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE reports ADD COLUMN reviewed_at TEXT NOT NULL DEFAULT ''`); err != nil {
			return fmt.Errorf("add reports.reviewed_at column: %w", err)
		}
	}
	return nil
}

func (s *Store) UpsertCollection(ctx context.Context, payload *CollectionIngestPayload) (*CollectionBatch, error) {
	if payload == nil {
		return nil, fmt.Errorf("%w: empty collection payload", ErrInvalidInput)
	}
	day := strings.TrimSpace(payload.Day)
	if day == "" {
		return nil, fmt.Errorf("%w: day is required", ErrInvalidInput)
	}
	batchID := strings.TrimSpace(payload.BatchID)
	if batchID == "" {
		batchID = "batch-" + day
	}
	reviewDate := strings.TrimSpace(payload.ReviewDate)
	collectedAt := strings.TrimSpace(payload.CollectedAt)
	status := strings.TrimSpace(payload.Status)
	sourcesJSON := normalizeJSONArray(payload.Sources)
	healthAlertsJSON := normalizeJSONArray(payload.HealthAlerts)
	entries := payload.ResolvedEntries()
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin collection tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	validEntryCount := 0
	for _, entry := range entries {
		if resolveEntryID(entry) != "" {
			validEntryCount++
		}
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO collection_batches (
			batch_id, day, review_date, collected_at, status,
			entry_count, sources_json, health_alerts_json, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(batch_id) DO UPDATE SET
			day = excluded.day,
			review_date = excluded.review_date,
			collected_at = excluded.collected_at,
			status = excluded.status,
			entry_count = excluded.entry_count,
			sources_json = excluded.sources_json,
			health_alerts_json = excluded.health_alerts_json
	`, batchID, day, reviewDate, collectedAt, status, validEntryCount, sourcesJSON, healthAlertsJSON, now)
	if err != nil {
		return nil, fmt.Errorf("upsert collection batch: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM collection_batch_items WHERE batch_id = ?`, batchID); err != nil {
		return nil, fmt.Errorf("clear batch item links: %w", err)
	}

	rawStmt, err := tx.PrepareContext(ctx, `
		INSERT INTO raw_items (
			id, batch_id, day, source, feed, title, url, canonical_url,
			published_at, content, raw_content, signal, status_at_collection,
			innovation_eligible, miniflux_entry_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			batch_id = CASE WHEN excluded.day >= raw_items.day THEN excluded.batch_id ELSE raw_items.batch_id END,
			day = CASE WHEN excluded.day >= raw_items.day THEN excluded.day ELSE raw_items.day END,
			source = excluded.source,
			feed = excluded.feed,
			title = excluded.title,
			url = excluded.url,
			canonical_url = excluded.canonical_url,
			published_at = excluded.published_at,
			content = excluded.content,
			raw_content = excluded.raw_content,
			signal = excluded.signal,
			status_at_collection = excluded.status_at_collection,
			innovation_eligible = excluded.innovation_eligible,
			miniflux_entry_id = COALESCE(excluded.miniflux_entry_id, raw_items.miniflux_entry_id)
	`)
	if err != nil {
		return nil, fmt.Errorf("prepare raw item upsert: %w", err)
	}
	defer rawStmt.Close()

	linkStmt, err := tx.PrepareContext(ctx, `
		INSERT OR IGNORE INTO collection_batch_items (batch_id, day, raw_item_id)
		VALUES (?, ?, ?)
	`)
	if err != nil {
		return nil, fmt.Errorf("prepare batch item link: %w", err)
	}
	defer linkStmt.Close()

	seenIDs := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		entryID := resolveEntryID(entry)
		if entryID == "" {
			continue
		}
		seenIDs[entryID] = struct{}{}
		var minifluxID any
		if entry.MinifluxEntryID != nil {
			minifluxID = *entry.MinifluxEntryID
		}
		_, err = rawStmt.ExecContext(ctx,
			entryID,
			batchID,
			day,
			strings.TrimSpace(entry.Source),
			strings.TrimSpace(entry.Feed),
			entry.Title,
			strings.TrimSpace(entry.URL),
			strings.TrimSpace(entry.CanonicalURL),
			strings.TrimSpace(entry.PublishedAt),
			entry.Content,
			entry.RawContent,
			strings.TrimSpace(entry.Signal),
			strings.TrimSpace(entry.StatusAtCollection),
			boolToInt(entry.InnovationEligible),
			minifluxID,
		)
		if err != nil {
			return nil, fmt.Errorf("upsert raw item %q: %w", entryID, err)
		}
		if _, err := linkStmt.ExecContext(ctx, batchID, day, entryID); err != nil {
			return nil, fmt.Errorf("link raw item %q to batch: %w", entryID, err)
		}
	}

	if len(seenIDs) != validEntryCount {
		_, err = tx.ExecContext(ctx, `UPDATE collection_batches SET entry_count = ? WHERE batch_id = ?`, len(seenIDs), batchID)
		if err != nil {
			return nil, fmt.Errorf("update batch entry count: %w", err)
		}
		validEntryCount = len(seenIDs)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit collection tx: %w", err)
	}

	return &CollectionBatch{
		BatchID:      batchID,
		Day:          day,
		ReviewDate:   reviewDate,
		CollectedAt:  collectedAt,
		Status:       status,
		EntryCount:   validEntryCount,
		Sources:      parseJSONObjectSlice(sourcesJSON),
		HealthAlerts: parseJSONObjectSlice(healthAlertsJSON),
		CreatedAt:    now,
	}, nil
}

func resolveEntryID(entry CollectionEntryInput) string {
	entryID := strings.TrimSpace(string(entry.ID))
	if entryID != "" {
		return entryID
	}
	if strings.TrimSpace(entry.URL) != "" {
		if strings.TrimSpace(entry.Source) != "" {
			return strings.TrimSpace(entry.Source) + ":" + strings.TrimSpace(entry.URL)
		}
		return strings.TrimSpace(entry.URL)
	}
	return ""
}

func (s *Store) UpsertReport(ctx context.Context, payload *ReportIngestPayload) (*Report, error) {
	if payload == nil {
		return nil, fmt.Errorf("%w: empty report payload", ErrInvalidInput)
	}
	normalized, err := payload.Normalize()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin report tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO reports (
			report_id, platform, report_date, review_date, run_id,
			collection_date, collection_batch_id, item_count,
			scope_count, deferred_count, read_count,
			access_blocked_json, sources_json, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(platform, report_date) DO UPDATE SET
			report_id = excluded.report_id,
			review_date = excluded.review_date,
			run_id = excluded.run_id,
			collection_date = excluded.collection_date,
			collection_batch_id = excluded.collection_batch_id,
			item_count = excluded.item_count,
			scope_count = excluded.scope_count,
			deferred_count = excluded.deferred_count,
			read_count = excluded.read_count,
			access_blocked_json = excluded.access_blocked_json,
			sources_json = excluded.sources_json
	`,
		normalized.ReportID,
		normalized.Platform,
		normalized.ReportDate,
		normalized.ReviewDate,
		normalized.RunID,
		normalized.CollectionDate,
		normalized.CollectionBatchID,
		len(normalized.Recommendations),
		normalized.ScopeCount,
		normalized.DeferredCount,
		normalized.ReadCount,
		normalized.AccessBlockedJSON,
		normalized.SourcesJSON,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("upsert report: %w", err)
	}

	recStmt, err := tx.PrepareContext(ctx, `
		INSERT INTO recommendations (
			report_id, platform, report_date, number, title, proposed_title,
			category, topic_key, summary, why_now, angle, caveat, url,
			sources_json, candidate_ids_json, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(platform, report_date, number) DO UPDATE SET
			report_id = excluded.report_id,
			title = excluded.title,
			proposed_title = excluded.proposed_title,
			category = excluded.category,
			topic_key = excluded.topic_key,
			summary = excluded.summary,
			why_now = excluded.why_now,
			angle = excluded.angle,
			caveat = excluded.caveat,
			url = excluded.url,
			sources_json = excluded.sources_json,
			candidate_ids_json = excluded.candidate_ids_json
	`)
	if err != nil {
		return nil, fmt.Errorf("prepare recommendation upsert: %w", err)
	}
	defer recStmt.Close()

	keptNumbers := make([]any, 0, len(normalized.Recommendations))
	for idx, rec := range normalized.Recommendations {
		number := rec.Number
		if number <= 0 {
			number = idx + 1
		}
		keptNumbers = append(keptNumbers, number)

		sources := rec.Sources
		if sources == nil {
			sources = []SourceRef{}
		}
		sourcesJSONBytes, err := json.Marshal(sources)
		if err != nil {
			return nil, fmt.Errorf("marshal recommendation sources: %w", err)
		}

		recURL := strings.TrimSpace(rec.URL)
		if recURL == "" {
			for _, src := range sources {
				if strings.TrimSpace(src.URL) != "" {
					recURL = strings.TrimSpace(src.URL)
					break
				}
			}
		}

		candidateIDs := normalizeCandidateIDs(rec.CandidateIDs, rec.EntryIDs)
		candidateIDsBytes, err := json.Marshal(candidateIDs)
		if err != nil {
			return nil, fmt.Errorf("marshal candidate ids: %w", err)
		}

		_, err = recStmt.ExecContext(ctx,
			normalized.ReportID,
			normalized.Platform,
			normalized.ReportDate,
			number,
			rec.Title,
			rec.ProposedTitle,
			rec.Category,
			rec.TopicKey,
			rec.Summary,
			rec.WhyNow,
			rec.Angle,
			rec.Caveat,
			recURL,
			string(sourcesJSONBytes),
			string(candidateIDsBytes),
			now,
		)
		if err != nil {
			return nil, fmt.Errorf("upsert recommendation #%d: %w", number, err)
		}
	}

	if len(keptNumbers) == 0 {
		_, err = tx.ExecContext(ctx, `DELETE FROM recommendations WHERE platform = ? AND report_date = ?`,
			normalized.Platform, normalized.ReportDate)
		if err != nil {
			return nil, fmt.Errorf("prune empty report recommendations: %w", err)
		}
	} else {
		placeholders := make([]string, len(keptNumbers))
		args := make([]any, 0, len(keptNumbers)+2)
		args = append(args, normalized.Platform, normalized.ReportDate)
		for idx, num := range keptNumbers {
			placeholders[idx] = "?"
			args = append(args, num)
		}
		deleteQuery := fmt.Sprintf(
			`DELETE FROM recommendations WHERE platform = ? AND report_date = ? AND number NOT IN (%s)`,
			strings.Join(placeholders, ","),
		)
		if _, err := tx.ExecContext(ctx, deleteQuery, args...); err != nil {
			return nil, fmt.Errorf("prune removed report recommendations: %w", err)
		}
	}

	var isReviewedInt int
	var reviewedAt string
	var createdAt string
	if err := tx.QueryRowContext(ctx, `
		SELECT is_reviewed, reviewed_at, created_at
		FROM reports
		WHERE platform = ? AND report_date = ?
	`, normalized.Platform, normalized.ReportDate).Scan(&isReviewedInt, &reviewedAt, &createdAt); err != nil {
		return nil, fmt.Errorf("read persisted report review state: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit report tx: %w", err)
	}

	return &Report{
		ReportID:          normalized.ReportID,
		Platform:          normalized.Platform,
		DisplayName:       PlatformDisplayName(normalized.Platform),
		ReportDate:        normalized.ReportDate,
		ReviewDate:        normalized.ReviewDate,
		RunID:             normalized.RunID,
		CollectionDate:    normalized.CollectionDate,
		CollectionBatchID: normalized.CollectionBatchID,
		ItemCount:         len(normalized.Recommendations),
		ScopeCount:        normalized.ScopeCount,
		DeferredCount:     normalized.DeferredCount,
		ReadCount:         normalized.ReadCount,
		AccessBlocked:     parseJSONObjectSlice(normalized.AccessBlockedJSON),
		Sources:           parseJSONObjectSlice(normalized.SourcesJSON),
		IsReviewed:        isReviewedInt != 0,
		ReviewedAt:        reviewedAt,
		CreatedAt:         createdAt,
	}, nil
}

func normalizeCandidateIDs(primary, fallback []FlexibleString) []string {
	sourceList := primary
	if len(sourceList) == 0 {
		sourceList = fallback
	}
	result := make([]string, 0, len(sourceList))
	seen := make(map[string]struct{}, len(sourceList))
	for _, raw := range sourceList {
		val := strings.TrimSpace(string(raw))
		if val == "" {
			continue
		}
		if _, exists := seen[val]; exists {
			continue
		}
		seen[val] = struct{}{}
		result = append(result, val)
	}
	return result
}

func (s *Store) GetPlatforms(ctx context.Context) ([]PlatformSummary, error) {
	reportStats := make(map[string]struct {
		latestDate      string
		totalReports    int
		unreviewedCount int
	})
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			platform,
			COALESCE(MAX(report_date), ''),
			COUNT(*),
			COALESCE(SUM(CASE WHEN is_reviewed = 0 THEN 1 ELSE 0 END), 0)
		FROM reports
		GROUP BY platform
	`)
	if err != nil {
		return nil, fmt.Errorf("query report stats: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var platform, latestDate string
		var totalReports, unreviewedCount int
		if err := rows.Scan(&platform, &latestDate, &totalReports, &unreviewedCount); err != nil {
			return nil, fmt.Errorf("scan report stats: %w", err)
		}
		reportStats[platform] = struct {
			latestDate      string
			totalReports    int
			unreviewedCount int
		}{latestDate: latestDate, totalReports: totalReports, unreviewedCount: unreviewedCount}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	recStats := make(map[string]struct {
		totalRecs int
		favorites int
	})
	recRows, err := s.db.QueryContext(ctx, `
		SELECT platform, COUNT(*), COALESCE(SUM(CASE WHEN is_favorited = 1 THEN 1 ELSE 0 END), 0)
		FROM recommendations
		GROUP BY platform
	`)
	if err != nil {
		return nil, fmt.Errorf("query recommendation stats: %w", err)
	}
	defer recRows.Close()
	for recRows.Next() {
		var platform string
		var totalRecs, favorites int
		if err := recRows.Scan(&platform, &totalRecs, &favorites); err != nil {
			return nil, fmt.Errorf("scan recommendation stats: %w", err)
		}
		recStats[platform] = struct {
			totalRecs int
			favorites int
		}{totalRecs: totalRecs, favorites: favorites}
	}
	if err := recRows.Err(); err != nil {
		return nil, err
	}

	platforms := KnownPlatforms()
	summaries := make([]PlatformSummary, 0, len(platforms))
	for _, meta := range platforms {
		rStat := reportStats[meta.Platform]
		recStat := recStats[meta.Platform]
		summaries = append(summaries, PlatformSummary{
			Platform:             meta.Platform,
			DisplayName:          meta.DisplayName,
			LatestDate:           rStat.latestDate,
			TotalReports:         rStat.totalReports,
			TotalRecommendations: recStat.totalRecs,
			FavoriteCount:        recStat.favorites,
			UnreviewedCount:      rStat.unreviewedCount,
		})
	}
	return summaries, nil
}

func (s *Store) GetPlatformDates(ctx context.Context, platform string) ([]ReportDateSummary, error) {
	normalized := NormalizePlatform(platform)
	if !IsValidPlatform(normalized) {
		return nil, fmt.Errorf("%w: invalid platform %q", ErrInvalidInput, platform)
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT
			r.report_date,
			r.review_date,
			r.report_id,
			r.run_id,
			r.item_count,
			r.scope_count,
			COALESCE(SUM(CASE WHEN rec.is_favorited = 1 THEN 1 ELSE 0 END), 0) AS favorite_count,
			r.is_reviewed,
			r.reviewed_at
		FROM reports r
		LEFT JOIN recommendations rec ON rec.report_id = r.report_id
		WHERE r.platform = ?
		GROUP BY r.report_id, r.report_date, r.review_date, r.run_id, r.item_count, r.scope_count, r.is_reviewed, r.reviewed_at
		ORDER BY r.report_date DESC
	`, normalized)
	if err != nil {
		return nil, fmt.Errorf("query platform dates: %w", err)
	}
	defer rows.Close()

	dates := make([]ReportDateSummary, 0)
	for rows.Next() {
		var item ReportDateSummary
		var isReviewedInt int
		if err := rows.Scan(
			&item.ReportDate,
			&item.ReviewDate,
			&item.ReportID,
			&item.RunID,
			&item.ItemCount,
			&item.ScopeCount,
			&item.FavoriteCount,
			&isReviewedInt,
			&item.ReviewedAt,
		); err != nil {
			return nil, fmt.Errorf("scan platform date: %w", err)
		}
		item.IsReviewed = isReviewedInt != 0
		dates = append(dates, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return dates, nil
}

func (s *Store) GetReport(ctx context.Context, platform, reportDate string) (*ReportDetail, error) {
	normalized := NormalizePlatform(platform)
	if !IsValidPlatform(normalized) {
		return nil, fmt.Errorf("%w: invalid platform %q", ErrInvalidInput, platform)
	}

	var report Report
	var accessBlockedJSON, sourcesJSON string
	var isReviewedInt int
	err := s.db.QueryRowContext(ctx, `
		SELECT
			report_id, platform, report_date, review_date, run_id,
			collection_date, collection_batch_id, item_count,
			scope_count, deferred_count, read_count,
			access_blocked_json, sources_json, is_reviewed, reviewed_at, created_at
		FROM reports
		WHERE platform = ? AND report_date = ?
	`, normalized, strings.TrimSpace(reportDate)).Scan(
		&report.ReportID,
		&report.Platform,
		&report.ReportDate,
		&report.ReviewDate,
		&report.RunID,
		&report.CollectionDate,
		&report.CollectionBatchID,
		&report.ItemCount,
		&report.ScopeCount,
		&report.DeferredCount,
		&report.ReadCount,
		&accessBlockedJSON,
		&sourcesJSON,
		&isReviewedInt,
		&report.ReviewedAt,
		&report.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query report: %w", err)
	}

	report.DisplayName = PlatformDisplayName(report.Platform)
	report.AccessBlocked = parseJSONObjectSlice(accessBlockedJSON)
	report.Sources = parseJSONObjectSlice(sourcesJSON)
	report.IsReviewed = isReviewedInt != 0

	rows, err := s.db.QueryContext(ctx, `
		SELECT
			id, report_id, platform, report_date, number, title, proposed_title,
			category, topic_key, summary, why_now, angle, caveat, url,
			sources_json, candidate_ids_json, is_favorited, favorited_at, user_note, created_at
		FROM recommendations
		WHERE report_id = ?
		ORDER BY number ASC, id ASC
	`, report.ReportID)
	if err != nil {
		return nil, fmt.Errorf("query report recommendations: %w", err)
	}
	defer rows.Close()

	recs := make([]Recommendation, 0)
	for rows.Next() {
		rec, err := scanRecommendation(rows)
		if err != nil {
			return nil, err
		}
		recs = append(recs, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &ReportDetail{
		Report:          report,
		Recommendations: recs,
		AccessBlocked:   report.AccessBlocked,
		Sources:         report.Sources,
	}, nil
}

func (s *Store) UpdateReportReview(ctx context.Context, platform, reportDate string, isReviewed bool) (*ReportReviewResult, error) {
	normalized := NormalizePlatform(platform)
	if !IsValidPlatform(normalized) {
		return nil, fmt.Errorf("%w: invalid platform %q", ErrInvalidInput, platform)
	}
	trimmedDate := strings.TrimSpace(reportDate)
	if trimmedDate == "" {
		return nil, fmt.Errorf("%w: report_date is required", ErrInvalidInput)
	}

	reviewedAt := ""
	reviewedInt := 0
	if isReviewed {
		reviewedInt = 1
		reviewedAt = time.Now().UTC().Format(time.RFC3339)
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE reports
		SET is_reviewed = ?, reviewed_at = ?
		WHERE platform = ? AND report_date = ?
	`, reviewedInt, reviewedAt, normalized, trimmedDate)
	if err != nil {
		return nil, fmt.Errorf("update report review state: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("check updated report rows: %w", err)
	}
	if rowsAffected == 0 {
		return nil, ErrNotFound
	}

	return &ReportReviewResult{
		Platform:   normalized,
		ReportDate: trimmedDate,
		IsReviewed: isReviewed,
		ReviewedAt: reviewedAt,
	}, nil
}

func (s *Store) GetRecommendation(ctx context.Context, id int64) (*RecommendationDetail, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT
			id, report_id, platform, report_date, number, title, proposed_title,
			category, topic_key, summary, why_now, angle, caveat, url,
			sources_json, candidate_ids_json, is_favorited, favorited_at, user_note, created_at
		FROM recommendations
		WHERE id = ?
	`, id)
	rec, err := scanRecommendation(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	rawItems, err := s.findLinkedRawItems(ctx, rec)
	if err != nil {
		return nil, err
	}

	return &RecommendationDetail{
		Recommendation: rec,
		RawItems:       rawItems,
	}, nil
}

func (s *Store) findLinkedRawItems(ctx context.Context, rec Recommendation) ([]RawItem, error) {
	idCandidates := make([]string, 0, len(rec.CandidateIDs)*2)
	minifluxIDs := make([]int64, 0)
	seenIDs := make(map[string]struct{})
	addCandidateID := func(val string) {
		if val == "" {
			return
		}
		if _, exists := seenIDs[val]; exists {
			return
		}
		seenIDs[val] = struct{}{}
		idCandidates = append(idCandidates, val)
	}

	for _, cid := range rec.CandidateIDs {
		trimmed := strings.TrimSpace(cid)
		if trimmed == "" {
			continue
		}
		addCandidateID(trimmed)
		if parsedNum, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
			minifluxIDs = append(minifluxIDs, parsedNum)
			addCandidateID("miniflux:news:" + trimmed)
		}
	}

	urlCandidates := make([]string, 0, 1+len(rec.Sources))
	seenURLs := make(map[string]struct{})
	addURL := func(rawURL string) {
		trimmed := strings.TrimSpace(rawURL)
		if trimmed == "" {
			return
		}
		if _, exists := seenURLs[trimmed]; exists {
			return
		}
		seenURLs[trimmed] = struct{}{}
		urlCandidates = append(urlCandidates, trimmed)
	}
	addURL(rec.URL)
	for _, src := range rec.Sources {
		addURL(src.URL)
	}

	if len(idCandidates) == 0 && len(minifluxIDs) == 0 && len(urlCandidates) == 0 {
		return []RawItem{}, nil
	}

	conditions := make([]string, 0, 4)
	args := make([]any, 0, len(idCandidates)+len(minifluxIDs)+len(urlCandidates)*2)

	if len(idCandidates) > 0 {
		conditions = append(conditions, fmt.Sprintf("id IN (%s)", makePlaceholders(len(idCandidates))))
		for _, val := range idCandidates {
			args = append(args, val)
		}
	}
	if len(minifluxIDs) > 0 {
		conditions = append(conditions, fmt.Sprintf("miniflux_entry_id IN (%s)", makePlaceholders(len(minifluxIDs))))
		for _, val := range minifluxIDs {
			args = append(args, val)
		}
	}
	if len(urlCandidates) > 0 {
		placeholders := makePlaceholders(len(urlCandidates))
		conditions = append(conditions, fmt.Sprintf("url IN (%s)", placeholders))
		for _, val := range urlCandidates {
			args = append(args, val)
		}
		conditions = append(conditions, fmt.Sprintf("canonical_url IN (%s)", placeholders))
		for _, val := range urlCandidates {
			args = append(args, val)
		}
	}

	query := fmt.Sprintf(`
		SELECT
			id, batch_id, day, source, feed, title, url, canonical_url,
			published_at, content, raw_content, signal, status_at_collection,
			innovation_eligible, miniflux_entry_id, is_favorited, favorited_at, user_note
		FROM raw_items
		WHERE %s
		ORDER BY day DESC, published_at DESC, id ASC
	`, strings.Join(conditions, " OR "))

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query linked raw items: %w", err)
	}
	defer rows.Close()

	items := make([]RawItem, 0)
	for rows.Next() {
		item, err := scanRawItem(rows, true)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Store) UpdateRecommendationFavorite(ctx context.Context, id int64, update FavoriteUpdate) (*Recommendation, error) {
	if update.IsFavorited == nil && update.UserNote == nil {
		return nil, fmt.Errorf("%w: is_favorited or user_note is required", ErrInvalidInput)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin favorite tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var currentFav int
	var currentFavAt, currentNote string
	err = tx.QueryRowContext(ctx, `
		SELECT is_favorited, favorited_at, user_note
		FROM recommendations
		WHERE id = ?
	`, id).Scan(&currentFav, &currentFavAt, &currentNote)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load recommendation favorite state: %w", err)
	}

	newFav := currentFav
	newFavAt := currentFavAt
	if update.IsFavorited != nil {
		if *update.IsFavorited {
			newFav = 1
			if newFavAt == "" {
				newFavAt = time.Now().UTC().Format(time.RFC3339)
			}
		} else {
			newFav = 0
			newFavAt = ""
		}
	}

	newNote := currentNote
	if update.UserNote != nil {
		newNote = *update.UserNote
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE recommendations
		SET is_favorited = ?, favorited_at = ?, user_note = ?
		WHERE id = ?
	`, newFav, newFavAt, newNote, id)
	if err != nil {
		return nil, fmt.Errorf("update recommendation favorite: %w", err)
	}

	row := tx.QueryRowContext(ctx, `
		SELECT
			id, report_id, platform, report_date, number, title, proposed_title,
			category, topic_key, summary, why_now, angle, caveat, url,
			sources_json, candidate_ids_json, is_favorited, favorited_at, user_note, created_at
		FROM recommendations
		WHERE id = ?
	`, id)
	rec, err := scanRecommendation(row)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit favorite tx: %w", err)
	}
	return &rec, nil
}

func (s *Store) GetFavorites(ctx context.Context, query FavoritesQuery) (*FavoritesResult, error) {
	platform := NormalizePlatform(query.Platform)
	if platform != "" && platform != "raw" && !IsValidPlatform(platform) {
		return nil, fmt.Errorf("%w: invalid platform %q", ErrInvalidInput, query.Platform)
	}

	sortBy := strings.ToLower(strings.TrimSpace(query.Sort))
	if sortBy == "" {
		sortBy = "favorited_at"
	}
	if sortBy != "favorited_at" && sortBy != "report_date" {
		return nil, fmt.Errorf("%w: invalid sort %q", ErrInvalidInput, query.Sort)
	}

	limit := query.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	offset := query.Offset
	if offset < 0 {
		offset = 0
	}

	search := strings.ToLower(strings.TrimSpace(query.Query))

	result := &FavoritesResult{
		Items:    []Recommendation{},
		Limit:    limit,
		Offset:   offset,
		RawItems: []RawItem{},
	}

	if platform != "raw" {
		where := []string{"is_favorited = 1"}
		args := make([]any, 0, 10)
		if platform != "" {
			where = append(where, "platform = ?")
			args = append(args, platform)
		}
		if search != "" {
			like := "%" + search + "%"
			where = append(where, `(
				LOWER(title) LIKE ? OR
				LOWER(proposed_title) LIKE ? OR
				LOWER(summary) LIKE ? OR
				LOWER(why_now) LIKE ? OR
				LOWER(angle) LIKE ? OR
				LOWER(user_note) LIKE ? OR
				LOWER(topic_key) LIKE ? OR
				LOWER(url) LIKE ?
			)`)
			for idx := 0; idx < 8; idx++ {
				args = append(args, like)
			}
		}
		whereClause := strings.Join(where, " AND ")

		if err := s.db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM recommendations WHERE "+whereClause, args...,
		).Scan(&result.Total); err != nil {
			return nil, fmt.Errorf("count favorite recommendations: %w", err)
		}

		orderClause := "favorited_at DESC, id DESC"
		if sortBy == "report_date" {
			orderClause = "report_date DESC, number ASC, id DESC"
		}

		queryArgs := append(append([]any{}, args...), limit, offset)
		rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
			SELECT
				id, report_id, platform, report_date, number, title, proposed_title,
				category, topic_key, summary, why_now, angle, caveat, url,
				sources_json, candidate_ids_json, is_favorited, favorited_at, user_note, created_at
			FROM recommendations
			WHERE %s
			ORDER BY %s
			LIMIT ? OFFSET ?
		`, whereClause, orderClause), queryArgs...)
		if err != nil {
			return nil, fmt.Errorf("query favorite recommendations: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			rec, err := scanRecommendation(rows)
			if err != nil {
				return nil, err
			}
			result.Items = append(result.Items, rec)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	if platform == "" || platform == "raw" {
		rawWhere := []string{"is_favorited = 1"}
		rawArgs := make([]any, 0, 6)
		if search != "" {
			like := "%" + search + "%"
			rawWhere = append(rawWhere, `(
				LOWER(title) LIKE ? OR
				LOWER(content) LIKE ? OR
				LOWER(feed) LIKE ? OR
				LOWER(source) LIKE ? OR
				LOWER(user_note) LIKE ? OR
				LOWER(url) LIKE ?
			)`)
			for idx := 0; idx < 6; idx++ {
				rawArgs = append(rawArgs, like)
			}
		}
		rawWhereClause := strings.Join(rawWhere, " AND ")

		if err := s.db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM raw_items WHERE "+rawWhereClause, rawArgs...,
		).Scan(&result.RawTotal); err != nil {
			return nil, fmt.Errorf("count favorite raw items: %w", err)
		}

		rawOrder := "favorited_at DESC, id ASC"
		if sortBy == "report_date" {
			rawOrder = "day DESC, published_at DESC, id ASC"
		}

		rawLimit := limit
		rawOffset := 0
		if platform == "raw" {
			rawOffset = offset
		}
		rawQueryArgs := append(append([]any{}, rawArgs...), rawLimit, rawOffset)
		rawRows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
			SELECT
				id, batch_id, day, source, feed, title, url, canonical_url,
				published_at, content, '' AS raw_content, signal, status_at_collection,
				innovation_eligible, miniflux_entry_id, is_favorited, favorited_at, user_note
			FROM raw_items
			WHERE %s
			ORDER BY %s
			LIMIT ? OFFSET ?
		`, rawWhereClause, rawOrder), rawQueryArgs...)
		if err != nil {
			return nil, fmt.Errorf("query favorite raw items: %w", err)
		}
		defer rawRows.Close()

		for rawRows.Next() {
			item, err := scanRawItem(rawRows, false)
			if err != nil {
				return nil, err
			}
			result.RawItems = append(result.RawItems, item)
		}
		if err := rawRows.Err(); err != nil {
			return nil, err
		}
	}

	return result, nil
}

func (s *Store) GetCollectionDates(ctx context.Context) ([]CollectionDateSummary, error) {
	rows, err := s.db.QueryContext(ctx, `
		WITH ranked AS (
			SELECT
				batch_id, day, review_date, collected_at, status, entry_count, sources_json,
				ROW_NUMBER() OVER (PARTITION BY day ORDER BY collected_at DESC, created_at DESC, batch_id DESC) AS rn
			FROM collection_batches
		)
		SELECT batch_id, day, review_date, collected_at, status, entry_count, sources_json
		FROM ranked
		WHERE rn = 1
		ORDER BY day DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("query collection dates: %w", err)
	}
	defer rows.Close()

	dates := make([]CollectionDateSummary, 0)
	for rows.Next() {
		var summary CollectionDateSummary
		var sourcesJSON string
		if err := rows.Scan(
			&summary.BatchID,
			&summary.Day,
			&summary.ReviewDate,
			&summary.CollectedAt,
			&summary.Status,
			&summary.EntryCount,
			&sourcesJSON,
		); err != nil {
			return nil, fmt.Errorf("scan collection date: %w", err)
		}
		summary.OKSources, summary.FailedSources = countSourceHealth(sourcesJSON)
		dates = append(dates, summary)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return dates, nil
}

func (s *Store) GetCollectionByDate(ctx context.Context, day string, query CollectionItemsQuery) (*CollectionDetail, error) {
	trimmedDay := strings.TrimSpace(day)
	if trimmedDay == "" {
		return nil, fmt.Errorf("%w: date is required", ErrInvalidInput)
	}

	var batch CollectionBatch
	var sourcesJSON, healthAlertsJSON string
	err := s.db.QueryRowContext(ctx, `
		SELECT
			batch_id, day, review_date, collected_at, status,
			entry_count, sources_json, health_alerts_json, created_at
		FROM collection_batches
		WHERE day = ?
		ORDER BY collected_at DESC, created_at DESC, batch_id DESC
		LIMIT 1
	`, trimmedDay).Scan(
		&batch.BatchID,
		&batch.Day,
		&batch.ReviewDate,
		&batch.CollectedAt,
		&batch.Status,
		&batch.EntryCount,
		&sourcesJSON,
		&healthAlertsJSON,
		&batch.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query collection batch: %w", err)
	}
	batch.Sources = parseJSONObjectSlice(sourcesJSON)
	batch.HealthAlerts = parseJSONObjectSlice(healthAlertsJSON)

	countRows, err := s.db.QueryContext(ctx, `
		SELECT r.source, COUNT(*) AS cnt
		FROM collection_batch_items cbi
		JOIN raw_items r ON r.id = cbi.raw_item_id
		WHERE cbi.batch_id = ?
		GROUP BY r.source
		ORDER BY cnt DESC, r.source ASC
	`, batch.BatchID)
	if err != nil {
		return nil, fmt.Errorf("query collection source counts: %w", err)
	}
	defer countRows.Close()

	sourceCounts := make([]SourceCount, 0)
	for countRows.Next() {
		var sc SourceCount
		if err := countRows.Scan(&sc.Source, &sc.Count); err != nil {
			return nil, fmt.Errorf("scan source count: %w", err)
		}
		sourceCounts = append(sourceCounts, sc)
	}
	if err := countRows.Err(); err != nil {
		return nil, err
	}

	page := query.Page
	if page < 1 {
		page = 1
	}
	limit := query.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	offset := (page - 1) * limit

	where := []string{"cbi.batch_id = ?"}
	args := []any{batch.BatchID}
	if trimmedSource := strings.TrimSpace(query.Source); trimmedSource != "" {
		where = append(where, "r.source = ?")
		args = append(args, trimmedSource)
	}
	if search := strings.ToLower(strings.TrimSpace(query.Query)); search != "" {
		like := "%" + search + "%"
		where = append(where, `(
			LOWER(r.title) LIKE ? OR
			LOWER(r.content) LIKE ? OR
			LOWER(r.feed) LIKE ? OR
			LOWER(r.url) LIKE ? OR
			LOWER(r.source) LIKE ?
		)`)
		for idx := 0; idx < 5; idx++ {
			args = append(args, like)
		}
	}
	whereClause := strings.Join(where, " AND ")

	var total int
	if err := s.db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COUNT(*)
		FROM collection_batch_items cbi
		JOIN raw_items r ON r.id = cbi.raw_item_id
		WHERE %s
	`, whereClause), args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count filtered collection items: %w", err)
	}

	queryArgs := append(append([]any{}, args...), limit, offset)
	itemRows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT
			r.id, cbi.batch_id, cbi.day, r.source, r.feed, r.title, r.url, r.canonical_url,
			r.published_at, r.content, '' AS raw_content, r.signal, r.status_at_collection,
			r.innovation_eligible, r.miniflux_entry_id, r.is_favorited, r.favorited_at, r.user_note
		FROM collection_batch_items cbi
		JOIN raw_items r ON r.id = cbi.raw_item_id
		WHERE %s
		ORDER BY r.published_at DESC, r.id ASC
		LIMIT ? OFFSET ?
	`, whereClause), queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("query collection items: %w", err)
	}
	defer itemRows.Close()

	items := make([]RawItem, 0)
	for itemRows.Next() {
		item, err := scanRawItem(itemRows, false)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := itemRows.Err(); err != nil {
		return nil, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	}

	return &CollectionDetail{
		Batch:        batch,
		Sources:      batch.Sources,
		HealthAlerts: batch.HealthAlerts,
		SourceCounts: sourceCounts,
		Items:        items,
		Page:         page,
		Limit:        limit,
		Total:        total,
		TotalPages:   totalPages,
	}, nil
}

func (s *Store) GetRawItem(ctx context.Context, id string) (*RawItem, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT
			id, batch_id, day, source, feed, title, url, canonical_url,
			published_at, content, raw_content, signal, status_at_collection,
			innovation_eligible, miniflux_entry_id, is_favorited, favorited_at, user_note
		FROM raw_items
		WHERE id = ?
	`, id)
	item, err := scanRawItem(row, true)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *Store) UpdateRawItemFavorite(ctx context.Context, id string, update FavoriteUpdate) (*RawItem, error) {
	if update.IsFavorited == nil && update.UserNote == nil {
		return nil, fmt.Errorf("%w: is_favorited or user_note is required", ErrInvalidInput)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin raw item favorite tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var currentFav int
	var currentFavAt, currentNote string
	err = tx.QueryRowContext(ctx, `
		SELECT is_favorited, favorited_at, user_note
		FROM raw_items
		WHERE id = ?
	`, id).Scan(&currentFav, &currentFavAt, &currentNote)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load raw item favorite state: %w", err)
	}

	newFav := currentFav
	newFavAt := currentFavAt
	if update.IsFavorited != nil {
		if *update.IsFavorited {
			newFav = 1
			if newFavAt == "" {
				newFavAt = time.Now().UTC().Format(time.RFC3339)
			}
		} else {
			newFav = 0
			newFavAt = ""
		}
	}

	newNote := currentNote
	if update.UserNote != nil {
		newNote = *update.UserNote
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE raw_items
		SET is_favorited = ?, favorited_at = ?, user_note = ?
		WHERE id = ?
	`, newFav, newFavAt, newNote, id)
	if err != nil {
		return nil, fmt.Errorf("update raw item favorite: %w", err)
	}

	row := tx.QueryRowContext(ctx, `
		SELECT
			id, batch_id, day, source, feed, title, url, canonical_url,
			published_at, content, raw_content, signal, status_at_collection,
			innovation_eligible, miniflux_entry_id, is_favorited, favorited_at, user_note
		FROM raw_items
		WHERE id = ?
	`, id)
	item, err := scanRawItem(row, true)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit raw item favorite tx: %w", err)
	}
	return &item, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRecommendation(scanner rowScanner) (Recommendation, error) {
	var rec Recommendation
	var sourcesJSON, candidateIDsJSON string
	var isFav int
	err := scanner.Scan(
		&rec.ID,
		&rec.ReportID,
		&rec.Platform,
		&rec.ReportDate,
		&rec.Number,
		&rec.Title,
		&rec.ProposedTitle,
		&rec.Category,
		&rec.TopicKey,
		&rec.Summary,
		&rec.WhyNow,
		&rec.Angle,
		&rec.Caveat,
		&rec.URL,
		&sourcesJSON,
		&candidateIDsJSON,
		&isFav,
		&rec.FavoritedAt,
		&rec.UserNote,
		&rec.CreatedAt,
	)
	if err != nil {
		return Recommendation{}, err
	}
	rec.DisplayName = PlatformDisplayName(rec.Platform)
	rec.IsFavorited = isFav != 0
	rec.Sources = parseSourceRefs(sourcesJSON)
	rec.CandidateIDs = parseStringSlice(candidateIDsJSON)
	return rec, nil
}

func scanRawItem(scanner rowScanner, includeRawContent bool) (RawItem, error) {
	var item RawItem
	var innovationEligible, isFav int
	var minifluxID sql.NullInt64
	var rawContent string
	err := scanner.Scan(
		&item.ID,
		&item.BatchID,
		&item.Day,
		&item.Source,
		&item.Feed,
		&item.Title,
		&item.URL,
		&item.CanonicalURL,
		&item.PublishedAt,
		&item.Content,
		&rawContent,
		&item.Signal,
		&item.StatusAtCollection,
		&innovationEligible,
		&minifluxID,
		&isFav,
		&item.FavoritedAt,
		&item.UserNote,
	)
	if err != nil {
		return RawItem{}, err
	}
	item.InnovationEligible = innovationEligible != 0
	item.IsFavorited = isFav != 0
	if minifluxID.Valid {
		val := minifluxID.Int64
		item.MinifluxEntryID = &val
	}
	if includeRawContent {
		item.RawContent = rawContent
	}
	return item, nil
}

func parseSourceRefs(raw string) []SourceRef {
	if strings.TrimSpace(raw) == "" {
		return []SourceRef{}
	}
	var refs []SourceRef
	if err := json.Unmarshal([]byte(raw), &refs); err != nil || refs == nil {
		return []SourceRef{}
	}
	return refs
}

func parseStringSlice(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var list []string
	if err := json.Unmarshal([]byte(raw), &list); err != nil || list == nil {
		return []string{}
	}
	return list
}

func parseJSONObjectSlice(raw string) []map[string]any {
	if strings.TrimSpace(raw) == "" {
		return []map[string]any{}
	}
	var list []map[string]any
	if err := json.Unmarshal([]byte(raw), &list); err != nil || list == nil {
		return []map[string]any{}
	}
	return list
}

func countSourceHealth(sourcesJSON string) (okCount int, failedCount int) {
	sources := parseJSONObjectSlice(sourcesJSON)
	for _, src := range sources {
		okVal, exists := src["ok"]
		if !exists {
			continue
		}
		if okBool, isBool := okVal.(bool); isBool {
			if okBool {
				okCount++
			} else {
				failedCount++
			}
		}
	}
	return okCount, failedCount
}

func makePlaceholders(count int) string {
	if count <= 0 {
		return ""
	}
	parts := make([]string, count)
	for idx := range parts {
		parts[idx] = "?"
	}
	return strings.Join(parts, ",")
}

func boolToInt(val bool) int {
	if val {
		return 1
	}
	return 0
}
