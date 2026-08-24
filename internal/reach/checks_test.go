package reach

import (
	"testing"

	"task193-tactilegraph/internal/model"
)

// TestTextureDistinctnessConflict 验证：两块区域使用同一纹理但语义
// 不同（水体 vs 森林）时，纹理区分度检查判定失败。
func TestTextureDistinctnessConflict(t *testing.T) {
	g := &TouchGraph{
		ProjectID: 1,
		Regions: []model.Region{
			{ID: 1, TextureID: 10, Semantics: "水体"},
			{ID: 2, TextureID: 10, Semantics: "森林"},
		},
		Textures: []model.Texture{{ID: 10, Pattern: "diagonal"}},
	}
	res, conflicts := CheckTextureDistinctness(g)
	if res.Status != model.CheckFail {
		t.Fatalf("expected fail, got %s", res.Status)
	}
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflicts))
	}
	if conflicts[0].TargetID != 10 {
		t.Fatalf("expected conflict on texture 10, got %d", conflicts[0].TargetID)
	}
}

// TestTextureDistinctnessPass 验证：同一纹理仅有一种语义时通过。
func TestTextureDistinctnessPass(t *testing.T) {
	g := &TouchGraph{
		ProjectID: 1,
		Regions: []model.Region{
			{ID: 1, TextureID: 10, Semantics: "水体"},
			{ID: 2, TextureID: 10, Semantics: "水体"},
			{ID: 3, TextureID: 0, Semantics: ""}, // 未绑定纹理不参与
		},
		Textures: []model.Texture{{ID: 10, Pattern: "diagonal"}},
	}
	res, conflicts := CheckTextureDistinctness(g)
	if res.Status != model.CheckPass {
		t.Fatalf("expected pass, got %s", res.Status)
	}
	if len(conflicts) != 0 {
		t.Fatalf("expected no conflicts, got %d", len(conflicts))
	}
}

// TestBoundaryContinuity 验证：关键区域无连续边界凸线时判定失败。
func TestBoundaryContinuity(t *testing.T) {
	g := &TouchGraph{
		ProjectID: 1,
		Regions: []model.Region{
			{ID: 1, Name: "关键区", IsKeyArea: true},
			{ID: 2, Name: "普通区", IsKeyArea: false},
		},
		Lines: []model.RaisedLine{
			{FromRegion: 1, ToRegion: 2, IsBoundary: true, Broken: true}, // 中断的边界线不算
		},
	}
	res, conflicts := CheckBoundaryContinuity(g)
	if res.Status != model.CheckFail {
		t.Fatalf("expected fail, got %s", res.Status)
	}
	if len(conflicts) != 1 || conflicts[0].TargetID != 1 {
		t.Fatalf("expected conflict on key region 1, got %+v", conflicts)
	}
}

// TestBoundaryContinuityPass 验证：关键区域有连续边界线时通过。
func TestBoundaryContinuityPass(t *testing.T) {
	g := &TouchGraph{
		ProjectID: 1,
		Regions: []model.Region{
			{ID: 1, Name: "关键区", IsKeyArea: true},
			{ID: 2, Name: "邻区", IsKeyArea: false},
		},
		Lines: []model.RaisedLine{
			{FromRegion: 1, ToRegion: 2, IsBoundary: true, Broken: false},
		},
	}
	res, _ := CheckBoundaryContinuity(g)
	if res.Status != model.CheckPass {
		t.Fatalf("expected pass, got %s", res.Status)
	}
}

// TestLabelSpacing 验证：标签靠近凸线（距离小于阈值）时判定失败。
func TestLabelSpacing(t *testing.T) {
	g := &TouchGraph{
		ProjectID: 1,
		Regions: []model.Region{
			{ID: 1, X: 0, Y: 0},
			{ID: 2, X: 10, Y: 0},
		},
		Lines: []model.RaisedLine{{FromRegion: 1, ToRegion: 2}},
		Labels: []model.Label{
			{ID: 7, Text: "太近", X: 4, Y: -0.5, Width: 1, Height: 1}, // 中心 (4.5,0)，距线段 0
		},
	}
	res, conflicts := CheckLabelSpacing(g)
	if res.Status != model.CheckFail {
		t.Fatalf("expected fail, got %s", res.Status)
	}
	if len(conflicts) != 1 || conflicts[0].TargetID != 7 {
		t.Fatalf("expected conflict on label 7, got %+v", conflicts)
	}
}

// TestLabelSpacingPass 验证：标签远离凸线时通过。
func TestLabelSpacingPass(t *testing.T) {
	g := &TouchGraph{
		ProjectID: 1,
		Regions: []model.Region{
			{ID: 1, X: 0, Y: 0},
			{ID: 2, X: 10, Y: 0},
		},
		Lines: []model.RaisedLine{{FromRegion: 1, ToRegion: 2}},
		Labels: []model.Label{
			{ID: 7, Text: "够远", X: 4, Y: 10, Width: 1, Height: 1}, // 中心 (4.5,10.5)，距线段 10.5
		},
	}
	res, conflicts := CheckLabelSpacing(g)
	if res.Status != model.CheckPass {
		t.Fatalf("expected pass, got %s", res.Status)
	}
	if len(conflicts) != 0 {
		t.Fatalf("expected no conflicts, got %d", len(conflicts))
	}
}

// TestLegendCoverage 验证：使用中的纹理缺少图例映射时判定失败。
func TestLegendCoverage(t *testing.T) {
	g := &TouchGraph{
		ProjectID: 1,
		Regions: []model.Region{
			{ID: 1, TextureID: 10},
		},
		Textures: []model.Texture{{ID: 10, Name: "斜线"}},
		Legends:  []model.LegendItem{}, // 无图例
	}
	res, conflicts := CheckLegendCoverage(g)
	if res.Status != model.CheckFail {
		t.Fatalf("expected fail, got %s", res.Status)
	}
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflicts))
	}
}

// TestLegendCoveragePass 验证：纹理有唯一图例映射且引用存在时通过。
func TestLegendCoveragePass(t *testing.T) {
	g := &TouchGraph{
		ProjectID: 1,
		Regions: []model.Region{
			{ID: 1, TextureID: 10},
		},
		Textures: []model.Texture{{ID: 10, Name: "斜线"}},
		Legends: []model.LegendItem{
			{ID: 1, TextureID: 10, Semantics: "水体", Status: model.LegendMapped},
		},
	}
	res, conflicts := CheckLegendCoverage(g)
	if res.Status != model.CheckPass {
		t.Fatalf("expected pass, got %s", res.Status)
	}
	if len(conflicts) != 0 {
		t.Fatalf("expected no conflicts, got %d", len(conflicts))
	}
}

func TestLegendCoverageRejectsNonMappedStatus(t *testing.T) {
	g := &TouchGraph{
		ProjectID: 1,
		Regions:   []model.Region{{ID: 1, TextureID: 10}},
		Textures:  []model.Texture{{ID: 10, Name: "斜线"}},
		Legends:   []model.LegendItem{{ID: 1, TextureID: 10, Semantics: "水体", Status: model.LegendDuplicateSemantic}},
	}
	res, conflicts := CheckLegendCoverage(g)
	if res.Status != model.CheckFail || len(conflicts) != 1 {
		t.Fatalf("expected non-mapped legend to fail, result=%+v conflicts=%+v", res, conflicts)
	}
}

// TestLegendCoverageDuplicateSemanticsBothMarked 验证：同一项目内两个图例项
// 语义重复时，覆盖检查判定失败，且两个图例项各自产出冲突（而非只标记后一项）。
func TestLegendCoverageDuplicateSemanticsBothMarked(t *testing.T) {
	g := &TouchGraph{
		ProjectID: 1,
		Regions:   []model.Region{{ID: 1, TextureID: 10}, {ID: 2, TextureID: 20}},
		Textures:  []model.Texture{{ID: 10, Name: "斜线"}, {ID: 20, Name: "网点"}},
		Legends: []model.LegendItem{
			{ID: 1, TextureID: 10, Semantics: "水体", Status: model.LegendDuplicateSemantic},
			{ID: 2, TextureID: 20, Semantics: "水体", Status: model.LegendDuplicateSemantic},
		},
	}
	res, conflicts := CheckLegendCoverage(g)
	if res.Status != model.CheckFail {
		t.Fatalf("expected fail on duplicate semantics, got %s", res.Status)
	}
	if len(conflicts) != 2 {
		t.Fatalf("expected 2 conflicts (one per duplicate legend), got %d: %+v", len(conflicts), conflicts)
	}
}

// TestPointSegDist 验证点到线段距离计算。
func TestPointSegDist(t *testing.T) {
	cases := []struct {
		px, py, ax, ay, bx, by, want float64
	}{
		{5, 1, 0, 0, 10, 0, 1},      // 垂足在线段内
		{0, 0, 0, 0, 10, 0, 0},      // 与端点重合
		{20, 5, 0, 0, 10, 0, 11.18}, // 垂足在线段外 -> 距端点 b
	}
	for _, c := range cases {
		got := pointSegDist(c.px, c.py, c.ax, c.ay, c.bx, c.by)
		if got < c.want-0.01 || got > c.want+0.01 {
			t.Fatalf("pointSegDist(%v,%v) = %v, want %v", c.px, c.py, got, c.want)
		}
	}
}
