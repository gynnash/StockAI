package repo

import (
	"database/sql"
	"time"
)

type AIAnalysisCacheRepo struct{ db *sql.DB }

func NewAIAnalysisCacheRepo(db *sql.DB) *AIAnalysisCacheRepo {
	return &AIAnalysisCacheRepo{db: db}
}

type AIAnalysisRecord struct {
	Symbol           string `json:"symbol"`
	AnalysisJSON     string `json:"analysisJson"`
	DataSnapshotHash string `json:"dataSnapshotHash"`
	ModelVersion     string `json:"modelVersion"`
	CreatedAt        string `json:"createdAt"`
	ExpiresAt        string `json:"expiresAt"`
}

func (r *AIAnalysisCacheRepo) Save(record AIAnalysisRecord) error {
	_, err := r.db.Exec(
		`INSERT OR REPLACE INTO ai_analysis_cache (symbol, analysis_json, data_snapshot_hash, model_version, created_at, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		record.Symbol, record.AnalysisJSON, record.DataSnapshotHash,
		record.ModelVersion, record.CreatedAt, record.ExpiresAt,
	)
	return err
}

func (r *AIAnalysisCacheRepo) Get(symbol string) (*AIAnalysisRecord, error) {
	row := r.db.QueryRow(
		`SELECT symbol, analysis_json, data_snapshot_hash, model_version, created_at, expires_at
		 FROM ai_analysis_cache WHERE symbol = ?`, symbol,
	)
	var rec AIAnalysisRecord
	err := row.Scan(&rec.Symbol, &rec.AnalysisJSON, &rec.DataSnapshotHash,
		&rec.ModelVersion, &rec.CreatedAt, &rec.ExpiresAt)
	if err != nil {
		return nil, err
	}
	if rec.ExpiresAt < time.Now().UTC().Format(time.RFC3339) {
		return nil, sql.ErrNoRows
	}
	return &rec, nil
}

func (r *AIAnalysisCacheRepo) Delete(symbol string) error {
	_, err := r.db.Exec("DELETE FROM ai_analysis_cache WHERE symbol = ?", symbol)
	return err
}
