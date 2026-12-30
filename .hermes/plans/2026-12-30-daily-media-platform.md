# Daily Media Platform — Architecture & Implementation Plan

## Goal
Replace long Feishu daily digest walls and manual number-reply → Valenote archiving with a lightweight, mobile-friendly self-hosted web platform (`daily-media-platform`) running on the local Linux host.

- **Backend**: Go (`net/http` stdlib router, Go 1.22+ patterns) + SQLite (`modernc.org/sqlite`, pure Go, WAL mode) + `embed.FS` serving the built React SPA.
- **Frontend**: React 19 + TypeScript + Vite + Material UI (MUI v6/v7) + React Router, responsive for both mobile phones and desktop browsers.
- **Workflow Integration**:
  1. 09:30 shared collector (`daily_sources.py` / `daily_collection_status.py`) ingests raw collected items & source statuses into `POST /api/ingest/collection`.
  2. 09:50 per-lane analysis (`innovation`, `wechat`, `redbook`) calls `daily_reports.py finalize`, which ingests the finalized report into `POST /api/ingest/report` and renders a concise Feishu title list (`(1) 标题1 ...`) + deep link (`{BASE_URL}/p/{platform}/{date}`).
  3. Anthony clicks the link from Feishu on phone or desktop to browse that platform's daily recommendations, open full details, bookmark/favorite items (with optional notes), filter all favorites across platforms, or inspect raw collected sources.

## Database Schema (SQLite)
Single SQLite database (`daily-media.db`) with clean platform separation:
- `collection_batches`: `batch_id TEXT PK`, `day TEXT`, `review_date TEXT`, `collected_at TEXT`, `status TEXT`, `entry_count INT`, `sources_json TEXT`, `health_alerts_json TEXT`, `created_at TEXT`
- `raw_items`: `id TEXT PK`, `batch_id TEXT`, `day TEXT`, `source TEXT`, `feed TEXT`, `title TEXT`, `url TEXT`, `canonical_url TEXT`, `published_at TEXT`, `content TEXT`, `raw_content TEXT`, `signal TEXT`, `status_at_collection TEXT`, `innovation_eligible INT`, `is_favorited INT DEFAULT 0`, `favorited_at TEXT`, `user_note TEXT DEFAULT ''`
- `reports`: `report_id TEXT PK`, `platform TEXT`, `report_date TEXT`, `review_date TEXT`, `run_id TEXT`, `collection_date TEXT`, `collection_batch_id TEXT`, `item_count INT`, `scope_count INT`, `deferred_count INT`, `read_count INT`, `access_blocked_json TEXT`, `sources_json TEXT`, `created_at TEXT`, UNIQUE(`platform`, `report_date`)
- `recommendations`: `id INTEGER PK AUTOINCREMENT`, `report_id TEXT`, `platform TEXT`, `report_date TEXT`, `number INT`, `title TEXT`, `proposed_title TEXT`, `category TEXT`, `topic_key TEXT`, `summary TEXT`, `why_now TEXT`, `angle TEXT`, `caveat TEXT`, `url TEXT`, `sources_json TEXT`, `candidate_ids_json TEXT`, `is_favorited INT DEFAULT 0`, `favorited_at TEXT`, `user_note TEXT DEFAULT ''`, `created_at TEXT`, UNIQUE(`platform`, `report_date`, `number`)

## API Endpoints
- `GET /api/health`
- `GET /api/platforms` — metadata + latest date + counts for `redbook`, `wechat`, `innovation`
- `GET /api/platforms/{platform}/dates` — available report dates (newest first) with item/favorite counts
- `GET /api/platforms/{platform}/reports/{date}` — full report + ordered recommendations + access_blocked
- `GET /api/recommendations/{id}` — single recommendation detail + linked raw items
- `PATCH /api/recommendations/{id}/favorite` — `{is_favorited: bool, user_note?: string}`
- `GET /api/favorites` — filterable by `platform`, `q` (search), `sort` (`favorited_at` | `report_date`)
- `GET /api/collections/dates` — available collection dates
- `GET /api/collections/{date}` — collection batch metadata, source health, and filterable raw items (`source`, `q`, `page`, `limit`)
- `GET /api/raw-items/{id}` — full raw item content
- `POST /api/ingest/collection` — idempotent upsert of a daily collection batch + raw items
- `POST /api/ingest/report` — idempotent upsert of a finalized platform report + recommendations (preserves existing `is_favorited` / `user_note` on re-ingest!)
- `GET /p/{platform}/{date}`, `/favorites`, `/raw`, `/raw/{date}`, `/` — SPA fallback

## Milestones
| Milestone | Status | Verification | Notes |
|---|---|---|---|
| 1. Architecture & plan | Done | Plan committed | |
| 2. Go backend + SQLite + tests | Done | `go vet ./... && go test -race ./... && go build ./cmd/server` | Backfill smoke: 50 collections, 15,499 raw items, 144 reports, 1,763 recs |
| 3. React + MUI frontend + embed | Done | `cd web && npx tsc --noEmit && npm run build && go test -race ./... && go build` | Embedded SPA, mobile BottomNav + desktop Drawer |
| 4. Historical backfill + UI check | Done | Backfilled 50 collections / 15,499 raw items / 144 reports / 1,763 recs; browser verified desktop + mobile (no overflow, drawer, favorite round-trip, raw view) | |
| 5. Systemd service + workflow integration | Done | `systemctl --user is-active daily-media-platform.service`, 109/109 Python tests pass (`test_daily*`, `test_wechat*`, `test_redbook*`), 4 skills updated | Auto-ingests on 09:30 collect & 09:50 finalize |
| 6. Commit & push to GitHub | Done | `git push -u origin main` + `git ls-remote` SHA match | |
