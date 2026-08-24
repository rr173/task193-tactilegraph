package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task193-tactilegraph/internal/model"
)

// TextureStore 负责 textures 表读写。
type TextureStore struct{ db *DB }

func NewTextureStore(db *DB) *TextureStore { return &TextureStore{db: db} }

const textureCols = "id, project_id, name, pattern, semantics, fingerprint, created_at, updated_at"

func scanTexture(row interface{ Scan(...any) error }) (model.Texture, error) {
	var t model.Texture
	var ca, ua string
	if err := row.Scan(&t.ID, &t.ProjectID, &t.Name, &t.Pattern, &t.Semantics, &t.Fingerprint, &ca, &ua); err != nil {
		return t, err
	}
	t.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	t.UpdatedAt, _ = time.Parse(time.RFC3339, ua)
	return t, nil
}

// Create 插入纹理。指纹冲突返回 model.ErrFingerprintExists。
func (s *TextureStore) Create(t *model.Texture) error {
	now := time.Now().UTC().Format(time.RFC3339)
	t.CreatedAt, t.UpdatedAt = time.Now().UTC(), time.Now().UTC()
	res, err := s.db.Conn().Exec(
		`INSERT INTO textures (project_id, name, pattern, semantics, fingerprint, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		t.ProjectID, t.Name, t.Pattern, t.Semantics, t.Fingerprint, now, now,
	)
	if isUniqueErr(err) {
		return model.ErrFingerprintExists
	}
	if err != nil {
		return fmt.Errorf("insert texture: %w", err)
	}
	t.ID, _ = res.LastInsertId()
	return nil
}

// ByID 按 ID 查询纹理。
func (s *TextureStore) ByID(id int64) (model.Texture, error) {
	row := s.db.Conn().QueryRow(`SELECT `+textureCols+` FROM textures WHERE id = ?`, id)
	t, err := scanTexture(row)
	if errors.Is(err, sql.ErrNoRows) {
		return t, model.ErrNotFound
	}
	return t, err
}

// ByFingerprint 按指纹查询纹理。
func (s *TextureStore) ByFingerprint(fp string) (model.Texture, error) {
	row := s.db.Conn().QueryRow(`SELECT `+textureCols+` FROM textures WHERE fingerprint = ?`, fp)
	t, err := scanTexture(row)
	if errors.Is(err, sql.ErrNoRows) {
		return t, model.ErrNotFound
	}
	return t, err
}

// ListByProject 列出项目下全部纹理。
func (s *TextureStore) ListByProject(projectID int64) ([]model.Texture, error) {
	rows, err := s.db.Conn().Query(`SELECT `+textureCols+` FROM textures WHERE project_id = ? ORDER BY id`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 初始化为空切片而非 nil，确保空集合的 JSON 响应为 [] 而非 null。
	out := make([]model.Texture, 0)
	for rows.Next() {
		t, err := scanTexture(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// CountByProject 统计项目下纹理数。
func (s *TextureStore) CountByProject(projectID int64) (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM textures WHERE project_id = ?`, projectID).Scan(&n)
	return n, err
}

// Count 统计全部纹理。
func (s *TextureStore) Count() (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM textures`).Scan(&n)
	return n, err
}
