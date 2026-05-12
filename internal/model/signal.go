package model

type Signal struct {
	ID         string         `json:"id"`
	Strategy   string         `json:"strategy"`
	Category   string         `json:"category"`
	Symbol     string         `json:"symbol"`
	Name       string         `json:"name"`
	Action     string         `json:"action"`
	Confidence float64        `json:"confidence"`
	Price      float64        `json:"price"`
	Reason     string         `json:"reason"`
	Indicators map[string]any `json:"indicators"`
	AIComment  string         `json:"aiComment,omitempty"`
	CreatedAt  string         `json:"createdAt"`
}

type SignalFilter struct {
	Strategy string `form:"strategy"`
	Symbol   string `form:"symbol"`
	Action   string `form:"action"`
	Limit    int    `form:"limit"`
	Offset   int    `form:"offset"`
}
