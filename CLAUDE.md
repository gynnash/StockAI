# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Development Commands

```bash
# Go backend (active)
make run          # Start server: go run ./cmd/server
make build        # Build binary: go build -o bin/stock-monitor ./cmd/server
make test         # Run all tests: go test ./internal/... -v
make migrate      # Run data migration tool: go run ./cmd/migrate

# Run a single test
go test ./internal/repo -run TestWatchlistRepo -v

# Flutter mobile app
cd mobile/stock_monitor && flutter run

# Old Node.js backend (deprecated, server/ directory)
npm start         # node server/index.js
```

## Environment Variables

Copy `.env.example` or set these vars (godotenv loads `.env` automatically):

| Variable | Default | Notes |
|----------|---------|-------|
| `PORT` | `3000` | HTTP server port |
| `QOS_KEY` | — | QOS Market API key (required for real-time quotes) |
| `DATA_DIR` | `data` | SQLite database directory |
| `JWT_SECRET` | auto-generated | HMAC-SHA256 signing key |
| `ADMIN_PASSWORD` | auto-generated | Initial admin user password |

## Architecture

### Backend (Go + Gin)

The Go backend in `cmd/server/main.go` is the active server. It replaces the old Node.js backend in `server/`.

**Startup wiring order** (see `cmd/server/main.go:26-121`):
1. Load config from env → open SQLite (WAL mode) → init repos → start WebSocket Hub goroutine
2. Init admin user (creates on first run, updates password if `ADMIN_PASSWORD` env is set)
3. Wire QOS client callbacks: quotes flow to `hub.BroadcastQuote` + `alertEngine.Evaluate`
4. Register HTTP routes (public → auth-protected → admin-only) → serve static files from `web/`
5. Start HTTP server → connect QOS WebSocket → wait for SIGINT/SIGTERM

**Package responsibilities:**
- `internal/config` — Reads env vars, auto-generates secrets if missing
- `internal/db` — SQLite schema (5 tables: watchlist, holdings, alerts, alert_logs, users, invite_codes), composite PK migrations, admin user seeding
- `internal/model` — Domain structs with JSON tags. `Quote` embeds a `GetCode()/GetPrice()/GetYP()` interface used by the alert engine
- `internal/repo` — One struct per domain table, all methods scoped by `user_id`. Shared sentinel errors: `ErrDuplicate`, `ErrNotFound`. Tests use `:memory:` SQLite
- `internal/handler` — Gin handler groups. Each handler struct holds its repo dependencies. `AuthHandler.Register()` is called on the public `/api` group; all others on the JWT-protected group
- `internal/middleware` — `AuthMiddleware` extracts JWT → sets `user_id`/`username`/`role` in Gin context. `AdminRequired()` checks role. Use `middleware.GetUserID(c)` to read user_id in handlers
- `internal/ws` — Hub pattern: register/unregister clients, fan-out broadcasts, snapshot on connect, JWT auth on WebSocket upgrade
- `internal/qos` — Persistent WebSocket client to QOS Market API with exponential backoff reconnect (max 30s), heartbeat every 15s, pending request tracking via sync.Map
- `internal/alert` — Evaluates price alerts (above/below/change_pct) with 30-minute cooldown per rule, broadcasts triggered events via WebSocket hub

### Frontend (vanilla JS, `web/`)

No bundler or framework. HTML pages load JS files via script tags in dependency order (see `index.html`).

- `web/js/api.js` — `ApiClient` class: REST wrappers (get/post/put/del with auth headers) + WebSocket connection with auto-reconnect
- `web/js/app.js` — Bootstrap: inits auth check, connects WS, wires components and event listeners
- `web/js/auth.js` — `auth` global: login/register/logout, JWT in localStorage, `getAuthHeaders()`
- `web/js/watchlist.js` — WatchlistComponent: renders stock cards, handles add/delete
- `web/js/kline.js` — KlineComponent: custom canvas candlestick chart with MA lines
- `web/js/holdings.js` — HoldingsComponent: portfolio tracking, P&L calculation
- `web/js/alerts.js` — AlertsComponent: price alert rules management
- `web/js/analysis.js` — AnalysisComponent: sell signal scoring (RSI/MACD divergence, MA crosses, etc.)
- `web/js/indicators.js` — Technical indicator calculations
- `web/js/utils.js` — Shared helpers (escapeHtml, format functions)

The `public/` directory mirrors `web/` (served as static files in production).

### Mobile (Flutter, `mobile/stock_monitor/`)

Riverpod + go_router. Screens mirror the web app: watchlist, kline, holdings, alerts, analysis. Auth state via `authProvider`. Uses `dio` for HTTP and `web_socket_channel` for real-time quotes.

### Old Node.js Backend (`server/`, deprecated)

Retained for reference. Used Express + local JSON file storage (`data/*.json`). Replaced by the Go backend.

## API Routes

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/auth/register` | No | Register (requires invite code) |
| POST | `/api/auth/login` | No | Login, returns JWT |
| GET/POST/DELETE | `/api/watchlist[/:symbol]` | JWT | Watchlist CRUD |
| GET/POST/PUT/DELETE | `/api/holdings[/:symbol]` | JWT | Holdings CRUD |
| GET/POST/PUT/DELETE | `/api/alerts[/:id]` | JWT | Alert rules CRUD |
| GET | `/api/quote/:symbol` | JWT | Single quote snapshot |
| GET | `/api/kline/:symbol?interval=&count=` | JWT | K-line data |
| POST | `/api/admin/invite-codes` | Admin | Generate invite codes |
| GET | `/ws?token=<jwt>` | — | WebSocket (quotes + alerts) |

## Database

SQLite with WAL mode. All user data tables use composite primary key `(symbol, user_id)` for multi-user scoping. The `alerts` table uses an auto-increment `id` PK. Migration logic in `internal/db/sqlite.go` handles both fresh installs and upgrades from single-column PKs.
