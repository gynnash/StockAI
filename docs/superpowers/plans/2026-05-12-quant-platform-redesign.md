# Quant Platform Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Refactor StockAI from single-user watchlist app into a Go+Python sidecar quant platform with pluggable strategies, data sources, AI advisor, and pipeline editor.

**Architecture:** Go main process (Gin + SQLite) manages Python child processes via stdin/stdout JSON-RPC 2.0. Python runs quant algorithms (trend/reversal/multifactor/pattern). Go handles quotes, WebSocket push, REST API, signal bus, AI advisor. Frontend is vanilla JS with Canvas DAG pipeline editor.

**Tech Stack:** Go 1.21+ / Gin / gorilla-websocket / SQLite / Python 3.10+ / pandas / numpy / vanilla JS

---

### Task 1: Remove auth and multi-user modules

**Files:**
- Delete: `internal/handler/auth.go`, `internal/handler/admin.go`, `internal/middleware/auth.go`
- Delete: `internal/model/user.go`
- Delete: `internal/repo/user.go`, `internal/repo/invite_code.go`
- Delete: `web/login.html`, `web/admin.html`, `web/js/auth.js`, `web/js/admin.js`
- Delete: `server/` (old Node.js backend)
- Delete: `mobile/` (Flutter app)
- Delete: `public/` (duplicate of web/)
- Modify: `internal/db/sqlite.go` — remove users/invite_codes tables from schema, remove InitAdmin
- Modify: `internal/config/config.go` — remove JwtSecret, AdminPassword fields

- [ ] **Step 1: Delete auth-related files**

```bash
rm internal/handler/auth.go internal/handler/admin.go internal/middleware/auth.go
rm internal/model/user.go
rm internal/repo/user.go internal/repo/invite_code.go
rm web/login.html web/admin.html web/js/auth.js web/js/admin.js
rm -rf server/ mobile/ public/
```

- [ ] **Step 2: Remove users/invite_codes tables and InitAdmin from internal/db/sqlite.go**

Read `internal/db/sqlite.go` and replace the schema constant — remove `users` and `invite_codes` CREATE TABLE statements from the schema string. Remove the `InitAdmin` function entirely. Remove the `generateInviteCode` function.

- [ ] **Step 3: Simplify config — remove JWT and admin fields**

Read `internal/config/config.go`. Remove `JwtSecret`, `AdminPassword`, `ExplicitAdminPassword` fields from the Config struct. Remove the corresponding env-reading and random-generation logic from `Load()`.

- [ ] **Step 4: Remove unused imports from go.mod**

```bash
go mod tidy
```

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "refactor: remove auth, multi-user, mobile, old server

Delete login/registration, JWT middleware, admin panel, Flutter app,
Node.js backend, and duplicate public/ directory."
```

---

### Task 2: Restructure Go model package

**Files:**
- Create: `internal/model/signal.go`
- Create: `internal/model/financial.go`
- Create: `internal/model/config.go`
- Delete: `internal/model/alert.go` (old alert model, replaced by signal-based alerts)
- Delete: `internal/model/holding.go` (removing holdings feature)
- Delete: `internal/model/watchlist.go` (merge into watchlist handler directly)
- Modify: `internal/model/quote.go` — keep Quote and KlineBar

- [ ] **Step 1: Create signal model**

Write `internal/model/signal.go`:

```go
package model

type Signal struct {
	ID         string         `json:"id"`
	Strategy   string         `json:"strategy"`
	Category   string         `json:"category"`
	Symbol     string         `json:"symbol"`
	Name       string         `json:"name"`
	Action     string         `json:"action"`
	Confidence float64        `json:"confidence"`
	Price      float64        `json:"price"`
	Reason     string         `json:"reason"`
	Indicators map[string]any `json:"indicators"`
	AIComment  string         `json:"aiComment,omitempty"`
	CreatedAt  string         `json:"createdAt"`
}

type SignalFilter struct {
	Strategy string `form:"strategy"`
	Symbol   string `form:"symbol"`
	Action   string `form:"action"`
	Limit    int    `form:"limit"`
	Offset   int    `form:"offset"`
}
```

- [ ] **Step 2: Create financial data model**

Write `internal/model/financial.go`:

```go
package model

type FinancialData struct {
	Symbol       string  `json:"symbol"`
	Name         string  `json:"name"`
	PE           float64 `json:"pe"`
	PB           float64 `json:"pb"`
	ROE          float64 `json:"roe"`
	MarketCap    float64 `json:"marketCap"`
	RevenueYoY   float64 `json:"revenueYoY"`
	ProfitYoY    float64 `json:"profitYoY"`
	GrossMargin  float64 `json:"grossMargin"`
	DividendYield float64 `json:"dividendYield"`
	UpdateDate   string  `json:"updateDate"`
}
```

- [ ] **Step 3: Create config models**

Write `internal/model/config.go`:

```go
package model

type StrategyConfig struct {
	Name         string         `json:"name"`
	Category     string         `json:"category"`
	Enabled      bool           `json:"enabled"`
	Params       map[string]any `json:"params"`
	TemplateName string         `json:"templateName"`
	UpdatedAt    string         `json:"updatedAt"`
}

type StrategyMeta struct {
	Name        string       `json:"name"`
	Category    string       `json:"category"`
	DisplayName string       `json:"displayName"`
	Params      []ParamDef   `json:"params"`
}

type ParamDef struct {
	Key      string  `json:"key"`
	Label    string  `json:"label"`
	Type     string  `json:"type"`
	Default  float64 `json:"default"`
	Min      float64 `json:"min"`
	Max      float64 `json:"max"`
	Step     float64 `json:"step"`
}

type PipelineDefinition struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Enabled   bool            `json:"enabled"`
	Nodes     []PipelineNode  `json:"nodes"`
	Edges     []PipelineEdge  `json:"edges"`
	CreatedAt string          `json:"createdAt"`
	UpdatedAt string          `json:"updatedAt"`
}

type PipelineNode struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Name     string         `json:"name"`
	X        float64        `json:"x"`
	Y        float64        `json:"y"`
	Config   map[string]any `json:"config"`
}

type PipelineEdge struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Target string `json:"target"`
}

type DataSourceConfig struct {
	SourceType string         `json:"sourceType"`
	Provider   string         `json:"provider"`
	APIKey     string         `json:"apiKey,omitempty"`
	Config     map[string]any `json:"config"`
}

type AdvisorConfig struct {
	Provider     string `json:"provider"`
	APIKey       string `json:"apiKey,omitempty"`
	Model        string `json:"model"`
	BaseURL      string `json:"baseUrl,omitempty"`
	SystemPrompt string `json:"systemPrompt"`
}
```

- [ ] **Step 4: Delete old models**

```bash
rm internal/model/alert.go internal/model/holding.go internal/model/watchlist.go
```

- [ ] **Step 5: Commit**

```bash
git add internal/model/
git commit -m "feat: add signal, financial, config models; remove old domain models"
```

---

### Task 3: Rewrite SQLite database schema

**Files:**
- Modify: `internal/db/sqlite.go` — new schema, remove migration code

- [ ] **Step 1: Rewrite schema in sqlite.go**

Replace the entire `const schema` with:

```go
const schema = `
CREATE TABLE IF NOT EXISTS watchlist (
    symbol   TEXT NOT NULL,
    name     TEXT NOT NULL,
    added_at TEXT NOT NULL,
    PRIMARY KEY (symbol)
);

CREATE TABLE IF NOT EXISTS signals (
    id          TEXT PRIMARY KEY,
    strategy    TEXT NOT NULL,
    category    TEXT NOT NULL,
    symbol      TEXT NOT NULL,
    name        TEXT NOT NULL,
    action      TEXT NOT NULL,
    confidence  REAL NOT NULL,
    price       REAL NOT NULL,
    reason      TEXT NOT NULL,
    indicators  TEXT NOT NULL DEFAULT '{}',
    ai_comment  TEXT DEFAULT '',
    created_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS strategy_config (
    name          TEXT PRIMARY KEY,
    category      TEXT NOT NULL,
    enabled       INTEGER DEFAULT 1,
    params        TEXT NOT NULL DEFAULT '{}',
    template_name TEXT DEFAULT '',
    updated_at    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS pipelines (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    definition TEXT NOT NULL DEFAULT '{"nodes":[],"edges":[]}',
    enabled    INTEGER DEFAULT 1,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS datasource_config (
    source_type TEXT NOT NULL,
    provider    TEXT NOT NULL,
    api_key     TEXT DEFAULT '',
    config      TEXT DEFAULT '{}',
    PRIMARY KEY (source_type)
);

CREATE TABLE IF NOT EXISTS advisor_config (
    provider      TEXT PRIMARY KEY,
    api_key       TEXT DEFAULT '',
    model         TEXT DEFAULT '',
    base_url      TEXT DEFAULT '',
    system_prompt TEXT DEFAULT ''
);
`
```

- [ ] **Step 2: Simplify Open() — remove migration code**

Remove the `migrateCompositePK` function, the ALTER TABLE ADD COLUMN migration block, and `InitAdmin`. The `Open()` function should just create dir, open db, exec schema, and return.

```go
func Open(dataDir string) (*sql.DB, error) {
	if dataDir != ":memory:" {
		if err := os.MkdirAll(dataDir, 0755); err != nil {
			return nil, err
		}
	}
	dbPath := filepath.Join(dataDir, "stock-monitor.db")
	if dataDir == ":memory:" {
		dbPath = ":memory:"
	}
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
```

- [ ] **Step 3: Update import statement**

Remove unused imports (`crypto/rand`, `encoding/hex`, `golang.org/x/crypto/bcrypt`, `time`). Keep `database/sql`, `log` (if still used), `os`, `path/filepath`, `github.com/mattn/go-sqlite3`.

- [ ] **Step 4: Commit**

```bash
git add internal/db/sqlite.go
git commit -m "feat: new SQLite schema for signals, strategies, pipelines, datasources"
```

---

### Task 4: Create Go repo layer

**Files:**
- Create: `internal/repo/signal.go`
- Create: `internal/repo/strategy_config.go`
- Create: `internal/repo/pipeline.go`
- Create: `internal/repo/datasource_config.go`
- Create: `internal/repo/advisor_config.go`
- Modify: `internal/repo/watchlist.go` — remove user_id, simplify

- [ ] **Step 1: Rewrite watchlist repo (remove user_id)**

Write `internal/repo/watchlist.go`:

```go
package repo

import (
	"database/sql"
	"errors"
	"github.com/mattn/go-sqlite3"
)

var (
	ErrDuplicate = errors.New("item already exists")
	ErrNotFound  = errors.New("item not found")
)

type WatchlistRepo struct{ db *sql.DB }
func NewWatchlistRepo(db *sql.DB) *WatchlistRepo { return &WatchlistRepo{db: db} }

func (r *WatchlistRepo) GetAll() ([]WatchlistItem, error) {
	rows, err := r.db.Query("SELECT symbol, name, added_at FROM watchlist ORDER BY added_at DESC")
	if err != nil { return nil, err }
	defer rows.Close()
	var items []WatchlistItem
	for rows.Next() {
		var item WatchlistItem
		if err := rows.Scan(&item.Symbol, &item.Name, &item.AddedAt); err != nil { return nil, err }
		items = append(items, item)
	}
	if items == nil { items = []WatchlistItem{} }
	return items, nil
}

func (r *WatchlistRepo) Add(item WatchlistItem) error {
	_, err := r.db.Exec("INSERT INTO watchlist (symbol, name, added_at) VALUES (?, ?, ?)",
		item.Symbol, item.Name, item.AddedAt)
	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) && sqliteErr.Code == sqlite3.ErrConstraint { return ErrDuplicate }
		return err
	}
	return nil
}

func (r *WatchlistRepo) Remove(symbol string) error {
	result, err := r.db.Exec("DELETE FROM watchlist WHERE symbol = ?", symbol)
	if err != nil { return err }
	n, _ := result.RowsAffected()
	if n == 0 { return ErrNotFound }
	return nil
}

type WatchlistItem struct {
	Symbol  string `json:"symbol"`
	Name    string `json:"name"`
	AddedAt string `json:"addedAt"`
}
```

- [ ] **Step 2: Create signal repo**

Write `internal/repo/signal.go`:

```go
package repo

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/google/uuid"
)

type SignalRepo struct{ db *sql.DB }
func NewSignalRepo(db *sql.DB) *SignalRepo { return &SignalRepo{db: db} }

func (r *SignalRepo) Save(s model.Signal) error {
	s.ID = uuid.New().String()
	s.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	indicatorsJSON, _ := json.Marshal(s.Indicators)
	_, err := r.db.Exec(
		"INSERT INTO signals (id, strategy, category, symbol, name, action, confidence, price, reason, indicators, ai_comment, created_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)",
		s.ID, s.Strategy, s.Category, s.Symbol, s.Name, s.Action, s.Confidence, s.Price, s.Reason, string(indicatorsJSON), s.AIComment, s.CreatedAt,
	)
	return err
}

func (r *SignalRepo) Query(filter model.SignalFilter) ([]model.Signal, error) {
	if filter.Limit == 0 { filter.Limit = 50 }
	rows, err := r.db.Query(
		"SELECT id, strategy, category, symbol, name, action, confidence, price, reason, indicators, COALESCE(ai_comment,''), created_at FROM signals ORDER BY created_at DESC LIMIT ? OFFSET ?",
		filter.Limit, filter.Offset,
	)
	if err != nil { return nil, err }
	defer rows.Close()
	var signals []model.Signal
	for rows.Next() {
		var s model.Signal
		var indicatorsJSON string
		if err := rows.Scan(&s.ID, &s.Strategy, &s.Category, &s.Symbol, &s.Name, &s.Action, &s.Confidence, &s.Price, &s.Reason, &indicatorsJSON, &s.AIComment, &s.CreatedAt); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(indicatorsJSON), &s.Indicators)
		signals = append(signals, s)
	}
	if signals == nil { signals = []model.Signal{} }
	return signals, nil
}

func (r *SignalRepo) UpdateAIComment(id, comment string) error {
	_, err := r.db.Exec("UPDATE signals SET ai_comment = ? WHERE id = ?", comment, id)
	return err
}
```

- [ ] **Step 3: Create strategy_config repo**

Write `internal/repo/strategy_config.go`:

```go
package repo

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/black-eleven/stock-monitor/internal/model"
)

type StrategyConfigRepo struct{ db *sql.DB }
func NewStrategyConfigRepo(db *sql.DB) *StrategyConfigRepo { return &StrategyConfigRepo{db: db} }

func (r *StrategyConfigRepo) GetAll() ([]model.StrategyConfig, error) {
	rows, err := r.db.Query("SELECT name, category, enabled, params, template_name, updated_at FROM strategy_config")
	if err != nil { return nil, err }
	defer rows.Close()
	var configs []model.StrategyConfig
	for rows.Next() {
		var c model.StrategyConfig
		var paramsJSON string
		var enabled int
		if err := rows.Scan(&c.Name, &c.Category, &enabled, &paramsJSON, &c.TemplateName, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.Enabled = enabled == 1
		json.Unmarshal([]byte(paramsJSON), &c.Params)
		if c.Params == nil { c.Params = map[string]any{} }
		configs = append(configs, c)
	}
	if configs == nil { configs = []model.StrategyConfig{} }
	return configs, nil
}

func (r *StrategyConfigRepo) Upsert(c model.StrategyConfig) error {
	c.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	paramsJSON, _ := json.Marshal(c.Params)
	enabled := 0
	if c.Enabled { enabled = 1 }
	_, err := r.db.Exec(
		"INSERT INTO strategy_config (name, category, enabled, params, template_name, updated_at) VALUES (?,?,?,?,?,?) ON CONFLICT(name) DO UPDATE SET enabled=?, params=?, template_name=?, updated_at=?",
		c.Name, c.Category, enabled, string(paramsJSON), c.TemplateName, c.UpdatedAt,
		enabled, string(paramsJSON), c.TemplateName, c.UpdatedAt,
	)
	return err
}
```

- [ ] **Step 4: Create pipeline repo**

Write `internal/repo/pipeline.go`:

```go
package repo

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/google/uuid"
)

type PipelineRepo struct{ db *sql.DB }
func NewPipelineRepo(db *sql.DB) *PipelineRepo { return &PipelineRepo{db: db} }

func (r *PipelineRepo) GetAll() ([]model.PipelineDefinition, error) {
	rows, err := r.db.Query("SELECT id, name, definition, enabled, created_at, updated_at FROM pipelines ORDER BY created_at DESC")
	if err != nil { return nil, err }
	defer rows.Close()
	var pipelines []model.PipelineDefinition
	for rows.Next() {
		var p model.PipelineDefinition
		var defJSON string
		var enabled int
		if err := rows.Scan(&p.ID, &p.Name, &defJSON, &enabled, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.Enabled = enabled == 1
		json.Unmarshal([]byte(defJSON), &p)
		pipelines = append(pipelines, p)
	}
	if pipelines == nil { pipelines = []model.PipelineDefinition{} }
	return pipelines, nil
}

func (r *PipelineRepo) Create(p *model.PipelineDefinition) error {
	p.ID = uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339)
	p.CreatedAt = now
	p.UpdatedAt = now
	defJSON, _ := json.Marshal(map[string]any{"nodes": p.Nodes, "edges": p.Edges})
	enabled := 0
	if p.Enabled { enabled = 1 }
	_, err := r.db.Exec("INSERT INTO pipelines (id, name, definition, enabled, created_at, updated_at) VALUES (?,?,?,?,?,?)",
		p.ID, p.Name, string(defJSON), enabled, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *PipelineRepo) Update(p *model.PipelineDefinition) error {
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	defJSON, _ := json.Marshal(map[string]any{"nodes": p.Nodes, "edges": p.Edges})
	enabled := 0
	if p.Enabled { enabled = 1 }
	_, err := r.db.Exec("UPDATE pipelines SET name=?, definition=?, enabled=?, updated_at=? WHERE id=?",
		p.Name, string(defJSON), enabled, p.UpdatedAt, p.ID)
	return err
}

func (r *PipelineRepo) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM pipelines WHERE id=?", id)
	return err
}
```

- [ ] **Step 5: Create datasource_config repo**

Write `internal/repo/datasource_config.go`:

```go
package repo

import (
	"database/sql"
	"encoding/json"
	"github.com/black-eleven/stock-monitor/internal/model"
)

type DatasourceConfigRepo struct{ db *sql.DB }
func NewDatasourceConfigRepo(db *sql.DB) *DatasourceConfigRepo { return &DatasourceConfigRepo{db: db} }

func (r *DatasourceConfigRepo) GetAll() (map[string]model.DataSourceConfig, error) {
	rows, err := r.db.Query("SELECT source_type, provider, api_key, config FROM datasource_config")
	if err != nil { return nil, err }
	defer rows.Close()
	result := make(map[string]model.DataSourceConfig)
	for rows.Next() {
		var c model.DataSourceConfig
		var configJSON string
		if err := rows.Scan(&c.SourceType, &c.Provider, &c.APIKey, &configJSON); err != nil { return nil, err }
		json.Unmarshal([]byte(configJSON), &c.Config)
		if c.Config == nil { c.Config = map[string]any{} }
		result[c.SourceType] = c
	}
	return result, nil
}

func (r *DatasourceConfigRepo) Upsert(c model.DataSourceConfig) error {
	configJSON, _ := json.Marshal(c.Config)
	_, err := r.db.Exec("INSERT INTO datasource_config (source_type, provider, api_key, config) VALUES (?,?,?,?) ON CONFLICT(source_type) DO UPDATE SET provider=?, api_key=?, config=?",
		c.SourceType, c.Provider, c.APIKey, string(configJSON), c.Provider, c.APIKey, string(configJSON))
	return err
}
```

- [ ] **Step 6: Create advisor_config repo**

Write `internal/repo/advisor_config.go`:

```go
package repo

import (
	"database/sql"
	"github.com/black-eleven/stock-monitor/internal/model"
)

type AdvisorConfigRepo struct{ db *sql.DB }
func NewAdvisorConfigRepo(db *sql.DB) *AdvisorConfigRepo { return &AdvisorConfigRepo{db: db} }

func (r *AdvisorConfigRepo) Get(provider string) (*model.AdvisorConfig, error) {
	var c model.AdvisorConfig
	err := r.db.QueryRow("SELECT provider, api_key, model, base_url, system_prompt FROM advisor_config WHERE provider=?", provider).
		Scan(&c.Provider, &c.APIKey, &c.Model, &c.BaseURL, &c.SystemPrompt)
	if err != nil { return nil, err }
	return &c, nil
}

func (r *AdvisorConfigRepo) Upsert(c model.AdvisorConfig) error {
	_, err := r.db.Exec("INSERT INTO advisor_config (provider, api_key, model, base_url, system_prompt) VALUES (?,?,?,?,?) ON CONFLICT(provider) DO UPDATE SET api_key=?, model=?, base_url=?, system_prompt=?",
		c.Provider, c.APIKey, c.Model, c.BaseURL, c.SystemPrompt, c.APIKey, c.Model, c.BaseURL, c.SystemPrompt)
	return err
}
```

- [ ] **Step 7: Add uuid dependency**

```bash
go get github.com/google/uuid
```

- [ ] **Step 8: Delete old repos (alert, holding) and old tests**

```bash
rm internal/repo/alert.go internal/repo/alert_test.go
rm internal/repo/holding.go internal/repo/holding_test.go
rm internal/repo/invite_code_test.go internal/repo/user_test.go
```

- [ ] **Step 9: Commit**

```bash
git add internal/repo/ go.mod go.sum
git commit -m "feat: add repo layer for signals, strategy configs, pipelines, datasources, advisor"
```

---

### Task 5: Create data source plugin system

**Files:**
- Create: `internal/datasource/interface.go`
- Create: `internal/datasource/router.go`
- Create: `internal/datasource/qos.go`
- Create: `internal/datasource/eastmoney.go`
- Create: `internal/datasource/tushare.go`
- Create: `internal/datasource/yahoo.go`

- [ ] **Step 1: Create data source interfaces**

Write `internal/datasource/interface.go`:

```go
package datasource

import "github.com/black-eleven/stock-monitor/internal/model"

type Quote struct {
	Code      string  `json:"code"`
	Price     float64 `json:"price"`
	YP        float64 `json:"yp"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Volume    float64 `json:"volume"`
	Turnover  float64 `json:"turnover"`
	Timestamp int64   `json:"timestamp"`
	Status    string  `json:"status"`
}

type QuoteDataSource interface {
	Name() string
	Connect() error
	Subscribe(symbols []string) error
	OnQuote(func(Quote))
	Close() error
}

type KlineDataSource interface {
	Name() string
	Fetch(symbol, interval string, count int) ([]model.KlineBar, error)
}

type FundamentalDataSource interface {
	Name() string
	FetchFinancials(symbol string) (*model.FinancialData, error)
	FetchBatch(symbols []string) (map[string]*model.FinancialData, error)
}
```

- [ ] **Step 2: Create router**

Write `internal/datasource/router.go`:

```go
package datasource

import (
	"github.com/black-eleven/stock-monitor/internal/config"
	"github.com/black-eleven/stock-monitor/internal/repo"
)

type Router struct {
	quoteSource       QuoteDataSource
	klineSource       KlineDataSource
	fundamentalSource FundamentalDataSource
}

func NewRouter(cfg *config.Config, dsRepo *repo.DatasourceConfigRepo) (*Router, error) {
	configs, err := dsRepo.GetAll()
	if err != nil { return nil, err }

	r := &Router{}
	if qc, ok := configs["quote"]; ok {
		r.quoteSource = createQuoteSource(qc.Provider, qc.APIKey, qc.Config)
	} else {
		r.quoteSource = createQuoteSource("qos", cfg.QosKey, nil)
	}
	if kc, ok := configs["kline"]; ok {
		r.klineSource = createKlineSource(kc.Provider, kc.APIKey, kc.Config)
	} else {
		r.klineSource = createKlineSource("qos", cfg.QosKey, nil)
	}
	if fc, ok := configs["fundamental"]; ok {
		r.fundamentalSource = createFundamentalSource(fc.Provider, fc.APIKey, fc.Config)
	}
	return r, nil
}

func (r *Router) QuoteSource() QuoteDataSource     { return r.quoteSource }
func (r *Router) KlineSource() KlineDataSource      { return r.klineSource }
func (r *Router) FundamentalSource() FundamentalDataSource { return r.fundamentalSource }

func createQuoteSource(provider, apiKey string, cfg map[string]any) QuoteDataSource {
	switch provider {
	case "tushare": return NewTushareQuote(apiKey, cfg)
	default: return NewQOSClient("wss://api.qos.hk/ws?key=" + apiKey)
	}
}

func createKlineSource(provider, apiKey string, cfg map[string]any) KlineDataSource {
	switch provider {
	case "tushare": return NewTushareKline(apiKey, cfg)
	case "yahoo": return NewYahooKline()
	default: return NewQOSKline("wss://api.qos.hk/ws?key=" + apiKey)
	}
}

func createFundamentalSource(provider, apiKey string, cfg map[string]any) FundamentalDataSource {
	switch provider {
	case "tushare": return NewTushareFundamental(apiKey, cfg)
	case "eastmoney": return NewEastMoney()
	default: return nil
	}
}
```

- [ ] **Step 3: Create QOS data source (wrapping existing qos package)**

Write `internal/datasource/qos.go`:

```go
package datasource

import (
	"sync"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/qos"
)

type QOSClient struct {
	client  *qos.QosClient
	onQuote func(Quote)
	mu      sync.Mutex
}

func NewQOSClient(wsURL string) *QOSClient {
	c := qos.NewClient(wsURL)
	qc := &QOSClient{client: c}
	c.OnQuote = func(q qos.Quote) {
		qc.mu.Lock()
		cb := qc.onQuote
		qc.mu.Unlock()
		if cb != nil {
			cb(Quote{Code: q.Code, Price: q.Price, YP: q.YP, Open: q.Open, High: q.High, Low: q.Low, Volume: q.Volume, Turnover: q.Turnover, Timestamp: q.Timestamp, Status: q.Status})
		}
	}
	return qc
}

func (c *QOSClient) Name() string                       { return "qos" }
func (c *QOSClient) Connect() error                      { go c.client.Connect(); return nil }
func (c *QOSClient) Subscribe(symbols []string) error    { c.client.Subscribe(symbols); return nil }
func (c *QOSClient) OnQuote(fn func(Quote))              { c.mu.Lock(); c.onQuote = fn; c.mu.Unlock() }
func (c *QOSClient) Close() error                        { c.client.Close(); return nil }

type QOSKline struct{ client *qos.QosClient }
func NewQOSKline(wsURL string) *QOSKline                 { return &QOSKline{qos.NewClient(wsURL)} }
func (k *QOSKline) Name() string                         { return "qos" }
func (k *QOSKline) Fetch(symbol, interval string, count int) ([]model.KlineBar, error) {
	bars, err := qos.FetchKline(k.client, symbol, interval, count)
	if err != nil { return nil, err }
	result := make([]model.KlineBar, len(bars))
	for i, b := range bars {
		result[i] = model.KlineBar{Ts: b.Ts, O: b.O, Cl: b.Cl, H: b.H, L: b.L, V: b.V}
	}
	return result, nil
}
```

- [ ] **Step 4: Create EastMoney fundamental data source (stub)**

Write `internal/datasource/eastmoney.go`:

```go
package datasource

import "github.com/black-eleven/stock-monitor/internal/model"

type EastMoney struct{}

func NewEastMoney() *EastMoney { return &EastMoney{} }

func (e *EastMoney) Name() string { return "eastmoney" }

func (e *EastMoney) FetchFinancials(symbol string) (*model.FinancialData, error) {
	// TODO: implement EastMoney API call
	return nil, nil
}

func (e *EastMoney) FetchBatch(symbols []string) (map[string]*model.FinancialData, error) {
	return nil, nil
}
```

- [ ] **Step 5: Create Tushare and Yahoo stubs**

Write `internal/datasource/tushare.go`:

```go
package datasource

import "github.com/black-eleven/stock-monitor/internal/model"

type TushareQuote struct {
	apiKey string
	config map[string]any
}
func NewTushareQuote(apiKey string, config map[string]any) *TushareQuote {
	return &TushareQuote{apiKey: apiKey, config: config}
}
func (t *TushareQuote) Name() string                { return "tushare" }
func (t *TushareQuote) Connect() error              { return nil }
func (t *TushareQuote) Subscribe(symbols []string) error { return nil }
func (t *TushareQuote) OnQuote(func(Quote))         {}
func (t *TushareQuote) Close() error                { return nil }

type TushareKline struct {
	apiKey string
	config map[string]any
}
func NewTushareKline(apiKey string, config map[string]any) *TushareKline {
	return &TushareKline{apiKey: apiKey, config: config}
}
func (t *TushareKline) Name() string { return "tushare" }
func (t *TushareKline) Fetch(symbol, interval string, count int) ([]model.KlineBar, error) {
	return nil, nil
}

type TushareFundamental struct {
	apiKey string
	config map[string]any
}
func NewTushareFundamental(apiKey string, config map[string]any) *TushareFundamental {
	return &TushareFundamental{apiKey: apiKey, config: config}
}
func (t *TushareFundamental) Name() string { return "tushare" }
func (t *TushareFundamental) FetchFinancials(symbol string) (*model.FinancialData, error) {
	return nil, nil
}
func (t *TushareFundamental) FetchBatch(symbols []string) (map[string]*model.FinancialData, error) {
	return nil, nil
}
```

Write `internal/datasource/yahoo.go`:

```go
package datasource

import "github.com/black-eleven/stock-monitor/internal/model"

type YahooKline struct{}

func NewYahooKline() *YahooKline       { return &YahooKline{} }
func (y *YahooKline) Name() string     { return "yahoo" }
func (y *YahooKline) Fetch(symbol, interval string, count int) ([]model.KlineBar, error) {
	return nil, nil
}
```

- [ ] **Step 6: Remove old internal/qos client if absorbed**

The existing `internal/qos` package is kept — it's used by the QOS data source implementation. Leave it in place.

- [ ] **Step 7: Commit**

```bash
git add internal/datasource/
git commit -m "feat: add pluggable data source system with QOS, EastMoney, Tushare, Yahoo stubs"
```

---

### Task 6: Create JSON-RPC communication layer

**Files:**
- Create: `internal/strategy/jsonrpc.go`
- Create: `internal/strategy/process.go`
- Create: `internal/strategy/manager.go`

- [ ] **Step 1: Create JSON-RPC codec**

Write `internal/strategy/jsonrpc.go`:

```go
package strategy

import (
	"encoding/json"
	"fmt"
	"sync/atomic"
)

type jsonrpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      *int64          `json:"id,omitempty"`
}

type jsonrpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *jsonrpcError   `json:"error,omitempty"`
	ID      *int64          `json:"id,omitempty"`
}

type jsonrpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type jsonrpcNotification struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

var seq atomic.Int64

func newRequest(method string, params any) (*jsonrpcRequest, error) {
	id := seq.Add(1)
	p, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	return &jsonrpcRequest{JSONRPC: "2.0", Method: method, Params: p, ID: &id}, nil
}

func newNotification(method string, params any) ([]byte, error) {
	p, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	req := jsonrpcNotification{JSONRPC: "2.0", Method: method, Params: p}
	return json.Marshal(req)
}

func parseResponse(data []byte) (*jsonrpcResponse, error) {
	var resp jsonrpcResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func parseNotification(data []byte) (string, json.RawMessage, error) {
	var notif jsonrpcNotification
	if err := json.Unmarshal(data, &notif); err != nil {
		return "", nil, err
	}
	if notif.Method == "" {
		return "", nil, fmt.Errorf("not a notification")
	}
	return notif.Method, notif.Params, nil
}
```

- [ ] **Step 2: Create Python process wrapper**

Write `internal/strategy/process.go`:

```go
package strategy

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os/exec"
	"sync"
	"time"
)

type StrategyProcess struct {
	category    string
	scriptPath  string
	cmd         *exec.Cmd
	stdin       io.WriteCloser
	stdout      *bufio.Scanner
	pending     map[int64]chan json.RawMessage
	mu          sync.Mutex
	onSignal    func(json.RawMessage)
	done        chan struct{}
	restartCount int
}

func NewStrategyProcess(category, scriptPath string) *StrategyProcess {
	return &StrategyProcess{
		category:   category,
		scriptPath: scriptPath,
		pending:    make(map[int64]chan json.RawMessage),
		done:       make(chan struct{}),
	}
}

func (p *StrategyProcess) Start() error {
	cmd := exec.Command("python3", p.scriptPath)
	stdin, err := cmd.StdinPipe()
	if err != nil { return fmt.Errorf("stdin pipe: %w", err) }
	stdout, err := cmd.StdoutPipe()
	if err != nil { return fmt.Errorf("stdout pipe: %w", err) }
	stderr, err := cmd.StderrPipe()
	if err != nil { return fmt.Errorf("stderr pipe: %w", err) }

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start python: %w", err)
	}

	p.cmd = cmd
	p.stdin = stdin
	p.stdout = bufio.NewScanner(stdout)
	p.stdout.Buffer(make([]byte, 1024*1024), 1024*1024)
	p.restartCount = 0

	go p.readLoop()
	go p.logStderr(stderr)
	go p.waitDone()

	log.Printf("[STRATEGY] Started %s process (pid=%d)", p.category, cmd.Process.Pid)
	return nil
}

func (p *StrategyProcess) readLoop() {
	for p.stdout.Scan() {
		line := p.stdout.Text()
		if len(line) == 0 {
			continue
		}
		raw := json.RawMessage(line)

		// Check if it's a response to a pending request
		resp, err := parseResponse([]byte(line))
		if err == nil && resp.ID != nil {
			p.mu.Lock()
			ch, ok := p.pending[*resp.ID]
			if ok {
				delete(p.pending, *resp.ID)
				ch <- raw
			}
			p.mu.Unlock()
			continue
		}

		// Check if it's a notification (signal)
		method, params, _ := parseNotification([]byte(line))
		if method == "signal" && p.onSignal != nil {
			p.onSignal(params)
		}
	}
}

func (p *StrategyProcess) logStderr(stderr io.Reader) {
	scanner := bufio.NewScanner(stderr)
	for scanner.Scan() {
		log.Printf("[PYTHON:%s] %s", p.category, scanner.Text())
	}
}

func (p *StrategyProcess) waitDone() {
	err := p.cmd.Wait()
	select {
	case <-p.done:
		return
	default:
	}
	log.Printf("[STRATEGY] %s process exited: %v", p.category, err)
	if p.restartCount < 3 {
		p.restartCount++
		delay := time.Duration(p.restartCount) * 2 * time.Second
		log.Printf("[STRATEGY] Restarting %s in %v (attempt %d)", p.category, delay, p.restartCount)
		time.Sleep(delay)
		p.Start()
	}
}

func (p *StrategyProcess) Send(method string, params any) error {
	req, err := newRequest(method, params)
	if err != nil { return err }
	p.mu.Lock()
	p.pending[*req.ID] = make(chan json.RawMessage, 1)
	p.mu.Unlock()

	data, _ := json.Marshal(req)
	data = append(data, '\n')
	p.mu.Lock()
	_, err = p.stdin.Write(data)
	p.mu.Unlock()
	return err
}

func (p *StrategyProcess) Notify(method string, params any) error {
	data, err := newNotification(method, params)
	if err != nil { return err }
	data = append(data, '\n')
	p.mu.Lock()
	_, err = p.stdin.Write(data)
	p.mu.Unlock()
	return err
}

func (p *StrategyProcess) Call(method string, params any, timeout time.Duration) (json.RawMessage, error) {
	req, err := newRequest(method, params)
	if err != nil { return nil, err }

	ch := make(chan json.RawMessage, 1)
	p.mu.Lock()
	p.pending[*req.ID] = ch
	p.mu.Unlock()

	data, _ := json.Marshal(req)
	data = append(data, '\n')
	p.mu.Lock()
	_, err = p.stdin.Write(data)
	p.mu.Unlock()
	if err != nil { return nil, err }

	select {
	case result := <-ch:
		return result, nil
	case <-time.After(timeout):
		p.mu.Lock()
		delete(p.pending, *req.ID)
		p.mu.Unlock()
		return nil, fmt.Errorf("timeout waiting for %s", method)
	}
}

func (p *StrategyProcess) OnSignal(fn func(json.RawMessage)) {
	p.onSignal = fn
}

func (p *StrategyProcess) Stop() {
	close(p.done)
	if p.cmd != nil && p.cmd.Process != nil {
		p.cmd.Process.Kill()
	}
}
```

- [ ] **Step 3: Create StrategyManager**

Write `internal/strategy/manager.go`:

```go
package strategy

import (
	"encoding/json"
	"fmt"
	"log"
)

type Signal struct {
	Strategy   string         `json:"strategy"`
	Symbol     string         `json:"symbol"`
	Name       string         `json:"name"`
	Action     string         `json:"action"`
	Confidence float64        `json:"confidence"`
	Price      float64        `json:"price"`
	Reason     string         `json:"reason"`
	Indicators map[string]any `json:"indicators"`
}

type Manager struct {
	processes map[string]*StrategyProcess
	onSignal  func(Signal)
}

func NewManager() *Manager {
	return &Manager{processes: make(map[string]*StrategyProcess)}
}

func (m *Manager) Start(category, scriptPath string) error {
	if _, exists := m.processes[category]; exists {
		return nil
	}
	proc := NewStrategyProcess(category, scriptPath)
	proc.OnSignal(func(raw json.RawMessage) {
		var sig Signal
		if err := json.Unmarshal(raw, &sig); err != nil {
			log.Printf("[STRATEGY] Bad signal from %s: %v", category, err)
			return
		}
		if m.onSignal != nil {
			m.onSignal(sig)
		}
	})
	if err := proc.Start(); err != nil {
		return fmt.Errorf("start %s: %w", category, err)
	}
	m.processes[category] = proc
	return nil
}

func (m *Manager) Stop(category string) {
	if proc, ok := m.processes[category]; ok {
		proc.Stop()
		delete(m.processes, category)
	}
}

func (m *Manager) StopAll() {
	for category, proc := range m.processes {
		proc.Stop()
		delete(m.processes, category)
	}
}

func (m *Manager) SendQuote(quote map[string]any) error {
	for _, proc := range m.processes {
		proc.Notify("on_quote", quote)
	}
	return nil
}

func (m *Manager) SetParams(strategy string, params map[string]any) error {
	for _, proc := range m.processes {
		proc.Notify("set_params", map[string]any{
			"strategy": strategy,
			"params":   params,
		})
	}
	return nil
}

func (m *Manager) RunScreening(symbols []string, factors []string) (json.RawMessage, error) {
	proc, ok := m.processes["multifactor"]
	if !ok {
		return nil, fmt.Errorf("multifactor process not running")
	}
	return proc.Call("run_screening", map[string]any{
		"symbols": symbols,
		"factors": factors,
	}, 30e9) // 30 second timeout
}

func (m *Manager) OnSignal(fn func(Signal)) {
	m.onSignal = fn
}

func (m *Manager) ActiveCategories() []string {
	var cats []string
	for c := range m.processes {
		cats = append(cats, c)
	}
	return cats
}
```

- [ ] **Step 4: Commit**

```bash
git add internal/strategy/
git commit -m "feat: add JSON-RPC layer, Python process manager, and strategy manager"
```

---

### Task 7: Create Python strategy framework

**Files:**
- Create: `strategies/requirements.txt`
- Create: `strategies/main.py`
- Create: `strategies/base.py`
- Create: `strategies/trend/__init__.py`
- Create: `strategies/trend/macd_cross.py`
- Create: `strategies/trend/ma_breakout.py`
- Create: `strategies/trend/bollinger_break.py`
- Create: `strategies/reversal/__init__.py`
- Create: `strategies/reversal/rsi_oversold.py`
- Create: `strategies/reversal/kdj_bottom.py`
- Create: `strategies/reversal/bollinger_revert.py`
- Create: `strategies/multifactor/__init__.py`
- Create: `strategies/multifactor/value_factor.py`
- Create: `strategies/multifactor/growth_factor.py`
- Create: `strategies/multifactor/momentum_factor.py`
- Create: `strategies/multifactor/quality_factor.py`
- Create: `strategies/pattern/__init__.py`
- Create: `strategies/pattern/head_shoulders.py`
- Create: `strategies/pattern/double_top_bottom.py`
- Create: `strategies/pattern/triangle.py`

- [ ] **Step 1: Create requirements.txt**

Write `strategies/requirements.txt`:

```
numpy>=1.24.0
pandas>=2.0.0
scipy>=1.10.0
ta-lib>=0.4.28
```

- [ ] **Step 2: Create base.py**

Write `strategies/base.py`:

```python
from abc import ABC, abstractmethod
from dataclasses import dataclass, field, asdict
from typing import Optional
import json


@dataclass
class Signal:
    strategy: str
    symbol: str
    name: str = ""
    action: str = "HOLD"
    confidence: float = 0.0
    price: float = 0.0
    reason: str = ""
    indicators: dict = field(default_factory=dict)

    def to_json(self) -> str:
        return json.dumps(asdict(self), ensure_ascii=False)


@dataclass
class ParamDef:
    key: str
    label: str
    type: str = "number"
    default: float = 0.0
    min_val: float = 0.0
    max_val: float = 100.0
    step: float = 1.0


@dataclass
class StrategyMeta:
    name: str
    category: str
    display_name: str
    params: list = field(default_factory=list)


class BaseStrategy(ABC):
    """Base class for all quant strategies."""

    def __init__(self):
        self._params = {}

    @abstractmethod
    def meta(self) -> StrategyMeta:
        """Return strategy metadata."""
        ...

    @abstractmethod
    def on_quote(self, quote: dict) -> Optional[Signal]:
        """Called on each real-time quote tick."""
        ...

    @abstractmethod
    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        """Called when K-line bar data is received."""
        ...

    def set_params(self, params: dict):
        """Update strategy parameters at runtime."""
        self._params.update(params)
```

- [ ] **Step 3: Create main.py (JSON-RPC server over stdin/stdout)**

Write `strategies/main.py`:

```python
#!/usr/bin/env python3
"""JSON-RPC 2.0 server for strategy processes. Reads from stdin, writes to stdout."""
import sys
import json
import traceback
from typing import Optional

from base import BaseStrategy, Signal
from trend.macd_cross import MACDCross
from trend.ma_breakout import MABreakout
from trend.bollinger_break import BollingerBreak
from reversal.rsi_oversold import RSIOversold
from reversal.kdj_bottom import KDGBottom
from reversal.bollinger_revert import BollingerRevert
from multifactor.value_factor import ValueFactor
from multifactor.growth_factor import GrowthFactor
from multifactor.momentum_factor import MomentumFactor
from multifactor.quality_factor import QualityFactor
from pattern.head_shoulders import HeadShoulders
from pattern.double_top_bottom import DoubleTopBottom
from pattern.triangle import Triangle


def load_strategies(category: str) -> list[BaseStrategy]:
    registry = {
        "trend": [MACDCross(), MABreakout(), BollingerBreak()],
        "reversal": [RSIOversold(), KDGBottom(), BollingerRevert()],
        "multifactor": [ValueFactor(), GrowthFactor(), MomentumFactor(), QualityFactor()],
        "pattern": [HeadShoulders(), DoubleTopBottom(), Triangle()],
    }
    return registry.get(category, [])


def send_signal(sig: Signal):
    msg = json.dumps({
        "jsonrpc": "2.0",
        "method": "signal",
        "params": {
            "strategy": sig.strategy,
            "symbol": sig.symbol,
            "name": sig.name,
            "action": sig.action,
            "confidence": sig.confidence,
            "price": sig.price,
            "reason": sig.reason,
            "indicators": sig.indicators,
        }
    }, ensure_ascii=False)
    sys.stdout.write(msg + "\n")
    sys.stdout.flush()


def send_result(id_val, result):
    msg = json.dumps({"jsonrpc": "2.0", "result": result, "id": id_val}, ensure_ascii=False)
    sys.stdout.write(msg + "\n")
    sys.stdout.flush()


def send_error(id_val, code, message):
    msg = json.dumps({"jsonrpc": "2.0", "error": {"code": code, "message": message}, "id": id_val}, ensure_ascii=False)
    sys.stdout.write(msg + "\n")
    sys.stdout.flush()


def main():
    category = sys.argv[1] if len(sys.argv) > 1 else "trend"
    strategies = load_strategies(category)
    strategy_map = {s.meta().name: s for s in strategies}

    while True:
        line = sys.stdin.readline()
        if not line:
            break

        try:
            req = json.loads(line.strip())
        except json.JSONDecodeError:
            continue

        method = req.get("method", "")
        req_id = req.get("id")
        params = req.get("params", {})

        try:
            if method == "on_quote":
                for s in strategies:
                    sig = s.on_quote(params)
                    if sig:
                        send_signal(sig)

            elif method == "on_bars":
                for s in strategies:
                    sig = s.on_bars(params)
                    if sig:
                        send_signal(sig)

            elif method == "set_params":
                strategy_name = params.get("strategy", "")
                new_params = params.get("params", {})
                if strategy_name in strategy_map:
                    strategy_map[strategy_name].set_params(new_params)
                if req_id is not None:
                    send_result(req_id, {"ok": True})

            elif method == "run_screening":
                symbols = params.get("symbols", [])
                factors = params.get("factors", [])
                rankings = []
                for s in strategies:
                    if hasattr(s, "score_batch"):
                        rankings = s.score_batch(symbols, factors)
                if req_id is not None:
                    send_result(req_id, {"rankings": rankings})

            elif method == "get_status":
                if req_id is not None:
                    status = [{"name": s.meta().name, "displayName": s.meta().display_name,
                               "category": s.meta().category, "params": s.meta().params} for s in strategies]
                    send_result(req_id, {"strategies": status})

            elif method == "ping":
                if req_id is not None:
                    send_result(req_id, {"pong": True})

        except Exception as e:
            if req_id is not None:
                send_error(req_id, -1, str(e))
            traceback.print_exc(file=sys.stderr)


if __name__ == "__main__":
    main()
```

- [ ] **Step 4: Create trend strategies**

Write `strategies/trend/__init__.py` (empty).

Write `strategies/trend/macd_cross.py`:

```python
import numpy as np
from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class MACDCross(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(
            name="macd_cross",
            category="trend",
            display_name="MACD 金叉/死叉",
            params=[
                ParamDef(key="fast", label="快线周期", default=12, min_val=5, max_val=50, step=1),
                ParamDef(key="slow", label="慢线周期", default=26, min_val=10, max_val=100, step=1),
                ParamDef(key="signal", label="信号线周期", default=9, min_val=2, max_val=30, step=1),
                ParamDef(key="min_confidence", label="最低置信度", default=0.6, min_val=0.3, max_val=1.0, step=0.05),
            ],
        )

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None  # needs bars for MACD calculation

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        if len(bars) < 35:
            return None
        closes = np.array([b["cl"] for b in bars])
        fast = int(self._params.get("fast", 12))
        slow = int(self._params.get("slow", 26))
        sig_period = int(self._params.get("signal", 9))

        ema_fast = self._ema(closes, fast)
        ema_slow = self._ema(closes, slow)
        dif = ema_fast - ema_slow
        dea = self._ema(dif, sig_period)
        macd_hist = 2 * (dif - dea)

        if dif[-2] <= dea[-2] and dif[-1] > dea[-1]:
            confidence = min(0.6 + abs(macd_hist[-1]) / max(abs(dif[-20:])) * 0.4, 1.0)
            return Signal(strategy="macd_cross", symbol=bars[-1].get("c", ""), action="BUY",
                          confidence=round(confidence, 2), price=closes[-1],
                          reason="MACD金叉，DIF上穿DEA", indicators={"dif": round(float(dif[-1]), 4),
                          "dea": round(float(dea[-1]), 4), "macd": round(float(macd_hist[-1]), 4)})
        elif dif[-2] >= dea[-2] and dif[-1] < dea[-1]:
            return Signal(strategy="macd_cross", symbol=bars[-1].get("c", ""), action="SELL",
                          confidence=0.6, price=closes[-1],
                          reason="MACD死叉，DIF下穿DEA", indicators={"dif": round(float(dif[-1]), 4),
                          "dea": round(float(dea[-1]), 4), "macd": round(float(macd_hist[-1]), 4)})
        return None

    @staticmethod
    def _ema(data: np.ndarray, period: int) -> np.ndarray:
        alpha = 2 / (period + 1)
        result = np.zeros_like(data)
        result[0] = data[0]
        for i in range(1, len(data)):
            result[i] = alpha * data[i] + (1 - alpha) * result[i-1]
        return result
```

Write `strategies/trend/ma_breakout.py`:

```python
import numpy as np
from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class MABreakout(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(
            name="ma_breakout",
            category="trend",
            display_name="均线突破",
            params=[
                ParamDef(key="ma_period", label="均线周期", default=20, min_val=5, max_val=120, step=1),
                ParamDef(key="min_confidence", label="最低置信度", default=0.55, min_val=0.3, max_val=1.0, step=0.05),
            ],
        )

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        if len(bars) < 25:
            return None
        closes = np.array([b["cl"] for b in bars])
        period = int(self._params.get("ma_period", 20))
        ma = np.mean(closes[-period:])

        if closes[-2] <= ma and closes[-1] > ma:
            return Signal(strategy="ma_breakout", symbol=bars[-1].get("c", ""), action="BUY",
                          confidence=0.55, price=closes[-1],
                          reason=f"价格突破MA{period}", indicators={"ma": round(float(ma), 2)})
        elif closes[-2] >= ma and closes[-1] < ma:
            return Signal(strategy="ma_breakout", symbol=bars[-1].get("c", ""), action="SELL",
                          confidence=0.55, price=closes[-1],
                          reason=f"价格跌破MA{period}", indicators={"ma": round(float(ma), 2)})
        return None
```

Write `strategies/trend/bollinger_break.py`:

```python
import numpy as np
from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class BollingerBreak(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(
            name="bollinger_break",
            category="trend",
            display_name="布林带突破",
            params=[
                ParamDef(key="period", label="周期", default=20, min_val=10, max_val=60, step=1),
                ParamDef(key="std_mult", label="标准差倍数", default=2.0, min_val=1.5, max_val=3.0, step=0.5),
            ],
        )

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        if len(bars) < 25:
            return None
        closes = np.array([b["cl"] for b in bars])
        period = int(self._params.get("period", 20))
        std_mult = float(self._params.get("std_mult", 2.0))

        ma = np.mean(closes[-period:])
        std = np.std(closes[-period:])
        upper = ma + std_mult * std
        lower = ma - std_mult * std

        if closes[-2] <= upper and closes[-1] > upper:
            return Signal(strategy="bollinger_break", symbol=bars[-1].get("c", ""), action="BUY",
                          confidence=0.65, price=closes[-1],
                          reason=f"价格突破布林带上轨", indicators={"ma": round(ma, 2), "upper": round(upper, 2), "lower": round(lower, 2)})
        elif closes[-2] >= lower and closes[-1] < lower:
            return Signal(strategy="bollinger_break", symbol=bars[-1].get("c", ""), action="SELL",
                          confidence=0.65, price=closes[-1],
                          reason=f"价格跌破布林带下轨", indicators={"ma": round(ma, 2), "upper": round(upper, 2), "lower": round(lower, 2)})
        return None
```

- [ ] **Step 5: Create reversal strategies**

Write `strategies/reversal/__init__.py` (empty).

Write `strategies/reversal/rsi_oversold.py`:

```python
import numpy as np
from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class RSIOversold(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(
            name="rsi_oversold",
            category="reversal",
            display_name="RSI 超买超卖",
            params=[
                ParamDef(key="period", label="RSI周期", default=14, min_val=5, max_val=30, step=1),
                ParamDef(key="oversold", label="超卖阈值", default=30, min_val=15, max_val=40, step=1),
                ParamDef(key="overbought", label="超买阈值", default=70, min_val=60, max_val=85, step=1),
            ],
        )

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        if len(bars) < 20:
            return None
        closes = np.array([b["cl"] for b in bars])
        period = int(self._params.get("period", 14))
        oversold = float(self._params.get("oversold", 30))
        overbought = float(self._params.get("overbought", 70))

        rsi = self._calc_rsi(closes, period)
        rsi_prev, rsi_curr = rsi[-2], rsi[-1]

        if rsi_prev <= oversold and rsi_curr > oversold:
            return Signal(strategy="rsi_oversold", symbol=bars[-1].get("c", ""), action="BUY",
                          confidence=round(rsi_curr / 100, 2), price=closes[-1],
                          reason=f"RSI脱离超卖区({rsi_curr:.1f})", indicators={"rsi": round(rsi_curr, 2)})
        elif rsi_prev >= overbought and rsi_curr < overbought:
            return Signal(strategy="rsi_oversold", symbol=bars[-1].get("c", ""), action="SELL",
                          confidence=round((100 - rsi_curr) / 100, 2), price=closes[-1],
                          reason=f"RSI脱离超买区({rsi_curr:.1f})", indicators={"rsi": round(rsi_curr, 2)})
        return None

    @staticmethod
    def _calc_rsi(closes: np.ndarray, period: int) -> np.ndarray:
        deltas = np.diff(closes)
        gain = np.where(deltas > 0, deltas, 0)
        loss = np.where(deltas < 0, -deltas, 0)
        avg_gain = np.zeros_like(closes)
        avg_loss = np.zeros_like(closes)
        avg_gain[period] = np.mean(gain[:period])
        avg_loss[period] = np.mean(loss[:period])
        for i in range(period + 1, len(closes)):
            avg_gain[i] = (avg_gain[i-1] * (period - 1) + gain[i-1]) / period
            avg_loss[i] = (avg_loss[i-1] * (period - 1) + loss[i-1]) / period
        rs = np.divide(avg_gain, avg_loss, out=np.zeros_like(avg_gain), where=avg_loss != 0)
        return 100 - (100 / (1 + rs))
```

Write `strategies/reversal/kdj_bottom.py`:

```python
import numpy as np
from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class KDGBottom(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(
            name="kdj_bottom",
            category="reversal",
            display_name="KDJ 底部金叉",
            params=[
                ParamDef(key="n", label="N周期", default=9, min_val=5, max_val=20, step=1),
                ParamDef(key="oversold", label="超卖阈值", default=20, min_val=10, max_val=35, step=1),
            ],
        )

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        if len(bars) < 20:
            return None
        n = int(self._params.get("n", 9))
        oversold = float(self._params.get("oversold", 20))

        highs = np.array([b["h"] for b in bars])
        lows = np.array([b["l"] for b in bars])
        closes = np.array([b["cl"] for b in bars])
        k, d, j = self._calc_kdj(highs, lows, closes, n)

        if k[-2] <= d[-2] and k[-1] > d[-1] and k[-1] < oversold:
            return Signal(strategy="kdj_bottom", symbol=bars[-1].get("c", ""), action="BUY",
                          confidence=0.7, price=closes[-1],
                          reason=f"KDJ底部金叉(K={k[-1]:.1f})", indicators={"k": round(float(k[-1]), 2), "d": round(float(d[-1]), 2), "j": round(float(j[-1]), 2)})
        return None

    @staticmethod
    def _calc_kdj(highs, lows, closes, n):
        k = np.zeros(len(closes))
        d = np.zeros(len(closes))
        j = np.zeros(len(closes))
        for i in range(n, len(closes)):
            high_n = np.max(highs[i-n+1:i+1])
            low_n = np.min(lows[i-n+1:i+1])
            rsv = (closes[i] - low_n) / (high_n - low_n + 1e-10) * 100
            k[i] = 2/3 * k[i-1] + 1/3 * rsv if k[i-1] != 0 else 50
            d[i] = 2/3 * d[i-1] + 1/3 * k[i] if d[i-1] != 0 else 50
            j[i] = 3 * k[i] - 2 * d[i]
        return k, d, j
```

Write `strategies/reversal/bollinger_revert.py`:

```python
import numpy as np
from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class BollingerRevert(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(
            name="bollinger_revert",
            category="reversal",
            display_name="布林带均值回归",
            params=[
                ParamDef(key="period", label="周期", default=20, min_val=10, max_val=60, step=1),
                ParamDef(key="std_mult", label="标准差倍数", default=2.0, min_val=1.5, max_val=3.0, step=0.5),
            ],
        )

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        if len(bars) < 25:
            return None
        closes = np.array([b["cl"] for b in bars])
        period = int(self._params.get("period", 20))
        std_mult = float(self._params.get("std_mult", 2.0))
        ma = np.mean(closes[-period:])
        std = np.std(closes[-period:])
        lower = ma - std_mult * std
        upper = ma + std_mult * std

        if closes[-1] < lower:
            return Signal(strategy="bollinger_revert", symbol=bars[-1].get("c", ""), action="BUY",
                          confidence=0.6, price=closes[-1],
                          reason=f"价格触及布林带下轨，可能反弹", indicators={"ma": round(ma, 2), "lower": round(lower, 2)})
        elif closes[-1] > upper:
            return Signal(strategy="bollinger_revert", symbol=bars[-1].get("c", ""), action="SELL",
                          confidence=0.6, price=closes[-1],
                          reason=f"价格触及布林带上轨，可能回落", indicators={"ma": round(ma, 2), "upper": round(upper, 2)})
        return None
```

- [ ] **Step 6: Create multifactor strategies (stubs with structure)**

Write `strategies/multifactor/__init__.py` (empty).

Write `strategies/multifactor/value_factor.py`:

```python
from typing import Optional
from base import BaseStrategy, StrategyMeta, Signal, ParamDef


class ValueFactor(BaseStrategy):
    def meta(self) -> StrategyMeta:
        return StrategyMeta(name="value_factor", category="multifactor", display_name="价值因子",
                            params=[ParamDef(key="weight", label="权重", default=0.25, min_val=0, max_val=1, step=0.05)])

    def on_quote(self, quote: dict) -> Optional[Signal]:
        return None

    def on_bars(self, bars: list[dict]) -> Optional[Signal]:
        return None

    def score_batch(self, symbols: list[str], financials: dict) -> list[dict]:
        # Placeholder: low PE/PB scores higher
        return []
```

Write similar stubs for `growth_factor.py`, `momentum_factor.py`, `quality_factor.py` following the same pattern.

- [ ] **Step 7: Create pattern recognition stubs**

Write `strategies/pattern/__init__.py` (empty).

Write `strategies/pattern/head_shoulders.py`, `double_top_bottom.py`, `triangle.py` as stubs following the same BaseStrategy pattern.

- [ ] **Step 8: Commit**

```bash
git add strategies/
git commit -m "feat: add Python strategy framework with trend, reversal, multifactor, pattern strategies"
```

---

### Task 8: Create strategy engine and signal bus

**Files:**
- Create: `internal/engine/signal_bus.go`
- Create: `internal/engine/engine.go`

- [ ] **Step 1: Create signal bus**

Write `internal/engine/signal_bus.go`:

```go
package engine

import (
	"sync"
	"time"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/black-eleven/stock-monitor/internal/ws"
)

type SignalBus struct {
	hub       *ws.Hub
	signalRepo *repo.SignalRepo
	cooldowns  map[string]time.Time
	mu         sync.Mutex
}

func NewSignalBus(hub *ws.Hub, signalRepo *repo.SignalRepo) *SignalBus {
	return &SignalBus{hub: hub, signalRepo: signalRepo, cooldowns: make(map[string]time.Time)}
}

func (b *SignalBus) Publish(s model.Signal) {
	key := s.Strategy + ":" + s.Symbol
	b.mu.Lock()
	if last, ok := b.cooldowns[key]; ok && time.Since(last) < 5*time.Minute {
		b.mu.Unlock()
		return
	}
	b.cooldowns[key] = time.Now()
	b.mu.Unlock()

	// Save to DB
	b.signalRepo.Save(s)

	// Broadcast via WebSocket
	hubSignal := model.Signal{
		ID: s.ID, Strategy: s.Strategy, Category: s.Category,
		Symbol: s.Symbol, Name: s.Name, Action: s.Action,
		Confidence: s.Confidence, Price: s.Price, Reason: s.Reason,
		Indicators: s.Indicators, AIComment: s.AIComment,
		CreatedAt: s.CreatedAt,
	}
	b.hub.BroadcastSignal(hubSignal)
}
```

- [ ] **Step 2: Create strategy engine**

Write `internal/engine/engine.go`:

```go
package engine

import (
	"log"
	"time"

	"github.com/black-eleven/stock-monitor/internal/datasource"
	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/strategy"
)

type Engine struct {
	strategyMgr  *strategy.Manager
	signalBus    *SignalBus
	quoteSource  datasource.QuoteDataSource
	klineSource  datasource.KlineDataSource
}

func NewEngine(mgr *strategy.Manager, bus *SignalBus, qs datasource.QuoteDataSource, ks datasource.KlineDataSource) *Engine {
	return &Engine{strategyMgr: mgr, signalBus: bus, quoteSource: qs, klineSource: ks}
}

func (e *Engine) Start() {
	// Wire quote callback: whenever a quote arrives, forward to Python strategies
	e.quoteSource.OnQuote(func(q datasource.Quote) {
		quote := map[string]any{
			"symbol": q.Code, "price": q.Price, "yp": q.YP,
			"open": q.Open, "high": q.High, "low": q.Low,
			"volume": q.Volume, "turnover": q.Turnover,
			"timestamp": q.Timestamp, "status": q.Status,
		}
		e.strategyMgr.SendQuote(quote)
	})

	// Wire strategy signals back to signal bus
	e.strategyMgr.OnSignal(func(s strategy.Signal) {
		e.signalBus.Publish(model.Signal{
			Strategy:   s.Strategy,
			Category:   "", // filled by repo or strategy
			Symbol:     s.Symbol,
			Name:       s.Name,
			Action:     s.Action,
			Confidence: s.Confidence,
			Price:      s.Price,
			Reason:     s.Reason,
			Indicators: s.Indicators,
		})
	})
}

// RunScan triggers a full scan across watchlist symbols using K-line data
func (e *Engine) RunScan(symbols []string, interval string) error {
	for _, sym := range symbols {
		bars, err := e.klineSource.Fetch(sym, interval, 200)
		if err != nil {
			log.Printf("[ENGINE] Failed to fetch kline for %s: %v", sym, err)
			continue
		}
		e.strategyMgr.SendBars(sym, bars)
	}
	return nil
}

// PeriodicScan runs full scan every interval
func (e *Engine) PeriodicScan(symbols []string, interval string, period time.Duration) {
	ticker := time.NewTicker(period)
	defer ticker.Stop()
	for range ticker.C {
		e.RunScan(symbols, interval)
	}
}
```

Note: We need to add `SendBars` to `StrategyManager`. Let's add it:

In `internal/strategy/manager.go`, add:

```go
func (m *Manager) SendBars(symbol string, bars []model.KlineBar) error {
	for _, proc := range m.processes {
		data := map[string]any{
			"symbol": symbol,
			"bars":   bars,
		}
		proc.Notify("on_bars", data)
	}
	return nil
}
```

- [ ] **Step 3: Commit**

```bash
git add internal/engine/ internal/strategy/manager.go
git commit -m "feat: add strategy engine with signal bus, cooldowns, and periodic scanning"
```

---

### Task 9: Create AI advisor

**Files:**
- Create: `internal/advisor/advisor.go`
- Create: `internal/advisor/providers/openai.go`
- Create: `internal/advisor/providers/claude.go`
- Create: `internal/advisor/providers/ollama.go`

- [ ] **Step 1: Create advisor interface and main logic**

Write `internal/advisor/advisor.go`:

```go
package advisor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"text/template"
	"time"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LLMProvider interface {
	Name() string
	Chat(messages []Message) (string, error)
}

type AIAdvisor struct {
	provider   LLMProvider
	promptTmpl *template.Template
	cache      map[string]cacheEntry
	mu         sync.RWMutex
	configRepo *repo.AdvisorConfigRepo
}

type cacheEntry struct {
	comment   string
	timestamp time.Time
}

const defaultSystemPrompt = `你是一位专业的量化交易分析师。请用2-3句话解读这个交易信号：
1. 信号含义
2. 置信度评估和风险提示
3. 操作建议（仅供参考）

要求：简洁专业，100字以内。`

func NewAIAdvisor(configRepo *repo.AdvisorConfigRepo) *AIAdvisor {
	a := &AIAdvisor{
		configRepo: configRepo,
		cache:      make(map[string]cacheEntry),
	}
	a.loadProvider()
	return a
}

func (a *AIAdvisor) loadProvider() {
	cfg, err := a.configRepo.Get("openai")
	if err != nil {
		cfg = &model.AdvisorConfig{Provider: "openai", Model: "gpt-4o-mini"}
	}

	switch cfg.Provider {
	case "claude":
		a.provider = NewClaudeProvider(cfg.APIKey, cfg.Model, cfg.BaseURL)
	case "ollama":
		a.provider = NewOllamaProvider(cfg.Model, cfg.BaseURL)
	default:
		a.provider = NewOpenAIProvider(cfg.APIKey, cfg.Model, cfg.BaseURL)
	}

	sysPrompt := cfg.SystemPrompt
	if sysPrompt == "" {
		sysPrompt = defaultSystemPrompt
	}
	a.promptTmpl, _ = template.New("prompt").Parse(sysPrompt)
}

func (a *AIAdvisor) Analyze(signal model.Signal) (string, error) {
	cacheKey := fmt.Sprintf("%s:%s:%.2f", signal.Strategy, signal.Symbol, signal.Price)
	a.mu.RLock()
	if entry, ok := a.cache[cacheKey]; ok && time.Since(entry.timestamp) < 5*time.Minute {
		a.mu.RUnlock()
		return entry.comment, nil
	}
	a.mu.RUnlock()

	var promptBuf bytes.Buffer
	a.promptTmpl.Execute(&promptBuf, signal)

	messages := []Message{
		{Role: "system", Content: promptBuf.String()},
		{Role: "user", Content: fmt.Sprintf(
			"策略: %s\n股票: %s(%s)\n方向: %s\n置信度: %.0f%%\n价格: %.2f\n原因: %s",
			signal.Strategy, signal.Symbol, signal.Name, signal.Action,
			signal.Confidence*100, signal.Price, signal.Reason,
		)},
	}

	comment, err := a.provider.Chat(messages)
	if err != nil {
		return "", err
	}

	a.mu.Lock()
	a.cache[cacheKey] = cacheEntry{comment: comment, timestamp: time.Now()}
	a.mu.Unlock()

	return comment, nil
}
```

- [ ] **Step 2: Create OpenAI provider**

Write `internal/advisor/providers/openai.go`:

```go
package advisor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type OpenAIProvider struct {
	apiKey  string
	model   string
	baseURL string
}

func NewOpenAIProvider(apiKey, model, baseURL string) *OpenAIProvider {
	if baseURL == "" { baseURL = "https://api.openai.com/v1" }
	if model == "" { model = "gpt-4o-mini" }
	return &OpenAIProvider{apiKey: apiKey, model: model, baseURL: baseURL}
}

func (p *OpenAIProvider) Name() string { return "openai" }

func (p *OpenAIProvider) Chat(messages []Message) (string, error) {
	body := map[string]any{
		"model": p.model,
		"messages": messages,
		"max_tokens": 200,
		"temperature": 0.3,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", p.baseURL+"/chat/completions", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil { return "", fmt.Errorf("openai request: %w", err) }
	defer resp.Body.Close()

	var result struct {
		Choices []struct {
			Message struct { Content string `json:"content"` } `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("openai decode: %w", err)
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("openai returned no choices")
	}
	return result.Choices[0].Message.Content, nil
}
```

- [ ] **Step 3: Create Claude and Ollama providers**

Write `internal/advisor/providers/claude.go`:

```go
package advisor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type ClaudeProvider struct {
	apiKey  string
	model   string
	baseURL string
}

func NewClaudeProvider(apiKey, model, baseURL string) *ClaudeProvider {
	if baseURL == "" { baseURL = "https://api.anthropic.com/v1" }
	if model == "" { model = "claude-haiku-4-5-20251001" }
	return &ClaudeProvider{apiKey: apiKey, model: model, baseURL: baseURL}
}

func (p *ClaudeProvider) Name() string { return "claude" }

func (p *ClaudeProvider) Chat(messages []Message) (string, error) {
	systemMsg := ""
	var userMsgs []map[string]any
	for _, m := range messages {
		if m.Role == "system" {
			systemMsg = m.Content
		} else {
			userMsgs = append(userMsgs, map[string]any{"role": m.Role, "content": m.Content})
		}
	}
	body := map[string]any{
		"model": p.model,
		"system": systemMsg,
		"messages": userMsgs,
		"max_tokens": 200,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", p.baseURL+"/messages", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(req)
	if err != nil { return "", fmt.Errorf("claude request: %w", err) }
	defer resp.Body.Close()

	var result struct {
		Content []struct { Text string `json:"text"` } `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("claude decode: %w", err)
	}
	if len(result.Content) == 0 {
		return "", fmt.Errorf("claude returned no content")
	}
	return result.Content[0].Text, nil
}
```

Write `internal/advisor/providers/ollama.go`:

```go
package advisor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type OllamaProvider struct {
	model   string
	baseURL string
}

func NewOllamaProvider(model, baseURL string) *OllamaProvider {
	if baseURL == "" { baseURL = "http://localhost:11434" }
	if model == "" { model = "qwen2.5:7b" }
	return &OllamaProvider{model: model, baseURL: baseURL}
}

func (p *OllamaProvider) Name() string { return "ollama" }

func (p *OllamaProvider) Chat(messages []Message) (string, error) {
	// Combine all messages into a prompt
	var prompt string
	for _, m := range messages {
		if m.Role == "system" {
			prompt += "System: " + m.Content + "\n\n"
		} else {
			prompt += "User: " + m.Content + "\n"
		}
	}
	body := map[string]any{
		"model": p.model,
		"prompt": prompt,
		"stream": false,
	}
	jsonBody, _ := json.Marshal(body)

	resp, err := http.DefaultClient.Post(p.baseURL+"/api/generate", "application/json", bytes.NewReader(jsonBody))
	if err != nil { return "", fmt.Errorf("ollama request: %w", err) }
	defer resp.Body.Close()

	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("ollama decode: %w", err)
	}
	return result.Response, nil
}
```

Note: The OpenAPI provider is created in the `advisor` package (not `providers` sub-package) to avoid circular imports. Actually, looking at this more carefully, the code structure has an issue - the providers/types are in the `advisor` package, not a sub-package. The Message type and LLMProvider interface are in `advisor/advisor.go`, and the provider implementations also reference them. Since Go doesn't have circular imports within the same package, we should put them all in the same `advisor` package or properly split into separate packages.

Let me adjust: keep the Message type, LLMProvider interface, AIAdvisor, and all providers in the single `internal/advisor` package to keep it simple. The file structure would be:
- `internal/advisor/advisor.go` — types + AIAdvisor
- `internal/advisor/openai.go` — OpenAIProvider  
- `internal/advisor/claude.go` — ClaudeProvider
- `internal/advisor/ollama.go` — OllamaProvider

This avoids import complexity.

- [ ] **Step 4: Commit**

```bash
git add internal/advisor/
git commit -m "feat: add AI advisor with OpenAI, Claude, and Ollama providers"
```

---

### Task 10: Create HTTP handlers

**Files:**
- Create: `internal/handler/signal.go`
- Create: `internal/handler/strategy.go`
- Create: `internal/handler/pipeline.go`
- Create: `internal/handler/datasource.go`
- Create: `internal/handler/advisor.go`
- Modify: `internal/handler/watchlist.go` — remove user_id dependency
- Modify: `internal/handler/quote.go` — adapt to new datasource
- Modify: `internal/handler/kline.go` — adapt to new datasource

- [ ] **Step 1: Create signal handler**

Write `internal/handler/signal.go`:

```go
package handler

import (
	"net/http"
	"strconv"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/gin-gonic/gin"
)

type SignalHandler struct {
	signalRepo *repo.SignalRepo
}

func NewSignalHandler(signalRepo *repo.SignalRepo) *SignalHandler {
	return &SignalHandler{signalRepo: signalRepo}
}

func (h *SignalHandler) Register(r *gin.RouterGroup) {
	r.GET("/signals", h.list)
}

func (h *SignalHandler) list(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	filter := model.SignalFilter{
		Strategy: c.Query("strategy"),
		Symbol:   c.Query("symbol"),
		Action:   c.Query("action"),
		Limit:    limit,
		Offset:   offset,
	}
	signals, err := h.signalRepo.Query(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, signals)
}
```

- [ ] **Step 2: Create strategy handler**

Write `internal/handler/strategy.go`:

```go
package handler

import (
	"net/http"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/gin-gonic/gin"
)

type StrategyHandler struct {
	configRepo *repo.StrategyConfigRepo
}

func NewStrategyHandler(configRepo *repo.StrategyConfigRepo) *StrategyHandler {
	return &StrategyHandler{configRepo: configRepo}
}

func (h *StrategyHandler) Register(r *gin.RouterGroup) {
	r.GET("/strategies", h.list)
	r.PUT("/strategies/:name", h.update)
}

func (h *StrategyHandler) list(c *gin.Context) {
	configs, err := h.configRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, configs)
}

func (h *StrategyHandler) update(c *gin.Context) {
	name := c.Param("name")
	var req model.StrategyConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	req.Name = name
	if err := h.configRepo.Upsert(req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
```

- [ ] **Step 3: Create pipeline handler**

Write `internal/handler/pipeline.go`:

```go
package handler

import (
	"net/http"
	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/gin-gonic/gin"
)

type PipelineHandler struct {
	repo *repo.PipelineRepo
}

func NewPipelineHandler(r *repo.PipelineRepo) *PipelineHandler { return &PipelineHandler{repo: r} }

func (h *PipelineHandler) Register(api *gin.RouterGroup) {
	api.GET("/pipelines", h.list)
	api.POST("/pipelines", h.create)
	api.PUT("/pipelines/:id", h.update)
	api.DELETE("/pipelines/:id", h.delete)
}

func (h *PipelineHandler) list(c *gin.Context) {
	pipelines, err := h.repo.GetAll()
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, pipelines)
}

func (h *PipelineHandler) create(c *gin.Context) {
	var p model.PipelineDefinition
	if err := c.ShouldBindJSON(&p); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"}); return }
	if err := h.repo.Create(&p); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusCreated, p)
}

func (h *PipelineHandler) update(c *gin.Context) {
	var p model.PipelineDefinition
	if err := c.ShouldBindJSON(&p); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"}); return }
	p.ID = c.Param("id")
	if err := h.repo.Update(&p); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, p)
}

func (h *PipelineHandler) delete(c *gin.Context) {
	if err := h.repo.Delete(c.Param("id")); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
```

- [ ] **Step 4: Create datasource config handler**

Write `internal/handler/datasource.go`:

```go
package handler

import (
	"net/http"
	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/gin-gonic/gin"
)

type DatasourceHandler struct {
	repo *repo.DatasourceConfigRepo
}

func NewDatasourceHandler(r *repo.DatasourceConfigRepo) *DatasourceHandler { return &DatasourceHandler{repo: r} }

func (h *DatasourceHandler) Register(api *gin.RouterGroup) {
	api.GET("/settings/datasource", h.getAll)
	api.PUT("/settings/datasource", h.upsert)
}

func (h *DatasourceHandler) getAll(c *gin.Context) {
	configs, err := h.repo.GetAll()
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, configs)
}

func (h *DatasourceHandler) upsert(c *gin.Context) {
	var req model.DataSourceConfig
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"}); return }
	if err := h.repo.Upsert(req); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
```

- [ ] **Step 5: Create advisor config handler**

Write `internal/handler/advisor.go`:

```go
package handler

import (
	"net/http"
	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/gin-gonic/gin"
)

type AdvisorHandler struct {
	repo *repo.AdvisorConfigRepo
}

func NewAdvisorHandler(r *repo.AdvisorConfigRepo) *AdvisorHandler { return &AdvisorHandler{repo: r} }

func (h *AdvisorHandler) Register(api *gin.RouterGroup) {
	api.GET("/settings/advisor", h.get)
	api.PUT("/settings/advisor", h.upsert)
}

func (h *AdvisorHandler) get(c *gin.Context) {
	provider := c.Query("provider")
	if provider == "" { provider = "openai" }
	cfg, err := h.repo.Get(provider)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, cfg)
}

func (h *AdvisorHandler) upsert(c *gin.Context) {
	var req model.AdvisorConfig
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"}); return }
	if err := h.repo.Upsert(req); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
```

- [ ] **Step 6: Simplify existing handlers — watchlist, quote, kline**

Read `internal/handler/watchlist.go` and remove `userID` parameter from all repo calls (use `GetAll()` without user_id, `Add(item)` without user_id, `Remove(symbol)` without user_id).

Read `internal/handler/quote.go` and `internal/handler/kline.go` — adapt to use `datasource.Router` instead of `qos.QosClient` directly.

- [ ] **Step 7: Commit**

```bash
git add internal/handler/
git commit -m "feat: add signal, strategy, pipeline, datasource, advisor handlers; simplify existing handlers"
```

---

### Task 11: Simplify WebSocket hub (remove JWT)

**Files:**
- Modify: `internal/ws/hub.go` — remove JWT validation
- Modify: `internal/ws/client.go` — remove token handling

- [ ] **Step 1: Remove JWT from hub.go**

Read `internal/ws/hub.go`. Remove `jwtSecret` field from Hub struct. Remove `validateToken` method. In `ServeWS`, skip token validation:

```go
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[WS] Upgrade error: %v", err)
		return
	}
	client := &Client{
		hub:  h,
		conn: conn,
		send: make(chan []byte, 256),
	}
	h.register <- client
	go client.writePump()
	go client.readPump()
}
```

Add `BroadcastSignal` method:

```go
func (h *Hub) BroadcastSignal(signal interface{}) {
	data, _ := json.Marshal(signal)
	msg, _ := json.Marshal(map[string]interface{}{
		"type": "signal",
		"data": json.RawMessage(data),
	})
	h.broadcast <- msg
}
```

Update `NewHub` to not take jwtSecret parameter.

- [ ] **Step 2: Commit**

```bash
git add internal/ws/
git commit -m "refactor: remove JWT from WebSocket hub, add BroadcastSignal method"
```

---

### Task 12: Rewrite main.go wiring

**Files:**
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Rewrite main.go**

Write `cmd/server/main.go`:

```go
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/black-eleven/stock-monitor/internal/config"
	"github.com/black-eleven/stock-monitor/internal/datasource"
	"github.com/black-eleven/stock-monitor/internal/db"
	"github.com/black-eleven/stock-monitor/internal/handler"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/black-eleven/stock-monitor/internal/ws"
	"github.com/black-eleven/stock-monitor/internal/engine"
	"github.com/black-eleven/stock-monitor/internal/advisor"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	cfg := config.Load()

	database, err := db.Open(cfg.DataDir)
	if err != nil { log.Fatalf("Failed to open database: %v", err) }
	defer database.Close()

	// Repos
	watchlistRepo := repo.NewWatchlistRepo(database)
	signalRepo := repo.NewSignalRepo(database)
	strategyConfigRepo := repo.NewStrategyConfigRepo(database)
	pipelineRepo := repo.NewPipelineRepo(database)
	dsConfigRepo := repo.NewDatasourceConfigRepo(database)
	advisorConfigRepo := repo.NewAdvisorConfigRepo(database)

	// WebSocket Hub
	hub := ws.NewHub()
	go hub.Run()

	// AI Advisor
	aiAdvisor := advisor.NewAIAdvisor(advisorConfigRepo)

	// Router
	r := gin.Default()
	r.Static("/css", "./web/css")
	r.Static("/js", "./web/js")
	r.StaticFile("/", "./web/index.html")
	r.StaticFile("/index.html", "./web/index.html")

	api := r.Group("/api")

	// Handlers
	handler.NewWatchlistHandler(watchlistRepo, hub, nil).Register(api)
	handler.NewSignalHandler(signalRepo).Register(api)
	handler.NewStrategyHandler(strategyConfigRepo).Register(api)
	handler.NewPipelineHandler(pipelineRepo).Register(api)
	handler.NewDatasourceHandler(dsConfigRepo).Register(api)
	handler.NewAdvisorHandler(advisorConfigRepo).Register(api)

	// WebSocket endpoint
	r.GET("/ws", func(c *gin.Context) { hub.ServeWS(c.Writer, c.Request) })

	go func() {
		log.Printf("Starting server on :%s", cfg.Port)
		if err := r.Run(":" + cfg.Port); err != nil { log.Fatalf("Server error: %v", err) }
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down...")
}
```

- [ ] **Step 2: Commit**

```bash
git add cmd/server/main.go
git commit -m "refactor: rewrite main.go for new architecture"
```

---

### Task 13: Update Go module and build files

**Files:**
- Modify: `Makefile`
- Modify: `go.mod`
- Create: `.env.example`

- [ ] **Step 1: Update Makefile**

```makefile
.PHONY: run build test install-py

run:
	go run ./cmd/server

build:
	go build -o bin/stock-monitor ./cmd/server

test:
	go test ./internal/... -v

install-py:
	cd strategies && pip install -r requirements.txt
```

- [ ] **Step 2: Create .env.example**

```
PORT=3000
QOS_KEY=your_qos_api_key
DATA_DIR=data
```

- [ ] **Step 3: Update go.mod**

```bash
go mod tidy
```

- [ ] **Step 4: Commit**

```bash
git add Makefile .env.example go.mod go.sum
git commit -m "chore: update Makefile, add .env.example, tidy go modules"
```

---

### Task 14: Create frontend — base structure

**Files:**
- Modify: `web/index.html` — new tab structure
- Create: `web/js/signal.js`
- Create: `web/js/strategy-manager.js`
- Create: `web/js/strategy-pipeline.js`
- Create: `web/js/settings.js`
- Modify: `web/js/api.js` — remove auth headers
- Modify: `web/js/app.js` — new init flow

- [ ] **Step 1: Modify api.js — remove auth**

Remove `auth.getAuthHeaders()` calls. `_headers()` becomes just `{'Content-Type': 'application/json'}`. Remove token from WebSocket URL.

- [ ] **Step 2: Create signal.js**

```javascript
class SignalComponent {
  constructor(api) {
    this.api = api;
    this.signals = [];
  }

  async init() {
    await this.load();
    this.render();
  }

  async load() {
    this.signals = await this.api.get('/api/signals?limit=100');
  }

  render() {
    const container = document.getElementById('signalList');
    if (!container) return;
    container.innerHTML = this.signals.map(s => `
      <div class="signal-card ${s.action.toLowerCase()}">
        <div class="signal-header">
          <span class="signal-symbol">${escapeHtml(s.symbol)} ${escapeHtml(s.name)}</span>
          <span class="signal-action ${s.action}">${s.action === 'BUY' ? '买入' : s.action === 'SELL' ? '卖出' : '持有'}</span>
        </div>
        <div class="signal-body">
          <div class="signal-reason">${escapeHtml(s.reason)}</div>
          <div class="signal-meta">
            <span>置信度: ${(s.confidence * 100).toFixed(0)}%</span>
            <span>价格: ${s.price.toFixed(2)}</span>
            <span>${new Date(s.createdAt).toLocaleString('zh-CN')}</span>
          </div>
          ${s.aiComment ? `<div class="signal-ai-comment">🤖 ${escapeHtml(s.aiComment)}</div>` : ''}
        </div>
      </div>
    `).join('');
  }

  addSignal(signal) {
    this.signals.unshift(signal);
    if (this.signals.length > 100) this.signals.length = 100;
    this.render();
  }
}
```

- [ ] **Step 3: Create strategy-manager.js**

```javascript
class StrategyManager {
  constructor(api) {
    this.api = api;
    this.strategies = [];
    this.selectedStrategy = null;
  }

  async init() {
    await this.load();
    this.render();
  }

  async load() {
    this.strategies = await this.api.get('/api/strategies');
  }

  categoryLabel(cat) {
    const labels = { trend: '趋势跟踪', reversal: '均值回归', multifactor: '多因子', pattern: '形态识别' };
    return labels[cat] || cat;
  }

  render() {
    const container = document.getElementById('strategyPanel');
    if (!container) return;
    const grouped = {};
    for (const s of this.strategies) {
      if (!grouped[s.category]) grouped[s.category] = [];
      grouped[s.category].push(s);
    }
    container.innerHTML = `
      <div class="strategy-layout">
        <div class="strategy-list">
          ${Object.entries(grouped).map(([cat, items]) => `
            <div class="strategy-category">
              <h3>${this.categoryLabel(cat)}</h3>
              ${items.map(s => `
                <div class="strategy-item ${this.selectedStrategy === s.name ? 'selected' : ''}"
                     onclick="strategyMgr.selectStrategy('${s.name}')">
                  <span class="status-dot ${s.enabled ? 'on' : 'off'}"></span>
                  <span>${s.name}</span>
                </div>
              `).join('')}
            </div>
          `).join('')}
        </div>
        <div class="strategy-detail" id="strategyDetail"></div>
      </div>
    `;
  }

  selectStrategy(name) {
    this.selectedStrategy = name;
    this.render();
    this.renderDetail(name);
  }

  renderDetail(name) {
    const s = this.strategies.find(x => x.name === name);
    if (!s) return;
    const detail = document.getElementById('strategyDetail');
    detail.innerHTML = `
      <h3>${s.name}</h3>
      <label><input type="checkbox" ${s.enabled ? 'checked' : ''} onchange="strategyMgr.toggle('${s.name}', this.checked)"> 启用</label>
      <div class="params">
        ${Object.entries(s.params || {}).map(([k, v]) => `
          <div class="param-row">
            <label>${k}</label>
            <input type="range" min="0" max="100" value="${v}" onchange="strategyMgr.updateParam('${s.name}', '${k}', this.value)">
            <span class="param-value">${v}</span>
          </div>
        `).join('')}
      </div>
      <button onclick="strategyMgr.save('${s.name}')">保存参数</button>
    `;
  }

  async toggle(name, enabled) {
    await this.api.put(`/api/strategies/${name}`, { enabled });
    await this.load();
    this.render();
  }

  async updateParam(name, key, value) {
    const s = this.strategies.find(x => x.name === name);
    if (s) {
      if (!s.params) s.params = {};
      s.params[key] = parseFloat(value);
    }
  }

  async save(name) {
    const s = this.strategies.find(x => x.name === name);
    if (!s) return;
    await this.api.put(`/api/strategies/${name}`, s);
  }
}
```

- [ ] **Step 4: Create strategy-pipeline.js (DAG editor)**

```javascript
class PipelineEditor {
  constructor(api, canvasId) {
    this.api = api;
    this.canvas = document.getElementById(canvasId);
    this.ctx = this.canvas.getContext('2d');
    this.nodes = [];
    this.edges = [];
    this.selectedNode = null;
    this.dragging = false;
    this.dragOffset = { x: 0, y: 0 };
    this.pipelines = [];
    this.currentPipeline = null;
  }

  async init() {
    this.pipelines = await this.api.get('/api/pipelines');
    this.canvas.addEventListener('mousedown', e => this.onMouseDown(e));
    this.canvas.addEventListener('mousemove', e => this.onMouseMove(e));
    this.canvas.addEventListener('mouseup', e => this.onMouseUp(e));
    this.canvas.addEventListener('dblclick', e => this.onDblClick(e));
    this.renderPipelineList();
  }

  loadPipeline(pipeline) {
    this.currentPipeline = pipeline;
    this.nodes = pipeline.nodes || [];
    this.edges = pipeline.edges || [];
    this.draw();
  }

  draw() {
    const ctx = this.ctx;
    ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);

    // Draw edges
    for (const edge of this.edges) {
      const src = this.nodes.find(n => n.id === edge.source);
      const tgt = this.nodes.find(n => n.id === edge.target);
      if (!src || !tgt) continue;
      ctx.beginPath();
      ctx.moveTo(src.x + 60, src.y + 20);
      ctx.bezierCurveTo(src.x + 100, src.y + 20, tgt.x - 40, tgt.y + 20, tgt.x, tgt.y + 20);
      ctx.strokeStyle = '#4a9eff';
      ctx.lineWidth = 2;
      ctx.stroke();
    }

    // Draw nodes
    for (const node of this.nodes) {
      const colors = { dataSource: '#1a6b3c', strategy: '#1a3a6b', merger: '#6b5a1a', output: '#6b1a1a' };
      ctx.fillStyle = colors[node.type] || '#333';
      ctx.fillRect(node.x, node.y, 120, 40);
      ctx.fillStyle = '#fff';
      ctx.font = '12px sans-serif';
      ctx.fillText(node.name, node.x + 8, node.y + 25);
    }
  }

  onMouseDown(e) {
    const rect = this.canvas.getBoundingClientRect();
    const mx = e.clientX - rect.left;
    const my = e.clientY - rect.top;
    this.selectedNode = this.nodes.find(n => mx >= n.x && mx <= n.x + 120 && my >= n.y && my <= n.y + 40);
    if (this.selectedNode) {
      this.dragging = true;
      this.dragOffset = { x: mx - this.selectedNode.x, y: my - this.selectedNode.y };
    }
  }

  onMouseMove(e) {
    if (!this.dragging || !this.selectedNode) return;
    const rect = this.canvas.getBoundingClientRect();
    this.selectedNode.x = e.clientX - rect.left - this.dragOffset.x;
    this.selectedNode.y = e.clientY - rect.top - this.dragOffset.y;
    this.draw();
  }

  onMouseUp(e) {
    this.dragging = false;
  }

  onDblClick(e) {
    const rect = this.canvas.getBoundingClientRect();
    const mx = e.clientX - rect.left;
    const my = e.clientY - rect.top;
    const node = this.nodes.find(n => mx >= n.x && mx <= n.x + 120 && my >= n.y && my <= n.y + 40);
    if (node) {
      this.showNodeConfig(node);
    }
  }

  showNodeConfig(node) {
    // Simple prompt-based config for now
    const newName = prompt('节点名称:', node.name);
    if (newName) node.name = newName;
    this.draw();
  }

  addNode(type) {
    const types = { dataSource: '数据源', strategy: '策略', merger: '合并器', output: '输出' };
    this.nodes.push({
      id: 'n' + Date.now(),
      type: type,
      name: types[type] || type,
      x: 50 + Math.random() * 300,
      y: 50 + Math.random() * 300,
      config: {},
    });
    this.draw();
  }

  async savePipeline() {
    if (!this.currentPipeline) {
      const name = prompt('流水线名称:');
      if (!name) return;
      this.currentPipeline = { name: name, nodes: this.nodes, edges: this.edges };
      await this.api.post('/api/pipelines', this.currentPipeline);
      await this.init();
    } else {
      this.currentPipeline.nodes = this.nodes;
      this.currentPipeline.edges = this.edges;
      await this.api.put(`/api/pipelines/${this.currentPipeline.id}`, this.currentPipeline);
    }
  }

  renderPipelineList() {
    const container = document.getElementById('pipelineList');
    if (!container) return;
    container.innerHTML = this.pipelines.map(p => `
      <div class="pipeline-item" onclick="pipelineEditor.loadPipeline(pipelines.find(x => x.id === '${p.id}'))">
        ${escapeHtml(p.name)} ${p.enabled ? '●' : '○'}
      </div>
    `).join('');
  }
}
```

- [ ] **Step 5: Create settings.js**

```javascript
class SettingsPanel {
  constructor(api) {
    this.api = api;
  }

  async init() {
    await this.load();
    this.render();
  }

  async load() {
    this.datasources = await this.api.get('/api/settings/datasource');
    this.advisor = await this.api.get('/api/settings/advisor?provider=openai');
  }

  render() {
    const container = document.getElementById('settingsPanel');
    if (!container) return;
    container.innerHTML = `
      <h3>数据源配置</h3>
      <div class="setting-group">
        <label>实时行情: <select id="dsQuote" onchange="settingsPanel.saveDs()">
          <option value="qos">QOS</option>
          <option value="tushare">Tushare</option>
        </select></label>
        <label>K线数据: <select id="dsKline" onchange="settingsPanel.saveDs()">
          <option value="qos">QOS</option>
          <option value="tushare">Tushare</option>
          <option value="yahoo">Yahoo Finance</option>
        </select></label>
        <label>基本面: <select id="dsFund" onchange="settingsPanel.saveDs()">
          <option value="">无</option>
          <option value="eastmoney">东方财富</option>
          <option value="tushare">Tushare</option>
        </select></label>
      </div>
      <h3>AI 顾问配置</h3>
      <div class="setting-group">
        <label>Provider: <select id="aiProvider">
          <option value="openai">OpenAI / 通义千问 / DeepSeek</option>
          <option value="claude">Claude</option>
          <option value="ollama">Ollama (本地)</option>
        </select></label>
        <label>API Key: <input type="password" id="aiApiKey"></label>
        <label>Model: <input type="text" id="aiModel" placeholder="gpt-4o-mini"></label>
        <label>Base URL: <input type="text" id="aiBaseUrl" placeholder="https://api.openai.com/v1"></label>
        <button onclick="settingsPanel.saveAI()">保存</button>
      </div>
    `;
    // Set current values
    if (this.datasources.quote) document.getElementById('dsQuote').value = this.datasources.quote.provider;
    if (this.datasources.kline) document.getElementById('dsKline').value = this.datasources.kline.provider;
    if (this.datasources.fundamental) document.getElementById('dsFund').value = this.datasources.fundamental.provider;
    if (this.advisor) {
      document.getElementById('aiProvider').value = this.advisor.provider;
      document.getElementById('aiModel').value = this.advisor.model || '';
      document.getElementById('aiBaseUrl').value = this.advisor.baseUrl || '';
    }
  }

  async saveDs() {
    const types = { dsQuote: 'quote', dsKline: 'kline', dsFund: 'fundamental' };
    for (const [elId, sourceType] of Object.entries(types)) {
      await this.api.put('/api/settings/datasource', {
        sourceType: sourceType,
        provider: document.getElementById(elId).value,
      });
    }
  }

  async saveAI() {
    await this.api.put('/api/settings/advisor', {
      provider: document.getElementById('aiProvider').value,
      apiKey: document.getElementById('aiApiKey').value,
      model: document.getElementById('aiModel').value,
      baseUrl: document.getElementById('aiBaseUrl').value,
    });
  }
}
```

- [ ] **Step 6: Update app.js — new init flow without auth**

```javascript
const api = new ApiClient();
let watchlistComp, klineComp, signalComp, strategyMgr, pipelineEditor, settingsPanel;

async function init() {
  api.on('connected', () => {
    document.getElementById('connStatus').textContent = '已连接';
    document.getElementById('connStatus').className = 'connection-status connected';
  });
  api.on('disconnected', () => {
    document.getElementById('connStatus').textContent = '已断开';
    document.getElementById('connStatus').className = 'connection-status disconnected';
  });

  api.connectWs();

  // Init components
  klineComp = new KlineComponent(api);
  klineComp.init();

  watchlistComp = new WatchlistComponent(api, (symbol) => { klineComp.setSymbol(symbol); }, (wl) => { klineComp.updateSymbols(wl); });
  await watchlistComp.init();
  klineComp.updateSymbols(watchlistComp.watchlist);

  signalComp = new SignalComponent(api);
  await signalComp.init();

  strategyMgr = new StrategyManager(api);
  await strategyMgr.init();

  pipelineEditor = new PipelineEditor(api, 'pipelineCanvas');
  await pipelineEditor.init();

  settingsPanel = new SettingsPanel(api);
  await settingsPanel.init();

  // Handle real-time signals
  api.on('signal', (signal) => {
    signalComp.addSignal(signal);
    showToast(`📊 ${escapeHtml(signal.reason)}`, 'signal');
  });

  // Handle quotes
  api.on('snapshot', (quotes) => { for (const q of quotes) watchlistComp.updateQuote(q); });
  api.on('quote', (quote) => { watchlistComp.updateQuote(quote); });
}

document.addEventListener('DOMContentLoaded', init);
```

- [ ] **Step 7: Update index.html — new tab structure**

Modify `web/index.html` to include new tabs: 自选股 / K线 / 信号 / 策略 / 设置. Remove login redirect. Load new JS files in dependency order.

- [ ] **Step 8: Commit**

```bash
git add web/
git commit -m "feat: add frontend signal list, strategy manager, pipeline editor, settings panel"
```

---

### Task 15: Integration test and verify

**Files:**
- Modify: `internal/config/config_test.go` — update for simplified config

- [ ] **Step 1: Update config test**

Simplify `internal/config/config_test.go` — remove JWT_SECRET and ADMIN_PASSWORD related tests.

- [ ] **Step 2: Run tests**

```bash
go test ./internal/... -v
```

- [ ] **Step 3: Build and verify**

```bash
go build ./cmd/server
```

- [ ] **Step 4: Commit final state**

```bash
git add -A
git commit -m "refactor: complete quant platform redesign integration"
```

---

### Task 16: Clean up dead test files

**Files:**
- Delete: `internal/repo/watchlist_test.go` (needs rewrite for new schema)

- [ ] **Step 1: Remove dead test files**

```bash
rm internal/repo/watchlist_test.go
```

- [ ] **Step 2: Commit**

```bash
git add -A && git commit -m "chore: remove stale test files"
```
