# AI Analysis Data Enrichment Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Boost Tushare data utilization from 10% to 90% in the AI analysis engine by aggregating 6 APIs with multi-period trends, and add MACD/volume/volatility/support-resistance to technical data.

**Architecture:** Single-file surgical rewrite of `gatherFundamentals` and `gatherTechnical` in `stock_analyst.go`. All required Tushare API methods and indicator functions already exist in the codebase.

**Tech Stack:** Go, existing tushare.Client, existing indicator package

---

### Task 1: Rewrite gatherFundamentals with 6-API aggregation

**Files:**
- Modify: `internal/advisor/stock_analyst.go`

- [ ] **Step 1: Replace gatherFundamentals**

Read `internal/advisor/stock_analyst.go`. Replace the entire `gatherFundamentals` function:

```go
func (a *StockAnalyst) gatherFundamentals(symbol string) string {
	if a.tushareCli == nil {
		return `{"status":"无基本面数据源"}`
	}
	tsCode := toTushareCode(symbol)
	result := map[string]any{}

	// 1. Stock basic info (industry, list date)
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

	// 2. Financial indicators (latest 4 periods for trend)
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

		// Trend: ROE, revenue growth, profit growth over N periods
		trends := map[string][]float64{}
		for i := 0; i < limit; i++ {
			trends["roe"] = append(trends["roe"], floatVal(items[i], "roe"))
			trends["revenueYoY"] = append(trends["revenueYoY"], floatVal(items[i], "revenue_yoy"))
			trends["profitYoY"] = append(trends["profitYoY"], floatVal(items[i], "netprofit_yoy"))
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
		latest := items[0]
		result["revenue"] = floatVal(latest, "revenue")
		result["netIncome"] = floatVal(latest, "n_income")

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
		result["currentAssets"] = floatVal(latest, "current_assets")
		result["currentLiab"] = floatVal(latest, "current_liab")
	}

	// 5. Cash flow (latest)
	if data, err := a.tushareCli.CashFlow(tsCode, "", ""); err == nil && data != nil && len(data.Items) > 0 {
		items := tushare.MapItems(data)
		latest := items[0]
		result["operatingCF"] = floatVal(latest, "n_cashflow_act")
		result["investingCF"] = floatVal(latest, "n_cashflow_inv_act")
		result["financingCF"] = floatVal(latest, "n_cashflow_fin_act")
	}

	// 6. Top 10 shareholders (latest)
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

	// 7. ST / price limit check
	if data, err := a.tushareCli.StkLimit(tsCode, time.Now().Format("20060102"), time.Now().Format("20060102")); err == nil && data != nil && len(data.Items) > 0 {
		items := tushare.MapItems(data)
		result["upLimit"] = floatVal(items[0], "up_limit")
		result["downLimit"] = floatVal(items[0], "down_limit")
	}

	b, _ := json.Marshal(result)
	return string(b)
}
```

IMPORTANT: Also add `"time"` to the import block if not already present.

- [ ] **Step 2: Build to verify**

```bash
go build ./internal/advisor 2>&1
```

Expected: compiles cleanly. If errors about unused imports or undefined functions, fix them. The `strVal` and `floatVal` helper functions already exist in stock_analyst.go.

- [ ] **Step 3: Commit**

```bash
git add internal/advisor/stock_analyst.go
git commit -m "feat: enrich fundamental data with 6 Tushare APIs + multi-period trends"
```

---

### Task 2: Rewrite gatherTechnical with full indicators

**Files:**
- Modify: `internal/advisor/stock_analyst.go`

- [ ] **Step 1: Replace gatherTechnical**

Replace the entire `gatherTechnical` function:

```go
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

	// Moving averages
	ma5 := indicator.MA(bars, 5)
	ma20 := indicator.MA(bars, 20)
	ma60 := indicator.MA(bars, 60)

	// RSI
	rsiVals := indicator.RSI(bars, 14)

	// MACD
	macdRes := indicator.MACD(bars, 12, 26, 9)
	macdDIF := 0.0
	macdDEA := 0.0
	macdHist := 0.0
	macdPrevHist := 0.0
	if macdRes != nil && last >= 0 {
		macdDIF = macdRes.DIF[last]
		macdDEA = macdRes.DEA[last]
		macdHist = macdRes.MACD[last]
		if last >= 1 {
			macdPrevHist = macdRes.MACD[last-1]
		}
	}

	// Volume analysis
	avgVol5 := 0.0
	avgVol20 := 0.0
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

	// Volatility (10-day ATR approximation)
	volatility := 0.0
	for i := last; i > last-10 && i >= 0; i-- {
		volatility += math.Abs(bars[i].Cl-bars[i].O) / bars[i].O
	}
	volatility /= 10

	// Support & resistance (20-period high/low)
	support := bars[last].L
	resistance := bars[last].H
	for i := last; i >= last-19 && i >= 0; i-- {
		if bars[i].L < support {
			support = bars[i].L
		}
		if bars[i].H > resistance {
			resistance = bars[i].H
		}
	}

	// Signal evaluation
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
```

- [ ] **Step 2: Add helper functions**

Add these new helper functions AFTER the existing `triggeredNames` function (before `extractJSON`):

```go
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
```

Also add `"math"` to the import block if not present.

- [ ] **Step 3: Build to verify**

```bash
go build ./internal/advisor 2>&1
```

Expected: compiles cleanly. Fix any import or compilation errors.

- [ ] **Step 4: Build entire project**

```bash
go build ./... 2>&1
```

Expected: builds cleanly.

- [ ] **Step 5: Commit**

```bash
git add internal/advisor/stock_analyst.go
git commit -m "feat: enrich technical data with MACD/volume/volatility/support-resistance"
```

---

### Task 3: Final verification

- [ ] **Step 1: Full build + test + vet**

```bash
go build ./... 2>&1 && echo "BUILD OK" && go test ./... 2>&1 && echo "TESTS OK" && go vet ./... 2>&1 && echo "VET OK"
```

Expected: BUILD OK, TESTS OK, VET OK
