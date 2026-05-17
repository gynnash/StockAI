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

CREATE TABLE IF NOT EXISTS recommendation_records (
    id           TEXT PRIMARY KEY,
    symbol       TEXT NOT NULL,
    name         TEXT NOT NULL,
    horizon      TEXT NOT NULL DEFAULT 'mid',
    action       TEXT NOT NULL DEFAULT 'HOLD',
    score        REAL NOT NULL DEFAULT 0,
    buy_score    REAL NOT NULL DEFAULT 0,
    sell_score   REAL NOT NULL DEFAULT 0,
    confidence   REAL NOT NULL DEFAULT 0,
    price        REAL NOT NULL DEFAULT 0,
    stop_loss    REAL NOT NULL DEFAULT 0,
    take_profit  REAL NOT NULL DEFAULT 0,
    explanations TEXT NOT NULL DEFAULT '[]',
    buy_signals  TEXT NOT NULL DEFAULT '[]',
    sell_signals TEXT NOT NULL DEFAULT '[]',
    created_at   TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS stock_basic_info (
    symbol        TEXT NOT NULL PRIMARY KEY,
    name          TEXT NOT NULL,
    market        TEXT NOT NULL DEFAULT '',
    industry_lv1  TEXT DEFAULT '',
    industry_lv2  TEXT DEFAULT '',
    concept_tags  TEXT DEFAULT '[]',
    list_date     TEXT DEFAULT '',
    is_st         INTEGER DEFAULT 0,
    is_suspended  INTEGER DEFAULT 0,
    updated_at    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS financial_reports (
    symbol           TEXT NOT NULL,
    report_period    TEXT NOT NULL,
    disclosure_date  TEXT DEFAULT '',
    revenue          REAL DEFAULT 0,
    net_profit       REAL DEFAULT 0,
    roe              REAL DEFAULT 0,
    gross_margin     REAL DEFAULT 0,
    eps              REAL DEFAULT 0,
    bps              REAL DEFAULT 0,
    cfps             REAL DEFAULT 0,
    debt_ratio       REAL DEFAULT 0,
    current_ratio    REAL DEFAULT 0,
    pe_ttm           REAL DEFAULT 0,
    pb_lf            REAL DEFAULT 0,
    ps_ttm           REAL DEFAULT 0,
    total_mv         REAL DEFAULT 0,
    top10_shareholders TEXT DEFAULT '[]',
    raw_data         TEXT DEFAULT '{}',
    updated_at       TEXT NOT NULL,
    PRIMARY KEY (symbol, report_period)
);

CREATE TABLE IF NOT EXISTS ai_analysis_cache (
    symbol              TEXT NOT NULL PRIMARY KEY,
    analysis_json       TEXT NOT NULL DEFAULT '{}',
    data_snapshot_hash  TEXT DEFAULT '',
    model_version       TEXT DEFAULT '',
    created_at          TEXT NOT NULL,
    expires_at          TEXT NOT NULL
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
