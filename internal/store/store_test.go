package store

import (
	"path/filepath"
	"testing"

	"task193-tactilegraph/internal/model"
)

// TestStoreRoundTrip 验证核心实体在 SQLite 中的完整往返：写入、
// 读取、幂等指纹、关闭重开后的持久化恢复。
func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "roundtrip.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	// 项目
	ps := NewProjectStore(db)
	p := model.GraphProject{
		Name:        "往返测试项目",
		Description: "验证持久化",
		Fingerprint: Fingerprint("project", "往返测试项目", "验证持久化"),
		Status:      model.ProjectDraft,
		Version:     1,
	}
	if err := ps.Create(&p); err != nil {
		t.Fatalf("create project: %v", err)
	}
	// 幂等：同指纹再次创建应报 ErrFingerprintExists
	p2 := p
	if err := ps.Create(&p2); err != model.ErrFingerprintExists {
		t.Fatalf("expected ErrFingerprintExists, got %v", err)
	}

	// 区域
	rs := NewRegionStore(db)
	r := model.Region{
		ProjectID: p.ID, Name: "区域A", Geometry: "rect(0,0,10,10)",
		X: 5, Y: 5, TextureID: 0, Semantics: "水体", IsKeyArea: true,
		Fingerprint: Fingerprint("region", "1", "区域A", "rect(0,0,10,10)"),
		Status:      model.ElementPending,
	}
	if err := rs.Create(&r); err != nil {
		t.Fatalf("create region: %v", err)
	}

	// 纹理 + 图例
	ts := NewTextureStore(db)
	tx := model.Texture{ProjectID: p.ID, Name: "斜线", Pattern: "diagonal", Semantics: "水体",
		Fingerprint: Fingerprint("texture", "1", "斜线", "diagonal")}
	if err := ts.Create(&tx); err != nil {
		t.Fatalf("create texture: %v", err)
	}
	ls := NewLegendStore(db)
	lg := model.LegendItem{ProjectID: p.ID, TextureID: tx.ID, Semantics: "水体",
		Status: model.LegendMapped, Fingerprint: Fingerprint("legend", "1", "1", "水体")}
	if err := ls.Create(&lg); err != nil {
		t.Fatalf("create legend: %v", err)
	}

	// 关闭重开恢复
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	db2, err := Open(dbPath)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer db2.Close()

	got, err := NewProjectStore(db2).ByID(p.ID)
	if err != nil {
		t.Fatalf("read project after reopen: %v", err)
	}
	if got.Name != p.Name || got.Status != model.ProjectDraft {
		t.Fatalf("project mismatch after reopen: %+v", got)
	}
	regions, err := NewRegionStore(db2).ListByProject(p.ID)
	if err != nil || len(regions) != 1 {
		t.Fatalf("regions after reopen: %v len=%d", err, len(regions))
	}
	legends, err := NewLegendStore(db2).ListByProject(p.ID)
	if err != nil || len(legends) != 1 {
		t.Fatalf("legends after reopen: %v len=%d", err, len(legends))
	}
}
