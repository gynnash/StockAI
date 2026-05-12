package datasource

import "github.com/black-eleven/stock-monitor/internal/model"

type TushareQuote struct {
	apiKey string
	config map[string]any
}

func NewTushareQuote(apiKey string, config map[string]any) *TushareQuote {
	return &TushareQuote{apiKey: apiKey, config: config}
}
func (t *TushareQuote) Name() string                     { return "tushare" }
func (t *TushareQuote) Connect() error                   { return nil }
func (t *TushareQuote) Subscribe(symbols []string) error { return nil }
func (t *TushareQuote) OnQuote(func(Quote))              {}
func (t *TushareQuote) Close() error                     { return nil }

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
