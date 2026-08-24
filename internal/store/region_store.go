package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task193-tactilegraph/internal/model"
)

// RegionStore 负责 regions 表读写。
type RegionStore struct{ db *DB }

func NewRegionStore(db *DB) *RegionStore { return &RegionStore{db: db} }

const regionCols = "id, project_id, name, geometry, x, y, texture_id, semantics, is_key_area, fingerprint, status, created_at, updated_at"

func scanRegion(row interface{ Scan(...any) error }) (model.Region, error) {
	var r model.Region
	var ka int
	var ca, ua string
	if err := row.Scan(&r.ID, &r.ProjectID, &r.Name, &r.Geometry, &r.X, &r.Y, &r.TextureID, &r.Semantics, &ka, &r.Fingerprint, &r.Status, &ca, &ua); err != nil {
		return r, err
	}
	r.IsKeyArea = ka != 0
	r.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	r.UpdatedAt, _ = time.Parse(time.RFC3339, ua)
	return r, nil
}

// Create 插入区域。指纹冲突返回 model.ErrFingerprintExists。
func (s *RegionStore) Create(r *model.Region) error {
	now := time.Now().UTC().Format(time.RFC3339)
	r.CreatedAt, r.UpdatedAt = time.Now().UTC(), time.Now().UTC()
	ka := 0
	if r.IsKeyArea {
		ka = 1
	}
	res, err := s.db.Conn().Exec(
		`INSERT INTO regions (project_id, name, geometry, x, y, texture_id, semantics, is_key_area, fingerprint, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ProjectID, r.Name, r.Geometry, r.X, r.Y, r.TextureID, r.Semantics, ka, r.Fingerprint, r.Status, now, now,
	)
	if isUniqueErr(err) {
		return model.ErrFingerprintExists
	}
	if err != nil {
		return fmt.Errorf("insert region: %w", err)
	}
	r.ID, _ = res.LastInsertId()
	return nil
}

// ByID 按 ID 查询区域。
func (s *RegionStore) ByID(id int64) (model.Region, error) {
	row := s.db.Conn().QueryRow(`SELECT `+regionCols+` FROM regions WHERE id = ?`, id)
	r, err := scanRegion(row)
	if errors.Is(err, sql.ErrNoRows) {
		return r, model.ErrNotFound
	}
	return r, err
}

// ByFingerprint 按指纹查询区域。
func (s *RegionStore) ByFingerprint(fp string) (model.Region, error) {
	row := s.db.Conn().QueryRow(`SELECT `+regionCols+` FROM regions WHERE fingerprint = ?`, fp)
	r, err := scanRegion(row)
	if errors.Is(err, sql.ErrNoRows) {
		return r, model.ErrNotFound
	}
	return r, err
}

// ListByProject 列出项目下的全部区域。
func (s *RegionStore) ListByProject(projectID int64) ([]model.Region, error) {
	rows, err := s.db.Conn().Query(`SELECT `+regionCols+` FROM regions WHERE project_id = ? ORDER BY id`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 初始化为空切片而非 nil，确保空集合的 JSON 响应为 [] 而非 null。
	out := make([]model.Region, 0)
	for rows.Next() {
		r, err := scanRegion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UpdateTexture 更新区域绑定的纹理与语义。
func (s *RegionStore) UpdateTexture(id int64, textureID int64, semantics string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Conn().Exec(
		`UPDATE regions SET texture_id = ?, semantics = ?, updated_at = ? WHERE id = ?`,
		textureID, semantics, now, id,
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

// UpdateStatus 更新区域状态。
func (s *RegionStore) UpdateStatus(id int64, status string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Conn().Exec(`UPDATE regions SET status = ?, updated_at = ? WHERE id = ?`, status, now, id)
	return err
}

// CountByProject 统计项目下区域数。
func (s *RegionStore) CountByProject(projectID int64) (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM regions WHERE project_id = ?`, projectID).Scan(&n)
	return n, err
}

// Count 统计全部区域。
func (s *RegionStore) Count() (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM regions`).Scan(&n)
	return n, err
}
