package service

import (
	"errors"
	"path/filepath"
	"testing"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

func TestBug01_ProjectIsolationAcrossRegistrationAndRead(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "bug01.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	app := New(db)
	first, err := app.Graph.CreateProject("主图形", "隔离")
	if err != nil {
		t.Fatalf("create first project: %v", err)
	}
	second, err := app.Graph.CreateProject("外部图形", "隔离")
	if err != nil {
		t.Fatalf("create second project: %v", err)
	}
	texture, err := app.Element.AddTexture(second.ID, "外部纹理", "dots", "外部语义")
	if err != nil {
		t.Fatalf("create external texture: %v", err)
	}
	if _, err := app.Graph.AddRegion(first.ID, "越界区域", "rect", 1, 1, texture.ID, "外部语义", false, app.Elements); !errors.Is(err, model.ErrConflict) {
		t.Errorf("cross-project region texture error=%v, want ErrConflict", err)
	}
	if _, err := app.Legend.AddLegend(first.ID, texture.ID, "外部语义"); !errors.Is(err, model.ErrConflict) {
		t.Errorf("cross-project legend texture error=%v, want ErrConflict", err)
	}
	textures, err := app.Textures.ListByProject(first.ID)
	if err != nil {
		t.Fatalf("list first project textures: %v", err)
	}
	if len(textures) != 0 {
		t.Errorf("first project leaked %d external textures", len(textures))
	}
}
