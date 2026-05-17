# AKShare News Integration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Integrate AKShare for real news/announcement/research data, giving the AI analysis engine actual news data instead of relying on training memory.

**Architecture:** Python FastAPI microservice (`services/akshare_server/`) wraps AKShare's news APIs behind REST endpoints with TTL caching. Go HTTP client (`internal/akshare/client.go`) calls the service. StockAnalyst aggregates news data and feeds it to the LLM prompt.

**Tech Stack:** Python (akshare, fastapi, uvicorn), Go (net/http, encoding/json)

---

### Task 1: Create AKShare Python FastAPI service

**Files:**
- Create: `services/akshare_server/main.py`
- Create: `services/akshare_server/cache.py`
- Create: `services/akshare_server/requirements.txt`

- [ ] **Step 1: Create requirements.txt**

```txt
akshare>=1.14.0
fastapi>=0.110.0
uvicorn>=0.29.0
```

- [ ] **Step 2: Create cache.py**

```python
import time
from threading import Lock

class TTLCache:
    def __init__(self):
        self._data = {}
        self._lock = Lock()

    def get(self, key):
        with self._lock:
            entry = self._data.get(key)
            if entry and time.time() < entry["expires"]:
                return entry["value"]
            return None

    def set(self, key, value, ttl_seconds):
        with self._lock:
            self._data[key] = {
                "value": value,
                "expires": time.time() + ttl_seconds,
            }

cache = TTLCache()
```

- [ ] **Step 3: Create main.py**

```python
"""AKShare data microservice for StockAI."""
import akshare as ak
from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from cache import cache

app = FastAPI(title="StockAI AKShare Service")
app.add_middleware(CORSMiddleware, allow_origins=["*"], allow_methods=["GET"])

def to_ak_code(symbol: str) -> str:
    """SH:600519 -> 600519, SZ:000001 -> 000001"""
    if ":" in symbol:
        return symbol.split(":")[1]
    return symbol

@app.get("/health")
def health():
    return {"status": "ok", "service": "akshare"}

@app.get("/news/{symbol}")
def get_news(symbol: str):
    """Get latest news for a stock."""
    code = to_ak_code(symbol)
    cache_key = f"news:{code}"
    cached = cache.get(cache_key)
    if cached:
        return cached

    try:
        df = ak.stock_news_em(symbol=code)
        if df is None or df.empty:
            return {"symbol": code, "news": []}
        items = []
        for _, row in df.head(15).iterrows():
            items.append({
                "title": str(row.get("标题", "")),
                "source": str(row.get("来源", "")),
                "time": str(row.get("发布时间", "")),
                "url": str(row.get("url", "")),
            })
        result = {"symbol": code, "news": items, "source": "eastmoney"}
        cache.set(cache_key, result, 900)  # 15 min
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

@app.get("/announcements/{symbol}")
def get_announcements(symbol: str):
    """Get latest announcements for a stock."""
    code = to_ak_code(symbol)
    cache_key = f"ann:{code}"
    cached = cache.get(cache_key)
    if cached:
        return cached

    try:
        df = ak.stock_notice_report(symbol=code)
        if df is None or df.empty:
            return {"symbol": code, "announcements": []}
        items = []
        cols = df.columns.tolist()
        for _, row in df.head(10).iterrows():
            item = {}
            for c in cols:
                item[c] = str(row.get(c, ""))
            items.append(item)
        result = {"symbol": code, "announcements": items, "source": "sse/szse"}
        cache.set(cache_key, result, 1800)  # 30 min
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

@app.get("/research/{symbol}")
def get_research(symbol: str):
    """Get latest research reports for a stock."""
    code = to_ak_code(symbol)
    cache_key = f"research:{code}"
    cached = cache.get(cache_key)
    if cached:
        return cached

    try:
        df = ak.stock_research_report_summary(symbol=code)
        if df is None or df.empty:
            return {"symbol": code, "research": []}
        items = []
        for _, row in df.head(10).iterrows():
            items.append({
                "title": str(row.get("标题", "")),
                "org": str(row.get("机构", "")),
                "date": str(row.get("日期", "")),
                "rating": str(row.get("评级", "")),
            })
        result = {"symbol": code, "research": items, "source": "eastmoney"}
        cache.set(cache_key, result, 3600)  # 1 hour
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8500)
```

- [ ] **Step 4: Commit**

```bash
git add services/akshare_server/main.py services/akshare_server/cache.py services/akshare_server/requirements.txt
git commit -m "feat: add AKShare Python FastAPI microservice for news/announcements/research"
```

---

### Task 2: Create Go akshare client

**Files:**
- Create: `internal/akshare/client.go`

- [ ] **Step 1: Create client.go**

```go
package akshare

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Client is a lightweight HTTP client for the AKShare Python service.
type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	if baseURL == "" {
		baseURL = "http://localhost:8500"
	}
	baseURL = strings.TrimRight(baseURL, "/")
	return &Client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// Health checks if the AKShare service is reachable.
func (c *Client) Health() error {
	resp, err := c.http.Get(c.baseURL + "/health")
	if err != nil {
		return fmt.Errorf("akshare service unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("akshare service returned %d", resp.StatusCode)
	}
	return nil
}

// NewsItem represents a single news article.
type NewsItem struct {
	Title  string `json:"title"`
	Source string `json:"source"`
	Time   string `json:"time"`
	URL    string `json:"url"`
}

// FetchNews retrieves latest news for a stock (e.g., "SH:600519").
func (c *Client) FetchNews(symbol string) ([]NewsItem, error) {
	resp, err := c.http.Get(c.baseURL + "/news/" + symbol)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result struct {
		News []NewsItem `json:"news"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.News, nil
}

// AnnouncementItem represents a single announcement.
type AnnouncementItem struct {
	Title string
	Time  string
	Type  string
}

// FetchAnnouncements retrieves latest announcements.
func (c *Client) FetchAnnouncements(symbol string) ([]map[string]any, error) {
	resp, err := c.http.Get(c.baseURL + "/announcements/" + symbol)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result struct {
		Announcements []map[string]any `json:"announcements"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Announcements, nil
}

// ResearchItem represents a research report summary.
type ResearchItem struct {
	Title  string `json:"title"`
	Org    string `json:"org"`
	Date   string `json:"date"`
	Rating string `json:"rating"`
}

// FetchResearch retrieves latest research reports.
func (c *Client) FetchResearch(symbol string) ([]ResearchItem, error) {
	resp, err := c.http.Get(c.baseURL + "/research/" + symbol)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result struct {
		Research []ResearchItem `json:"research"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Research, nil
}
```

- [ ] **Step 2: Build to verify**

```bash
go build ./internal/akshare 2>&1
```

Expected: compiles cleanly.

- [ ] **Step 3: Commit**

```bash
git add internal/akshare/client.go
git commit -m "feat: add Go akshare HTTP client for news/announcements/research"
```

---

### Task 3: Wire akshare into StockAnalyst and main.go

**Files:**
- Modify: `internal/advisor/stock_analyst.go`
- Modify: `cmd/server/main.go`
- Modify: `internal/config/config.go`

- [ ] **Step 1: Read current StockAnalyst struct and NewStockAnalyst**

Read `internal/advisor/stock_analyst.go`. Note the existing constructor signature and struct fields.

- [ ] **Step 2: Add akshareClient to StockAnalyst**

Add `"github.com/black-eleven/stock-monitor/internal/akshare"` to imports.

Add field to StockAnalyst struct:
```go
	akshareCli  *akshare.Client
```

Update NewStockAnalyst to accept it:
```go
func NewStockAnalyst(
	tushareCli *tushare.Client,
	qosCli *qos.QosClient,
	akshareCli *akshare.Client,
	cacheRepo *repo.AIAnalysisCacheRepo,
	configRepo *repo.AdvisorConfigRepo,
) *StockAnalyst {
	return &StockAnalyst{
		tushareCli: tushareCli,
		qosCli:     qosCli,
		akshareCli: akshareCli,
		cacheRepo:  cacheRepo,
		configRepo: configRepo,
	}
}
```

- [ ] **Step 3: Add gatherNews method**

Add this method to StockAnalyst:

```go
func (a *StockAnalyst) gatherNews(symbol string) string {
	if a.akshareCli == nil {
		return `{"status":"无消息面数据源"}`
	}
	result := map[string]any{}

	if news, err := a.akshareCli.FetchNews(symbol); err == nil && len(news) > 0 {
		items := []map[string]any{}
		for _, n := range news {
			items = append(items, map[string]any{
				"title": n.Title, "source": n.Source, "time": n.Time,
			})
		}
		result["news"] = items
	}

	if ann, err := a.akshareCli.FetchAnnouncements(symbol); err == nil && len(ann) > 0 {
		limit := 5
		if len(ann) < limit { limit = len(ann) }
		result["announcements"] = ann[:limit]
	}

	if research, err := a.akshareCli.FetchResearch(symbol); err == nil && len(research) > 0 {
		items := []map[string]any{}
		for _, r := range research {
			items = append(items, map[string]any{
				"title": r.Title, "org": r.Org, "date": r.Date, "rating": r.Rating,
			})
		}
		result["research"] = items
	}

	b, _ := json.Marshal(result)
	return string(b)
}
```

- [ ] **Step 4: Update Analyze method to include news data**

In the `Analyze` method, find the data gathering and prompt building lines. Change from:
```go
fundamentalData := a.gatherFundamentals(symbol)
technicalData := a.gatherTechnical(symbol)
dataSnapshot := fmt.Sprintf("%s:%s:%.2f", fundamentalData, technicalData, currentPrice)
prompt := a.buildPrompt(symbol, name, currentPrice, fundamentalData, technicalData)
```
To:
```go
fundamentalData := a.gatherFundamentals(symbol)
technicalData := a.gatherTechnical(symbol)
newsData := a.gatherNews(symbol)
dataSnapshot := fmt.Sprintf("%s:%s:%s:%.2f", fundamentalData, technicalData, newsData, currentPrice)
prompt := a.buildPrompt(symbol, name, currentPrice, fundamentalData, technicalData, newsData)
```

Update `buildPrompt` to accept `newsData`:
```go
func (a *StockAnalyst) buildPrompt(symbol, name string, price float64, fundamental, technical, news string) string {
	return fmt.Sprintf(
		"股票代码: %s\n股票名称: %s\n当前价格: %.2f\n\n基本面数据(JSON):\n%s\n\n技术面数据(JSON):\n%s\n\n消息面数据(JSON):\n%s\n\n请根据以上数据进行分析，输出JSON。",
		symbol, name, price, fundamental, technical, news,
	)
}
```

- [ ] **Step 5: Update main.go**

Read `cmd/server/main.go`.

Add `"github.com/black-eleven/stock-monitor/internal/akshare"` to imports (if not present).

Add config env var in `internal/config/config.go`:
```go
type Config struct {
	// ... existing fields ...
	AkshareServiceURL string
}
```
In `Load()`:
```go
akshareURL := os.Getenv("AKSHARE_SERVICE_URL")
if akshareURL == "" {
	akshareURL = "http://localhost:8500"
}
```
Return with `AkshareServiceURL: akshareURL`.

In main.go, update StockAnalyst creation:
```go
akshareClient := akshare.NewClient(cfg.AkshareServiceURL)
stockAnalyst := advisor.NewStockAnalyst(tushareClient, qosClient, akshareClient, aiAnalysisRepo, advisorConfigRepo)
```

- [ ] **Step 6: Build and test**

```bash
go build ./... 2>&1 && go test ./... 2>&1
```

Expected: BUILD OK, TESTS OK. Fix any import or compilation errors.

- [ ] **Step 7: Update .env.example**

Add to `.env.example`:
```
AKSHARE_SERVICE_URL=http://localhost:8500
```

- [ ] **Step 8: Commit**

```bash
git add internal/akshare/client.go internal/advisor/stock_analyst.go cmd/server/main.go internal/config/config.go .env.example
git commit -m "feat: wire akshare news data into AI analysis engine"
```

---

### Task 4: Makefile + final verification

**Files:**
- Modify: `Makefile`

- [ ] **Step 1: Add run-akshare target**

Read `Makefile`. Add:
```makefile
run-akshare:
	pip install -r services/akshare_server/requirements.txt
	cd services/akshare_server && python main.py
```

- [ ] **Step 2: Full verification**

```bash
go build ./... 2>&1 && echo "BUILD OK" && go test ./... 2>&1 && echo "TESTS OK" && go vet ./... 2>&1 && echo "VET OK"
```

Expected: BUILD OK, TESTS OK, VET OK

- [ ] **Step 3: Commit**

```bash
git add Makefile
git commit -m "feat: add run-akshare make target"
```
