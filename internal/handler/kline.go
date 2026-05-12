package handler

import "github.com/gin-gonic/gin"

type KlineHandler struct{}

func NewKlineHandler() *KlineHandler { return &KlineHandler{} }

func (h *KlineHandler) Register(r *gin.RouterGroup) {
	r.GET("/kline/:symbol", func(c *gin.Context) {
		c.JSON(200, gin.H{"code": c.Param("symbol"), "klines": []interface{}{}})
	})
}
