package graph

import (
	"errors"
	"path/filepath"
	"testing"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

func TestManagerRejectsSelfLineAndPublishedEdit(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "graph.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	projects := store.NewProjectStore(db)
	regions := store.NewRegionStore(db)
	textures := store.NewTextureStore(db)
	lines := store.NewLineStore(db)
	labels := store.NewLabelStore(db)
	elements := store.NewElementStore(db)
	manager := NewManager(projects, regions, textures, lines, labels)

	project, err := manager.CreateProject("图形约束", "边界测试")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	region, err := manager.AddRegion(project.ID, "区域", "rect", 1, 1, 0, "区域", true, elements)
	if err != nil {
		t.Fatalf("add region: %v", err)
	}
	if _, err := manager.AddLine(project.ID, region.ID, region.ID, true, false, ""); !errors.Is(err, model.ErrInvalidState) {
		t.Fatalf("self line error=%v, want ErrInvalidState", err)
	}
	other, err := manager.CreateProject("另一个图形", "隔离测试")
	if err != nil {
		t.Fatalf("create other project: %v", err)
	}
	otherTexture := model.Texture{
		ProjectID: other.ID, Name: "外部纹理", Pattern: "dots", Semantics: "外部",
		Fingerprint: store.Fingerprint("texture", "other", "dots"),
	}
	if err := textures.Create(&otherTexture); err != nil {
		t.Fatalf("create other texture: %v", err)
	}
	if _, err := manager.AddRegion(project.ID, "越界区域", "rect", 2, 2, otherTexture.ID, "外部", false, elements); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("cross-project texture error=%v, want ErrConflict", err)
	}
	localTexture := model.Texture{
		ProjectID: project.ID, Name: "本地图案", Pattern: "lines", Semantics: "本地",
		Fingerprint: store.Fingerprint("texture", "local", "lines"),
	}
	if err := textures.Create(&localTexture); err != nil {
		t.Fatalf("create local texture: %v", err)
	}
	if err := projects.UpdateStatus(project.ID, model.ProjectPublished, project.Version); err != nil {
		t.Fatalf("publish fixture: %v", err)
	}
	if _, err := manager.AddLabel(project.ID, region.ID, "禁止编辑", 0, 0, 1, 1); !errors.Is(err, model.ErrPublishedImmutable) {
		t.Fatalf("published edit error=%v, want ErrPublishedImmutable", err)
	}
	if err := manager.UpdateRegionTexture(region.ID, localTexture.ID, "本地"); !errors.Is(err, model.ErrPublishedImmutable) {
		t.Fatalf("published texture update error=%v, want ErrPublishedImmutable", err)
	}
}
