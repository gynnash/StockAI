package db

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

const schema = `
CREATE TABLE IF NOT EXISTS watchlist (
    symbol   TEXT NOT NULL,
    name     TEXT NOT NULL,
    added_at TEXT NOT NULL,
    PRIMARY KEY (symbol)
);

CREATE TABLE IF NOT EXISTS signals (
    id          TEXT PRIMARY KEY,
    strategy    TEXT NOT NULL,
    category    TEXT NOT NULL,
    symbol      TEXT NOT NULL,
    name        TEXT NOT NULL,
    action      TEXT NOT NULL,
    confidence  REAL NOT NULL,
    price       REAL NOT NULL,
    reason      TEXT NOT NULL,
    indicators  TEXT NOT NULL DEFAULT '{}',
    ai_comment  TEXT DEFAULT '',
    created_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS strategy_config (
    name          TEXT PRIMARY KEY,
    category      TEXT NOT NULL,
    enabled       INTEGER DEFAULT 1,
    params        TEXT NOT NULL DEFAULT '{}',
    template_name TEXT DEFAULT '',
    updated_at    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS pipelines (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    definition TEXT NOT NULL DEFAULT '{"nodes":[],"edges":[]}',
    enabled    INTEGER DEFAULT 1,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS datasource_config (
    source_type TEXT NOT NULL,
    provider    TEXT NOT NULL,
    api_key     TEXT DEFAULT '',
    config      TEXT DEFAULT '{}',
    PRIMARY KEY (source_type)
);

CREATE TABLE IF NOT EXISTS advisor_config (
    provider      TEXT PRIMARY KEY,
    api_key       TEXT DEFAULT '',
    model         TEXT DEFAULT '',
    base_url      TEXT DEFAULT '',
    system_prompt TEXT DEFAULT ''
);
`

func Open(dataDir string) (*sql.DB, error) {
	if dataDir != ":memory:" {
		if err := os.MkdirAll(dataDir, 0755); err != nil {
			return nil, err
		}
	}
	dbPath := filepath.Join(dataDir, "stock-monitor.db")
	if dataDir == ":memory:" {
		dbPath = ":memory:"
	}

	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
