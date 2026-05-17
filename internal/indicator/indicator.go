package indicator

import (
	"math"
	"sort"

	"github.com/black-eleven/stock-monitor/internal/model"
)

// MA computes simple moving average. Returns a slice aligned with bars (first period-1 entries are 0).
func MA(bars []model.KlineBar, period int) []float64 {
	if len(bars) < period {
		return nil
	}
	result := make([]float64, len(bars))
	sum := 0.0
	for i := 0; i < period-1; i++ {
		sum += bars[i].Cl
	}
	for i := period - 1; i < len(bars); i++ {
		sum += bars[i].Cl
		result[i] = sum / float64(period)
		sum -= bars[i-period+1].Cl
	}
	return result
}

// EMA computes exponential moving average.
func EMA(bars []model.KlineBar, period int) []float64 {
	if len(bars) == 0 {
		return nil
	}
	k := 2.0 / float64(period+1)
	result := make([]float64, len(bars))
	result[0] = bars[0].Cl
	for i := 1; i < len(bars); i++ {
		result[i] = (bars[i].Cl-result[i-1])*k + result[i-1]
	}
	return result
}

// EMAFromValues computes EMA from a float64 slice.
func EMAFromValues(values []float64, period int) []float64 {
	if len(values) == 0 {
		return nil
	}
	k := 2.0 / float64(period+1)
	result := make([]float64, len(values))
	result[0] = values[0]
	for i := 1; i < len(values); i++ {
		result[i] = (values[i]-result[i-1])*k + result[i-1]
	}
	return result
}

// RSI computes Relative Strength Index using Wilder smoothing.
// Returns a slice aligned with bars (first period entries are 0).
func RSI(bars []model.KlineBar, period int) []float64 {
	if len(bars) < period+1 {
		return nil
	}
	result := make([]float64, len(bars))
	gain, loss := 0.0, 0.0
	for i := 1; i <= period; i++ {
		diff := bars[i].Cl - bars[i-1].Cl
		if diff > 0 {
			gain += diff
		} else {
			loss -= diff
		}
	}
	avgGain := gain / float64(period)
	avgLoss := loss / float64(period)
	for i := period; i < len(bars); i++ {
		if i > period {
			diff := bars[i].Cl - bars[i-1].Cl
			var g, l float64
			if diff > 0 {
				g = diff
			} else {
				l = -diff
			}
			avgGain = (avgGain*float64(period-1) + g) / float64(period)
			avgLoss = (avgLoss*float64(period-1) + l) / float64(period)
		}
		if avgLoss == 0 {
			result[i] = 100
		} else {
			rs := avgGain / avgLoss
			result[i] = 100 - 100/(1+rs)
		}
	}
	return result
}

// MACDResult holds the MACD indicator lines.
type MACDResult struct {
	DIF  []float64
	DEA  []float64
	MACD []float64
}

// MACD computes the MACD indicator. Returns slices aligned with bars.
func MACD(bars []model.KlineBar, fast, slow, signal int) *MACDResult {
	if len(bars) < slow {
		return nil
	}
	emaFast := EMA(bars, fast)
	emaSlow := EMA(bars, slow)
	dif := make([]float64, len(bars))
	for i := 0; i < len(bars); i++ {
		dif[i] = emaFast[i] - emaSlow[i]
	}
	dea := EMAFromValues(dif, signal)
	macd := make([]float64, len(bars))
	for i := 0; i < len(dif); i++ {
		macd[i] = (dif[i] - dea[i]) * 2
	}
	return &MACDResult{DIF: dif, DEA: dea, MACD: macd}
}

// detectBearishDivergence checks if price made a higher high but the indicator made a lower high.
func detectBearishDivergence(bars []model.KlineBar, indicator []float64) bool {
	n := min(20, len(bars), len(indicator))
	if n < 2 {
		return false
	}
	recentBars := bars[len(bars)-n:]
	recentInd := indicator[len(indicator)-n:]

	maxHigh := -math.MaxFloat64
	maxHighIdx := -1
	for i, b := range recentBars {
		if b.H > maxHigh {
			maxHigh = b.H
			maxHighIdx = i
		}
	}
	maxInd := -math.MaxFloat64
	maxIndIdx := -1
	for i, v := range recentInd {
		if v > maxInd {
			maxInd = v
			maxIndIdx = i
		}
	}
	if maxHighIdx < 0 || maxIndIdx < 0 {
		return false
	}
	return maxHighIdx > maxIndIdx && recentInd[maxHighIdx] < maxInd
}

// detectBullishDivergence checks if price made a lower low but the indicator made a higher low.
func detectBullishDivergence(bars []model.KlineBar, indicator []float64) bool {
	n := min(20, len(bars), len(indicator))
	if n < 2 {
		return false
	}
	recentBars := bars[len(bars)-n:]
	recentInd := indicator[len(indicator)-n:]

	minLow := math.MaxFloat64
	minLowIdx := -1
	for i, b := range recentBars {
		if b.L < minLow {
			minLow = b.L
			minLowIdx = i
		}
	}
	minInd := math.MaxFloat64
	minIndIdx := -1
	for i, v := range recentInd {
		if v < minInd {
			minInd = v
			minIndIdx = i
		}
	}
	if minLowIdx < 0 || minIndIdx < 0 {
		return false
	}
	return minLowIdx > minIndIdx && recentInd[minLowIdx] > minInd
}

// detectVolumeDeathCross checks if average turnover on down days exceeds up days by 1.2x.
func detectVolumeDeathCross(bars []model.KlineBar) bool {
	n := min(5, len(bars))
	if n < 3 {
		return false
	}
	recent := bars[len(bars)-n:]
	upVol, upDays := 0.0, 0
	downVol, downDays := 0.0, 0
	for _, b := range recent {
		turnover := b.Cl * b.V
		if b.Cl >= b.O {
			upVol += turnover
			upDays++
		} else {
			downVol += turnover
			downDays++
		}
	}
	if upDays == 0 || downDays == 0 {
		return false
	}
	return downVol/float64(downDays) > (upVol/float64(upDays))*1.2
}

// detectVolumeGoldenCross checks if average turnover on up days exceeds down days by 1.2x.
func detectVolumeGoldenCross(bars []model.KlineBar) bool {
	n := min(5, len(bars))
	if n < 3 {
		return false
	}
	recent := bars[len(bars)-n:]
	upVol, upDays := 0.0, 0
	downVol, downDays := 0.0, 0
	for _, b := range recent {
		turnover := b.Cl * b.V
		if b.Cl >= b.O {
			upVol += turnover
			upDays++
		} else {
			downVol += turnover
			downDays++
		}
	}
	if upDays == 0 || downDays == 0 {
		return false
	}
	return upVol/float64(upDays) > (downVol/float64(downDays))*1.2
}

// SignalResult holds the result of a signal evaluation.
type SignalResult struct {
	Score    float64        `json:"score"`
	MaxScore float64        `json:"maxScore"`
	Count    int            `json:"count"`
	Total    int            `json:"total"`
	Signals  []SignalDetail `json:"signals"`
	Summary  string         `json:"summary"`
}

// SignalDetail describes a single signal.
type SignalDetail struct {
	Key       string  `json:"key"`
	Name      string  `json:"name"`
	Triggered bool    `json:"triggered"`
	Value     string  `json:"value,omitempty"`
	Status    string  `json:"status"`
	Weight    float64 `json:"weight"`
}

const (
	sellMaxScore = 13.0
	sellTotal    = 8
	buyMaxScore  = 17.0
	buyTotal     = 10
)

// EvaluateSellSignals evaluates 8 sell signals (max score 13.0).
func EvaluateSellSignals(bars []model.KlineBar) *SignalResult {
	ma5 := MA(bars, 5)
	ma20 := MA(bars, 20)
	ma60 := MA(bars, 60)
	rsi := RSI(bars, 14)
	macdRes := MACD(bars, 12, 26, 9)

	w := struct{ maCross, priceMA20, priceMA60, rsiOB, rsiDiv, macdCross, macdDiv, volDeath float64 }{
		2.0, 1.0, 0.5, 1.0, 2.5, 2.0, 2.5, 1.5,
	}

	signals := make([]SignalDetail, 0, sellTotal)
	score := 0.0
	count := 0
	last := len(bars) - 1

	// 1. MA5 dead cross MA20
	s1 := SignalDetail{Key: "ma_cross_dead", Name: "MA5死叉MA20", Weight: w.maCross}
	if last >= 1 && ma5[last-1] != 0 && ma20[last-1] != 0 && ma5[last] != 0 && ma20[last] != 0 {
		if ma5[last-1] >= ma20[last-1] && ma5[last] < ma20[last] {
			s1.Triggered = true
			s1.Value = formatMAValues(ma5[last], ma20[last])
			s1.Status = "danger"
			score += w.maCross
			count++
		}
	}
	signals = append(signals, s1)

	// 2. Close below MA20
	s2 := SignalDetail{Key: "price_below_ma20", Name: "收盘价低于MA20", Weight: w.priceMA20}
	if ma20[last] != 0 && bars[last].Cl < ma20[last] {
		s2.Triggered = true
		s2.Value = formatPriceMA(bars[last].Cl, ma20[last])
		s2.Status = "warn"
		score += w.priceMA20
		count++
	}
	signals = append(signals, s2)

	// 3. Close below MA60
	s3 := SignalDetail{Key: "price_below_ma60", Name: "收盘价低于MA60", Weight: w.priceMA60}
	if ma60[last] != 0 && bars[last].Cl < ma60[last] {
		s3.Triggered = true
		s3.Value = formatPriceMA(bars[last].Cl, ma60[last])
		s3.Status = "warn"
		score += w.priceMA60
		count++
	}
	signals = append(signals, s3)

	// 4. RSI overbought
	s4 := SignalDetail{Key: "rsi_overbought", Name: "RSI超买", Weight: w.rsiOB}
	if rsi[last] > 70 {
		s4.Triggered = true
		s4.Value = formatRSI(rsi[last])
		if rsi[last] > 80 {
			s4.Status = "danger"
		} else {
			s4.Status = "warn"
		}
		score += w.rsiOB
		count++
	}
	signals = append(signals, s4)

	// 5. RSI bearish divergence
	s5 := SignalDetail{Key: "rsi_divergence", Name: "RSI顶背离", Weight: w.rsiDiv}
	if detectBearishDivergence(bars, rsi) {
		s5.Triggered = true
		s5.Value = "价格创新高，RSI未创新高"
		s5.Status = "danger"
		score += w.rsiDiv
		count++
	}
	signals = append(signals, s5)

	// 6. MACD dead cross
	s6 := SignalDetail{Key: "macd_dead_cross", Name: "MACD死叉", Weight: w.macdCross}
	if macdRes != nil && last >= 1 {
		if macdRes.DIF[last-1] >= macdRes.DEA[last-1] && macdRes.DIF[last] < macdRes.DEA[last] {
			s6.Triggered = true
			s6.Value = formatMACDValues(macdRes.DIF[last], macdRes.DEA[last])
			s6.Status = "danger"
			score += w.macdCross
			count++
		}
	}
	signals = append(signals, s6)

	// 7. MACD bearish divergence
	s7 := SignalDetail{Key: "macd_divergence", Name: "MACD顶背离", Weight: w.macdDiv}
	if macdRes != nil && detectBearishDivergence(bars, macdRes.DIF) {
		s7.Triggered = true
		s7.Value = "价格创新高，DIF未创新高"
		s7.Status = "danger"
		score += w.macdDiv
		count++
	}
	signals = append(signals, s7)

	// 8. Volume death cross
	s8 := SignalDetail{Key: "volume_death_cross", Name: "成交量死叉（下跌放量）", Weight: w.volDeath}
	if detectVolumeDeathCross(bars) {
		s8.Triggered = true
		s8.Value = "近5日下跌日平均成交量 > 上涨日1.2倍"
		s8.Status = "warn"
		score += w.volDeath
		count++
	}
	signals = append(signals, s8)

	return &SignalResult{
		Score: score, MaxScore: sellMaxScore, Count: count, Total: sellTotal,
		Signals: signals, Summary: sellSummary(score / sellMaxScore),
	}
}

// EvaluateBuySignals evaluates 10 buy signals (max score 17.0).
func EvaluateBuySignals(bars []model.KlineBar) *SignalResult {
	ma5 := MA(bars, 5)
	ma20 := MA(bars, 20)
	ma60 := MA(bars, 60)
	rsi := RSI(bars, 14)
	macdRes := MACD(bars, 12, 26, 9)

	w := struct {
		maCross, priceMA20, priceMA60, rsiOS, rsiDiv, macdCross, macdDiv, volGold, volBreak, bullAlign float64
	}{2.0, 1.0, 0.5, 1.0, 2.5, 2.0, 2.5, 1.5, 2.0, 2.0}

	signals := make([]SignalDetail, 0, buyTotal)
	score := 0.0
	count := 0
	last := len(bars) - 1

	// 1. MA5 golden cross MA20
	s1 := SignalDetail{Key: "ma_cross_golden", Name: "MA5金叉MA20", Weight: w.maCross}
	if last >= 1 && ma5[last-1] != 0 && ma20[last-1] != 0 && ma5[last] != 0 && ma20[last] != 0 {
		if ma5[last-1] <= ma20[last-1] && ma5[last] > ma20[last] {
			s1.Triggered = true
			s1.Value = formatMAValues(ma5[last], ma20[last])
			s1.Status = "danger"
			score += w.maCross
			count++
		}
	}
	signals = append(signals, s1)

	// 2. Close above MA20
	s2 := SignalDetail{Key: "price_above_ma20", Name: "收盘价高于MA20", Weight: w.priceMA20}
	if ma20[last] != 0 && bars[last].Cl > ma20[last] {
		s2.Triggered = true
		s2.Value = formatPriceMA(bars[last].Cl, ma20[last])
		s2.Status = "warn"
		score += w.priceMA20
		count++
	}
	signals = append(signals, s2)

	// 3. Close above MA60
	s3 := SignalDetail{Key: "price_above_ma60", Name: "收盘价高于MA60", Weight: w.priceMA60}
	if ma60[last] != 0 && bars[last].Cl > ma60[last] {
		s3.Triggered = true
		s3.Value = formatPriceMA(bars[last].Cl, ma60[last])
		s3.Status = "warn"
		score += w.priceMA60
		count++
	}
	signals = append(signals, s3)

	// 4. RSI oversold
	s4 := SignalDetail{Key: "rsi_oversold", Name: "RSI超卖", Weight: w.rsiOS}
	if rsi[last] > 0 && rsi[last] < 30 {
		s4.Triggered = true
		s4.Value = formatRSI(rsi[last])
		if rsi[last] < 20 {
			s4.Status = "danger"
		} else {
			s4.Status = "warn"
		}
		score += w.rsiOS
		count++
	}
	signals = append(signals, s4)

	// 5. RSI bullish divergence
	s5 := SignalDetail{Key: "rsi_bullish_divergence", Name: "RSI底背离", Weight: w.rsiDiv}
	if detectBullishDivergence(bars, rsi) {
		s5.Triggered = true
		s5.Value = "价格创新低，RSI未创新低"
		s5.Status = "danger"
		score += w.rsiDiv
		count++
	}
	signals = append(signals, s5)

	// 6. MACD golden cross
	s6 := SignalDetail{Key: "macd_cross_golden", Name: "MACD金叉", Weight: w.macdCross}
	if macdRes != nil && last >= 1 {
		if macdRes.DIF[last-1] <= macdRes.DEA[last-1] && macdRes.DIF[last] > macdRes.DEA[last] {
			s6.Triggered = true
			s6.Value = formatMACDValues(macdRes.DIF[last], macdRes.DEA[last])
			s6.Status = "danger"
			score += w.macdCross
			count++
		}
	}
	signals = append(signals, s6)

	// 7. MACD bullish divergence
	s7 := SignalDetail{Key: "macd_bullish_divergence", Name: "MACD底背离", Weight: w.macdDiv}
	if macdRes != nil && detectBullishDivergence(bars, macdRes.DIF) {
		s7.Triggered = true
		s7.Value = "价格创新低，DIF未创新低"
		s7.Status = "danger"
		score += w.macdDiv
		count++
	}
	signals = append(signals, s7)

	// 8. Volume golden cross
	s8 := SignalDetail{Key: "volume_golden_cross", Name: "成交量金叉（上涨放量）", Weight: w.volGold}
	if detectVolumeGoldenCross(bars) {
		s8.Triggered = true
		s8.Value = "近5日上涨日平均成交量 > 下跌日1.2倍"
		s8.Status = "warn"
		score += w.volGold
		count++
	}
	signals = append(signals, s8)

	// 9. Volume breakout
	s9 := SignalDetail{Key: "vol_breakout", Name: "放量突破", Weight: w.volBreak}
	if len(bars) >= 5 && ma20[last] != 0 {
		sumVol := 0.0
		for i := last - 4; i <= last; i++ {
			sumVol += bars[i].Cl * bars[i].V
		}
		avgVol5 := sumVol / 5
		curTurnover := bars[last].Cl * bars[last].V
		if curTurnover > avgVol5*1.5 && bars[last].Cl > ma20[last] {
			s9.Triggered = true
			s9.Value = formatVolBreakout(curTurnover, avgVol5)
			s9.Status = "danger"
			score += w.volBreak
			count++
		}
	}
	signals = append(signals, s9)

	// 10. Bull alignment
	s10 := SignalDetail{Key: "bull_alignment", Name: "多头均线排列", Weight: w.bullAlign}
	if ma5[last] != 0 && ma20[last] != 0 && ma60[last] != 0 {
		if ma5[last] > ma20[last] && ma20[last] > ma60[last] {
			s10.Triggered = true
			s10.Value = formatBullAlign(ma5[last], ma20[last], ma60[last])
			s10.Status = "danger"
			score += w.bullAlign
			count++
		}
	}
	signals = append(signals, s10)

	return &SignalResult{
		Score: score, MaxScore: buyMaxScore, Count: count, Total: buyTotal,
		Signals: signals, Summary: buySummary(score / buyMaxScore),
	}
}

// MergeScore computes a unified score from buy and sell evaluations.
// Positive means buy bias, negative means sell bias.
func MergeScore(buy, sell *SignalResult) (score, buyPct, sellPct float64, action string) {
	buyPct = 0.0
	sellPct = 0.0
	if buy != nil && buy.MaxScore > 0 {
		buyPct = buy.Score / buy.MaxScore
	}
	if sell != nil && sell.MaxScore > 0 {
		sellPct = sell.Score / sell.MaxScore
	}
	// Net: buy strength minus sell pressure, normalized to [-1, 1]
	score = buyPct - sellPct
	switch {
	case score >= 0.30:
		action = "BUY"
	case score >= 0.10:
		action = "WATCH"
	case score >= -0.10:
		action = "HOLD"
	case score >= -0.30:
		action = "REDUCE"
	default:
		action = "SELL"
	}
	return
}

// SortedBar converts KlineBar to a sortable type.
type SortedBar struct {
	Bar model.KlineBar
}

type byTime []SortedBar

func (a byTime) Len() int           { return len(a) }
func (a byTime) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a byTime) Less(i, j int) bool { return a[i].Bar.Ts < a[j].Bar.Ts }

// SortBarsByTime sorts bars by timestamp ascending.
func SortBarsByTime(bars []model.KlineBar) {
	sorted := make([]SortedBar, len(bars))
	for i, b := range bars {
		sorted[i] = SortedBar{Bar: b}
	}
	sort.Sort(byTime(sorted))
	for i, s := range sorted {
		bars[i] = s.Bar
	}
}

func sellSummary(pct float64) string {
	switch {
	case pct >= 0.50:
		return "强烈卖出信号"
	case pct >= 0.25:
		return "偏弱，注意风险"
	case pct > 0:
		return "短期偏弱"
	default:
		return "正常"
	}
}

func buySummary(pct float64) string {
	switch {
	case pct >= 0.50:
		return "强烈买入信号"
	case pct >= 0.25:
		return "值得关注"
	case pct > 0:
		return "观望"
	default:
		return "暂无买入信号"
	}
}

func formatMAValues(ma5, ma20 float64) string {
	return "MA5=" + f2(ma5) + ", MA20=" + f2(ma20)
}

func formatPriceMA(price, ma float64) string {
	return "收盘=" + f2(price) + ", MA=" + f2(ma)
}

func formatRSI(v float64) string {
	return "RSI=" + f2(v)
}

func formatMACDValues(dif, dea float64) string {
	return "DIF=" + f4(dif) + ", DEA=" + f4(dea)
}

func formatVolBreakout(cur, avg float64) string {
	return "当日成交额=" + f0(cur) + ", 5日均额=" + f0(avg)
}

func formatBullAlign(ma5, ma20, ma60 float64) string {
	return "MA5=" + f2(ma5) + " > MA20=" + f2(ma20) + " > MA60=" + f2(ma60)
}

func f0(v float64) string  { return formatFloat(v, 0) }
func f2(v float64) string  { return formatFloat(v, 2) }
func f4(v float64) string  { return formatFloat(v, 4) }

func formatFloat(v float64, decimals int) string {
	pow := math.Pow10(decimals)
	rounded := math.Round(v*pow) / pow
	s := ""
	if rounded < 0 {
		s = "-"
		rounded = -rounded
	}
	intPart := int64(rounded)
	s += itoa(intPart)
	if decimals > 0 {
		s += "."
		frac := int64((rounded - float64(intPart)) * pow + 0.5)
		fracStr := itoa(frac)
		for len(fracStr) < decimals {
			fracStr = "0" + fracStr
		}
		s += fracStr
	}
	return s
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
