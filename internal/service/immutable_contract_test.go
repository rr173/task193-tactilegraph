package service

import (
	"errors"
	"path/filepath"
	"testing"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

// TestPublishedImmutableContract 验证规范包发布后，区域、纹理、凸线、
// 标签和图例的每一种写入或修订操作都必须以 ErrPublishedImmutable 被拒绝，
// 并且只有 fork 后的版本可以继续编辑。
func TestPublishedImmutableContract(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "imm.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	app := New(db)

	p, err := app.Graph.CreateProject("不可变契约", "端到端")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	t1, err := app.Element.AddTexture(p.ID, "斜线", "diagonal", "水体")
	if err != nil {
		t.Fatalf("add texture: %v", err)
	}
	r1, err := app.Graph.AddRegion(p.ID, "湖泊", "poly(0,0,10,0,10,10,0,10)", 5, 5, t1.ID, "水体", true, app.Elements)
	if err != nil {
		t.Fatalf("add region1: %v", err)
	}
	r2, err := app.Graph.AddRegion(p.ID, "森林", "poly(20,0,30,0,30,10,20,10)", 25, 5, t1.ID, "森林", true, app.Elements)
	if err != nil {
		t.Fatalf("add region2: %v", err)
	}
	if _, err := app.Graph.AddLine(p.ID, r1.ID, r2.ID, true, true, "x:15,y:5"); err != nil {
		t.Fatalf("add broken line: %v", err)
	}
	if _, err := app.Graph.AddLabel(p.ID, r1.ID, "湖", 14, 4.5, 2, 1); err != nil {
		t.Fatalf("add label: %v", err)
	}
	if _, err := app.Legend.AddLegend(p.ID, t1.ID, "水体"); err != nil {
		t.Fatalf("add legend: %v", err)
	}

	// 走完检查 -> 修复 -> 复核 -> 冻结 -> 发布，进入 published
	if _, err := app.RunChecks(p.ID); err != nil {
		t.Fatalf("run checks: %v", err)
	}
	t2, err := app.Element.AddTexture(p.ID, "网点", "dots", "森林")
	if err != nil {
		t.Fatalf("add texture2: %v", err)
	}
	if err := app.Graph.UpdateRegionTexture(r2.ID, t2.ID, "森林"); err != nil {
		t.Fatalf("revise region: %v", err)
	}
	if _, err := app.Graph.AddLine(p.ID, r1.ID, r2.ID, true, false, ""); err != nil {
		t.Fatalf("add fixed line: %v", err)
	}
	if err := app.MoveLabelAway(p.ID); err != nil {
		t.Fatalf("move label: %v", err)
	}
	if _, err := app.Legend.AddLegend(p.ID, t2.ID, "森林"); err != nil {
		t.Fatalf("add legend2: %v", err)
	}
	if _, err := app.RunChecks(p.ID); err != nil {
		t.Fatalf("rerun checks: %v", err)
	}
	rep, err := app.Report.Generate(p.ID)
	if err != nil {
		t.Fatalf("generate report: %v", err)
	}
	els, err := app.Element.ListElements(p.ID)
	if err != nil {
		t.Fatalf("list elements: %v", err)
	}
	for _, e := range els {
		if _, err := app.Report.Decide(rep.ID, e.ID, model.DecisionAccept, "ok"); err != nil {
			t.Fatalf("decide %d: %v", e.ID, err)
		}
	}
	if err := app.Report.Freeze(rep.ID); err != nil {
		t.Fatalf("freeze: %v", err)
	}
	if _, err := app.Report.Publish(p.ID); err != nil {
		t.Fatalf("publish: %v", err)
	}
	gp, err := app.Graph.GetProject(p.ID)
	if err != nil || gp.Status != model.ProjectPublished {
		t.Fatalf("expected published, got %+v err=%v", gp, err)
	}

	// 契约：发布后区域/纹理/凸线/标签/图例的每一种写入或修订都必须拒绝。
	cases := []struct {
		name string
		fn   func() error
	}{
		{"AddTexture", func() error { _, e := app.Element.AddTexture(p.ID, "非法纹理", "x", "y"); return e }},
		{"AddRegion", func() error { _, e := app.Graph.AddRegion(p.ID, "非法区域", "poly", 0, 0, t1.ID, "非法", false, app.Elements); return e }},
		{"AddLine", func() error { _, e := app.Graph.AddLine(p.ID, r1.ID, r2.ID, false, false, ""); return e }},
		{"AddLabel", func() error { _, e := app.Graph.AddLabel(p.ID, r1.ID, "非法", 0, 0, 1, 1); return e }},
		{"AddLegend", func() error { _, e := app.Legend.AddLegend(p.ID, t1.ID, "非法"); return e }},
		{"UpdateRegionTexture", func() error { return app.Graph.UpdateRegionTexture(r2.ID, t2.ID, "非法") }},
		{"MoveLabelAway", func() error { return app.MoveLabelAway(p.ID) }},
	}
	for _, c := range cases {
		err := c.fn()
		if !errors.Is(err, model.ErrPublishedImmutable) {
			t.Errorf("published %s: got %v, want ErrPublishedImmutable", c.name, err)
		}
	}

	// 契约：只有 fork 后的版本可以继续编辑。
	forked, err := app.CreateVersion(p.ID, "不可变契约 v2")
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	if forked.Status != model.ProjectDraft {
		t.Fatalf("expected forked draft, got %s", forked.Status)
	}
	fRegions, _ := app.Regions.ListByProject(forked.ID)
	fTextures, _ := app.Textures.ListByProject(forked.ID)
	if len(fRegions) != 2 || len(fTextures) != 2 {
		t.Fatalf("forked entities mismatch: regions=%d textures=%d", len(fRegions), len(fTextures))
	}
	if _, err := app.Element.AddTexture(forked.ID, "新纹理", "newp", "新"); err != nil {
		t.Errorf("forked AddTexture should succeed, got %v", err)
	}
	if err := app.Graph.UpdateRegionTexture(fRegions[0].ID, fTextures[0].ID, "修订"); err != nil {
		t.Errorf("forked UpdateRegionTexture should succeed, got %v", err)
	}
	if _, err := app.Graph.AddLabel(forked.ID, fRegions[0].ID, "新标签", 1, 1, 1, 1); err != nil {
		t.Errorf("forked AddLabel should succeed, got %v", err)
	}
	if _, err := app.Legend.AddLegend(forked.ID, fTextures[0].ID, "新语义"); err != nil {
		t.Errorf("forked AddLegend should succeed, got %v", err)
	}
	if err := app.MoveLabelAway(forked.ID); err != nil {
		t.Errorf("forked MoveLabelAway should succeed, got %v", err)
	}
}
