package handler

import (
	"net/http"
	"strconv"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/gin-gonic/gin"
)

type SignalHandler struct {
	signalRepo *repo.SignalRepo
}

func NewSignalHandler(signalRepo *repo.SignalRepo) *SignalHandler {
	return &SignalHandler{signalRepo: signalRepo}
}

func (h *SignalHandler) Register(r *gin.RouterGroup) {
	r.GET("/signals", h.list)
}

func (h *SignalHandler) list(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	filter := model.SignalFilter{
		Strategy: c.Query("strategy"),
		Symbol:   c.Query("symbol"),
		Action:   c.Query("action"),
		Limit:    limit,
		Offset:   offset,
	}
	signals, err := h.signalRepo.Query(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, signals)
}
