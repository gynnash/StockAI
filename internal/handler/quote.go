package handler

import (
	"net/http"

	"github.com/black-eleven/stock-monitor/internal/qos"
	"github.com/gin-gonic/gin"
)

type QuoteHandler struct {
	qos *qos.QosClient
}

func NewQuoteHandler(qos *qos.QosClient) *QuoteHandler {
	return &QuoteHandler{qos: qos}
}

func (h *QuoteHandler) Register(r *gin.RouterGroup) {
	r.GET("/quote/:symbol", h.getQuote)
}

func (h *QuoteHandler) getQuote(c *gin.Context) {
	symbol := c.Param("symbol")
	quote, err := h.qos.FetchQuoteCached(symbol)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": symbol, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":      quote.Code,
		"price":     quote.Price,
		"yp":        quote.YP,
		"open":      quote.Open,
		"high":      quote.High,
		"low":       quote.Low,
		"volume":    quote.Volume,
		"turnover":  quote.Turnover,
		"timestamp": quote.Timestamp,
		"status":    quote.Status,
	})
}
