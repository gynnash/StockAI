package handler

import "github.com/gin-gonic/gin"

type QuoteHandler struct{}

func NewQuoteHandler() *QuoteHandler { return &QuoteHandler{} }

func (h *QuoteHandler) Register(r *gin.RouterGroup) {
	r.GET("/quote/:symbol", func(c *gin.Context) {
		c.JSON(200, gin.H{"code": c.Param("symbol"), "price": 0})
	})
}
