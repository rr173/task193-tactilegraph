package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task193-tactilegraph/internal/model"
)

// ProjectStore 负责 graph_projects 表的读写。
type ProjectStore struct{ db *DB }

func NewProjectStore(db *DB) *ProjectStore { return &ProjectStore{db: db} }

const projectCols = "id, name, description, fingerprint, status, version, created_at, updated_at"

func scanProject(row interface{ Scan(...any) error }) (model.GraphProject, error) {
	var p model.GraphProject
	var ca, ua string
	if err := row.Scan(&p.ID, &p.Name, &p.Description, &p.Fingerprint, &p.Status, &p.Version, &ca, &ua); err != nil {
		return p, err
	}
	p.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	p.UpdatedAt, _ = time.Parse(time.RFC3339, ua)
	return p, nil
}

// Create 插入项目。指纹冲突返回 model.ErrFingerprintExists。
func (s *ProjectStore) Create(p *model.GraphProject) error {
	now := time.Now().UTC().Format(time.RFC3339)
	p.CreatedAt, p.UpdatedAt = time.Now().UTC(), time.Now().UTC()
	res, err := s.db.Conn().Exec(
		`INSERT INTO graph_projects (name, description, fingerprint, status, version, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.Name, p.Description, p.Fingerprint, p.Status, p.Version, now, now,
	)
	if isUniqueErr(err) {
		return model.ErrFingerprintExists
	}
	if err != nil {
		return fmt.Errorf("insert project: %w", err)
	}
	p.ID, _ = res.LastInsertId()
	return nil
}

// ByID 按 ID 查询项目。
func (s *ProjectStore) ByID(id int64) (model.GraphProject, error) {
	row := s.db.Conn().QueryRow(`SELECT `+projectCols+` FROM graph_projects WHERE id = ?`, id)
	p, err := scanProject(row)
	if errors.Is(err, sql.ErrNoRows) {
		return p, model.ErrNotFound
	}
	return p, err
}

// ByFingerprint 按指纹查询项目。
func (s *ProjectStore) ByFingerprint(fp string) (model.GraphProject, error) {
	row := s.db.Conn().QueryRow(`SELECT `+projectCols+` FROM graph_projects WHERE fingerprint = ?`, fp)
	p, err := scanProject(row)
	if errors.Is(err, sql.ErrNoRows) {
		return p, model.ErrNotFound
	}
	return p, err
}

// List 列出全部项目（按创建时间倒序）。
func (s *ProjectStore) List() ([]model.GraphProject, error) {
	rows, err := s.db.Conn().Query(`SELECT ` + projectCols + ` FROM graph_projects ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 初始化为空切片而非 nil，确保空集合的 JSON 响应为 [] 而非 null。
	out := make([]model.GraphProject, 0)
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// UpdateStatus 更新项目状态与版本。
func (s *ProjectStore) UpdateStatus(id int64, status string, version int) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Conn().Exec(
		`UPDATE graph_projects SET status = ?, version = ?, updated_at = ? WHERE id = ?`,
		status, version, now, id,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// Count 统计项目总数。
func (s *ProjectStore) Count() (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM graph_projects`).Scan(&n)
	return n, err
}
