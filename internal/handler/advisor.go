package handler

import (
	"net/http"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/gin-gonic/gin"
)

type AdvisorHandler struct {
	repo *repo.AdvisorConfigRepo
}

func NewAdvisorHandler(r *repo.AdvisorConfigRepo) *AdvisorHandler {
	return &AdvisorHandler{repo: r}
}

func (h *AdvisorHandler) Register(api *gin.RouterGroup) {
	api.GET("/settings/advisor", h.get)
	api.PUT("/settings/advisor", h.upsert)
}

func (h *AdvisorHandler) get(c *gin.Context) {
	provider := c.Query("provider")
	if provider == "" {
		provider = "openai"
	}
	cfg, err := h.repo.Get(provider)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, cfg)
}

func (h *AdvisorHandler) upsert(c *gin.Context) {
	var req model.AdvisorConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if err := h.repo.Upsert(req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
