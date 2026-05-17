package handler

import (
	"net/http"

	"github.com/black-eleven/stock-monitor/internal/advisor"
	"github.com/gin-gonic/gin"
)

type AIAnalysisHandler struct {
	analyst *advisor.StockAnalyst
}

func NewAIAnalysisHandler(analyst *advisor.StockAnalyst) *AIAnalysisHandler {
	return &AIAnalysisHandler{analyst: analyst}
}

func (h *AIAnalysisHandler) Register(api *gin.RouterGroup) {
	api.POST("/ai/analyze", h.analyze)
	api.GET("/ai/analysis/:symbol", h.getAnalysis)
}

func (h *AIAnalysisHandler) analyze(c *gin.Context) {
	var req struct {
		Symbol string  `json:"symbol"`
		Name   string  `json:"name"`
		Price  float64 `json:"price"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol is required"})
		return
	}

	result, err := h.analyst.Analyze(req.Symbol, req.Name, req.Price)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *AIAnalysisHandler) getAnalysis(c *gin.Context) {
	symbol := c.Param("symbol")
	result, err := h.analyst.Analyze(symbol, symbol, 0)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no cached analysis"})
		return
	}
	c.JSON(http.StatusOK, result)
}
