package engine

import (
	"log"
	"time"

	"github.com/black-eleven/stock-monitor/internal/datasource"
	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/strategy"
)

type Engine struct {
	strategyMgr *strategy.Manager
	signalBus   *SignalBus
	quoteSource datasource.QuoteDataSource
	klineSource datasource.KlineDataSource
}

func NewEngine(mgr *strategy.Manager, bus *SignalBus, qs datasource.QuoteDataSource, ks datasource.KlineDataSource) *Engine {
	return &Engine{
		strategyMgr: mgr,
		signalBus:   bus,
		quoteSource: qs,
		klineSource: ks,
	}
}

func (e *Engine) Start() {
	// Wire quote callback: whenever a quote arrives, forward to Python strategies
	e.quoteSource.OnQuote(func(q datasource.Quote) {
		quote := map[string]any{
			"symbol": q.Code, "price": q.Price, "yp": q.YP,
			"open": q.Open, "high": q.High, "low": q.Low,
			"volume": q.Volume, "turnover": q.Turnover,
			"timestamp": q.Timestamp, "status": q.Status,
		}
		e.strategyMgr.SendQuote(quote)
	})

	// Wire strategy signals back to signal bus
	e.strategyMgr.OnSignal(func(s strategy.Signal) {
		e.signalBus.Publish(model.Signal{
			Strategy:   s.Strategy,
			Symbol:     s.Symbol,
			Name:       s.Name,
			Action:     s.Action,
			Confidence: s.Confidence,
			Price:      s.Price,
			Reason:     s.Reason,
			Indicators: s.Indicators,
		})
	})
}

// RunScan triggers a full scan across symbols using K-line data
func (e *Engine) RunScan(symbols []string, interval string) error {
	for _, sym := range symbols {
		bars, err := e.klineSource.Fetch(sym, interval, 200)
		if err != nil {
			log.Printf("[ENGINE] Failed to fetch kline for %s: %v", sym, err)
			continue
		}
		if bars != nil {
			e.strategyMgr.SendBars(sym, bars)
		}
	}
	return nil
}

// PeriodicScan runs full scan every period
func (e *Engine) PeriodicScan(symbols []string, interval string, period time.Duration) {
	ticker := time.NewTicker(period)
	defer ticker.Stop()
	for range ticker.C {
		e.RunScan(symbols, interval)
	}
}
