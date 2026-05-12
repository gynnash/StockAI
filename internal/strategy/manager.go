package strategy

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/black-eleven/stock-monitor/internal/model"
)

type Signal struct {
	Strategy   string         `json:"strategy"`
	Symbol     string         `json:"symbol"`
	Name       string         `json:"name"`
	Action     string         `json:"action"`
	Confidence float64        `json:"confidence"`
	Price      float64        `json:"price"`
	Reason     string         `json:"reason"`
	Indicators map[string]any `json:"indicators"`
}

type Manager struct {
	processes map[string]*StrategyProcess
	onSignal  func(Signal)
}

func NewManager() *Manager {
	return &Manager{processes: make(map[string]*StrategyProcess)}
}

func (m *Manager) Start(category, scriptPath string) error {
	if _, exists := m.processes[category]; exists {
		return nil
	}
	proc := NewStrategyProcess(category, scriptPath)
	proc.OnSignal(func(raw json.RawMessage) {
		var sig Signal
		if err := json.Unmarshal(raw, &sig); err != nil {
			log.Printf("[STRATEGY] Bad signal from %s: %v", category, err)
			return
		}
		if m.onSignal != nil {
			m.onSignal(sig)
		}
	})
	if err := proc.Start(); err != nil {
		return fmt.Errorf("start %s: %w", category, err)
	}
	m.processes[category] = proc
	return nil
}

func (m *Manager) Stop(category string) {
	if proc, ok := m.processes[category]; ok {
		proc.Stop()
		delete(m.processes, category)
	}
}

func (m *Manager) StopAll() {
	for category, proc := range m.processes {
		proc.Stop()
		delete(m.processes, category)
	}
}

func (m *Manager) SendQuote(quote map[string]any) error {
	for _, proc := range m.processes {
		proc.Notify("on_quote", quote)
	}
	return nil
}

func (m *Manager) SendBars(symbol string, bars []model.KlineBar) error {
	for _, proc := range m.processes {
		proc.Notify("on_bars", map[string]any{
			"symbol": symbol,
			"bars":   bars,
		})
	}
	return nil
}

func (m *Manager) SetParams(strategy string, params map[string]any) error {
	for _, proc := range m.processes {
		proc.Notify("set_params", map[string]any{
			"strategy": strategy,
			"params":   params,
		})
	}
	return nil
}

func (m *Manager) RunScreening(symbols []string, factors []string) (json.RawMessage, error) {
	proc, ok := m.processes["multifactor"]
	if !ok {
		return nil, fmt.Errorf("multifactor process not running")
	}
	return proc.Call("run_screening", map[string]any{
		"symbols": symbols,
		"factors": factors,
	}, 30*1e9)
}

func (m *Manager) OnSignal(fn func(Signal)) { m.onSignal = fn }

func (m *Manager) ActiveCategories() []string {
	var cats []string
	for c := range m.processes {
		cats = append(cats, c)
	}
	return cats
}
