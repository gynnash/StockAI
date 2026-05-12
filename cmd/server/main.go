package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/black-eleven/stock-monitor/internal/config"
	"github.com/black-eleven/stock-monitor/internal/db"
	"github.com/black-eleven/stock-monitor/internal/handler"
	"github.com/black-eleven/stock-monitor/internal/repo"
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

	// WebSocket Hub
	hub := ws.NewHub()
	go hub.Run()

	// Router
	r := gin.Default()
	r.Static("/css", "./web/css")
	r.Static("/js", "./web/js")
	r.StaticFile("/", "./web/index.html")
	r.StaticFile("/index.html", "./web/index.html")

	api := r.Group("/api")

	// Handlers
	handler.NewWatchlistHandler(watchlistRepo).Register(api)
	handler.NewQuoteHandler().Register(api)
	handler.NewKlineHandler().Register(api)
	handler.NewSignalHandler(signalRepo).Register(api)
	handler.NewStrategyHandler(strategyConfigRepo).Register(api)
	handler.NewPipelineHandler(pipelineRepo).Register(api)
	handler.NewDatasourceHandler(dsConfigRepo).Register(api)
	handler.NewAdvisorHandler(advisorConfigRepo).Register(api)

	// WebSocket endpoint
	r.GET("/ws", func(c *gin.Context) { hub.ServeWS(c.Writer, c.Request) })

	go func() {
		log.Printf("Starting server on :%s", cfg.Port)
		if err := r.Run(":" + cfg.Port); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down...")
}
