package service

import (
	"path/filepath"
	"testing"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

// TestDuplicateLegendBlocksCheckAndPublish 是重复图例语义障碍回归测试：
// 同一项目内登记语义重复的图例项后，可达性检查必须失败、存在未解决冲突，
// 且发布门禁必须以 ErrUnresolvedBlocks 阻断，确保重复语义状态在检查链路
// 中不再丢失（既不被 AddLegend 误置为 mapped，也不被 scanLegend 改写）。
func TestDuplicateLegendBlocksCheckAndPublish(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "duplegend.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	app := New(db)

	p, err := app.Graph.CreateProject("重复语义项目", "验证重复语义阻断发布")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	// 两个纹理 + 各自区域（其余检查维度不触发障碍）
	t1, err := app.Element.AddTexture(p.ID, "斜线", "diagonal", "水体")
	if err != nil {
		t.Fatalf("add texture1: %v", err)
	}
	t2, err := app.Element.AddTexture(p.ID, "网点", "dots", "森林")
	if err != nil {
		t.Fatalf("add texture2: %v", err)
	}
	if _, err := app.Graph.AddRegion(p.ID, "湖泊", "rect(0,0,10,10)", 5, 5, t1.ID, "水体", false, app.Elements); err != nil {
		t.Fatalf("add region1: %v", err)
	}
	if _, err := app.Graph.AddRegion(p.ID, "林区", "rect(20,0,30,10)", 25, 5, t2.ID, "森林", false, app.Elements); err != nil {
		t.Fatalf("add region2: %v", err)
	}
	// 登记两个语义重复的图例项（绑定到不同纹理，因此指纹不同可分别落库）：
	// 第一个为 mapped，第二个语义与第一个相同（空白差异归一后视为重复）
	// 必须落库为 duplicate_semantic，并把第一个同步刷新为 duplicate_semantic。
	lg1, err := app.Legend.AddLegend(p.ID, t1.ID, "水体")
	if err != nil {
		t.Fatalf("add legend1: %v", err)
	}
	if lg1.Status != model.LegendMapped {
		t.Fatalf("first legend should be mapped, got %s", lg1.Status)
	}
	lg2, err := app.Legend.AddLegend(p.ID, t2.ID, " 水体 ") // 空白差异归一后仍视为重复
	if err != nil {
		t.Fatalf("add legend2: %v", err)
	}
	if lg2.Status != model.LegendDuplicateSemantic {
		t.Fatalf("duplicate legend should be duplicate_semantic, got %s", lg2.Status)
	}

	// 读回验证：scanLegend 不得把 duplicate_semantic 改写为 mapped。
	// 两个语义相等的图例项应都被标为 duplicate_semantic（第一个被同步刷新）。
	legends, err := app.Legends.ListByProject(p.ID)
	if err != nil {
		t.Fatalf("list legends: %v", err)
	}
	dupCount := 0
	for _, lg := range legends {
		if lg.Status == model.LegendDuplicateSemantic {
			dupCount++
		}
	}
	if dupCount != 2 {
		t.Fatalf("expected both duplicate legends flagged duplicate_semantic on readback, got %d", dupCount)
	}

	// 可达性检查必须失败并产出未解决冲突
	rep, err := app.RunChecks(p.ID)
	if err != nil {
		t.Fatalf("run checks: %v", err)
	}
	if !rep.HasFail() {
		t.Fatalf("expected check failure on duplicate semantics")
	}
	open, err := app.ListOpenConflicts(p.ID)
	if err != nil || len(open) == 0 {
		t.Fatalf("expected open conflicts, got %d err=%v", len(open), err)
	}

	// 生成报告并冻结后，发布仍被未解决冲突阻断
	report, err := app.Report.Generate(p.ID)
	if err != nil {
		t.Fatalf("generate report: %v", err)
	}
	els, err := app.Element.ListElements(p.ID)
	if err != nil {
		t.Fatalf("list elements: %v", err)
	}
	for _, e := range els {
		if _, err := app.Report.Decide(report.ID, e.ID, model.DecisionAccept, "接受"); err != nil {
			t.Fatalf("decide %d: %v", e.ID, err)
		}
	}
	if err := app.Report.Freeze(report.ID); err != nil {
		t.Fatalf("freeze: %v", err)
	}
	// 发布门禁：未解决冲突存在 -> ErrUnresolvedBlocks
	if _, err := app.Report.Publish(p.ID); err == nil {
		t.Fatalf("expected publish blocked by duplicate semantics, but succeeded")
	}
}

// TestRunDemo 端到端演示场景：创建项目 -> 登记实体 -> 检查发现障碍 ->
// 修复 -> 复核通过 -> 发布规范包 -> 已发布项目不可编辑 -> 重启恢复。
// 与 --smoke-test 场景步骤对齐。
func TestRunDemo(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "demo.db")

	// ---------- 阶段 1：登记 ----------
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	app := New(db)
	p, err := app.Graph.CreateProject("触觉图演示", "端到端闭环")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	if p.Status != model.ProjectDraft {
		t.Fatalf("expected draft, got %s", p.Status)
	}
	t1, err := app.Element.AddTexture(p.ID, "斜线纹理", "diagonal", "水体")
	if err != nil {
		t.Fatalf("add texture: %v", err)
	}
	// 幂等：重复登记同指纹纹理返回既有实体
	t1b, err := app.Element.AddTexture(p.ID, "斜线纹理", "diagonal", "水体")
	if err != nil {
		t.Fatalf("idempotent texture: %v", err)
	}
	if t1b.ID != t1.ID {
		t.Fatalf("expected same texture id, got %d vs %d", t1b.ID, t1.ID)
	}
	if _, err := db.Conn().Exec(`DELETE FROM tactile_elements WHERE kind = ? AND target_id = ?`, model.ElementKindTexture, t1.ID); err != nil {
		t.Fatalf("remove texture view fixture: %v", err)
	}
	if _, err := app.Element.AddTexture(p.ID, "斜线纹理", "diagonal", "水体"); err != nil {
		t.Fatalf("idempotent texture replay: %v", err)
	}
	restoredTextures, err := app.Element.ListElements(p.ID)
	if err != nil || len(restoredTextures) != 1 {
		t.Fatalf("expected texture view to be restored, elements=%d err=%v", len(restoredTextures), err)
	}
	r1, err := app.Graph.AddRegion(p.ID, "湖泊", "poly(0,0,10,0,10,10,0,10)", 5, 5, t1.ID, "水体", true, app.Elements)
	if err != nil {
		t.Fatalf("add region1: %v", err)
	}
	r2, err := app.Graph.AddRegion(p.ID, "森林", "poly(20,0,30,0,30,10,20,10)", 25, 5, t1.ID, "森林", true, app.Elements)
	if err != nil {
		t.Fatalf("add region2: %v", err)
	}
	// 边界中断 + 标签遮挡 + 图例缺森林 -> 三类障碍
	if _, err := app.Graph.AddLine(p.ID, r1.ID, r2.ID, true, true, "x:15,y:5"); err != nil {
		t.Fatalf("add broken line: %v", err)
	}
	if _, err := app.Graph.AddLabel(p.ID, r1.ID, "湖", 14, 4.5, 2, 1); err != nil {
		t.Fatalf("add label: %v", err)
	}
	if _, err := app.Legend.AddLegend(p.ID, t1.ID, "水体"); err != nil {
		t.Fatalf("add legend: %v", err)
	}

	// ---------- 阶段 2：检查（预期失败） ----------
	rep, err := app.RunChecks(p.ID)
	if err != nil {
		t.Fatalf("run checks: %v", err)
	}
	if !rep.HasFail() {
		t.Fatalf("expected failures before repair")
	}
	results, err := app.ListChecks(p.ID)
	if err != nil || len(results) != 4 {
		t.Fatalf("expected 4 checks, got %d err=%v", len(results), err)
	}
	open, err := app.ListOpenConflicts(p.ID)
	if err != nil || len(open) == 0 {
		t.Fatalf("expected open conflicts, got %d err=%v", len(open), err)
	}

	// ---------- 阶段 3：修复 ----------
	t2, err := app.Element.AddTexture(p.ID, "网点纹理", "dots", "森林")
	if err != nil {
		t.Fatalf("add texture2: %v", err)
	}
	if err := app.Graph.UpdateRegionTexture(r2.ID, t2.ID, "森林"); err != nil {
		t.Fatalf("update region2: %v", err)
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
	rep, err = app.RunChecks(p.ID)
	if err != nil {
		t.Fatalf("rerun checks: %v", err)
	}
	if rep.HasFail() {
		t.Fatalf("expected pass after repair, got %s", rep.Results[0].Summary)
	}

	// ---------- 阶段 4：复核 ----------
	report, err := app.Report.Generate(p.ID)
	if err != nil {
		t.Fatalf("generate report: %v", err)
	}
	if report.Status != model.ReportPending {
		t.Fatalf("expected pending report")
	}
	els, err := app.Element.ListElements(p.ID)
	if err != nil {
		t.Fatalf("list elements: %v", err)
	}
	for _, e := range els {
		if _, err := app.Report.Decide(report.ID, e.ID, model.DecisionAccept, "满足可达性"); err != nil {
			t.Fatalf("decide accept %d: %v", e.ID, err)
		}
	}
	if err := app.Report.Freeze(report.ID); err != nil {
		t.Fatalf("freeze: %v", err)
	}

	// ---------- 阶段 5：发布 ----------
	pkg, err := app.Report.Publish(p.ID)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if pkg.Version != 1 {
		t.Fatalf("expected version 1, got %d", pkg.Version)
	}
	gp, err := app.Graph.GetProject(p.ID)
	if err != nil || gp.Status != model.ProjectPublished {
		t.Fatalf("expected published, got %+v err=%v", gp, err)
	}

	// 已发布不可编辑
	if _, err := app.Graph.AddRegion(p.ID, "非法", "poly(0,0,1,1)", 0, 0, t1.ID, "非法", false, app.Elements); err == nil {
		t.Fatalf("expected immutable error on published project")
	}
	if _, err := app.Element.AddTexture(p.ID, "非法纹理", "x", "y"); err == nil {
		t.Fatalf("expected immutable error adding texture to published project")
	}

	// ---------- 阶段 6：版本派生与重启恢复 ----------
	forked, err := app.CreateVersion(p.ID, "触觉图演示 v2")
	if err != nil {
		t.Fatalf("fork: %v", err)
	}
	if forked.Status != model.ProjectDraft {
		t.Fatalf("expected forked project draft")
	}
	forkedRegions, err := app.Regions.ListByProject(forked.ID)
	if err != nil || len(forkedRegions) != 2 {
		t.Fatalf("forked regions: %d err=%v", len(forkedRegions), err)
	}
	forkedTextures, err := app.Textures.ListByProject(forked.ID)
	if err != nil || len(forkedTextures) != 2 {
		t.Fatalf("forked textures: %d err=%v", len(forkedTextures), err)
	}
	forkedTextureIDs := map[int64]bool{}
	for _, texture := range forkedTextures {
		forkedTextureIDs[texture.ID] = true
	}
	for _, region := range forkedRegions {
		if !forkedTextureIDs[region.TextureID] {
			t.Fatalf("forked region %d still references source texture %d", region.ID, region.TextureID)
		}
	}
	forkedLines, err := app.Lines.ListByProject(forked.ID)
	if err != nil || len(forkedLines) != 2 {
		t.Fatalf("forked lines: %d err=%v", len(forkedLines), err)
	}
	forkedLabels, err := app.Labels.ListByProject(forked.ID)
	if err != nil || len(forkedLabels) != 1 {
		t.Fatalf("forked labels: %d err=%v", len(forkedLabels), err)
	}
	forkedLegends, err := app.Legends.ListByProject(forked.ID)
	if err != nil || len(forkedLegends) != 2 {
		t.Fatalf("forked legends: %d err=%v", len(forkedLegends), err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	db2, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer db2.Close()
	app2 := New(db2)
	recovered, err := app2.Graph.GetProject(p.ID)
	if err != nil {
		t.Fatalf("recover project: %v", err)
	}
	if recovered.Status != model.ProjectPublished {
		t.Fatalf("recovered status mismatch: %s", recovered.Status)
	}
	pkgs, err := app2.Report.ListPackages(p.ID)
	if err != nil || len(pkgs) != 1 {
		t.Fatalf("recovered packages: %d err=%v", len(pkgs), err)
	}
	// 版本比较
	diff, err := app2.Report.CompareVersions(p.ID, 1, 1)
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	if len(diff.AddedElements) != 0 {
		t.Fatalf("self-compare should have no additions: %v", diff.AddedElements)
	}
}
