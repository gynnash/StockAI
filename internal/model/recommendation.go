package model

// RecommendationRecord stores a generated recommendation.
type RecommendationRecord struct {
	ID          string     `json:"id"`
	Symbol      string     `json:"symbol"`
	Name        string     `json:"name"`
	Horizon     string     `json:"horizon"`
	Action      string     `json:"action"`
	Score       float64    `json:"score"`
	BuyScore    float64    `json:"buyScore"`
	SellScore   float64    `json:"sellScore"`
	Confidence  float64    `json:"confidence"`
	Price       float64    `json:"price"`
	StopLoss    float64    `json:"stopLoss"`
	TakeProfit  float64    `json:"takeProfit"`
	Explanations []string  `json:"explanations"`
	BuySignals  []SignalRef `json:"buySignals"`
	SellSignals []SignalRef `json:"sellSignals"`
	CreatedAt   string     `json:"createdAt"`
}

// SignalRef is a lightweight reference to a triggered signal.
type SignalRef struct {
	Key       string  `json:"key"`
	Name      string  `json:"name"`
	Weight    float64 `json:"weight"`
}

// RecommendationResponse is the API response for the recommendation list.
type RecommendationResponse struct {
	AsOf    string                   `json:"asOf"`
	Horizon string                   `json:"horizon"`
	Market  string                   `json:"market"`
	Items   []RecommendationRecord   `json:"items"`
}
