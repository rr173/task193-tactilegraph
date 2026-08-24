package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task193-tactilegraph/internal/model"
)

// CheckStore 负责 check_results 与 conflicts 表读写。
type CheckStore struct{ db *DB }

func NewCheckStore(db *DB) *CheckStore { return &CheckStore{db: db} }

const checkCols = "id, project_id, check_type, status, summary, details, created_at"

func scanCheck(row interface{ Scan(...any) error }) (model.CheckResult, error) {
	var c model.CheckResult
	var ca string
	if err := row.Scan(&c.ID, &c.ProjectID, &c.CheckType, &c.Status, &c.Summary, &c.Details, &ca); err != nil {
		return c, err
	}
	c.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	return c, nil
}

// SaveCheck 保存一条检查结果。
func (s *CheckStore) SaveCheck(c *model.CheckResult) error {
	now := time.Now().UTC().Format(time.RFC3339)
	c.CreatedAt = time.Now().UTC()
	res, err := s.db.Conn().Exec(
		`INSERT INTO check_results (project_id, check_type, status, summary, details, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		c.ProjectID, c.CheckType, c.Status, c.Summary, c.Details, now,
	)
	if err != nil {
		return fmt.Errorf("insert check result: %w", err)
	}
	c.ID, _ = res.LastInsertId()
	return nil
}

// ListByProject 列出项目下全部检查结果（倒序）。
func (s *CheckStore) ListByProject(projectID int64) ([]model.CheckResult, error) {
	rows, err := s.db.Conn().Query(`SELECT `+checkCols+` FROM check_results WHERE project_id = ? ORDER BY id DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 初始化为空切片而非 nil，确保空集合的 JSON 响应为 [] 而非 null。
	out := make([]model.CheckResult, 0)
	for rows.Next() {
		c, err := scanCheck(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

const conflictCols = "id, project_id, check_type, element_kind, target_id, message, severity, created_at, resolved"

func scanConflict(row interface{ Scan(...any) error }) (model.Conflict, error) {
	var c model.Conflict
	var ca string
	var r int
	if err := row.Scan(&c.ID, &c.ProjectID, &c.CheckType, &c.ElementKind, &c.TargetID, &c.Message, &c.Severity, &ca, &r); err != nil {
		return c, err
	}
	c.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	c.Resolved = r != 0
	return c, nil
}

// SaveConflict 保存一条冲突记录。
func (s *CheckStore) SaveConflict(c *model.Conflict) error {
	now := time.Now().UTC().Format(time.RFC3339)
	c.CreatedAt = time.Now().UTC()
	res, err := s.db.Conn().Exec(
		`INSERT INTO conflicts (project_id, check_type, element_kind, target_id, message, severity, created_at, resolved)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ProjectID, c.CheckType, c.ElementKind, c.TargetID, c.Message, c.Severity, now, c.Resolved,
	)
	if err != nil {
		return fmt.Errorf("insert conflict: %w", err)
	}
	c.ID, _ = res.LastInsertId()
	return nil
}

// ListConflictsByProject 列出项目下全部冲突（未解决在前）。
func (s *CheckStore) ListConflictsByProject(projectID int64) ([]model.Conflict, error) {
	rows, err := s.db.Conn().Query(
		`SELECT `+conflictCols+` FROM conflicts WHERE project_id = ? ORDER BY resolved ASC, id DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 初始化为空切片而非 nil，确保空集合的 JSON 响应为 [] 而非 null。
	out := make([]model.Conflict, 0)
	for rows.Next() {
		c, err := scanConflict(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListOpenByProject 列出项目下未解决冲突。
func (s *CheckStore) ListOpenByProject(projectID int64) ([]model.Conflict, error) {
	rows, err := s.db.Conn().Query(
		`SELECT `+conflictCols+` FROM conflicts WHERE project_id = ? AND resolved = 0 ORDER BY id DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 初始化为空切片而非 nil，确保空集合的 JSON 响应为 [] 而非 null。
	out := make([]model.Conflict, 0)
	for rows.Next() {
		c, err := scanConflict(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// MarkResolved 标记冲突已解决。
func (s *CheckStore) MarkResolved(id int64) error {
	res, err := s.db.Conn().Exec(`UPDATE conflicts SET resolved = 1 WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// ResolveAllOpen 把项目下全部未解决冲突标记为已解决（重跑检查前调用）。
func (s *CheckStore) ResolveAllOpen(projectID int64) error {
	_, err := s.db.Conn().Exec(`UPDATE conflicts SET resolved = 1 WHERE project_id = ? AND resolved = 0`, projectID)
	return err
}

// CountOpen 统计全部未解决冲突。
func (s *CheckStore) CountOpen() (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM conflicts WHERE resolved = 0`).Scan(&n)
	return n, err
}

// CountAll 统计全部冲突。
func (s *CheckStore) CountAll() (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM conflicts`).Scan(&n)
	return n, err
}

// ByID 按 ID 查询冲突（供解决接口使用）。
func (s *CheckStore) ByID(id int64) (model.Conflict, error) {
	row := s.db.Conn().QueryRow(`SELECT `+conflictCols+` FROM conflicts WHERE id = ?`, id)
	c, err := scanConflict(row)
	if errors.Is(err, sql.ErrNoRows) {
		return c, model.ErrNotFound
	}
	return c, err
}
