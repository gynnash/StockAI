package datasource

import "github.com/black-eleven/stock-monitor/internal/model"

type YahooKline struct{}

func NewYahooKline() *YahooKline   { return &YahooKline{} }
func (y *YahooKline) Name() string { return "yahoo" }
func (y *YahooKline) Fetch(symbol, interval string, count int) ([]model.KlineBar, error) {
	return nil, nil
}
