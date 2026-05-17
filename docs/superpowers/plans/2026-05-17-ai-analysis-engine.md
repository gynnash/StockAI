# AI Analysis Engine + Frontend Panel Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build an on-demand AI stock analysis engine that orchestrates Tushare fundamentals + technical indicators + LLM reasoning into structured JSON, with a frontend panel for display.

**Architecture:** New `StockAnalyst` struct in `internal/advisor/` aggregates data from Tushare + QOS, builds a structured prompt, calls OpenAI with extended token limit, parses JSON response, and caches to SQLite. New REST handler exposes `POST /api/ai/analyze` (trigger) and `GET /api/ai/analysis/:symbol` (retrieve). Frontend `AI Analysis` component renders the result in the recommendation detail panel.

**Tech Stack:** Go + OpenAI chat completions API + vanilla JS + existing SQLite ai_analysis_cache table

---

### Task 1: Extend OpenAI provider to support configurable max_tokens

**Files:**
- Modify: `internal/advisor/openai.go`

- [ ] **Step 1: Add ChatFull method to OpenAIProvider**

Read `internal/advisor/openai.go`. Add a `ChatFull` method that accepts maxTokens and temperature parameters. The existing `Chat` method delegates to `ChatFull` with defaults.

Add to `OpenAIProvider`:

```go
func (p *OpenAIProvider) ChatFull(messages []Message, maxTokens int, temperature float64) (string, error) {
	body := map[string]any{
		"model":       p.model,
		"messages":    messages,
		"max_tokens":  maxTokens,
		"temperature": temperature,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", p.baseURL+"/chat/completions", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("openai request: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Choices []struct {
			Message struct{ Content string } `json:"message"`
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

Then modify the existing `Chat` method to delegate:

```go
func (p *OpenAIProvider) Chat(messages []Message) (string, error) {
	return p.ChatFull(messages, 200, 0.3)
}
```

This keeps backward compatibility — existing callers of `Chat` are unaffected.

- [ ] **Step 2: Build to verify**

```bash
go build ./internal/advisor 2>&1
```

Expected: compiles cleanly.

- [ ] **Step 3: Commit**

```bash
git add internal/advisor/openai.go
git commit -m "feat: add ChatFull method with configurable max_tokens and temperature"
```

---

### Task 2: Create AI analysis repo for cache persistence

**Files:**
- Create: `internal/repo/ai_analysis.go`

- [ ] **Step 1: Write the repo file**

Create `internal/repo/ai_analysis.go`:

```go
package repo

import (
	"database/sql"
	"time"
)

type AIAnalysisCacheRepo struct{ db *sql.DB }

func NewAIAnalysisCacheRepo(db *sql.DB) *AIAnalysisCacheRepo {
	return &AIAnalysisCacheRepo{db: db}
}

type AIAnalysisRecord struct {
	Symbol           string `json:"symbol"`
	AnalysisJSON     string `json:"analysisJson"`
	DataSnapshotHash string `json:"dataSnapshotHash"`
	ModelVersion     string `json:"modelVersion"`
	CreatedAt        string `json:"createdAt"`
	ExpiresAt        string `json:"expiresAt"`
}

func (r *AIAnalysisCacheRepo) Save(record AIAnalysisRecord) error {
	_, err := r.db.Exec(
		`INSERT OR REPLACE INTO ai_analysis_cache (symbol, analysis_json, data_snapshot_hash, model_version, created_at, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		record.Symbol, record.AnalysisJSON, record.DataSnapshotHash,
		record.ModelVersion, record.CreatedAt, record.ExpiresAt,
	)
	return err
}

func (r *AIAnalysisCacheRepo) Get(symbol string) (*AIAnalysisRecord, error) {
	row := r.db.QueryRow(
		`SELECT symbol, analysis_json, data_snapshot_hash, model_version, created_at, expires_at
		 FROM ai_analysis_cache WHERE symbol = ?`, symbol,
	)
	var rec AIAnalysisRecord
	err := row.Scan(&rec.Symbol, &rec.AnalysisJSON, &rec.DataSnapshotHash,
		&rec.ModelVersion, &rec.CreatedAt, &rec.ExpiresAt)
	if err != nil {
		return nil, err
	}
	if rec.ExpiresAt < time.Now().UTC().Format(time.RFC3339) {
		return nil, sql.ErrNoRows
	}
	return &rec, nil
}

func (r *AIAnalysisCacheRepo) Delete(symbol string) error {
	_, err := r.db.Exec("DELETE FROM ai_analysis_cache WHERE symbol = ?", symbol)
	return err
}
```

- [ ] **Step 2: Build to verify**

```bash
go build ./internal/repo 2>&1
```

Expected: compiles cleanly.

- [ ] **Step 3: Commit**

```bash
git add internal/repo/ai_analysis.go
git commit -m "feat: add AI analysis cache repo"
```

---

### Task 3: Create StockAnalyst engine

**Files:**
- Create: `internal/advisor/stock_analyst.go`

- [ ] **Step 1: Write the StockAnalyst**

Create `internal/advisor/stock_analyst.go`:

```go
package advisor

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/black-eleven/stock-monitor/internal/indicator"
	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/qos"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/black-eleven/stock-monitor/internal/tushare"
)

// AIAnalysisResult is the structured output from LLM analysis.
type AIAnalysisResult struct {
	Action             string   `json:"action"`
	Score              float64  `json:"score"`
	Confidence         float64  `json:"confidence"`
	TechnicalScore     float64  `json:"technicalScore"`
	FundamentalScore   float64  `json:"fundamentalScore"`
	NewsScore          float64  `json:"newsScore"`
	Summary            string   `json:"summary"`
	TechnicalAnalysis  string   `json:"technicalAnalysis"`
	FundamentalAnalysis string  `json:"fundamentalAnalysis"`
	NewsAnalysis       string   `json:"newsAnalysis"`
	RiskWarnings       []string `json:"riskWarnings"`
	BuyPrice           float64  `json:"buyPrice"`
	StopLoss           float64  `json:"stopLoss"`
	TakeProfit         float64  `json:"takeProfit"`
}

const stockAnalysisPrompt = `你是一位资深A股量化分析师。请基于以下数据对股票进行全面分析，输出严格的JSON格式结果。

## 分析要求
1. 综合技术面、基本面、消息面三个维度
2. 给出明确的买卖建议：BUY(买入)/WATCH(关注)/HOLD(持有)/REDUCE(减仓)/SELL(卖出)
3. 给出0-1的综合评分和置信度(0-1)
4. 每个维度独立打分(0-1)
5. 列出主要风险
6. 给出建议买入价、止损价、止盈价

## 输出JSON格式
{
  "action": "BUY",
  "score": 0.78,
  "confidence": 0.71,
  "technicalScore": 0.82,
  "fundamentalScore": 0.75,
  "newsScore": 0.65,
  "summary": "一句话总结",
  "technicalAnalysis": "技术面分析(100字)",
  "fundamentalAnalysis": "基本面分析(100字)",
  "newsAnalysis": "消息面分析(100字)",
  "riskWarnings": ["风险1", "风险2"],
  "buyPrice": 1680.00,
  "stopLoss": 1580.00,
  "takeProfit": 1950.00
}

只输出JSON，不要其他内容。`

// StockAnalyst performs on-demand AI analysis of a single stock.
type StockAnalyst struct {
	openAI      *OpenAIProvider
	tushareCli  *tushare.Client
	qosCli      *qos.QosClient
	cacheRepo   *repo.AIAnalysisCacheRepo
	configRepo  *repo.AdvisorConfigRepo
}

func NewStockAnalyst(
	tushareCli *tushare.Client,
	qosCli *qos.QosClient,
	cacheRepo *repo.AIAnalysisCacheRepo,
	configRepo *repo.AdvisorConfigRepo,
) *StockAnalyst {
	return &StockAnalyst{
		tushareCli: tushareCli,
		qosCli:     qosCli,
		cacheRepo:  cacheRepo,
		configRepo: configRepo,
	}
}

func (a *StockAnalyst) loadProvider() *OpenAIProvider {
	cfg, err := a.configRepo.Get("openai")
	if err != nil {
		cfg = &model.AdvisorConfig{Provider: "openai", Model: "gpt-4o-mini"}
	}
	apiKey := cfg.APIKey
	model := cfg.Model
	if model == "" {
		model = "gpt-4o-mini"
	}
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	return NewOpenAIProvider(apiKey, model, baseURL)
}

// Analyze performs full AI analysis for a stock. Returns cached result if fresh.
func (a *StockAnalyst) Analyze(symbol, name string, currentPrice float64) (*AIAnalysisResult, error) {
	// Check cache
	cached, err := a.cacheRepo.Get(symbol)
	if err == nil && cached != nil {
		var result AIAnalysisResult
		if json.Unmarshal([]byte(cached.AnalysisJSON), &result) == nil {
			return &result, nil
		}
	}

	// Gather data
	fundamentalData := a.gatherFundamentals(symbol)
	technicalData := a.gatherTechnical(symbol)
	dataSnapshot := fmt.Sprintf("%s:%s:%.2f", fundamentalData, technicalData, currentPrice)

	// Build prompt
	prompt := a.buildPrompt(symbol, name, currentPrice, fundamentalData, technicalData)

	provider := a.loadProvider()
	messages := []Message{
		{Role: "system", Content: stockAnalysisPrompt},
		{Role: "user", Content: prompt},
	}

	// Call LLM
	response, err := provider.ChatFull(messages, 2000, 0.3)
	if err != nil {
		return nil, fmt.Errorf("LLM call: %w", err)
	}

	// Parse JSON response
	var result AIAnalysisResult
	if err := json.Unmarshal([]byte(response), &result); err != nil {
		// Try to extract JSON from markdown code blocks
		cleaned := extractJSON(response)
		if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
			return nil, fmt.Errorf("parse AI response: %w (raw: %.200s)", err, response)
		}
	}

	// Cache result
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(dataSnapshot)))
	now := time.Now().UTC()
	cacheRecord := repo.AIAnalysisRecord{
		Symbol:           symbol,
		AnalysisJSON:     mustMarshal(result),
		DataSnapshotHash: hash[:16],
		ModelVersion:     provider.model,
		CreatedAt:        now.Format(time.RFC3339),
		ExpiresAt:        now.Add(4 * time.Hour).Format(time.RFC3339),
	}
	a.cacheRepo.Save(cacheRecord)

	return &result, nil
}

func (a *StockAnalyst) gatherFundamentals(symbol string) string {
	if a.tushareCli == nil {
		return "无基本面数据"
	}
	tsCode := toTushareCode(symbol)
	data, err := a.tushareCli.FinaIndicator(tsCode, "", "")
	if err != nil || data == nil || len(data.Items) == 0 {
		return "无基本面数据"
	}
	items := tushare.MapItems(data)
	if len(items) == 0 {
		return "无基本面数据"
	}
	b, _ := json.Marshal(items[0])
	return string(b)
}

func (a *StockAnalyst) gatherTechnical(symbol string) string {
	if a.qosCli == nil {
		return "无技术面数据"
	}
	raw, err := a.qosCli.FetchHistoryKlineCached(symbol, 240, 60)
	if err != nil || len(raw) == 0 {
		return "无技术面数据"
	}
	// Parse and compute indicators
	bars := parseKlineBarsFromRaw(raw)
	if len(bars) < 20 {
		return "K线数据不足"
	}
	indicator.SortBarsByTime(bars)
	buyResult := indicator.EvaluateBuySignals(bars)
	sellResult := indicator.EvaluateSellSignals(bars)

	latest := bars[len(bars)-1]
	rsiVals := indicator.RSI(bars, 14)
	ma5 := indicator.MA(bars, 5)
	ma20 := indicator.MA(bars, 20)

	techSummary := map[string]any{
		"price":       latest.Cl,
		"ma5":         lastOrZero(ma5),
		"ma20":        lastOrZero(ma20),
		"rsi14":       lastOrZero(rsiVals),
		"buyScore":    buyPct(buyResult),
		"sellScore":   sellPct(sellResult),
		"buySignals":  triggeredNames(buyResult),
		"sellSignals": triggeredNames(sellResult),
	}
	b, _ := json.Marshal(techSummary)
	return string(b)
}

func (a *StockAnalyst) buildPrompt(symbol, name string, price float64, fundamental, technical string) string {
	return fmt.Sprintf(
		"股票代码: %s\n股票名称: %s\n当前价格: %.2f\n\n基本面数据(JSON):\n%s\n\n技术面数据(JSON):\n%s\n\n请根据以上数据进行分析，输出JSON。",
		symbol, name, price, fundamental, technical,
	)
}

func toTushareCode(symbol string) string {
	for i, c := range symbol {
		if c == ':' {
			return symbol[i+1:] + "." + symbol[:i]
		}
	}
	return symbol
}

func parseKlineBarsFromRaw(raw []json.RawMessage) []model.KlineBar {
	var bars []model.KlineBar
	for _, r := range raw {
		var item struct{ K [][]any `json:"k"` }
		if json.Unmarshal(r, &item) != nil {
			continue
		}
		for _, k := range item.K {
			if len(k) < 6 {
				continue
			}
			bars = append(bars, model.KlineBar{
				Ts: toInt64(k[0]), O: toFloat64(k[1]), Cl: toFloat64(k[2]),
				H: toFloat64(k[3]), L: toFloat64(k[4]), V: toFloat64(k[5]),
			})
		}
	}
	return bars
}

func lastOrZero(arr []float64) float64 {
	if len(arr) == 0 {
		return 0
	}
	return arr[len(arr)-1]
}

func buyPct(r *indicator.SignalResult) float64 {
	if r == nil || r.MaxScore == 0 {
		return 0
	}
	return r.Score / r.MaxScore
}

func sellPct(r *indicator.SignalResult) float64 {
	if r == nil || r.MaxScore == 0 {
		return 0
	}
	return r.Score / r.MaxScore
}

func triggeredNames(r *indicator.SignalResult) []string {
	if r == nil {
		return nil
	}
	var names []string
	for _, s := range r.Signals {
		if s.Triggered {
			names = append(names, s.Name)
		}
	}
	return names
}

func extractJSON(s string) string {
	// Handle LLM outputs wrapped in ```json ... ```
	start := 0
	end := len(s)
	for i, c := range s {
		if c == '{' {
			start = i
			break
		}
	}
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '}' {
			end = i + 1
			break
		}
	}
	if start < end {
		return s[start:end]
	}
	return s
}

func mustMarshal(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func toFloat64(v any) float64 {
	switch val := v.(type) {
	case float64: return val
	case string: var f float64; json.Unmarshal([]byte(val), &f); return f
	case json.Number: f, _ := val.Float64(); return f
	}
	return 0
}

func toInt64(v any) int64 {
	switch val := v.(type) {
	case float64: return int64(val)
	case string: var f float64; json.Unmarshal([]byte(val), &f); return int64(f)
	case json.Number: i, _ := val.Int64(); return i
	}
	return 0
}
```

- [ ] **Step 2: Build to verify**

```bash
go build ./internal/advisor 2>&1
```

Expected: compiles cleanly. Fix any import issues.

- [ ] **Step 3: Commit**

```bash
git add internal/advisor/stock_analyst.go
git commit -m "feat: add StockAnalyst engine for on-demand AI analysis"
```

---

### Task 4: Create AI analysis handler and wire into main.go

**Files:**
- Create: `internal/handler/ai_analysis.go`
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Write the handler**

Create `internal/handler/ai_analysis.go`:

```go
package handler

import (
	"net/http"

	"github.com/black-eleven/stock-monitor/internal/advisor"
	"github.com/gin-gonic/gin"
)

type AIAnalysisHandler struct {
	analyst *advisor.StockAnalyst
}

func NewAIAnalysisHandler(analyst *advisor.StockAnalyst) *AIAnalysisHandler {
	return &AIAnalysisHandler{analyst: analyst}
}

func (h *AIAnalysisHandler) Register(api *gin.RouterGroup) {
	api.POST("/ai/analyze", h.analyze)
	api.GET("/ai/analysis/:symbol", h.getAnalysis)
}

func (h *AIAnalysisHandler) analyze(c *gin.Context) {
	var req struct {
		Symbol string  `json:"symbol"`
		Name   string  `json:"name"`
		Price  float64 `json:"price"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol is required"})
		return
	}

	result, err := h.analyst.Analyze(req.Symbol, req.Name, req.Price)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *AIAnalysisHandler) getAnalysis(c *gin.Context) {
	symbol := c.Param("symbol")
	result, err := h.analyst.Analyze(symbol, symbol, 0)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no cached analysis"})
		return
	}
	c.JSON(http.StatusOK, result)
}
```

- [ ] **Step 2: Wire into main.go**

Read `cmd/server/main.go`. Add after the advisor handler registration:

```go
// Create StockAnalyst
tushareClient := tushare.NewClient(cfg.TushareToken)
aiAnalysisRepo := repo.NewAIAnalysisCacheRepo(database)
stockAnalyst := advisor.NewStockAnalyst(tushareClient, qosClient, aiAnalysisRepo, advisorConfigRepo)
handler.NewAIAnalysisHandler(stockAnalyst).Register(api)
```

Add this import:
```go
"github.com/black-eleven/stock-monitor/internal/advisor"
"github.com/black-eleven/stock-monitor/internal/tushare"
```

- [ ] **Step 3: Build and test**

```bash
go build ./... 2>&1 && go test ./... 2>&1
```

Expected: BUILD OK, TESTS OK.

- [ ] **Step 4: Commit**

```bash
git add internal/handler/ai_analysis.go cmd/server/main.go
git commit -m "feat: add AI analysis handler and wire into main.go"
```

---

### Task 5: Build frontend AI analysis component

**Files:**
- Create: `web/js/ai-analysis.js`
- Modify: `web/js/api.js`
- Modify: `web/js/app.js`
- Modify: `web/index.html`
- Modify: `web/css/style.css`

- [ ] **Step 1: Create ai-analysis.js**

Create `web/js/ai-analysis.js`:

```javascript
class AIAnalysisComponent {
  constructor(api) {
    this.api = api;
    this.loading = false;
  }

  async analyze(symbol, name, price) {
    const detail = document.getElementById('recoDetail');
    if (!detail || this.loading) return;

    this.loading = true;
    detail.innerHTML = '<div class="ai-loading">' +
      '<div class="ai-loading-spinner"></div>' +
      '<div class="ai-loading-text">AI正在分析 ' + escapeHtml(name) + '...</div>' +
      '<div class="ai-loading-steps">' +
      '<div>拉取基本面数据...</div>' +
      '<div>计算技术指标...</div>' +
      '<div>生成综合研判...</div>' +
      '</div></div>';

    try {
      const result = await this.api.aiAnalyze(symbol, name, price);
      this._renderResult(result, symbol, name);
    } catch (err) {
      console.error('AI analysis error:', err);
      detail.innerHTML = '<div class="empty-state">AI分析失败: ' + escapeHtml(err.message) + '<br><small>请检查AI顾问配置(API Key/Model)</small></div>';
    }
    this.loading = false;
  }

  _renderResult(r, symbol, name) {
    const detail = document.getElementById('recoDetail');
    if (!detail) return;

    const actionClass = this._actionClass(r.action);
    const actionLabel = this._actionLabel(r.action);
    const scorePct = Math.round(r.score * 100);

    let html = '<div class="ai-result">';
    html += '<div class="ai-header">' +
      '<span class="ai-badge">AI 深度研判</span>' +
      '<span class="ai-model">gpt-5.5</span>' +
      '</div>';

    html += '<div class="ai-score-row">' +
      '<span class="reco-action-lg ' + actionClass + '">' + actionLabel + '</span>' +
      '<span class="ai-score-big">' + scorePct + '%</span>' +
      '<span class="ai-confidence">置信度 ' + Math.round(r.confidence * 100) + '%</span>' +
      '</div>';

    html += '<div class="ai-summary">' + escapeHtml(r.summary) + '</div>';

    html += '<div class="ai-factors">' +
      this._factorBar('技术面', r.technicalScore, r.technicalAnalysis) +
      this._factorBar('基本面', r.fundamentalScore, r.fundamentalAnalysis) +
      this._factorBar('消息面', r.newsScore, r.newsAnalysis) +
      '</div>';

    if (r.riskWarnings && r.riskWarnings.length > 0) {
      html += '<div class="ai-risks"><h4>风险提示</h4>';
      for (const w of r.riskWarnings) {
        html += '<div class="ai-risk-item">' + escapeHtml(w) + '</div>';
      }
      html += '</div>';
    }

    html += '<div class="reco-risk">' +
      '<div class="risk-item"><span>建议买入价</span><strong>' + formatPrice(r.buyPrice) + '</strong></div>' +
      '<div class="risk-item"><span>止损价</span><strong style="color:#f85149">' + formatPrice(r.stopLoss) + '</strong></div>' +
      '<div class="risk-item"><span>止盈价</span><strong style="color:#3fb950">' + formatPrice(r.takeProfit) + '</strong></div>' +
      '</div>';

    html += '<div class="ai-disclaimer">以上分析由AI生成，仅供参考，不构成投资建议</div>';
    html += '</div>';

    detail.innerHTML = html;
  }

  _factorBar(label, score, text) {
    const pct = Math.round(score * 100);
    return '<div class="ai-factor">' +
      '<div class="ai-factor-header"><span>' + label + '</span><span>' + pct + '分</span></div>' +
      '<div class="factor-bar"><div class="factor-fill" style="width:' + pct + '%;background:' + this._scoreColor(score) + ';"></div></div>' +
      '<div class="ai-factor-text">' + escapeHtml(text || '') + '</div>' +
      '</div>';
  }

  _scoreColor(s) {
    if (s >= 0.7) return '#3fb950';
    if (s >= 0.4) return '#d29922';
    return '#f85149';
  }

  _actionClass(a) {
    switch (a) {
      case 'BUY': return 'action-buy';
      case 'WATCH': return 'action-watch';
      case 'HOLD': return 'action-hold';
      case 'REDUCE': return 'action-reduce';
      case 'SELL': return 'action-sell';
      default: return '';
    }
  }

  _actionLabel(a) {
    switch (a) {
      case 'BUY': return '买入';
      case 'WATCH': return '关注';
      case 'HOLD': return '持有';
      case 'REDUCE': return '减仓';
      case 'SELL': return '卖出';
      default: return a;
    }
  }
}
```

- [ ] **Step 2: Add AI analysis API methods to api.js**

Read `web/js/api.js`. Add before the closing `}` of the class:

```javascript
  async aiAnalyze(symbol, name, price) {
    return this.post('/api/ai/analyze', { symbol, name, price });
  }

  async getAIAnalysis(symbol) {
    return this.get('/api/ai/analysis/' + symbol);
  }
```

- [ ] **Step 3: Wire into app.js**

Read `web/js/app.js`. Add after `let recoComp` declaration:

```javascript
let aiAnalysisComp;
```

Add after `recoComp` initialization in `init()`:

```javascript
  aiAnalysisComp = new AIAnalysisComponent(api);
```

- [ ] **Step 4: Add AI analysis button to recommendation cards**

Read `web/js/recommendation.js`. In the `_renderList` method, add an [AI分析] button to each recommendation card. After the `reco-card-footer` div closing tag, add:

```javascript
      html += '<div class="reco-card-actions"><button class="btn btn-sm ai-analyze-btn" data-symbol="' + escapeHtml(item.symbol) + '" data-name="' + escapeHtml(item.name) + '" data-price="' + item.price + '">AI分析</button></div>';
```

Then bind click events for these buttons:

```javascript
    container.querySelectorAll('.ai-analyze-btn').forEach(btn => {
      btn.addEventListener('click', (e) => {
        e.stopPropagation();
        const symbol = btn.dataset.symbol;
        const name = btn.dataset.name;
        const price = parseFloat(btn.dataset.price);
        if (aiAnalysisComp) aiAnalysisComp.analyze(symbol, name, price);
      });
    });
```

- [ ] **Step 5: Load ai-analysis.js in index.html**

Read `web/index.html`. Add before the app.js script tag:

```html
  <script src="js/ai-analysis.js"></script>
```

- [ ] **Step 6: Add AI analysis CSS to style.css**

Read `web/css/style.css`. Append:

```css
/* AI Analysis */
.ai-result { padding: 4px 0; }
.ai-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 12px; }
.ai-badge { background: #1a2744; color: #58a6ff; padding: 2px 10px; border-radius: 4px; font-size: 12px; font-weight: 600; }
.ai-model { font-size: 11px; color: #484f58; }
.ai-score-row { display: flex; align-items: center; gap: 12px; margin: 8px 0; }
.ai-score-big { font-size: 36px; font-weight: 700; color: #e6edf3; }
.ai-confidence { font-size: 13px; color: #8b949e; }
.ai-summary { padding: 12px; background: #0d1117; border-radius: 6px; margin: 12px 0; font-size: 14px; line-height: 1.6; }
.ai-factors { margin: 12px 0; }
.ai-factor { margin-bottom: 12px; }
.ai-factor-header { display: flex; justify-content: space-between; font-size: 13px; margin-bottom: 4px; }
.ai-factor-header span:first-child { color: #e6edf3; font-weight: 500; }
.ai-factor-text { font-size: 12px; color: #8b949e; margin-top: 4px; line-height: 1.5; }
.ai-risks { margin: 12px 0; }
.ai-risks h4 { font-size: 13px; color: #f85149; margin-bottom: 6px; }
.ai-risk-item { padding: 4px 0; font-size: 13px; color: #d29922; border-bottom: 1px solid #21262d; }
.ai-disclaimer { font-size: 11px; color: #484f58; text-align: center; margin-top: 12px; padding-top: 8px; border-top: 1px solid #21262d; }

.ai-loading { text-align: center; padding: 40px 20px; }
.ai-loading-spinner { width: 40px; height: 40px; border: 3px solid #30363d; border-top-color: #58a6ff; border-radius: 50%; animation: ai-spin 1s linear infinite; margin: 0 auto 16px; }
@keyframes ai-spin { to { transform: rotate(360deg); } }
.ai-loading-text { font-size: 14px; color: #e6edf3; margin-bottom: 12px; }
.ai-loading-steps { font-size: 12px; color: #8b949e; line-height: 1.8; }
.ai-loading-steps div { animation: ai-fade 1.5s ease-in-out infinite; }
.ai-loading-steps div:nth-child(2) { animation-delay: 0.5s; }
.ai-loading-steps div:nth-child(3) { animation-delay: 1s; }
@keyframes ai-fade { 0%, 100% { opacity: 0.4; } 50% { opacity: 1; } }

.reco-card-actions { margin-top: 8px; }
.ai-analyze-btn { background: #1a2744; border-color: #1f6feb; color: #58a6ff; font-size: 11px; padding: 2px 8px; }
.ai-analyze-btn:hover { background: #1f6feb; color: #fff; }
```

- [ ] **Step 7: Build backend to verify no breaking changes**

```bash
go build ./... 2>&1 && echo "BUILD OK"
```

Expected: BUILD OK.

- [ ] **Step 8: Commit all frontend changes**

```bash
git add web/js/ai-analysis.js web/js/api.js web/js/app.js web/js/recommendation.js web/index.html web/css/style.css
git commit -m "feat: add AI analysis frontend panel with loading/cached/failure states"
```

---

### Task 6: Final verification

- [ ] **Step 1: Full build + test + vet**

```bash
go build ./... 2>&1 && echo "BUILD OK" && go test ./... 2>&1 && echo "TESTS OK" && go vet ./... 2>&1 && echo "VET OK"
```

Expected: BUILD OK, TESTS OK, VET OK.
