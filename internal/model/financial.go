package model

type FinancialData struct {
	Symbol        string  `json:"symbol"`
	Name          string  `json:"name"`
	PE            float64 `json:"pe"`
	PB            float64 `json:"pb"`
	ROE           float64 `json:"roe"`
	MarketCap     float64 `json:"marketCap"`
	RevenueYoY    float64 `json:"revenueYoY"`
	ProfitYoY     float64 `json:"profitYoY"`
	GrossMargin   float64 `json:"grossMargin"`
	DividendYield float64 `json:"dividendYield"`
	UpdateDate    string  `json:"updateDate"`
}
