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
	lines := store.NewLineStore(db)
	labels := store.NewLabelStore(db)
	elements := store.NewElementStore(db)
	manager := NewManager(projects, regions, lines, labels)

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
	if err := projects.UpdateStatus(project.ID, model.ProjectPublished, project.Version); err != nil {
		t.Fatalf("publish fixture: %v", err)
	}
	if _, err := manager.AddLabel(project.ID, region.ID, "禁止编辑", 0, 0, 1, 1); !errors.Is(err, model.ErrPublishedImmutable) {
		t.Fatalf("published edit error=%v, want ErrPublishedImmutable", err)
	}
}
