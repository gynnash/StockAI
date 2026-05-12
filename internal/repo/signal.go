package repo

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/google/uuid"
)

type SignalRepo struct{ db *sql.DB }

func NewSignalRepo(db *sql.DB) *SignalRepo { return &SignalRepo{db: db} }

func (r *SignalRepo) Save(s model.Signal) error {
	s.ID = uuid.New().String()
	s.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	indicatorsJSON, _ := json.Marshal(s.Indicators)
	_, err := r.db.Exec(
		"INSERT INTO signals (id, strategy, category, symbol, name, action, confidence, price, reason, indicators, ai_comment, created_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)",
		s.ID, s.Strategy, s.Category, s.Symbol, s.Name, s.Action, s.Confidence, s.Price, s.Reason, string(indicatorsJSON), s.AIComment, s.CreatedAt,
	)
	return err
}

func (r *SignalRepo) Query(filter model.SignalFilter) ([]model.Signal, error) {
	if filter.Limit == 0 {
		filter.Limit = 50
	}
	rows, err := r.db.Query(
		"SELECT id, strategy, category, symbol, name, action, confidence, price, reason, indicators, COALESCE(ai_comment,''), created_at FROM signals ORDER BY created_at DESC LIMIT ? OFFSET ?",
		filter.Limit, filter.Offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var signals []model.Signal
	for rows.Next() {
		var s model.Signal
		var indicatorsJSON string
		if err := rows.Scan(&s.ID, &s.Strategy, &s.Category, &s.Symbol, &s.Name, &s.Action, &s.Confidence, &s.Price, &s.Reason, &indicatorsJSON, &s.AIComment, &s.CreatedAt); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(indicatorsJSON), &s.Indicators)
		signals = append(signals, s)
	}
	if signals == nil {
		signals = []model.Signal{}
	}
	return signals, nil
}

func (r *SignalRepo) UpdateAIComment(id, comment string) error {
	_, err := r.db.Exec("UPDATE signals SET ai_comment = ? WHERE id = ?", comment, id)
	return err
}
