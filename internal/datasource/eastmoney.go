package datasource

import "github.com/black-eleven/stock-monitor/internal/model"

type EastMoney struct{}

func NewEastMoney() *EastMoney { return &EastMoney{} }
func (e *EastMoney) Name() string { return "eastmoney" }
func (e *EastMoney) FetchFinancials(symbol string) (*model.FinancialData, error) {
	return nil, nil
}
func (e *EastMoney) FetchBatch(symbols []string) (map[string]*model.FinancialData, error) {
	return nil, nil
}
