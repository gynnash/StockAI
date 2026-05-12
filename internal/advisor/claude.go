package advisor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type ClaudeProvider struct {
	apiKey  string
	model   string
	baseURL string
}

func NewClaudeProvider(apiKey, model, baseURL string) *ClaudeProvider {
	if baseURL == "" { baseURL = "https://api.anthropic.com/v1" }
	if model == "" { model = "claude-haiku-4-5-20251001" }
	return &ClaudeProvider{apiKey: apiKey, model: model, baseURL: baseURL}
}

func (p *ClaudeProvider) Name() string { return "claude" }

func (p *ClaudeProvider) Chat(messages []Message) (string, error) {
	systemMsg := ""
	var userMsgs []map[string]any
	for _, m := range messages {
		if m.Role == "system" {
			systemMsg = m.Content
		} else {
			userMsgs = append(userMsgs, map[string]any{"role": m.Role, "content": m.Content})
		}
	}
	body := map[string]any{
		"model": p.model,
		"system": systemMsg,
		"messages": userMsgs,
		"max_tokens": 200,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", p.baseURL+"/messages", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(req)
	if err != nil { return "", fmt.Errorf("claude request: %w", err) }
	defer resp.Body.Close()

	var result struct {
		Content []struct { Text string `json:"text"` } `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("claude decode: %w", err)
	}
	if len(result.Content) == 0 {
		return "", fmt.Errorf("claude returned no content")
	}
	return result.Content[0].Text, nil
}
