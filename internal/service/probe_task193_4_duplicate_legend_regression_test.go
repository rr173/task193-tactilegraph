package service

import (
	"path/filepath"
	"testing"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

func TestBug04_DuplicateLegendSemanticsBlockCoverage(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "bug04.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	app := New(db)
	project, err := app.Graph.CreateProject("图例语义", "重复语义")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	t1, err := app.Element.AddTexture(project.ID, "纹理一", "lines", "水体")
	if err != nil {
		t.Fatalf("texture one: %v", err)
	}
	t2, err := app.Element.AddTexture(project.ID, "纹理二", "dots", "森林")
	if err != nil {
		t.Fatalf("texture two: %v", err)
	}
	if _, err := app.Graph.AddRegion(project.ID, "区域一", "rect1", 0, 0, t1.ID, "水体", false, app.Elements); err != nil {
		t.Fatalf("region one: %v", err)
	}
	if _, err := app.Graph.AddRegion(project.ID, "区域二", "rect2", 10, 0, t2.ID, "森林", false, app.Elements); err != nil {
		t.Fatalf("region two: %v", err)
	}
	if _, err := app.Legend.AddLegend(project.ID, t1.ID, "同一语义"); err != nil {
		t.Fatalf("legend one: %v", err)
	}
	duplicate, err := app.Legend.AddLegend(project.ID, t2.ID, "同一语义")
	if err != nil {
		t.Fatalf("legend two: %v", err)
	}
	if duplicate.Status != model.LegendDuplicateSemantic {
		t.Errorf("duplicate legend status=%q, want %q", duplicate.Status, model.LegendDuplicateSemantic)
	}
	checks, err := app.RunChecks(project.ID)
	if err != nil {
		t.Fatalf("run checks: %v", err)
	}
	if checks.Results[3].Status != model.CheckFail {
		t.Errorf("duplicate legend semantics status=%q, want fail", checks.Results[3].Status)
	}
}
