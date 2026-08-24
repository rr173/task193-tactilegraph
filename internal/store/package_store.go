package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task193-tactilegraph/internal/model"
)

// PackageStore 负责 spec_packages 表读写。
type PackageStore struct{ db *DB }

func NewPackageStore(db *DB) *PackageStore { return &PackageStore{db: db} }

const pkgCols = "id, project_id, version, status, element_json, legend_json, created_at"

func scanPkg(row interface{ Scan(...any) error }) (model.SpecPackage, error) {
	var p model.SpecPackage
	var ca string
	if err := row.Scan(&p.ID, &p.ProjectID, &p.Version, &p.Status, &p.ElementJSON, &p.LegendJSON, &ca); err != nil {
		return p, err
	}
	p.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	return p, nil
}

// Create 创建规范包快照。
func (s *PackageStore) Create(p *model.SpecPackage) error {
	now := time.Now().UTC().Format(time.RFC3339)
	p.CreatedAt = time.Now().UTC()
	res, err := s.db.Conn().Exec(
		`INSERT INTO spec_packages (project_id, version, status, element_json, legend_json, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		p.ProjectID, p.Version, p.Status, p.ElementJSON, p.LegendJSON, now,
	)
	if isUniqueErr(err) {
		return model.ErrFingerprintExists
	}
	if err != nil {
		return fmt.Errorf("insert spec package: %w", err)
	}
	p.ID, _ = res.LastInsertId()
	return nil
}

// ByVersion 按项目与版本查询规范包。
func (s *PackageStore) ByVersion(projectID int64, version int) (model.SpecPackage, error) {
	row := s.db.Conn().QueryRow(`SELECT `+pkgCols+` FROM spec_packages WHERE project_id = ? AND version = ?`, projectID, version)
	p, err := scanPkg(row)
	if errors.Is(err, sql.ErrNoRows) {
		return p, model.ErrNotFound
	}
	return p, err
}

// ListByProject 列出项目下全部规范包（版本倒序）。
func (s *PackageStore) ListByProject(projectID int64) ([]model.SpecPackage, error) {
	rows, err := s.db.Conn().Query(`SELECT `+pkgCols+` FROM spec_packages WHERE project_id = ? ORDER BY version DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 初始化为空切片而非 nil，确保空集合的 JSON 响应为 [] 而非 null。
	out := make([]model.SpecPackage, 0)
	for rows.Next() {
		p, err := scanPkg(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Latest 返回项目最新规范包。
func (s *PackageStore) Latest(projectID int64) (model.SpecPackage, error) {
	row := s.db.Conn().QueryRow(
		`SELECT `+pkgCols+` FROM spec_packages WHERE project_id = ? ORDER BY version DESC LIMIT 1`, projectID)
	p, err := scanPkg(row)
	if errors.Is(err, sql.ErrNoRows) {
		return p, model.ErrNotFound
	}
	return p, err
}

// CountByProject 统计项目下规范包数。
func (s *PackageStore) CountByProject(projectID int64) (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM spec_packages WHERE project_id = ?`, projectID).Scan(&n)
	return n, err
}

// Count 统计全部规范包。
func (s *PackageStore) Count() (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM spec_packages`).Scan(&n)
	return n, err
}
