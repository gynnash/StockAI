package repo

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/black-eleven/stock-monitor/internal/model"
)

type StrategyConfigRepo struct{ db *sql.DB }

func NewStrategyConfigRepo(db *sql.DB) *StrategyConfigRepo { return &StrategyConfigRepo{db: db} }

func (r *StrategyConfigRepo) GetAll() ([]model.StrategyConfig, error) {
	rows, err := r.db.Query("SELECT name, category, enabled, params, template_name, updated_at FROM strategy_config")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var configs []model.StrategyConfig
	for rows.Next() {
		var c model.StrategyConfig
		var paramsJSON string
		var enabled int
		if err := rows.Scan(&c.Name, &c.Category, &enabled, &paramsJSON, &c.TemplateName, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.Enabled = enabled == 1
		json.Unmarshal([]byte(paramsJSON), &c.Params)
		if c.Params == nil {
			c.Params = map[string]any{}
		}
		configs = append(configs, c)
	}
	if configs == nil {
		configs = []model.StrategyConfig{}
	}
	return configs, nil
}

func (r *StrategyConfigRepo) Upsert(c model.StrategyConfig) error {
	c.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	paramsJSON, _ := json.Marshal(c.Params)
	enabled := 0
	if c.Enabled {
		enabled = 1
	}
	_, err := r.db.Exec(
		"INSERT INTO strategy_config (name, category, enabled, params, template_name, updated_at) VALUES (?,?,?,?,?,?) ON CONFLICT(name) DO UPDATE SET enabled=?, params=?, template_name=?, updated_at=?",
		c.Name, c.Category, enabled, string(paramsJSON), c.TemplateName, c.UpdatedAt,
		enabled, string(paramsJSON), c.TemplateName, c.UpdatedAt,
	)
	return err
}
