package service

import (
	"path/filepath"
	"testing"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

func TestBug03_ForkRewritesEveryCrossEntityReference(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "bug03.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	app := New(db)
	source, err := app.Graph.CreateProject("版本源图形", "引用重写")
	if err != nil {
		t.Fatalf("create source: %v", err)
	}
	texture, err := app.Element.AddTexture(source.ID, "源纹理", "lines", "源语义")
	if err != nil {
		t.Fatalf("create texture: %v", err)
	}
	first, err := app.Graph.AddRegion(source.ID, "区域一", "rect1", 0, 0, texture.ID, "源语义", true, app.Elements)
	if err != nil {
		t.Fatalf("create first region: %v", err)
	}
	second, err := app.Graph.AddRegion(source.ID, "区域二", "rect2", 10, 0, texture.ID, "源语义", true, app.Elements)
	if err != nil {
		t.Fatalf("create second region: %v", err)
	}
	if _, err := app.Graph.AddLine(source.ID, first.ID, second.ID, true, false, ""); err != nil {
		t.Fatalf("create line: %v", err)
	}
	if _, err := app.Graph.AddLabel(source.ID, first.ID, "标签", 1, 1, 1, 1); err != nil {
		t.Fatalf("create label: %v", err)
	}
	if _, err := app.Legend.AddLegend(source.ID, texture.ID, "源语义"); err != nil {
		t.Fatalf("create legend: %v", err)
	}
	if err := app.Projects.UpdateStatus(source.ID, model.ProjectPublished, source.Version); err != nil {
		t.Fatalf("publish fixture: %v", err)
	}
	forked, err := app.CreateVersion(source.ID, "版本二")
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	textures, err := app.Textures.ListByProject(forked.ID)
	if err != nil {
		t.Fatalf("list forked textures: %v", err)
	}
	textureIDs := map[int64]bool{}
	for _, item := range textures {
		textureIDs[item.ID] = true
	}
	regions, err := app.Regions.ListByProject(forked.ID)
	if err != nil {
		t.Fatalf("list forked regions: %v", err)
	}
	for _, item := range regions {
		if !textureIDs[item.TextureID] {
			t.Errorf("forked region %d references source texture %d", item.ID, item.TextureID)
		}
	}
	legends, err := app.Legends.ListByProject(forked.ID)
	if err != nil {
		t.Fatalf("list forked legends: %v", err)
	}
	for _, item := range legends {
		if !textureIDs[item.TextureID] {
			t.Errorf("forked legend %d references source texture %d", item.ID, item.TextureID)
		}
	}
}
