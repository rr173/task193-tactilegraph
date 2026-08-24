package service

import (
	"errors"
	"path/filepath"
	"testing"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

func TestBug02_PublishedProjectRejectsEveryMutation(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "bug02.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	app := New(db)
	project, err := app.Graph.CreateProject("冻结图形", "不可变")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	texture, err := app.Element.AddTexture(project.ID, "原纹理", "lines", "原语义")
	if err != nil {
		t.Fatalf("create texture: %v", err)
	}
	region, err := app.Graph.AddRegion(project.ID, "区域", "rect", 1, 1, texture.ID, "原语义", true, app.Elements)
	if err != nil {
		t.Fatalf("create region: %v", err)
	}
	if err := app.Projects.UpdateStatus(project.ID, model.ProjectPublished, project.Version); err != nil {
		t.Fatalf("publish fixture: %v", err)
	}
	if _, err := app.Element.AddTexture(project.ID, "新纹理", "dots", "新语义"); !errors.Is(err, model.ErrPublishedImmutable) {
		t.Errorf("texture mutation error=%v, want ErrPublishedImmutable", err)
	}
	if _, err := app.Graph.AddLabel(project.ID, region.ID, "新标签", 2, 2, 1, 1); !errors.Is(err, model.ErrPublishedImmutable) {
		t.Errorf("label mutation error=%v, want ErrPublishedImmutable", err)
	}
	if err := app.Graph.UpdateRegionTexture(region.ID, texture.ID, "新语义"); !errors.Is(err, model.ErrPublishedImmutable) {
		t.Errorf("region mutation error=%v, want ErrPublishedImmutable", err)
	}
	if _, err := app.Legend.AddLegend(project.ID, texture.ID, "原语义"); !errors.Is(err, model.ErrPublishedImmutable) {
		t.Errorf("legend mutation error=%v, want ErrPublishedImmutable", err)
	}
}
