package store

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DB 封装数据库连接与迁移。
type DB struct {
	conn *sql.DB
	path string
}

// Open 打开（必要时创建）SQLite 数据库并执行建表迁移。
// CGO_ENABLED=0 下使用 modernc.org/sqlite 纯 Go 驱动。
func Open(path string) (*DB, error) {
	if path == "" {
		path = filepath.Join(".", "tactilegraph.db")
	}
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}
	// DSN 启用 busy_timeout：写竞争时等待而非立即返回 SQLITE_BUSY；
	// _txlock=immediate 使写事务尽早获取保留锁，缩短持锁窗口。
	dsn := path + "?" + url.Values{
		"_pragma": {"busy_timeout=5000"},
		"_txlock": {"immediate"},
	}.Encode()
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1) // 单连接串行化所有读写，彻底消除 SQLITE_BUSY
	db := &DB{conn: conn, path: path}
	if err := db.migrate(); err != nil {
		conn.Close()
		return nil, err
	}
	return db, nil
}

// Close 关闭数据库连接。
func (db *DB) Close() error {
	return db.conn.Close()
}

// Path 返回数据库文件路径。
func (db *DB) Path() string { return db.path }

// Conn 暴露底层连接供事务使用。
func (db *DB) Conn() *sql.DB { return db.conn }

// migrate 执行全部建表语句（幂等：CREATE TABLE IF NOT EXISTS）。
func (db *DB) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS graph_projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			fingerprint TEXT NOT NULL UNIQUE,
			status TEXT NOT NULL,
			version INTEGER NOT NULL DEFAULT 1,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS regions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			geometry TEXT NOT NULL DEFAULT '',
			x REAL NOT NULL DEFAULT 0,
			y REAL NOT NULL DEFAULT 0,
			texture_id INTEGER NOT NULL DEFAULT 0,
			semantics TEXT NOT NULL DEFAULT '',
			is_key_area INTEGER NOT NULL DEFAULT 0,
			fingerprint TEXT NOT NULL UNIQUE,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			FOREIGN KEY (project_id) REFERENCES graph_projects(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_regions_project ON regions(project_id)`,
		`CREATE TABLE IF NOT EXISTS textures (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			pattern TEXT NOT NULL DEFAULT '',
			semantics TEXT NOT NULL DEFAULT '',
			fingerprint TEXT NOT NULL UNIQUE,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			FOREIGN KEY (project_id) REFERENCES graph_projects(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_textures_project ON textures(project_id)`,
		`CREATE TABLE IF NOT EXISTS raised_lines (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			from_region INTEGER NOT NULL,
			to_region INTEGER NOT NULL,
			is_boundary INTEGER NOT NULL DEFAULT 0,
			broken INTEGER NOT NULL DEFAULT 0,
			break_point TEXT NOT NULL DEFAULT '',
			fingerprint TEXT NOT NULL UNIQUE,
			created_at TEXT NOT NULL,
			FOREIGN KEY (project_id) REFERENCES graph_projects(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_lines_project ON raised_lines(project_id)`,
		`CREATE TABLE IF NOT EXISTS labels (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			region_id INTEGER NOT NULL DEFAULT 0,
			text TEXT NOT NULL,
			x REAL NOT NULL DEFAULT 0,
			y REAL NOT NULL DEFAULT 0,
			width REAL NOT NULL DEFAULT 0,
			height REAL NOT NULL DEFAULT 0,
			fingerprint TEXT NOT NULL UNIQUE,
			created_at TEXT NOT NULL,
			FOREIGN KEY (project_id) REFERENCES graph_projects(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_labels_project ON labels(project_id)`,
		`CREATE TABLE IF NOT EXISTS legend_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			texture_id INTEGER NOT NULL,
			semantics TEXT NOT NULL,
			status TEXT NOT NULL,
			fingerprint TEXT NOT NULL UNIQUE,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			FOREIGN KEY (project_id) REFERENCES graph_projects(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_legends_project ON legend_items(project_id)`,
		`CREATE TABLE IF NOT EXISTS tactile_elements (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			kind TEXT NOT NULL,
			target_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			UNIQUE(project_id, kind, target_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_elements_project ON tactile_elements(project_id)`,
		`CREATE TABLE IF NOT EXISTS check_results (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			check_type TEXT NOT NULL,
			status TEXT NOT NULL,
			summary TEXT NOT NULL DEFAULT '',
			details TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			FOREIGN KEY (project_id) REFERENCES graph_projects(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_checks_project ON check_results(project_id)`,
		`CREATE TABLE IF NOT EXISTS conflicts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			check_type TEXT NOT NULL,
			element_kind TEXT NOT NULL,
			target_id INTEGER NOT NULL DEFAULT 0,
			message TEXT NOT NULL,
			severity TEXT NOT NULL,
			created_at TEXT NOT NULL,
			resolved INTEGER NOT NULL DEFAULT 0,
			FOREIGN KEY (project_id) REFERENCES graph_projects(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_conflicts_project ON conflicts(project_id)`,
		`CREATE TABLE IF NOT EXISTS review_reports (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			status TEXT NOT NULL,
			summary TEXT NOT NULL DEFAULT '',
			decisions INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			FOREIGN KEY (project_id) REFERENCES graph_projects(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_reports_project ON review_reports(project_id)`,
		`CREATE TABLE IF NOT EXISTS review_decisions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			report_id INTEGER NOT NULL,
			element_id INTEGER NOT NULL,
			decision TEXT NOT NULL,
			comment TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			UNIQUE(report_id, element_id),
			FOREIGN KEY (report_id) REFERENCES review_reports(id)
		)`,
		`CREATE TABLE IF NOT EXISTS spec_packages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			version INTEGER NOT NULL,
			status TEXT NOT NULL,
			element_json TEXT NOT NULL,
			legend_json TEXT NOT NULL,
			created_at TEXT NOT NULL,
			UNIQUE(project_id, version),
			FOREIGN KEY (project_id) REFERENCES graph_projects(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_packages_project ON spec_packages(project_id)`,
	}
	for _, s := range stmts {
		if _, err := db.conn.Exec(s); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	return nil
}
