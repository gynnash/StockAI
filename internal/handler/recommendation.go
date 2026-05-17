package handler

import (
	"net/http"
	"time"

	"github.com/black-eleven/stock-monitor/internal/engine"
	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/gin-gonic/gin"
)

type RecommendationHandler struct {
	engine        *engine.RecommendEngine
	recRepo       *repo.RecommendationRepo
	watchlistRepo *repo.WatchlistRepo
}

func NewRecommendationHandler(eng *engine.RecommendEngine, recRepo *repo.RecommendationRepo, wlRepo *repo.WatchlistRepo) *RecommendationHandler {
	return &RecommendationHandler{engine: eng, recRepo: recRepo, watchlistRepo: wlRepo}
}

func (h *RecommendationHandler) Register(api *gin.RouterGroup) {
	api.GET("/recommendations", h.listRecommendations)
	api.GET("/recommendations/:symbol", h.getStockRecommendation)
	api.POST("/recommendations/refresh", h.refreshRecommendations)
}

func (h *RecommendationHandler) getWatchlist() []engine.WatchlistItem {
	items, err := h.watchlistRepo.GetAll()
	if err != nil {
		return nil
	}
	result := make([]engine.WatchlistItem, len(items))
	for i, item := range items {
		result[i] = engine.WatchlistItem{Symbol: item.Symbol, Name: item.Name}
	}
	return result
}

func (h *RecommendationHandler) listRecommendations(c *gin.Context) {
	interval := c.DefaultQuery("interval", "1d")
	horizon := intervalToHorizon(interval)

	// Return cached recommendations if available
	records, err := h.recRepo.ListLatest(horizon, 20)
	if err == nil && len(records) > 0 {
		c.JSON(http.StatusOK, model.RecommendationResponse{
			AsOf:    records[0].CreatedAt,
			Horizon: horizon,
			Market:  "CN-A",
			Items:   records,
		})
		return
	}

	// Generate fresh recommendations
	wl := h.getWatchlist()
	if len(wl) == 0 {
		c.JSON(http.StatusOK, model.RecommendationResponse{
			AsOf:    time.Now().Format(time.RFC3339),
			Horizon: horizon,
			Market:  "CN-A",
			Items:   []model.RecommendationRecord{},
		})
		return
	}

	recs := h.engine.AnalyzeWatchlist(wl, interval)
	for _, rec := range recs {
		h.recRepo.Save(*rec)
	}

	c.JSON(http.StatusOK, model.RecommendationResponse{
		AsOf:    time.Now().Format(time.RFC3339),
		Horizon: horizon,
		Market:  "CN-A",
		Items:   convertRecs(recs),
	})
}

func (h *RecommendationHandler) getStockRecommendation(c *gin.Context) {
	symbol := c.Param("symbol")
	interval := c.DefaultQuery("interval", "1d")
	horizon := intervalToHorizon(interval)

	rec, err := h.recRepo.GetLatest(symbol, horizon)
	if err == nil {
		c.JSON(http.StatusOK, rec)
		return
	}

	result, err := h.engine.Analyze(symbol, symbol, interval)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}
	h.recRepo.Save(*result)
	c.JSON(http.StatusOK, result)
}

func (h *RecommendationHandler) refreshRecommendations(c *gin.Context) {
	interval := c.DefaultQuery("interval", "1d")
	horizon := intervalToHorizon(interval)

	wl := h.getWatchlist()
	if len(wl) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "No stocks in watchlist"})
		return
	}

	recs := h.engine.AnalyzeWatchlist(wl, interval)
	for _, rec := range recs {
		h.recRepo.Save(*rec)
	}

	c.JSON(http.StatusOK, model.RecommendationResponse{
		AsOf:    time.Now().Format(time.RFC3339),
		Horizon: horizon,
		Market:  "CN-A",
		Items:   convertRecs(recs),
	})
}

func intervalToHorizon(interval string) string {
	switch interval {
	case "5m", "15m", "30m", "60m":
		return "short"
	case "1d":
		return "mid"
	case "1w", "1M":
		return "long"
	default:
		return "mid"
	}
}

func convertRecs(recs []*model.RecommendationRecord) []model.RecommendationRecord {
	result := make([]model.RecommendationRecord, len(recs))
	for i, r := range recs {
		result[i] = *r
	}
	return result
}
