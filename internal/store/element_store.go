package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task193-tactilegraph/internal/model"
)

// ElementStore 负责 tactile_elements 表读写。
type ElementStore struct{ db *DB }

func NewElementStore(db *DB) *ElementStore { return &ElementStore{db: db} }

const elementCols = "id, project_id, kind, target_id, name, status, created_at, updated_at"

func scanElement(row interface{ Scan(...any) error }) (model.TactileElement, error) {
	var e model.TactileElement
	var ca, ua string
	if err := row.Scan(&e.ID, &e.ProjectID, &e.Kind, &e.TargetID, &e.Name, &e.Status, &ca, &ua); err != nil {
		return e, err
	}
	e.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	e.UpdatedAt, _ = time.Parse(time.RFC3339, ua)
	return e, nil
}

// Upsert 插入或更新元素（按 project_id+kind+target_id 唯一）。
// 已存在时更新名称与状态，返回 (是否新建, 错误)。
func (s *ElementStore) Upsert(e *model.TactileElement) (bool, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	// 先查
	var existing model.TactileElement
	err := s.db.Conn().QueryRow(
		`SELECT `+elementCols+` FROM tactile_elements WHERE project_id = ? AND kind = ? AND target_id = ?`,
		e.ProjectID, e.Kind, e.TargetID,
	).Scan(&existing.ID, &existing.ProjectID, &existing.Kind, &existing.TargetID, &existing.Name, &existing.Status, &existing.CreatedAt, &existing.UpdatedAt)
	if err == nil {
		// 更新
		_, err := s.db.Conn().Exec(
			`UPDATE tactile_elements SET name = ?, status = ?, updated_at = ? WHERE id = ?`,
			e.Name, e.Status, now, existing.ID,
		)
		if err != nil {
			return false, err
		}
		e.ID = existing.ID
		return false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	res, err := s.db.Conn().Exec(
		`INSERT INTO tactile_elements (project_id, kind, target_id, name, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		e.ProjectID, e.Kind, e.TargetID, e.Name, e.Status, now, now,
	)
	if err != nil {
		return false, fmt.Errorf("insert element: %w", err)
	}
	e.ID, _ = res.LastInsertId()
	return true, nil
}

// ByID 按 ID 查询元素。
func (s *ElementStore) ByID(id int64) (model.TactileElement, error) {
	row := s.db.Conn().QueryRow(`SELECT `+elementCols+` FROM tactile_elements WHERE id = ?`, id)
	e, err := scanElement(row)
	if errors.Is(err, sql.ErrNoRows) {
		return e, model.ErrNotFound
	}
	return e, err
}

// ListByProject 列出项目下全部元素。
func (s *ElementStore) ListByProject(projectID int64) ([]model.TactileElement, error) {
	rows, err := s.db.Conn().Query(`SELECT `+elementCols+` FROM tactile_elements WHERE project_id = ? ORDER BY id`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.TactileElement
	for rows.Next() {
		e, err := scanElement(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// UpdateStatus 更新元素状态。
func (s *ElementStore) UpdateStatus(id int64, status string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Conn().Exec(
		`UPDATE tactile_elements SET status = ?, updated_at = ? WHERE id = ?`, status, now, id,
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

// CountByProject 统计项目下元素数。
func (s *ElementStore) CountByProject(projectID int64) (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM tactile_elements WHERE project_id = ?`, projectID).Scan(&n)
	return n, err
}

// Count 统计全部元素。
func (s *ElementStore) Count() (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM tactile_elements`).Scan(&n)
	return n, err
}
