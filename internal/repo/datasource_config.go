package repo

import (
	"database/sql"
	"encoding/json"

	"github.com/black-eleven/stock-monitor/internal/model"
)

type DatasourceConfigRepo struct{ db *sql.DB }

func NewDatasourceConfigRepo(db *sql.DB) *DatasourceConfigRepo { return &DatasourceConfigRepo{db: db} }

func (r *DatasourceConfigRepo) GetAll() (map[string]model.DataSourceConfig, error) {
	rows, err := r.db.Query("SELECT source_type, provider, api_key, config FROM datasource_config")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string]model.DataSourceConfig)
	for rows.Next() {
		var c model.DataSourceConfig
		var configJSON string
		if err := rows.Scan(&c.SourceType, &c.Provider, &c.APIKey, &configJSON); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(configJSON), &c.Config)
		if c.Config == nil {
			c.Config = map[string]any{}
		}
		result[c.SourceType] = c
	}
	return result, nil
}

func (r *DatasourceConfigRepo) Upsert(c model.DataSourceConfig) error {
	configJSON, _ := json.Marshal(c.Config)
	_, err := r.db.Exec("INSERT INTO datasource_config (source_type, provider, api_key, config) VALUES (?,?,?,?) ON CONFLICT(source_type) DO UPDATE SET provider=?, api_key=?, config=?",
		c.SourceType, c.Provider, c.APIKey, string(configJSON), c.Provider, c.APIKey, string(configJSON))
	return err
}
