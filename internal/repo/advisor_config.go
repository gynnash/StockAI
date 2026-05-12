package repo

import (
	"database/sql"

	"github.com/black-eleven/stock-monitor/internal/model"
)

type AdvisorConfigRepo struct{ db *sql.DB }

func NewAdvisorConfigRepo(db *sql.DB) *AdvisorConfigRepo { return &AdvisorConfigRepo{db: db} }

func (r *AdvisorConfigRepo) Get(provider string) (*model.AdvisorConfig, error) {
	var c model.AdvisorConfig
	err := r.db.QueryRow("SELECT provider, api_key, model, base_url, system_prompt FROM advisor_config WHERE provider=?", provider).
		Scan(&c.Provider, &c.APIKey, &c.Model, &c.BaseURL, &c.SystemPrompt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *AdvisorConfigRepo) Upsert(c model.AdvisorConfig) error {
	_, err := r.db.Exec("INSERT INTO advisor_config (provider, api_key, model, base_url, system_prompt) VALUES (?,?,?,?,?) ON CONFLICT(provider) DO UPDATE SET api_key=?, model=?, base_url=?, system_prompt=?",
		c.Provider, c.APIKey, c.Model, c.BaseURL, c.SystemPrompt, c.APIKey, c.Model, c.BaseURL, c.SystemPrompt)
	return err
}
