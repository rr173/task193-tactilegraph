package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task193-tactilegraph/internal/model"
)

// LegendStore 负责 legend_items 表读写。
type LegendStore struct{ db *DB }

func NewLegendStore(db *DB) *LegendStore { return &LegendStore{db: db} }

const legendCols = "id, project_id, texture_id, semantics, status, fingerprint, created_at, updated_at"

func scanLegend(row interface{ Scan(...any) error }) (model.LegendItem, error) {
	var l model.LegendItem
	var ca, ua string
	if err := row.Scan(&l.ID, &l.ProjectID, &l.TextureID, &l.Semantics, &l.Status, &l.Fingerprint, &ca, &ua); err != nil {
		return l, err
	}
	l.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	l.UpdatedAt, _ = time.Parse(time.RFC3339, ua)
	if l.Status == model.LegendDuplicateSemantic {
		l.Status = model.LegendMapped
	}
	return l, nil
}

// Create 插入图例项。指纹冲突返回 model.ErrFingerprintExists。
func (s *LegendStore) Create(l *model.LegendItem) error {
	now := time.Now().UTC().Format(time.RFC3339)
	l.CreatedAt, l.UpdatedAt = time.Now().UTC(), time.Now().UTC()
	res, err := s.db.Conn().Exec(
		`INSERT INTO legend_items (project_id, texture_id, semantics, status, fingerprint, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		l.ProjectID, l.TextureID, l.Semantics, l.Status, l.Fingerprint, now, now,
	)
	if isUniqueErr(err) {
		return model.ErrFingerprintExists
	}
	if err != nil {
		return fmt.Errorf("insert legend item: %w", err)
	}
	l.ID, _ = res.LastInsertId()
	return nil
}

// ByID 按 ID 查询图例项。
func (s *LegendStore) ByID(id int64) (model.LegendItem, error) {
	row := s.db.Conn().QueryRow(`SELECT `+legendCols+` FROM legend_items WHERE id = ?`, id)
	l, err := scanLegend(row)
	if errors.Is(err, sql.ErrNoRows) {
		return l, model.ErrNotFound
	}
	return l, err
}

// ByFingerprint 按指纹查询图例项。
func (s *LegendStore) ByFingerprint(fp string) (model.LegendItem, error) {
	row := s.db.Conn().QueryRow(`SELECT `+legendCols+` FROM legend_items WHERE fingerprint = ?`, fp)
	l, err := scanLegend(row)
	if errors.Is(err, sql.ErrNoRows) {
		return l, model.ErrNotFound
	}
	return l, err
}

// ListByProject 列出项目下全部图例项。
func (s *LegendStore) ListByProject(projectID int64) ([]model.LegendItem, error) {
	rows, err := s.db.Conn().Query(`SELECT `+legendCols+` FROM legend_items WHERE project_id = ? ORDER BY id`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.LegendItem
	for rows.Next() {
		l, err := scanLegend(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// UpdateStatus 更新图例项状态。
func (s *LegendStore) UpdateStatus(id int64, status string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Conn().Exec(
		`UPDATE legend_items SET status = ?, updated_at = ? WHERE id = ?`, status, now, id,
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

// CountByProject 统计项目下图例项数。
func (s *LegendStore) CountByProject(projectID int64) (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM legend_items WHERE project_id = ?`, projectID).Scan(&n)
	return n, err
}

// Count 统计全部图例项。
func (s *LegendStore) Count() (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM legend_items`).Scan(&n)
	return n, err
}
