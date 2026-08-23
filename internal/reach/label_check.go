package reach

import (
	"math"

	"task193-tactilegraph/internal/model"
)

// 标签到凸线的最小安全间距；小于该距离视为标签遮挡触摸路径。
const minLabelPathGap = 2.0

// CheckLabelSpacing 标签间距检查：
// 每个标签矩形不得越过任何触摸路径（凸线线段）。
// 通过计算标签中心到线段的最小距离，距离小于 minLabelPathGap 视为越过。
// 判定失败产出 conflict（element_kind=label）。
func CheckLabelSpacing(g *TouchGraph) (model.CheckResult, []model.Conflict) {
	var conflicts []model.Conflict
	var details []map[string]any
	fail := false

	for _, lb := range g.Labels {
		cx := lb.X + lb.Width/2
		cy := lb.Y + lb.Height/2
		for _, line := range g.Lines {
			from, okF := g.RegionByID(line.FromRegion)
			if !okF {
				continue
			}
			to, okT := g.RegionByID(line.ToRegion)
			if !okT {
				continue
			}
			d := pointSegDist(cx, cy, from.X, from.Y, to.X, to.Y)
			if d < minLabelPathGap {
				fail = true
				conflicts = append(conflicts, model.Conflict{
					ProjectID:   g.ProjectID,
					CheckType:   model.CheckLabelSpacing,
					ElementKind: model.ElementKindLabel,
					TargetID:    lb.ID,
					Message:     "标签越过触摸路径",
					Severity:    "error",
				})
				details = append(details, map[string]any{
					"label_id": lb.ID,
					"text":     lb.Text,
					"gap":      math.Round(d*100) / 100,
				})
				break // 每个标签只报告一次
			}
		}
	}
	res := model.CheckResult{
		ProjectID: g.ProjectID,
		CheckType: model.CheckLabelSpacing,
		Details:   toJSON(details),
	}
	if fail {
		res.Status = model.CheckFail
		res.Summary = "存在标签遮挡触摸路径"
	} else {
		res.Status = model.CheckPass
		res.Summary = "全部标签与触摸路径保持安全间距"
	}
	return res, conflicts
}

// pointSegDist 计算点 (px,py) 到线段 (ax,ay)-(bx,by) 的最短距离。
func pointSegDist(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	len2 := dx*dx + dy*dy
	if len2 == 0 {
		return math.Hypot(px-ax, py-ay)
	}
	t := ((px-ax)*dx + (py-ay)*dy) / len2
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	projX, projY := ax+t*dx, ay+t*dy
	return math.Hypot(px-projX, py-projY)
}
