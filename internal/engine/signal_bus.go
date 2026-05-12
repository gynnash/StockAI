package engine

import (
	"sync"
	"time"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
	"github.com/black-eleven/stock-monitor/internal/ws"
)

type SignalBus struct {
	hub        *ws.Hub
	signalRepo *repo.SignalRepo
	cooldowns  map[string]time.Time
	mu         sync.Mutex
}

func NewSignalBus(hub *ws.Hub, signalRepo *repo.SignalRepo) *SignalBus {
	return &SignalBus{
		hub:        hub,
		signalRepo: signalRepo,
		cooldowns:  make(map[string]time.Time),
	}
}

func (b *SignalBus) Publish(s model.Signal) {
	key := s.Strategy + ":" + s.Symbol
	b.mu.Lock()
	if last, ok := b.cooldowns[key]; ok && time.Since(last) < 5*time.Minute {
		b.mu.Unlock()
		return
	}
	b.cooldowns[key] = time.Now()
	b.mu.Unlock()

	// Save to DB
	b.signalRepo.Save(s)

	// Broadcast via WebSocket
	b.hub.BroadcastSignal(s)
}
