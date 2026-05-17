package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/black-eleven/stock-monitor/internal/advisor"
	"github.com/black-eleven/stock-monitor/internal/akshare"
	"github.com/black-eleven/stock-monitor/internal/config"
	"github.com/black-eleven/stock-monitor/internal/db"
	"github.com/black-eleven/stock-monitor/internal/engine"
	"github.com/black-eleven/stock-monitor/internal/handler"
	"github.com/black-eleven/stock-monitor/internal/qos"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/black-eleven/stock-monitor/internal/tushare"
	"github.com/black-eleven/stock-monitor/internal/ws"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	cfg := config.Load()

	database, err := db.Open(cfg.DataDir)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	// Repos
	watchlistRepo := repo.NewWatchlistRepo(database)
	signalRepo := repo.NewSignalRepo(database)
	strategyConfigRepo := repo.NewStrategyConfigRepo(database)
	pipelineRepo := repo.NewPipelineRepo(database)
	dsConfigRepo := repo.NewDatasourceConfigRepo(database)
	advisorConfigRepo := repo.NewAdvisorConfigRepo(database)
	recommendationRepo := repo.NewRecommendationRepo(database)

	// QOS client
	qosClient := qos.NewClient(cfg.QosWsUrl)
	go qosClient.Connect()
	defer qosClient.Close()

	// WebSocket Hub
	hub := ws.NewHub()
	go hub.Run()

	// Set QOS quote callback to broadcast via hub
	qosClient.OnQuote = func(q qos.Quote) {
		hub.BroadcastQuote(q)
	}

	// Recommendation Engine
	recommendEngine := engine.NewRecommendEngine(qosClient)

	// Router
	r := gin.Default()
	r.Static("/css", "./web/css")
	r.Static("/js", "./web/js")
	r.StaticFile("/", "./web/index.html")
	r.StaticFile("/index.html", "./web/index.html")

	api := r.Group("/api")

	// Handlers
	handler.NewWatchlistHandler(watchlistRepo).Register(api)
	handler.NewQuoteHandler(qosClient).Register(api)
	handler.NewKlineHandler(qosClient).Register(api)
	handler.NewSignalHandler(signalRepo).Register(api)
	handler.NewStrategyHandler(strategyConfigRepo).Register(api)
	handler.NewPipelineHandler(pipelineRepo).Register(api)
	handler.NewDatasourceHandler(dsConfigRepo).Register(api)
	handler.NewAdvisorHandler(advisorConfigRepo).Register(api)

	// AI Stock Analysis
	tushareClient := tushare.NewClient(cfg.TushareToken)
	aiAnalysisRepo := repo.NewAIAnalysisCacheRepo(database)
	akshareClient := akshare.NewClient(cfg.AkshareServiceURL)
	stockAnalyst := advisor.NewStockAnalyst(tushareClient, qosClient, akshareClient, aiAnalysisRepo, advisorConfigRepo)
	handler.NewAIAnalysisHandler(stockAnalyst).Register(api)
	handler.NewRecommendationHandler(recommendEngine, recommendationRepo, watchlistRepo).Register(api)

	// WebSocket endpoint with quote-on-connect snapshot
	r.GET("/ws", func(c *gin.Context) { hub.ServeWS(c.Writer, c.Request) })

	go func() {
		log.Printf("Starting server on :%s", cfg.Port)
		if err := r.Run(":" + cfg.Port); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Subscribe to watchlist symbols for real-time quotes if QOS connected
	go func() {
		// Wait for QOS to connect, then subscribe
		for !qosClient.IsConnected() {
			// Will be connected via Connect() goroutine
			select {
			case <-time.After(time.Second):
			}
		}
		_ = qosClient
		// Subscription handled by engine if needed
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down...")
}
