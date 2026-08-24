package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task193-tactilegraph/internal/model"
)

// LabelStore 负责 labels 表读写。
type LabelStore struct{ db *DB }

func NewLabelStore(db *DB) *LabelStore { return &LabelStore{db: db} }

const labelCols = "id, project_id, region_id, text, x, y, width, height, fingerprint, created_at"

func scanLabel(row interface{ Scan(...any) error }) (model.Label, error) {
	var l model.Label
	var ca string
	if err := row.Scan(&l.ID, &l.ProjectID, &l.RegionID, &l.Text, &l.X, &l.Y, &l.Width, &l.Height, &l.Fingerprint, &ca); err != nil {
		return l, err
	}
	l.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	return l, nil
}

// Create 插入标签。指纹冲突返回 model.ErrFingerprintExists。
func (s *LabelStore) Create(l *model.Label) error {
	now := time.Now().UTC().Format(time.RFC3339)
	l.CreatedAt = time.Now().UTC()
	res, err := s.db.Conn().Exec(
		`INSERT INTO labels (project_id, region_id, text, x, y, width, height, fingerprint, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		l.ProjectID, l.RegionID, l.Text, l.X, l.Y, l.Width, l.Height, l.Fingerprint, now,
	)
	if isUniqueErr(err) {
		return model.ErrFingerprintExists
	}
	if err != nil {
		return fmt.Errorf("insert label: %w", err)
	}
	l.ID, _ = res.LastInsertId()
	return nil
}

// ByID 按 ID 查询标签。
func (s *LabelStore) ByID(id int64) (model.Label, error) {
	row := s.db.Conn().QueryRow(`SELECT `+labelCols+` FROM labels WHERE id = ?`, id)
	l, err := scanLabel(row)
	if errors.Is(err, sql.ErrNoRows) {
		return l, model.ErrNotFound
	}
	return l, err
}

// ByFingerprint 按指纹查询标签。
func (s *LabelStore) ByFingerprint(fp string) (model.Label, error) {
	row := s.db.Conn().QueryRow(`SELECT `+labelCols+` FROM labels WHERE fingerprint = ?`, fp)
	l, err := scanLabel(row)
	if errors.Is(err, sql.ErrNoRows) {
		return l, model.ErrNotFound
	}
	return l, err
}

// ListByProject 列出项目下全部标签。
func (s *LabelStore) ListByProject(projectID int64) ([]model.Label, error) {
	rows, err := s.db.Conn().Query(`SELECT `+labelCols+` FROM labels WHERE project_id = ? ORDER BY id`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 初始化为空切片而非 nil，确保空集合的 JSON 响应为 [] 而非 null。
	out := make([]model.Label, 0)
	for rows.Next() {
		l, err := scanLabel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// CountByProject 统计项目下标签数。
func (s *LabelStore) CountByProject(projectID int64) (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM labels WHERE project_id = ?`, projectID).Scan(&n)
	return n, err
}

// Count 统计全部标签。
func (s *LabelStore) Count() (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM labels`).Scan(&n)
	return n, err
}

// UpdatePosition 更新标签位置（修订标签以避免遮挡触摸路径）。
func (s *LabelStore) UpdatePosition(id int64, x, y, w, h float64) error {
	res, err := s.db.Conn().Exec(
		`UPDATE labels SET x = ?, y = ?, width = ?, height = ? WHERE id = ?`,
		x, y, w, h, id,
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
