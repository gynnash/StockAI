package repo

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/black-eleven/stock-monitor/internal/model"
	"github.com/google/uuid"
)

type PipelineRepo struct{ db *sql.DB }

func NewPipelineRepo(db *sql.DB) *PipelineRepo { return &PipelineRepo{db: db} }

func (r *PipelineRepo) GetAll() ([]model.PipelineDefinition, error) {
	rows, err := r.db.Query("SELECT id, name, definition, enabled, created_at, updated_at FROM pipelines ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pipelines []model.PipelineDefinition
	for rows.Next() {
		var p model.PipelineDefinition
		var defJSON string
		var enabled int
		if err := rows.Scan(&p.ID, &p.Name, &defJSON, &enabled, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.Enabled = enabled == 1
		json.Unmarshal([]byte(defJSON), &p)
		pipelines = append(pipelines, p)
	}
	if pipelines == nil {
		pipelines = []model.PipelineDefinition{}
	}
	return pipelines, nil
}

func (r *PipelineRepo) Create(p *model.PipelineDefinition) error {
	p.ID = uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339)
	p.CreatedAt = now
	p.UpdatedAt = now
	defJSON, _ := json.Marshal(map[string]any{"nodes": p.Nodes, "edges": p.Edges})
	enabled := 0
	if p.Enabled {
		enabled = 1
	}
	_, err := r.db.Exec("INSERT INTO pipelines (id, name, definition, enabled, created_at, updated_at) VALUES (?,?,?,?,?,?)",
		p.ID, p.Name, string(defJSON), enabled, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *PipelineRepo) Update(p *model.PipelineDefinition) error {
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	defJSON, _ := json.Marshal(map[string]any{"nodes": p.Nodes, "edges": p.Edges})
	enabled := 0
	if p.Enabled {
		enabled = 1
	}
	_, err := r.db.Exec("UPDATE pipelines SET name=?, definition=?, enabled=?, updated_at=? WHERE id=?",
		p.Name, string(defJSON), enabled, p.UpdatedAt, p.ID)
	return err
}

func (r *PipelineRepo) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM pipelines WHERE id=?", id)
	return err
}
