# Tushare Data Layer Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build Tushare HTTP API client, expand SQLite schema with 3 new tables for stock info/financials/AI cache, and replace stub tushare datasource with real implementations.

**Architecture:** New `internal/tushare/client.go` handles all Tushare HTTP communication (POST to api.tushare.pro, fields/items response parsing, TTL cache). Existing `internal/datasource/tushare.go` stub implementations are replaced with real calls through the client. Three new SQLite tables store stock_basic_info, financial_reports, and ai_analysis_cache.

**Tech Stack:** Go stdlib net/http, encoding/json, sync (mutex cache), existing mattn/go-sqlite3

---

### Task 1: Add TushareToken to config

**Files:**
- Modify: `internal/config/config.go`

- [ ] **Step 1: Add TushareToken field and env loading**

Read `internal/config/config.go` and add the `TushareToken` field after `QosWsUrl`:

```go
type Config struct {
	Port         string
	QosKey       string
	DataDir      string
	QosWsUrl     string
	TushareToken string
}
```

In the `Load()` function, add after the `qosWsUrl` block:

```go
tushareToken := os.Getenv("TUSHARE_TOKEN")
```

Update the return statement to include `TushareToken: tushareToken`.

- [ ] **Step 2: Build to verify**

```bash
go build ./... 2>&1
```

Expected: builds with no errors (existing code references cfg.TushareToken need to be added later — for now just the field exists).

- [ ] **Step 3: Commit**

```bash
git add internal/config/config.go
git commit -m "feat: add TushareToken to config"
```

---

### Task 2: Create Tushare HTTP API Client

**Files:**
- Create: `internal/tushare/client.go`

- [ ] **Step 1: Write the client file**

Create `internal/tushare/client.go`:

```go
package tushare

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const baseURL = "https://api.tushare.pro"

// Client is a Tushare HTTP API client.
type Client struct {
	token  string
	http   *http.Client
	cache  map[string]*cacheEntry
	cacheMu sync.RWMutex
}

type cacheEntry struct {
	data      any
	expiresAt time.Time
}

// TushareRequest is the standard request body.
type TushareRequest struct {
	APIName string         `json:"api_name"`
	Token   string         `json:"token"`
	Params  map[string]any `json:"params,omitempty"`
	Fields  string         `json:"fields,omitempty"`
}

// TushareResponse is the standard response envelope.
type TushareResponse struct {
	Code int              `json:"code"`
	Msg  string           `json:"msg"`
	Data *TushareData     `json:"data"`
}

// TushareData holds fields and items arrays.
type TushareData struct {
	Fields  []string `json:"fields"`
	Items   [][]any  `json:"items"`
	HasMore bool     `json:"has_more"`
}

func NewClient(token string) *Client {
	return &Client{
		token: token,
		http:  &http.Client{Timeout: 15 * time.Second},
		cache: make(map[string]*cacheEntry),
	}
}

func (c *Client) SetToken(token string) {
	c.token = token
}

// Call invokes a Tushare API and returns the parsed response.
func (c *Client) Call(apiName string, params map[string]any, fields string) (*TushareData, error) {
	if c.token == "" {
		return nil, fmt.Errorf("tushare token not configured")
	}

	reqBody := TushareRequest{
		APIName: apiName,
		Token:   c.token,
		Params:  params,
		Fields:  fields,
	}
	body, _ := json.Marshal(reqBody)

	resp, err := c.http.Post(baseURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("tushare request: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	var tresp TushareResponse
	if err := json.Unmarshal(raw, &tresp); err != nil {
		return nil, fmt.Errorf("tushare response: %w", err)
	}
	if tresp.Code != 0 {
		return nil, fmt.Errorf("tushare error: %s", tresp.Msg)
	}
	return tresp.Data, nil
}

// CallCached invokes Call with a TTL cache. cacheKey should be "<api>_<params_hash>".
func (c *Client) CallCached(apiName string, params map[string]any, fields string, ttl time.Duration) (*TushareData, error) {
	key := cacheKey(apiName, params, fields)

	c.cacheMu.RLock()
	if e, ok := c.cache[key]; ok && time.Now().Before(e.expiresAt) {
		data := e.data.(*TushareData)
		c.cacheMu.RUnlock()
		return data, nil
	}
	c.cacheMu.RUnlock()

	data, err := c.Call(apiName, params, fields)
	if err != nil {
		return nil, err
	}

	c.cacheMu.Lock()
	c.cache[key] = &cacheEntry{data: data, expiresAt: time.Now().Add(ttl)}
	c.cacheMu.Unlock()
	return data, nil
}

func cacheKey(api string, params map[string]any, fields string) string {
	b, _ := json.Marshal(params)
	return fmt.Sprintf("%s:%s:%s", api, string(b), fields)
}

// MapItem converts a raw item array to a map keyed by field name.
func MapItem(fields []string, item []any) map[string]any {
	m := make(map[string]any, len(fields))
	for i, f := range fields {
		if i < len(item) {
			m[f] = item[i]
		}
	}
	return m
}

// MapItems converts all items to maps.
func MapItems(data *TushareData) []map[string]any {
	if data == nil {
		return nil
	}
	items := make([]map[string]any, len(data.Items))
	for i, item := range data.Items {
		items[i] = MapItem(data.Fields, item)
	}
	return items
}

// Convenience methods for common endpoints

// StockBasic fetches stock basic info list.
func (c *Client) StockBasic(market string) (*TushareData, error) {
	params := map[string]any{"exchange": market, "list_status": "L"}
	return c.CallCached("stock_basic", params,
		"ts_code,name,area,industry,market,list_date,is_hs",
		24*time.Hour)
}

// Daily fetches daily market data.
func (c *Client) Daily(tsCode, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "start_date": startDate, "end_date": endDate}
	return c.CallCached("daily", params,
		"ts_code,trade_date,open,high,low,close,vol,amount,pct_chg",
		5*time.Minute)
}

// FinaIndicator fetches financial indicators.
func (c *Client) FinaIndicator(tsCode, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "start_date": startDate, "end_date": endDate}
	return c.CallCached("fina_indicator", params,
		"ts_code,end_date,roe,roa,grossprofit_margin,netprofit_margin,debt_to_assets,current_ratio,eps,bps,cfps,pe_ttm,pb_lf,ps_ttm,total_mv,revenue_yoy,profit_yoy,netprofit_yoy",
		12*time.Hour)
}

// Income fetches income statement.
func (c *Client) Income(tsCode, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "start_date": startDate, "end_date": endDate}
	return c.CallCached("income", params,
		"ts_code,end_date,revenue,total_cogs,n_income,diluted_eps,revenue_less_interest",
		12*time.Hour)
}

// BalanceSheet fetches balance sheet.
func (c *Client) BalanceSheet(tsCode, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "start_date": startDate, "end_date": endDate}
	return c.CallCached("balancesheet", params,
		"ts_code,end_date,total_assets,total_liab,total_hldr_eqy_inc_min_int,current_assets,current_liab",
		12*time.Hour)
}

// CashFlow fetches cash flow statement.
func (c *Client) CashFlow(tsCode, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "start_date": startDate, "end_date": endDate}
	return c.CallCached("cashflow", params,
		"ts_code,end_date,n_cashflow_act,n_cashflow_inv_act,n_cashflow_fin_act,c_fr_sale_sg,c_inf_fr_operate_act",
		12*time.Hour)
}

// Top10Holders fetches top 10 shareholders.
func (c *Client) Top10Holders(tsCode, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "end_date": endDate}
	return c.CallCached("top10_holders", params,
		"ts_code,end_date,holder_name,hold_amount,hold_ratio",
		24*time.Hour)
}

// TradeCal fetches trading calendar (for ST/suspension check).
func (c *Client) TradeCal(exchange, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"exchange": exchange, "start_date": startDate, "end_date": endDate, "is_open": "0"}
	return c.CallCached("trade_cal", params,
		"exchange,cal_date,is_open,pretrade_date",
		24*time.Hour)
}

// StkLimit fetches daily price limits.
func (c *Client) StkLimit(tsCode, startDate, endDate string) (*TushareData, error) {
	params := map[string]any{"ts_code": tsCode, "start_date": startDate, "end_date": endDate}
	return c.CallCached("stk_limit", params,
		"ts_code,trade_date,up_limit,down_limit",
		5*time.Minute)
}
```

- [ ] **Step 2: Build to verify**

```bash
go build ./internal/tushare 2>&1
```

Expected: compiles cleanly.

- [ ] **Step 3: Commit**

```bash
git add internal/tushare/client.go
git commit -m "feat: add Tushare HTTP API client with caching"
```

---

### Task 3: Add 3 new tables to SQLite schema

**Files:**
- Modify: `internal/db/sqlite.go`

- [ ] **Step 1: Add table DDL to schema constant**

In `internal/db/sqlite.go`, add the following before the closing backtick of the `schema` constant (after the `recommendation_records` table):

```sql

CREATE TABLE IF NOT EXISTS stock_basic_info (
    symbol        TEXT NOT NULL PRIMARY KEY,
    name          TEXT NOT NULL,
    market        TEXT NOT NULL DEFAULT '',
    industry_lv1  TEXT DEFAULT '',
    industry_lv2  TEXT DEFAULT '',
    concept_tags  TEXT DEFAULT '[]',
    list_date     TEXT DEFAULT '',
    is_st         INTEGER DEFAULT 0,
    is_suspended  INTEGER DEFAULT 0,
    updated_at    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS financial_reports (
    symbol           TEXT NOT NULL,
    report_period    TEXT NOT NULL,
    disclosure_date  TEXT DEFAULT '',
    revenue          REAL DEFAULT 0,
    net_profit       REAL DEFAULT 0,
    roe              REAL DEFAULT 0,
    gross_margin     REAL DEFAULT 0,
    eps              REAL DEFAULT 0,
    bps              REAL DEFAULT 0,
    cfps             REAL DEFAULT 0,
    debt_ratio       REAL DEFAULT 0,
    current_ratio    REAL DEFAULT 0,
    pe_ttm           REAL DEFAULT 0,
    pb_lf            REAL DEFAULT 0,
    ps_ttm           REAL DEFAULT 0,
    total_mv         REAL DEFAULT 0,
    top10_shareholders TEXT DEFAULT '[]',
    raw_data         TEXT DEFAULT '{}',
    updated_at       TEXT NOT NULL,
    PRIMARY KEY (symbol, report_period)
);

CREATE TABLE IF NOT EXISTS ai_analysis_cache (
    symbol              TEXT NOT NULL PRIMARY KEY,
    analysis_json       TEXT NOT NULL DEFAULT '{}',
    data_snapshot_hash  TEXT DEFAULT '',
    model_version       TEXT DEFAULT '',
    created_at          TEXT NOT NULL,
    expires_at          TEXT NOT NULL
);
```

- [ ] **Step 2: Update existing test to include new tables**

Read `internal/db/sqlite_test.go` and add the new table names to the expected list:

```go
for _, want := range []string{
    "watchlist", "signals", "strategy_config", "pipelines",
    "datasource_config", "advisor_config", "recommendation_records",
    "stock_basic_info", "financial_reports", "ai_analysis_cache",
} {
```

- [ ] **Step 3: Run tests**

```bash
go test ./internal/db -v 2>&1
```

Expected: TestOpenAndMigrate PASS

- [ ] **Step 4: Commit**

```bash
git add internal/db/sqlite.go internal/db/sqlite_test.go
git commit -m "feat: add stock_basic_info, financial_reports, ai_analysis_cache tables"
```

---

### Task 4: Replace stub tushare datasource with real implementations

**Files:**
- Modify: `internal/datasource/tushare.go`

- [ ] **Step 1: Rewrite tushare.go with real implementations**

Rewrite `internal/datasource/tushare.go`:

```go
package datasource

import (
	"fmt"
	"time"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/tushare"
)

// ---- Quote DataSource ----

type TushareQuote struct {
	client *tushare.Client
}

func NewTushareQuote(apiKey string, config map[string]any) *TushareQuote {
	return &TushareQuote{client: tushare.NewClient(apiKey)}
}

func (t *TushareQuote) Name() string   { return "tushare" }
func (t *TushareQuote) Connect() error { return nil }
func (t *TushareQuote) Subscribe(symbols []string) error {
	// Tushare is REST-based, no persistent subscription needed
	return nil
}
func (t *TushareQuote) OnQuote(func(Quote)) {}
func (t *TushareQuote) Close() error        { return nil }

// ---- Kline DataSource ----

type TushareKline struct {
	client *tushare.Client
}

func NewTushareKline(apiKey string, config map[string]any) *TushareKline {
	return &TushareKline{client: tushare.NewClient(apiKey)}
}

func (t *TushareKline) Name() string { return "tushare" }

func (t *TushareKline) Fetch(symbol, interval string, count int) ([]model.KlineBar, error) {
	// Tushare only supports daily and above via the daily endpoint.
	// For intraday, we'd need the mins API. Default to daily.
	tsCode := toTushareCode(symbol)
	endDate := time.Now().Format("20060102")
	startDate := time.Now().AddDate(0, 0, -count-5).Format("20060102")

	data, err := t.client.Daily(tsCode, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("tushare daily: %w", err)
	}

	items := tushare.MapItems(data)
	bars := make([]model.KlineBar, 0, len(items))
	for _, item := range items {
		bar := model.KlineBar{
			O:  floatVal(item, "open"),
			Cl: floatVal(item, "close"),
			H:  floatVal(item, "high"),
			L:  floatVal(item, "low"),
			V:  floatVal(item, "vol"),
			Ts: dateToUnix(item, "trade_date"),
		}
		bars = append(bars, bar)
	}
	return bars, nil
}

// ---- Fundamental DataSource ----

type TushareFundamental struct {
	client *tushare.Client
}

func NewTushareFundamental(apiKey string, config map[string]any) *TushareFundamental {
	return &TushareFundamental{client: tushare.NewClient(apiKey)}
}

func (t *TushareFundamental) Name() string { return "tushare" }

func (t *TushareFundamental) FetchFinancials(symbol string) (*model.FinancialData, error) {
	tsCode := toTushareCode(symbol)
	data, err := t.client.FinaIndicator(tsCode, "", "")
	if err != nil {
		return nil, fmt.Errorf("tushare fina_indicator: %w", err)
	}
	items := tushare.MapItems(data)
	if len(items) == 0 {
		return nil, fmt.Errorf("no financial data for %s", symbol)
	}
	latest := items[0]
	return &model.FinancialData{
		Symbol:      symbol,
		Name:        symbol,
		PE:          floatVal(latest, "pe_ttm"),
		PB:          floatVal(latest, "pb_lf"),
		ROE:         floatVal(latest, "roe"),
		MarketCap:   floatVal(latest, "total_mv"),
		RevenueYoY:  floatVal(latest, "revenue_yoy"),
		ProfitYoY:   floatVal(latest, "profit_yoy"),
		GrossMargin: floatVal(latest, "grossprofit_margin"),
		UpdateDate:  strVal(latest, "end_date"),
	}, nil
}

func (t *TushareFundamental) FetchBatch(symbols []string) (map[string]*model.FinancialData, error) {
	results := make(map[string]*model.FinancialData, len(symbols))
	for _, symbol := range symbols {
		fd, err := t.FetchFinancials(symbol)
		if err != nil {
			continue // skip symbols with no data
		}
		results[symbol] = fd
	}
	return results, nil
}

// ---- helpers ----

// toTushareCode converts QOS-style codes (SH:600519) to Tushare format (600519.SH).
func toTushareCode(symbol string) string {
	if len(symbol) < 4 {
		return symbol
	}
	// Expect "SH:600519" or "SZ:000001"
	for i, c := range symbol {
		if c == ':' {
			code := symbol[i+1:]
			market := symbol[:i]
			return code + "." + market
		}
	}
	return symbol
}

func floatVal(m map[string]any, key string) float64 {
	v, ok := m[key]
	if !ok {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return n
	case string:
		var f float64
		fmt.Sscanf(n, "%f", &f)
		return f
	case nil:
		return 0
	}
	return 0
}

func strVal(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	switch s := v.(type) {
	case string:
		return s
	case float64:
		return fmt.Sprintf("%.0f", s)
	case nil:
		return ""
	}
	return fmt.Sprint(v)
}

func dateToUnix(m map[string]any, key string) int64 {
	s := strVal(m, key)
	if len(s) == 8 {
		t, err := time.Parse("20060102", s)
		if err == nil {
			return t.Unix()
		}
	}
	return 0
}
```

- [ ] **Step 2: Build to verify**

```bash
go build ./internal/datasource 2>&1
```

Expected: compiles cleanly.

- [ ] **Step 3: Build entire project**

```bash
go build ./... 2>&1
```

Expected: entire project compiles cleanly.

- [ ] **Step 4: Run all tests**

```bash
go test ./... -v 2>&1
```

Expected: all existing tests pass.

- [ ] **Step 5: Commit**

```bash
git add internal/datasource/tushare.go
git commit -m "feat: replace stub tushare datasource with real Tushare API implementations"
```

---

### Task 5: Final verification

**Files:** none (verification only)

- [ ] **Step 1: Full build + test + vet**

```bash
go build ./... 2>&1 && echo "BUILD OK" && go test ./... 2>&1 && echo "TESTS OK" && go vet ./... 2>&1 && echo "VET OK"
```

Expected: BUILD OK, TESTS OK, VET OK

- [ ] **Step 2: Verify the .env.example mentions TUSHARE_TOKEN**

Read `.env.example`. If `TUSHARE_TOKEN` is not listed, add it:

```
# Tushare API token (free registration at https://tushare.pro)
TUSHARE_TOKEN=
```

- [ ] **Step 3: Final commit if .env.example was modified**

```bash
git add .env.example && git commit -m "docs: add TUSHARE_TOKEN to .env.example"
```
