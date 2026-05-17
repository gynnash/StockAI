package repo

import (
	"database/sql"
	"encoding/json"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/google/uuid"
	"time"
)

type RecommendationRepo struct{ db *sql.DB }

func NewRecommendationRepo(db *sql.DB) *RecommendationRepo {
	return &RecommendationRepo{db: db}
}

func (r *RecommendationRepo) Save(rec model.RecommendationRecord) error {
	rec.ID = uuid.New().String()
	rec.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	buyJSON, _ := json.Marshal(rec.BuySignals)
	sellJSON, _ := json.Marshal(rec.SellSignals)
	expJSON, _ := json.Marshal(rec.Explanations)
	_, err := r.db.Exec(
		`INSERT INTO recommendation_records (id, symbol, name, horizon, action, score, buy_score, sell_score,
		 confidence, price, stop_loss, take_profit, explanations, buy_signals, sell_signals, created_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		rec.ID, rec.Symbol, rec.Name, rec.Horizon, rec.Action, rec.Score, rec.BuyScore, rec.SellScore,
		rec.Confidence, rec.Price, rec.StopLoss, rec.TakeProfit, string(expJSON), string(buyJSON), string(sellJSON), rec.CreatedAt,
	)
	return err
}

func (r *RecommendationRepo) GetLatest(symbol, horizon string) (*model.RecommendationRecord, error) {
	row := r.db.QueryRow(
		`SELECT id, symbol, name, horizon, action, score, buy_score, sell_score,
		 confidence, price, stop_loss, take_profit, explanations, buy_signals, sell_signals, created_at
		 FROM recommendation_records WHERE symbol = ? AND horizon = ?
		 ORDER BY created_at DESC LIMIT 1`, symbol, horizon,
	)
	var rec model.RecommendationRecord
	var buyJSON, sellJSON, expJSON string
	err := row.Scan(&rec.ID, &rec.Symbol, &rec.Name, &rec.Horizon, &rec.Action, &rec.Score,
		&rec.BuyScore, &rec.SellScore, &rec.Confidence, &rec.Price, &rec.StopLoss, &rec.TakeProfit,
		&expJSON, &buyJSON, &sellJSON, &rec.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(buyJSON), &rec.BuySignals)
	json.Unmarshal([]byte(sellJSON), &rec.SellSignals)
	json.Unmarshal([]byte(expJSON), &rec.Explanations)
	return &rec, nil
}

func (r *RecommendationRepo) ListLatest(horizon string, limit int) ([]model.RecommendationRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := r.db.Query(
		`SELECT id, symbol, name, horizon, action, score, buy_score, sell_score,
		 confidence, price, stop_loss, take_profit, explanations, buy_signals, sell_signals, created_at
		 FROM recommendation_records WHERE horizon = ?
		 AND created_at = (SELECT MAX(created_at) FROM recommendation_records r2 WHERE r2.symbol = recommendation_records.symbol AND r2.horizon = recommendation_records.horizon)
		 ORDER BY score DESC LIMIT ?`, horizon, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var recs []model.RecommendationRecord
	for rows.Next() {
		var rec model.RecommendationRecord
		var buyJSON, sellJSON, expJSON string
		if err := rows.Scan(&rec.ID, &rec.Symbol, &rec.Name, &rec.Horizon, &rec.Action, &rec.Score,
			&rec.BuyScore, &rec.SellScore, &rec.Confidence, &rec.Price, &rec.StopLoss, &rec.TakeProfit,
			&expJSON, &buyJSON, &sellJSON, &rec.CreatedAt,
		); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(buyJSON), &rec.BuySignals)
		json.Unmarshal([]byte(sellJSON), &rec.SellSignals)
		json.Unmarshal([]byte(expJSON), &rec.Explanations)
		recs = append(recs, rec)
	}
	if recs == nil {
		recs = []model.RecommendationRecord{}
	}
	return recs, nil
}
