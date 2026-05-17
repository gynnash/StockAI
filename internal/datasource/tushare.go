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
			continue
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
