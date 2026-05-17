package advisor

import (
	"crypto/sha256"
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

## 输出JSON格式（不要markdown代码块，只输出纯JSON）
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
	tushareCli *tushare.Client
	qosCli     *qos.QosClient
	cacheRepo  *repo.AIAnalysisCacheRepo
	configRepo *repo.AdvisorConfigRepo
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
	modelName := cfg.Model
	if modelName == "" {
		modelName = "gpt-4o-mini"
	}
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	return NewOpenAIProvider(apiKey, modelName, baseURL)
}

// Analyze performs full AI analysis for a stock. Returns cached result if fresh.
func (a *StockAnalyst) Analyze(symbol, name string, currentPrice float64) (*AIAnalysisResult, error) {
	// Check cache first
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

	// Call LLM with 2000 max tokens
	response, err := provider.ChatFull(messages, 2000, 0.3)
	if err != nil {
		return nil, fmt.Errorf("LLM call: %w", err)
	}

	// Parse JSON response
	var result AIAnalysisResult
	if err := json.Unmarshal([]byte(response), &result); err != nil {
		// Try to extract JSON from markdown code blocks if LLM wrapped it
		cleaned := extractJSON(response)
		if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
			return nil, fmt.Errorf("parse AI response: %w (raw: %.200s)", err, response)
		}
	}

	// Cache result for 4 hours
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
		"buyScore":    signalPct(buyResult),
		"sellScore":   signalPct(sellResult),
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

// ---- helpers ----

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
		var item struct {
			K [][]any `json:"k"`
		}
		if json.Unmarshal(r, &item) != nil {
			continue
		}
		for _, k := range item.K {
			if len(k) < 6 {
				continue
			}
			bars = append(bars, model.KlineBar{
				Ts: toInt64(k[0]),
				O:  toFloat64(k[1]),
				Cl: toFloat64(k[2]),
				H:  toFloat64(k[3]),
				L:  toFloat64(k[4]),
				V:  toFloat64(k[5]),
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

func signalPct(r *indicator.SignalResult) float64 {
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
	case float64:
		return val
	case string:
		var f float64
		json.Unmarshal([]byte(val), &f)
		return f
	case json.Number:
		f, _ := val.Float64()
		return f
	}
	return 0
}

func toInt64(v any) int64 {
	switch val := v.(type) {
	case float64:
		return int64(val)
	case string:
		var f float64
		json.Unmarshal([]byte(val), &f)
		return int64(f)
	case json.Number:
		i, _ := val.Int64()
		return i
	}
	return 0
}
