package engine

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sort"

	"github.com/black-eleven/stock-monitor/internal/indicator"
	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/qos"
)

// RecommendEngine generates stock recommendations using multi-strategy analysis.
type RecommendEngine struct {
	qosClient *qos.QosClient
}

func NewRecommendEngine(qosClient *qos.QosClient) *RecommendEngine {
	return &RecommendEngine{qosClient: qosClient}
}

var ktMap = map[string]int{
	"1m": 1, "5m": 5, "15m": 15, "30m": 30, "60m": 60,
	"1d": 240, "1w": 360, "1M": 480,
}

// strategyWeights defines per-horizon weight configurations for the fusion formula.
// Each strategy decomposes the recommendation into: trend, momentum, volume, risk.
type strategyWeights struct {
	Trend    float64 // MA alignment, price vs key MAs
	Momentum float64 // RSI, MACD, divergence signals
	Volume   float64 // Volume price confirmation, breakout
	Risk     float64 // Volatility, overbought/oversold extremes
}

var strategies = map[string]strategyWeights{
	"short": {Trend: 0.25, Momentum: 0.40, Volume: 0.25, Risk: 0.10},
	"mid":   {Trend: 0.35, Momentum: 0.30, Volume: 0.15, Risk: 0.20},
	"long":  {Trend: 0.50, Momentum: 0.20, Volume: 0.10, Risk: 0.20},
}

// actionThresholds defines score ranges per action per horizon.
var actionThresholds = map[string]struct{ Buy, Watch, Reduce float64 }{
	"short": {Buy: 0.30, Watch: 0.10, Reduce: -0.10},
	"mid":   {Buy: 0.25, Watch: 0.08, Reduce: -0.10},
	"long":  {Buy: 0.20, Watch: 0.05, Reduce: -0.10},
}

// Analyze generates a recommendation for a single stock using multi-strategy scoring.
func (e *RecommendEngine) Analyze(symbol, name, interval string) (*model.RecommendationRecord, error) {
	kt, ok := ktMap[interval]
	if !ok {
		kt = 240
	}

	raw, err := e.qosClient.FetchHistoryKlineCached(symbol, kt, 100)
	if err != nil {
		return nil, fmt.Errorf("fetch kline: %w", err)
	}

	bars, err := parseKlineBars(raw)
	if err != nil {
		return nil, fmt.Errorf("parse kline: %w", err)
	}
	if len(bars) < 30 {
		return nil, fmt.Errorf("insufficient data: %d bars", len(bars))
	}

	indicator.SortBarsByTime(bars)

	horizon := horizonFromInterval(interval)
	sw := strategies[horizon]

	// Compute all sub-scores
	trendScore, trendReasons := evaluateTrend(bars, horizon)
	momentumScore, momentumReasons := evaluateMomentum(bars)
	volumeScore, volumeReasons := evaluateVolume(bars)
	riskScore, riskWarnings := evaluateRisk(bars, horizon)

	// Weighted fusion
	rawScore := sw.Trend*trendScore + sw.Momentum*momentumScore + sw.Volume*volumeScore - sw.Risk*riskScore
	score := math.Round(rawScore*10000) / 10000

	// Determine action
	action := determineAction(score, horizon)

	// Collect triggered buy/sell signals for detailed reference
	buyResult := indicator.EvaluateBuySignals(bars)
	sellResult := indicator.EvaluateSellSignals(bars)
	buyPct := 0.0
	sellPct := 0.0
	if buyResult != nil {
		buyPct = buyResult.Score / buyResult.MaxScore
	}
	if sellResult != nil {
		sellPct = sellResult.Score / sellResult.MaxScore
	}

	// Build explanations — strategy-oriented natural language reasons
	explanations := buildExplanations(action, horizon, trendReasons, momentumReasons, volumeReasons, riskWarnings, trendScore, momentumScore, volumeScore, riskScore)

	// Risk control: stop-loss and take-profit based on volatility and horizon
	latestPrice := bars[len(bars)-1].Cl
	volatility := calcVolatility(bars)
	stopLoss, takeProfit := calcRiskLevels(latestPrice, volatility, action, horizon)

	buyRefs := triggeredSignals(buyResult)
	sellRefs := triggeredSignals(sellResult)

	return &model.RecommendationRecord{
		Symbol:       symbol,
		Name:         name,
		Horizon:      horizon,
		Action:       action,
		Score:        score,
		BuyScore:     math.Round(buyPct*10000) / 10000,
		SellScore:    math.Round(sellPct*10000) / 10000,
		Confidence:   calcConfidence(trendScore, momentumScore, volumeScore, riskScore),
		Price:        math.Round(latestPrice*100) / 100,
		StopLoss:     math.Round(stopLoss*100) / 100,
		TakeProfit:   math.Round(takeProfit*100) / 100,
		Explanations: explanations,
		BuySignals:   buyRefs,
		SellSignals:  sellRefs,
	}, nil
}

// WatchlistItem is a simple stock reference for the engine.
type WatchlistItem struct {
	Symbol string
	Name   string
}

// AnalyzeWatchlist generates recommendations for all stocks in the watchlist.
func (e *RecommendEngine) AnalyzeWatchlist(watchlist []WatchlistItem, interval string) []*model.RecommendationRecord {
	results := make([]*model.RecommendationRecord, 0)
	for _, w := range watchlist {
		rec, err := e.Analyze(w.Symbol, w.Name, interval)
		if err != nil {
			log.Printf("[Recommend] %s (%s): %v", w.Symbol, w.Name, err)
			continue
		}
		results = append(results, rec)
	}
	// Sort by score descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
	return results
}

// ---- Sub-strategy evaluators ----

// evaluateTrend scores trend strength: MA alignment, price position vs key MAs.
func evaluateTrend(bars []model.KlineBar, horizon string) (float64, []string) {
	ma5 := indicator.MA(bars, 5)
	ma20 := indicator.MA(bars, 20)
	ma60 := indicator.MA(bars, 60)
	last := len(bars) - 1

	if ma5[last] == 0 || ma20[last] == 0 || ma60[last] == 0 {
		return 0.5, []string{"均线数据不足，趋势评分中性"}
	}

	price := bars[last].Cl
	var reasons []string
	score := 0.5 // neutral base

	// Bullish alignment: MA5 > MA20 > MA60
	if ma5[last] > ma20[last] && ma20[last] > ma60[last] {
		score += 0.25
		reasons = append(reasons, "均线多头排列（MA5>MA20>MA60），处于上升趋势")
	} else if ma5[last] < ma20[last] && ma20[last] < ma60[last] {
		score -= 0.25
		reasons = append(reasons, "均线空头排列（MA5<MA20<MA60），处于下降趋势")
	}

	// Price vs MA20
	if price > ma20[last] {
		score += 0.10
		reasons = append(reasons, fmt.Sprintf("股价%.2f站稳MA20（%.2f），中短期趋势偏多", price, ma20[last]))
	} else {
		score -= 0.10
		reasons = append(reasons, fmt.Sprintf("股价%.2f位于MA20（%.2f）下方，中短期趋势偏空", price, ma20[last]))
	}

	// Price vs MA60 (more important for mid/long term)
	if horizon == "long" {
		if price > ma60[last] {
			score += 0.10
		} else {
			score -= 0.10
		}
	}

	// MA5-MA20 golden/dead cross detection
	if last >= 1 && ma5[last-1] != 0 && ma20[last-1] != 0 {
		if ma5[last-1] <= ma20[last-1] && ma5[last] > ma20[last] {
			score += 0.15
			reasons = append(reasons, "MA5上穿MA20形成金叉，短线趋势转强")
		} else if ma5[last-1] >= ma20[last-1] && ma5[last] < ma20[last] {
			score -= 0.15
			reasons = append(reasons, "MA5下穿MA20形成死叉，短线趋势转弱")
		}
	}

	return clamp(score), reasons
}

// evaluateMomentum scores momentum: RSI position, MACD state, divergences.
func evaluateMomentum(bars []model.KlineBar) (float64, []string) {
	rsi := indicator.RSI(bars, 14)
	macdRes := indicator.MACD(bars, 12, 26, 9)
	last := len(bars) - 1

	var reasons []string
	score := 0.5

	if rsi[last] == 0 {
		return 0.5, []string{"RSI数据不足"}
	}

	rsiVal := rsi[last]
	switch {
	case rsiVal < 25:
		score += 0.20
		reasons = append(reasons, fmt.Sprintf("RSI=%.1f处于深度超卖区域，反弹概率较高", rsiVal))
	case rsiVal < 35:
		score += 0.10
		reasons = append(reasons, fmt.Sprintf("RSI=%.1f处于超卖区域，存在反弹动能", rsiVal))
	case rsiVal > 75:
		score -= 0.20
		reasons = append(reasons, fmt.Sprintf("RSI=%.1f处于深度超买区域，回调风险较大", rsiVal))
	case rsiVal > 65:
		score -= 0.10
		reasons = append(reasons, fmt.Sprintf("RSI=%.1f偏高，短期上行动能趋弱", rsiVal))
	default:
		reasons = append(reasons, fmt.Sprintf("RSI=%.1f处于中性区间", rsiVal))
	}

	// MACD state
	if macdRes != nil && last >= 1 {
		dif := macdRes.DIF[last]
		dea := macdRes.DEA[last]
		prevDIF := macdRes.DIF[last-1]
		prevDEA := macdRes.DEA[last-1]

		if prevDIF <= prevDEA && dif > dea {
			score += 0.15
			reasons = append(reasons, "MACD金叉形成，动能由空转多")
		} else if prevDIF >= prevDEA && dif < dea {
			score -= 0.15
			reasons = append(reasons, "MACD死叉形成，动能由多转空")
		} else if dif > dea {
			score += 0.05
			reasons = append(reasons, "MACD处于多头区域，动能偏多")
		} else {
			score -= 0.05
			reasons = append(reasons, "MACD处于空头区域，动能偏空")
		}

		// MACD histogram direction
		if last >= 4 {
			prevHist := macdRes.MACD[last-4]
			currHist := macdRes.MACD[last]
			if currHist > prevHist && currHist < 0 {
				reasons = append(reasons, "MACD绿柱缩短，空头力量衰减")
			} else if currHist < prevHist && currHist > 0 {
				reasons = append(reasons, "MACD红柱缩短，多头力量衰减")
			}
		}
	}

	// Divergence detection
	hadDiv := false
	for i := 0; i < len(bars); i++ {
		for j := i + 1; j < len(bars); j++ {
			if bars[j].H > bars[i].H && rsi[j] < rsi[i] && j-i >= 5 {
				score -= 0.20
				reasons = append(reasons, "RSI顶背离：股价创新高但RSI未确认，顶部信号")
				hadDiv = true
				break
			}
			if bars[j].L < bars[i].L && rsi[j] > rsi[i] && j-i >= 5 {
				score += 0.20
				reasons = append(reasons, "RSI底背离：股价创新低但RSI拒绝下跌，底部信号")
				hadDiv = true
				break
			}
		}
		if hadDiv {
			break
		}
	}

	return clamp(score), reasons
}

// evaluateVolume scores volume characteristics: volume-price relationship, breakout.
func evaluateVolume(bars []model.KlineBar) (float64, []string) {
	last := len(bars) - 1
	var reasons []string
	score := 0.5

	if len(bars) < 6 {
		return 0.5, []string{"成交量数据不足"}
	}

	// Average volume over last 5 and 20 bars
	sum5, sum20 := 0.0, 0.0
	for i := last; i >= last-4 && i >= 0; i-- {
		sum5 += bars[i].V * bars[i].Cl
	}
	for i := last; i >= last-19 && i >= 0; i-- {
		sum20 += bars[i].V * bars[i].Cl
	}
	avgVol5 := sum5 / 5
	avgVol20 := sum20 / 20
	curVol := bars[last].V * bars[last].Cl

	priceChange := bars[last].Cl - bars[last].O
	isUpDay := priceChange >= 0

	// Volume breakout detection
	if curVol > avgVol20*1.5 && isUpDay {
		score += 0.20
		reasons = append(reasons, fmt.Sprintf("放量上涨：当日成交额是20日均量的%.1f倍，主力资金进场迹象", curVol/avgVol20))
	} else if curVol > avgVol20*1.5 && !isUpDay {
		score -= 0.20
		reasons = append(reasons, fmt.Sprintf("放量下跌：当日成交额是20日均量的%.1f倍，恐慌盘涌出", curVol/avgVol20))
	}

	// Volume trend: 5-day vs 20-day
	if avgVol5 > avgVol20*1.1 {
		reasons = append(reasons, "近5日均量高于20日均量，市场活跃度提升")
	} else if avgVol5 < avgVol20*0.8 {
		reasons = append(reasons, "近5日均量低于20日均量，交投清淡")
	}

	// Up/down volume comparison over last 5 days
	upVol, upDays := 0.0, 0
	downVol, downDays := 0.0, 0
	for i := last; i >= last-4 && i >= 0; i-- {
		if bars[i].Cl >= bars[i].O {
			upVol += bars[i].V * bars[i].Cl
			upDays++
		} else {
			downVol += bars[i].V * bars[i].Cl
			downDays++
		}
	}
	if upDays > 0 && downDays > 0 {
		avgUpVol := upVol / float64(upDays)
		avgDownVol := downVol / float64(downDays)
		if avgUpVol > avgDownVol*1.2 {
			score += 0.10
			reasons = append(reasons, "近5日上涨放量、下跌缩量，量价配合良好")
		} else if avgDownVol > avgUpVol*1.2 {
			score -= 0.10
			reasons = append(reasons, "近5日下跌放量、上涨缩量，量价背离")
		}
	}

	return clamp(score), reasons
}

// evaluateRisk identifies risk factors and returns a penalty score (0 = no risk, 1 = extreme risk).
func evaluateRisk(bars []model.KlineBar, horizon string) (float64, []string) {
	last := len(bars) - 1
	var warnings []string
	penalty := 0.0

	rsi := indicator.RSI(bars, 14)
	if rsi[last] > 80 {
		penalty += 0.30
		warnings = append(warnings, "RSI极度超买（>80），追高风险极大")
	} else if rsi[last] > 70 {
		penalty += 0.15
		warnings = append(warnings, "RSI超买（>70），短期注意回调")
	} else if rsi[last] < 15 {
		penalty += 0.15
		warnings = append(warnings, "RSI极度超卖（<15），可能存在基本面风险")
	}

	// Recent volatility check
	vol := calcVolatility(bars)
	if vol > 0.05 {
		penalty += 0.20
		warnings = append(warnings, fmt.Sprintf("近期波动率%.1f%%偏高，风险较大", vol*100))
	}

	// Gap risk: check for consecutive large moves
	consecutiveDown := 0
	for i := last; i >= last-4 && i > 0; i-- {
		pct := (bars[i].Cl - bars[i].O) / bars[i].O
		if pct < -0.03 {
			consecutiveDown++
		}
	}
	if consecutiveDown >= 3 {
		penalty += 0.20
		warnings = append(warnings, "连续多日下跌，存在恐慌性抛售风险")
	}

	if len(warnings) == 0 {
		warnings = append(warnings, "未检测到显著风险信号")
	}

	return math.Min(penalty, 0.8), warnings
}

// ---- Helpers ----

func horizonFromInterval(interval string) string {
	switch interval {
	case "5m", "15m", "30m", "60m":
		return "short"
	case "1d":
		return "mid"
	case "1w", "1M":
		return "long"
	default:
		return "mid"
	}
}

func determineAction(score float64, horizon string) string {
	th := actionThresholds[horizon]
	switch {
	case score >= th.Buy:
		return "BUY"
	case score >= th.Watch:
		return "WATCH"
	case score >= th.Reduce:
		return "HOLD"
	case score >= -0.30:
		return "REDUCE"
	default:
		return "SELL"
	}
}

func calcVolatility(bars []model.KlineBar) float64 {
	if len(bars) < 10 {
		return 0.02
	}
	sum := 0.0
	for i := len(bars) - 10; i < len(bars); i++ {
		pct := math.Abs(bars[i].Cl-bars[i].O) / bars[i].O
		sum += pct
	}
	return sum / 10
}

func calcRiskLevels(price, volatility float64, action, horizon string) (float64, float64) {
	// Horizon-based risk multiplier
	mult := 1.0
	switch horizon {
	case "short":
		mult = 0.7
	case "long":
		mult = 1.8
	}

	// ATR-based stop (approximate)
	stopPct := 0.05 + volatility*mult
	tpPct := stopPct * 2.5

	if action == "BUY" {
		stopPct *= 0.9
		tpPct *= 1.2
	} else if action == "SELL" || action == "REDUCE" {
		stopPct *= 0.7
		tpPct *= 0.8
	}

	return price * (1 - stopPct), price * (1 + tpPct)
}

func calcConfidence(trend, momentum, volume, risk float64) float64 {
	// Higher when trend/momentum agree and risk is low
	agreement := 1.0 - math.Abs(trend-momentum)
	riskFactor := 1.0 - risk
	conf := (agreement*0.6 + riskFactor*0.4)
	return math.Round(clamp(conf)*10000) / 10000
}

func buildExplanations(action, horizon string, trend, momentum, volume, risk []string,
	tScore, mScore, vScore, rScore float64) []string {

	var lines []string

	// Header: strategy summary
	horizonLabel := map[string]string{"short": "短线", "mid": "中线", "long": "长线"}[horizon]
	actionLabel := map[string]string{
		"BUY": "推荐买入", "WATCH": "建议关注", "HOLD": "建议持有",
		"REDUCE": "建议减仓", "SELL": "建议卖出",
	}[action]

	lines = append(lines, fmt.Sprintf("【%s策略】综合评分：%s", horizonLabel, actionLabel))

	// Category reasons
	addCategory := func(label string, score float64, reasons []string) {
		if len(reasons) > 0 {
			level := "偏强"
			if score < 0.4 {
				level = "偏弱"
			} else if score < 0.6 {
				level = "中性"
			}
			lines = append(lines, fmt.Sprintf("▸ %s（%s）：%s", label, level, reasons[0]))
			for _, r := range reasons[1:] {
				lines = append(lines, fmt.Sprintf("  · %s", r))
			}
		}
	}

	addCategory("趋势分析", tScore, trend)
	addCategory("动量分析", mScore, momentum)
	addCategory("量能分析", vScore, volume)
	if rScore > 0.1 {
		addCategory("风险提示", 1.0-rScore, risk)
	}

	return lines
}

func triggeredSignals(r *indicator.SignalResult) []model.SignalRef {
	if r == nil {
		return nil
	}
	var refs []model.SignalRef
	for _, s := range r.Signals {
		if s.Triggered {
			refs = append(refs, model.SignalRef{Key: s.Key, Name: s.Name, Weight: s.Weight})
		}
	}
	if refs == nil {
		refs = []model.SignalRef{}
	}
	return refs
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ---- Kline parsing ----

func parseKlineBars(raw []json.RawMessage) ([]model.KlineBar, error) {
	var bars []model.KlineBar
	for _, r := range raw {
		var item struct {
			K [][]any `json:"k"`
		}
		if err := json.Unmarshal(r, &item); err != nil {
			continue
		}
		for _, k := range item.K {
			if len(k) < 6 {
				continue
			}
			bar := model.KlineBar{
				Ts: toInt64(k[0]),
				O:  toFloat64(k[1]),
				Cl: toFloat64(k[2]),
				H:  toFloat64(k[3]),
				L:  toFloat64(k[4]),
				V:  toFloat64(k[5]),
			}
			bars = append(bars, bar)
		}
	}
	return bars, nil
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
