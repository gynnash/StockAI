package handler

import (
	"net/http"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/gin-gonic/gin"
)

type PipelineHandler struct {
	repo *repo.PipelineRepo
}

func NewPipelineHandler(r *repo.PipelineRepo) *PipelineHandler { return &PipelineHandler{repo: r} }

func (h *PipelineHandler) Register(api *gin.RouterGroup) {
	api.GET("/pipelines", h.list)
	api.POST("/pipelines", h.create)
	api.PUT("/pipelines/:id", h.update)
	api.DELETE("/pipelines/:id", h.delete)
}

func (h *PipelineHandler) list(c *gin.Context) {
	pipelines, err := h.repo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, pipelines)
}

func (h *PipelineHandler) create(c *gin.Context) {
	var p model.PipelineDefinition
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if err := h.repo.Create(&p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *PipelineHandler) update(c *gin.Context) {
	var p model.PipelineDefinition
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	p.ID = c.Param("id")
	if err := h.repo.Update(&p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *PipelineHandler) delete(c *gin.Context) {
	if err := h.repo.Delete(c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
