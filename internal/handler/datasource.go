package handler

import (
	"net/http"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/gin-gonic/gin"
)

type DatasourceHandler struct {
	repo *repo.DatasourceConfigRepo
}

func NewDatasourceHandler(r *repo.DatasourceConfigRepo) *DatasourceHandler {
	return &DatasourceHandler{repo: r}
}

func (h *DatasourceHandler) Register(api *gin.RouterGroup) {
	api.GET("/settings/datasource", h.getAll)
	api.PUT("/settings/datasource", h.upsert)
}

func (h *DatasourceHandler) getAll(c *gin.Context) {
	configs, err := h.repo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, configs)
}

func (h *DatasourceHandler) upsert(c *gin.Context) {
	var req model.DataSourceConfig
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
