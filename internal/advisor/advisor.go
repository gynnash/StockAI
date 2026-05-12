package advisor

import (
	"bytes"
	"fmt"
	"sync"
	"text/template"
	"time"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/black-eleven/stock-monitor/internal/repo"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LLMProvider interface {
	Name() string
	Chat(messages []Message) (string, error)
}

type AIAdvisor struct {
	provider   LLMProvider
	promptTmpl *template.Template
	cache      map[string]cacheEntry
	mu         sync.RWMutex
	configRepo *repo.AdvisorConfigRepo
}

type cacheEntry struct {
	comment   string
	timestamp time.Time
}

const defaultSystemPrompt = `你是一位专业的量化交易分析师。请用2-3句话解读这个交易信号：
1. 信号含义
2. 置信度评估和风险提示
3. 操作建议（仅供参考）

要求：简洁专业，100字以内。`

func NewAIAdvisor(configRepo *repo.AdvisorConfigRepo) *AIAdvisor {
	a := &AIAdvisor{
		configRepo: configRepo,
		cache:      make(map[string]cacheEntry),
	}
	a.loadProvider()
	return a
}

func (a *AIAdvisor) loadProvider() {
	cfg, err := a.configRepo.Get("openai")
	if err != nil {
		cfg = &model.AdvisorConfig{Provider: "openai", Model: "gpt-4o-mini"}
	}
	switch cfg.Provider {
	case "claude":
		a.provider = NewClaudeProvider(cfg.APIKey, cfg.Model, cfg.BaseURL)
	case "ollama":
		a.provider = NewOllamaProvider(cfg.Model, cfg.BaseURL)
	default:
		a.provider = NewOpenAIProvider(cfg.APIKey, cfg.Model, cfg.BaseURL)
	}
	sysPrompt := cfg.SystemPrompt
	if sysPrompt == "" {
		sysPrompt = defaultSystemPrompt
	}
	a.promptTmpl, _ = template.New("prompt").Parse(sysPrompt)
}

func (a *AIAdvisor) Analyze(signal model.Signal) (string, error) {
	cacheKey := fmt.Sprintf("%s:%s:%.2f", signal.Strategy, signal.Symbol, signal.Price)
	a.mu.RLock()
	if entry, ok := a.cache[cacheKey]; ok && time.Since(entry.timestamp) < 5*time.Minute {
		a.mu.RUnlock()
		return entry.comment, nil
	}
	a.mu.RUnlock()

	var promptBuf bytes.Buffer
	a.promptTmpl.Execute(&promptBuf, signal)

	messages := []Message{
		{Role: "system", Content: promptBuf.String()},
		{Role: "user", Content: fmt.Sprintf(
			"策略: %s\n股票: %s(%s)\n方向: %s\n置信度: %.0f%%\n价格: %.2f\n原因: %s",
			signal.Strategy, signal.Symbol, signal.Name, signal.Action,
			signal.Confidence*100, signal.Price, signal.Reason,
		)},
	}

	comment, err := a.provider.Chat(messages)
	if err != nil {
		return "", err
	}

	a.mu.Lock()
	a.cache[cacheKey] = cacheEntry{comment: comment, timestamp: time.Now()}
	a.mu.Unlock()

	return comment, nil
}
