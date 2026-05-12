package handler

import (
	"net/http"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/gin-gonic/gin"
)

type StrategyHandler struct {
	configRepo *repo.StrategyConfigRepo
}

func NewStrategyHandler(configRepo *repo.StrategyConfigRepo) *StrategyHandler {
	return &StrategyHandler{configRepo: configRepo}
}

func (h *StrategyHandler) Register(r *gin.RouterGroup) {
	r.GET("/strategies", h.list)
	r.PUT("/strategies/:name", h.update)
}

func (h *StrategyHandler) list(c *gin.Context) {
	configs, err := h.configRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, configs)
}

func (h *StrategyHandler) update(c *gin.Context) {
	name := c.Param("name")
	var req model.StrategyConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	req.Name = name
	if err := h.configRepo.Upsert(req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
