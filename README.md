# Daily Media Platform

Lightweight single-binary platform for browsing daily multi-channel content recommendations (小红书短图文 / 一只技术宅公众号 / 产品创新灵感), managing favorites & editorial notes, and inspecting raw collected materials.

## Architecture

- **Backend (`cmd/server`, `internal/api`, `internal/store`, `internal/backfill`)**: Go HTTP server using `net/http` and embedded SQLite (`modernc.org/sqlite`). Stores collection batches, raw items, daily platform reports, recommendations, favorites, and user notes.
- **Frontend (`web/`)**: React 19 + TypeScript + Material UI (MUI) + Vite SPA, mobile-first with light/dark theme toggle, responsive detail drawers, and deep-linkable daily report URLs (`/p/{platform}/{date}`).
- **Embedded Web UI (`internal/webui`)**: Vite builds static assets directly into `internal/webui/dist/`, which Go embeds via `//go:embed all:dist` into a single deployable binary with SPA fallback routing.

## Quick Start (Local Development)

1. **Install frontend dependencies & build embedded UI**
   ```bash
   make web-install
   make build
   ```

2. **Run the Go server**
   ```bash
   ./bin/daily-media-platform \
     -addr :8780 \
     -db-path ~/.hermes/data/daily-media-platform/daily-media.db \
     -public-base-url http://127.0.0.1:8780
   ```

3. **Frontend dev mode with hot reload** (proxies `/api` to `http://127.0.0.1:8780`)
   ```bash
   cd web && npm run dev
   ```

### Environment Variables & Flags

| Flag | Env Var | Default | Description |
| --- | --- | --- | --- |
| `-addr` | `ADDR` | `:8780` | HTTP listen address |
| `-db-path` | `DB_PATH` | `~/.hermes/data/daily-media-platform/daily-media.db` | SQLite database file path |
| `-public-base-url` | `PUBLIC_BASE_URL` | `http://192.168.6.176:8780` | Public base URL for deep links |
| `-api-token` | `API_TOKEN` | _(empty)_ | Optional bearer / `X-API-Token` secret for `POST /api/ingest/*` |
| `-backfill-dir` | — | _(empty)_ | Import historical `collections/` & `reports/` from Hermes data dir and exit |

## Historical Backfill

Import existing Hermes daily collections and reports idempotently (existing favorites and user notes are preserved):

```bash
make backfill BACKFILL_DIR=~/.hermes/data
```

Or run the binary directly:

```bash
./bin/daily-media-platform -backfill-dir ~/.hermes/data
```

## Running with systemd

Example user service at `~/.config/systemd/user/daily-media-platform.service`:

```ini
[Unit]
Description=Daily Media Platform
After=network.target

[Service]
Type=simple
ExecStart=/path/to/daily-media-platform/bin/daily-media-platform
Environment=ADDR=:8780
Environment=DB_PATH=%h/.hermes/data/daily-media-platform/daily-media.db
Environment=PUBLIC_BASE_URL=http://192.168.6.176:8780
# Environment=API_TOKEN=change-me
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
```

Enable and start:

```bash
systemctl --user daemon-reload
systemctl --user enable --now daily-media-platform
journalctl --user -u daily-media-platform -f
```

## API Endpoints

| Method & Path | Description |
| --- | --- |
| `GET /api/health` | Service and SQLite health check |
| `GET /api/platforms` | List platforms with latest date, report counts, and favorite counts |
| `GET /api/platforms/{platform}/dates` | List available report dates for `redbook`, `wechat`, or `innovation` |
| `GET /api/platforms/{platform}/reports/{date}` | Daily report detail, recommendations, `access_blocked`, and `sources` |
| `GET /api/recommendations/{id}` | Single recommendation detail with linked `raw_items` |
| `PATCH /api/recommendations/{id}/favorite` | Update `is_favorited` and/or `user_note` on a recommendation |
| `GET /api/favorites` | Query favorites (`platform`, `q`, `sort=favorited_at\|report_date`, `limit`, `offset`) |
| `GET /api/collections/dates` | List raw collection dates with entry counts and source health totals |
| `GET /api/collections/{date}` | Daily collection batch, source health, alerts, and paginated raw items (`source`, `q`, `page`, `limit`) |
| `GET /api/raw-items/{id}` | Single raw item detail (URL-encode `{id}` when it contains `/` or `:`) |
| `PATCH /api/raw-items/{id}/favorite` | Update `is_favorited` and/or `user_note` on a raw item |
| `POST /api/ingest/collection` | Ingest a daily collection batch (protected by `API_TOKEN` when set) |
| `POST /api/ingest/report` | Ingest a daily platform report (protected by `API_TOKEN` when set) |

## Verification & Common Targets

```bash
make build      # Build frontend into internal/webui/dist and compile Go binary
make test       # Run go vet, go test -race, and TypeScript check
make clean      # Remove bin/ and built web assets (preserves .gitkeep)
```
