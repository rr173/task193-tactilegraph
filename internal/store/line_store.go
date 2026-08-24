package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task193-tactilegraph/internal/model"
)

// LineStore 负责 raised_lines 表读写。
type LineStore struct{ db *DB }

func NewLineStore(db *DB) *LineStore { return &LineStore{db: db} }

const lineCols = "id, project_id, from_region, to_region, is_boundary, broken, break_point, fingerprint, created_at"

func scanLine(row interface{ Scan(...any) error }) (model.RaisedLine, error) {
	var l model.RaisedLine
	var b int
	var ca string
	if err := row.Scan(&l.ID, &l.ProjectID, &l.FromRegion, &l.ToRegion, &b, &l.Broken, &l.BreakPoint, &l.Fingerprint, &ca); err != nil {
		return l, err
	}
	l.IsBoundary = b != 0
	l.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	return l, nil
}

// Create 插入凸线。指纹冲突返回 model.ErrFingerprintExists。
func (s *LineStore) Create(l *model.RaisedLine) error {
	now := time.Now().UTC().Format(time.RFC3339)
	l.CreatedAt = time.Now().UTC()
	b := 0
	if l.IsBoundary {
		b = 1
	}
	res, err := s.db.Conn().Exec(
		`INSERT INTO raised_lines (project_id, from_region, to_region, is_boundary, broken, break_point, fingerprint, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		l.ProjectID, l.FromRegion, l.ToRegion, b, l.Broken, l.BreakPoint, l.Fingerprint, now,
	)
	if isUniqueErr(err) {
		return model.ErrFingerprintExists
	}
	if err != nil {
		return fmt.Errorf("insert raised line: %w", err)
	}
	l.ID, _ = res.LastInsertId()
	return nil
}

// ByID 按 ID 查询凸线。
func (s *LineStore) ByID(id int64) (model.RaisedLine, error) {
	row := s.db.Conn().QueryRow(`SELECT `+lineCols+` FROM raised_lines WHERE id = ?`, id)
	l, err := scanLine(row)
	if errors.Is(err, sql.ErrNoRows) {
		return l, model.ErrNotFound
	}
	return l, err
}

// ByFingerprint 按指纹查询凸线。
func (s *LineStore) ByFingerprint(fp string) (model.RaisedLine, error) {
	row := s.db.Conn().QueryRow(`SELECT `+lineCols+` FROM raised_lines WHERE fingerprint = ?`, fp)
	l, err := scanLine(row)
	if errors.Is(err, sql.ErrNoRows) {
		return l, model.ErrNotFound
	}
	return l, err
}

// ListByProject 列出项目下全部凸线。
func (s *LineStore) ListByProject(projectID int64) ([]model.RaisedLine, error) {
	rows, err := s.db.Conn().Query(`SELECT `+lineCols+` FROM raised_lines WHERE project_id = ? ORDER BY id`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 初始化为空切片而非 nil，确保空集合的 JSON 响应为 [] 而非 null。
	out := make([]model.RaisedLine, 0)
	for rows.Next() {
		l, err := scanLine(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// CountByProject 统计项目下凸线数。
func (s *LineStore) CountByProject(projectID int64) (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM raised_lines WHERE project_id = ?`, projectID).Scan(&n)
	return n, err
}

// Count 统计全部凸线。
func (s *LineStore) Count() (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM raised_lines`).Scan(&n)
	return n, err
}
