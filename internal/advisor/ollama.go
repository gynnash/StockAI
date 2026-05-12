package advisor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type OllamaProvider struct {
	model   string
	baseURL string
}

func NewOllamaProvider(model, baseURL string) *OllamaProvider {
	if baseURL == "" { baseURL = "http://localhost:11434" }
	if model == "" { model = "qwen2.5:7b" }
	return &OllamaProvider{model: model, baseURL: baseURL}
}

func (p *OllamaProvider) Name() string { return "ollama" }

func (p *OllamaProvider) Chat(messages []Message) (string, error) {
	var prompt string
	for _, m := range messages {
		if m.Role == "system" {
			prompt += "System: " + m.Content + "\n\n"
		} else {
			prompt += "User: " + m.Content + "\n"
		}
	}
	body := map[string]any{
		"model": p.model,
		"prompt": prompt,
		"stream": false,
	}
	jsonBody, _ := json.Marshal(body)

	resp, err := http.DefaultClient.Post(p.baseURL+"/api/generate", "application/json", bytes.NewReader(jsonBody))
	if err != nil { return "", fmt.Errorf("ollama request: %w", err) }
	defer resp.Body.Close()

	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("ollama decode: %w", err)
	}
	return result.Response, nil
}
