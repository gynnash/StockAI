package advisor

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/black-eleven/stock-monitor/internal/akshare"
	"github.com/black-eleven/stock-monitor/internal/indicator"
	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/qos"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/black-eleven/stock-monitor/internal/tushare"
)

// ReasoningTrace holds the step-by-step reasoning evidence from CoT analysis.
type ReasoningTrace struct {
	TechnicalEvidence   []string `json:"technicalEvidence"`
	FundamentalEvidence []string `json:"fundamentalEvidence"`
	SelfCritique        []string `json:"selfCritique"`
	Contradictions      []string `json:"contradictions"`
	KeyDrivers          []string `json:"keyDrivers"`
}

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
	ReasoningTrace     *ReasoningTrace `json:"reasoningTrace,omitempty"`
}

const stockAnalysisPrompt = `你是一位资深A股量化分析师。请按照以下三步思维链进行严格分析，每一步都必须给出具体的数据支撑。

## 步骤1：独立维度分析

### 技术面分析
从技术面数据JSON中提取具体数值作为证据：
- 均线关系：当前价格与MA5/MA20的位置关系，排列形态（多头/空头/交叉）
- 动能指标：RSI数值及所处区间（超买>70 / 超卖<30 / 中性）
- 买卖信号：已触发的买入/卖出信号列表
- 综合技术面评分（0-1）

### 基本面分析
从基本面数据JSON中提取具体数值作为证据：
- 盈利能力：ROE、毛利率、净利增速的具体数值及行业对比判断
- 估值水平：PE_TTM、PB_LF、PS_TTM的具体数值及估值高低判断
- 成长性：营收增速、利润增速的数值及趋势判断
- 偿债能力：负债率、流动比率
- 综合基本面评分（0-1）

### 消息面分析
结合训练数据中的知识判断：
- 近期是否有重大公告或事件
- 行业政策面是利好还是利空
- 市场情绪偏向
- 综合消息面评分（0-1，如果信息不足则取0.5中性）

## 步骤2：自我质疑与交叉验证

必须回答以下问题：
1. 技术面和基本面给出的信号是否一致？如果不一致，哪个维度更可信？为什么？
2. 是否存在被忽略的反向证据？（例如：技术面看多但RSI已经超买；基本面优质但估值偏高）
3. 当前分析中最薄弱的环节是什么？这如何影响置信度？
4. 如果我的判断是错的，最可能的错误原因是什么？
5. 基于以上质疑，是否需要上调或下调任何维度的评分？

## 步骤3：修正后综合输出

综合步骤1的证据和步骤2的质疑修正，给出最终判断。

## 输出JSON格式（不要markdown代码块，只输出纯JSON）
{
  "action": "BUY",
  "score": 0.78,
  "confidence": 0.71,
  "technicalScore": 0.82,
  "fundamentalScore": 0.75,
  "newsScore": 0.65,
  "summary": "一句话给出最终判断和核心理由",
  "technicalAnalysis": "技术面分析结论(50-80字)",
  "fundamentalAnalysis": "基本面分析结论(50-80字)",
  "newsAnalysis": "消息面分析结论(50-80字)",
  "riskWarnings": ["具体风险1", "具体风险2", "具体风险3"],
  "buyPrice": 1680.00,
  "stopLoss": 1580.00,
  "takeProfit": 1950.00,
  "reasoningTrace": {
    "technicalEvidence": ["均线证据1", "动能证据2"],
    "fundamentalEvidence": ["盈利能力证据1", "估值证据2"],
    "selfCritique": ["自我质疑1", "修正说明2"],
    "contradictions": ["发现的矛盾信号"],
    "keyDrivers": ["最终决策最关键的因素1", "因素2"]
  }
}

## 关键原则
- 每一步评分必须有数据支撑，禁止拍脑袋打分
- 步骤2的自我质疑必须真实，不能走过场
- 如果数据不足，在相应维度明确标注并降低该维度权重
- 置信度必须反映自我质疑中发现的问题
- reasoningTrace中的evidence必须引用数据中的具体数值

只输出JSON，不要其他内容。`

// StockAnalyst performs on-demand AI analysis of a single stock.
type StockAnalyst struct {
	tushareCli *tushare.Client
	qosCli     *qos.QosClient
	akshareCli *akshare.Client
	cacheRepo  *repo.AIAnalysisCacheRepo
	configRepo *repo.AdvisorConfigRepo
}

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
	newsData := a.gatherNews(symbol)
	dataSnapshot := fmt.Sprintf("%s:%s:%s:%.2f", fundamentalData, technicalData, newsData, currentPrice)

	// Build prompt
	prompt := a.buildPrompt(symbol, name, currentPrice, fundamentalData, technicalData, newsData)

	provider := a.loadProvider()
	messages := []Message{
		{Role: "system", Content: stockAnalysisPrompt},
		{Role: "user", Content: prompt},
	}

	// Call LLM with 4000 max tokens
	response, err := provider.ChatFull(messages, 4000, 0.3)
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
		return `{"status":"无基本面数据源"}`
	}
	tsCode := toTushareCode(symbol)
	result := map[string]any{}

	// 1. Stock basic info (industry, list date, HS300)
	if data, err := a.tushareCli.StockBasic(""); err == nil && data != nil && len(data.Items) > 0 {
		items := tushare.MapItems(data)
		for _, item := range items {
			if strVal(item, "ts_code") == tsCode {
				result["industry"] = strVal(item, "industry")
				result["listDate"] = strVal(item, "list_date")
				result["isHS300"] = strVal(item, "is_hs")
				break
			}
		}
	}

	// 2. Financial indicators (latest 4 periods for trend analysis)
	if data, err := a.tushareCli.FinaIndicator(tsCode, "", ""); err == nil && data != nil && len(data.Items) > 0 {
		items := tushare.MapItems(data)
		limit := 4
		if len(items) < limit {
			limit = len(items)
		}
		latest := items[0]
		result["roe"] = floatVal(latest, "roe")
		result["grossMargin"] = floatVal(latest, "grossprofit_margin")
		result["netMargin"] = floatVal(latest, "netprofit_margin")
		result["debtRatio"] = floatVal(latest, "debt_to_assets")
		result["currentRatio"] = floatVal(latest, "current_ratio")
		result["pe_ttm"] = floatVal(latest, "pe_ttm")
		result["pb_lf"] = floatVal(latest, "pb_lf")
		result["ps_ttm"] = floatVal(latest, "ps_ttm")
		result["totalMv"] = floatVal(latest, "total_mv")
		result["eps"] = floatVal(latest, "eps")
		result["bps"] = floatVal(latest, "bps")

		trends := map[string][]float64{}
		for i := 0; i < limit; i++ {
			trends["roeTrend"] = append(trends["roeTrend"], floatVal(items[i], "roe"))
			trends["revenueYoYTrend"] = append(trends["revenueYoYTrend"], floatVal(items[i], "revenue_yoy"))
			trends["profitYoYTrend"] = append(trends["profitYoYTrend"], floatVal(items[i], "netprofit_yoy"))
		}
		result["trends"] = trends
	}

	// 3. Income statement (latest 4 periods)
	if data, err := a.tushareCli.Income(tsCode, "", ""); err == nil && data != nil && len(data.Items) > 0 {
		items := tushare.MapItems(data)
		limit := 4
		if len(items) < limit {
			limit = len(items)
		}
		result["revenue"] = floatVal(items[0], "revenue")
		result["netIncome"] = floatVal(items[0], "n_income")
		revTrend := []float64{}
		for i := 0; i < limit; i++ {
			revTrend = append(revTrend, floatVal(items[i], "revenue"))
		}
		result["revenueTrend"] = revTrend
	}

	// 4. Balance sheet (latest)
	if data, err := a.tushareCli.BalanceSheet(tsCode, "", ""); err == nil && data != nil && len(data.Items) > 0 {
		items := tushare.MapItems(data)
		latest := items[0]
		result["totalAssets"] = floatVal(latest, "total_assets")
		result["totalLiab"] = floatVal(latest, "total_liab")
		result["totalEquity"] = floatVal(latest, "total_hldr_eqy_inc_min_int")
		result["assetLiabilityRatio"] = 0.0
		if result["totalAssets"].(float64) > 0 {
			result["assetLiabilityRatio"] = result["totalLiab"].(float64) / result["totalAssets"].(float64)
		}
	}

	// 5. Cash flow (latest)
	if data, err := a.tushareCli.CashFlow(tsCode, "", ""); err == nil && data != nil && len(data.Items) > 0 {
		items := tushare.MapItems(data)
		latest := items[0]
		result["operatingCF"] = floatVal(latest, "n_cashflow_act")
		result["investingCF"] = floatVal(latest, "n_cashflow_inv_act")
		result["financingCF"] = floatVal(latest, "n_cashflow_fin_act")
		result["freeCF"] = floatVal(latest, "c_fr_sale_sg")
	}

	// 6. Top 10 shareholders
	if data, err := a.tushareCli.Top10Holders(tsCode, ""); err == nil && data != nil && len(data.Items) > 0 {
		items := tushare.MapItems(data)
		totalRatio := 0.0
		holders := []map[string]any{}
		for i, item := range items {
			if i >= 10 {
				break
			}
			ratio := floatVal(item, "hold_ratio")
			totalRatio += ratio
			holders = append(holders, map[string]any{
				"name":  strVal(item, "holder_name"),
				"ratio": ratio,
			})
		}
		result["top10Concentration"] = totalRatio
		result["topHolders"] = holders
	}

	// 7. Price limits
	if data, err := a.tushareCli.StkLimit(tsCode, time.Now().Format("20060102"), time.Now().Format("20060102")); err == nil && data != nil && len(data.Items) > 0 {
		items := tushare.MapItems(data)
		result["upLimit"] = floatVal(items[0], "up_limit")
		result["downLimit"] = floatVal(items[0], "down_limit")
	}

	b, _ := json.Marshal(result)
	return string(b)
}

func (a *StockAnalyst) gatherTechnical(symbol string) string {
	if a.qosCli == nil {
		return `{"status":"无技术面数据源"}`
	}
	raw, err := a.qosCli.FetchHistoryKlineCached(symbol, 240, 80)
	if err != nil || len(raw) == 0 {
		return `{"status":"K线数据获取失败"}`
	}
	bars := parseKlineBarsFromRaw(raw)
	if len(bars) < 20 {
		return `{"status":"K线数据不足（需至少20根）"}`
	}
	indicator.SortBarsByTime(bars)
	last := len(bars) - 1

	ma5 := indicator.MA(bars, 5)
	ma20 := indicator.MA(bars, 20)
	ma60 := indicator.MA(bars, 60)
	rsiVals := indicator.RSI(bars, 14)

	macdRes := indicator.MACD(bars, 12, 26, 9)
	macdDIF, macdDEA, macdHist, macdPrevHist := 0.0, 0.0, 0.0, 0.0
	if macdRes != nil && last >= 0 {
		macdDIF = macdRes.DIF[last]
		macdDEA = macdRes.DEA[last]
		macdHist = macdRes.MACD[last]
		if last >= 1 {
			macdPrevHist = macdRes.MACD[last-1]
		}
	}

	avgVol5, avgVol20 := 0.0, 0.0
	for i := last; i >= last-4 && i >= 0; i-- {
		avgVol5 += bars[i].V * bars[i].Cl
	}
	avgVol5 /= 5
	for i := last; i >= last-19 && i >= 0; i-- {
		avgVol20 += bars[i].V * bars[i].Cl
	}
	avgVol20 /= 20
	curVol := bars[last].V * bars[last].Cl
	volRatio := 0.0
	if avgVol20 > 0 {
		volRatio = curVol / avgVol20
	}

	upVol, upDays, downVol, downDays := 0.0, 0, 0.0, 0
	for i := last; i >= last-4 && i >= 0; i-- {
		if bars[i].Cl >= bars[i].O {
			upVol += bars[i].V * bars[i].Cl
			upDays++
		} else {
			downVol += bars[i].V * bars[i].Cl
			downDays++
		}
	}

	volatility := 0.0
	for i := last; i > last-10 && i >= 0; i-- {
		volatility += math.Abs(bars[i].Cl-bars[i].O) / bars[i].O
	}
	volatility /= 10

	support, resistance := bars[last].L, bars[last].H
	for i := last; i >= last-19 && i >= 0; i-- {
		if bars[i].L < support {
			support = bars[i].L
		}
		if bars[i].H > resistance {
			resistance = bars[i].H
		}
	}

	buyResult := indicator.EvaluateBuySignals(bars)
	sellResult := indicator.EvaluateSellSignals(bars)

	techSummary := map[string]any{
		"price":       bars[last].Cl,
		"open":        bars[last].O,
		"high":        bars[last].H,
		"low":         bars[last].L,
		"ma5":         lastOrZero(ma5),
		"ma20":        lastOrZero(ma20),
		"ma60":        lastOrZero(ma60),
		"maAlignment": describeMAAlignment(ma5, ma20, ma60, last),
		"rsi14":       lastOrZero(rsiVals),
		"rsiZone":     describeRSIZone(lastOrZero(rsiVals)),
		"macd": map[string]any{
			"dif":      macdDIF,
			"dea":      macdDEA,
			"hist":     macdHist,
			"prevHist": macdPrevHist,
			"status":   describeMACDStatus(macdDIF, macdDEA),
		},
		"volume": map[string]any{
			"currentTurnover": curVol,
			"avgVol5":         avgVol5,
			"avgVol20":        avgVol20,
			"volRatio":        volRatio,
			"upDownRatio":     describeVolumeRatio(upVol, upDays, downVol, downDays),
		},
		"volatility":  volatility,
		"support":     support,
		"resistance":  resistance,
		"buyScore":    signalPct(buyResult),
		"sellScore":   signalPct(sellResult),
		"buySignals":  triggeredNames(buyResult),
		"sellSignals": triggeredNames(sellResult),
	}
	b, _ := json.Marshal(techSummary)
	return string(b)
}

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
		if len(ann) < limit {
			limit = len(ann)
		}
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

func (a *StockAnalyst) buildPrompt(symbol, name string, price float64, fundamental, technical, news string) string {
	return fmt.Sprintf(
		"股票代码: %s\n股票名称: %s\n当前价格: %.2f\n\n基本面数据(JSON):\n%s\n\n技术面数据(JSON):\n%s\n\n消息面数据(JSON):\n%s\n\n请根据以上数据进行分析，输出JSON。",
		symbol, name, price, fundamental, technical, news,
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

func describeMAAlignment(ma5, ma20, ma60 []float64, last int) string {
	if last < 0 || ma5[last] == 0 || ma20[last] == 0 || ma60[last] == 0 {
		return "数据不足"
	}
	if ma5[last] > ma20[last] && ma20[last] > ma60[last] {
		return "多头排列(MA5>MA20>MA60)"
	}
	if ma5[last] < ma20[last] && ma20[last] < ma60[last] {
		return "空头排列(MA5<MA20<MA60)"
	}
	return "交叉/震荡"
}

func describeRSIZone(rsi float64) string {
	switch {
	case rsi > 80:
		return "极度超买"
	case rsi > 70:
		return "超买"
	case rsi < 20:
		return "极度超卖"
	case rsi < 30:
		return "超卖"
	default:
		return "中性"
	}
}

func describeMACDStatus(dif, dea float64) string {
	if dif > dea {
		return "多头(DIF>DEA)"
	}
	return "空头(DIF<DEA)"
}

func describeVolumeRatio(upVol float64, upDays int, downVol float64, downDays int) string {
	if upDays == 0 || downDays == 0 {
		return "数据不足"
	}
	avgUp := upVol / float64(upDays)
	avgDown := downVol / float64(downDays)
	if avgUp > avgDown*1.2 {
		return "上涨放量"
	}
	if avgDown > avgUp*1.2 {
		return "下跌放量"
	}
	return "量价均衡"
}

func strVal(item map[string]any, key string) string {
	if item == nil {
		return ""
	}
	v, ok := item[key]
	if !ok || v == nil {
		return ""
	}
	switch s := v.(type) {
	case string:
		return s
	default:
		return fmt.Sprintf("%v", s)
	}
}

func floatVal(item map[string]any, key string) float64 {
	if item == nil {
		return 0
	}
	v, ok := item[key]
	if !ok || v == nil {
		return 0
	}
	switch f := v.(type) {
	case float64:
		return f
	case string:
		var val float64
		json.Unmarshal([]byte(f), &val)
		return val
	case json.Number:
		val, _ := f.Float64()
		return val
	default:
		return 0
	}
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
