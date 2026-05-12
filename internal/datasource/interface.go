package datasource

import "github.com/black-eleven/stock-monitor/internal/model"

type Quote struct {
	Code      string  `json:"code"`
	Price     float64 `json:"price"`
	YP        float64 `json:"yp"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Volume    float64 `json:"volume"`
	Turnover  float64 `json:"turnover"`
	Timestamp int64   `json:"timestamp"`
	Status    string  `json:"status"`
}

type QuoteDataSource interface {
	Name() string
	Connect() error
	Subscribe(symbols []string) error
	OnQuote(func(Quote))
	Close() error
}

type KlineDataSource interface {
	Name() string
	Fetch(symbol, interval string, count int) ([]model.KlineBar, error)
}

type FundamentalDataSource interface {
	Name() string
	FetchFinancials(symbol string) (*model.FinancialData, error)
	FetchBatch(symbols []string) (map[string]*model.FinancialData, error)
}
