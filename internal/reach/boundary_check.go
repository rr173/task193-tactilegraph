package reach

import (
	"task193-tactilegraph/internal/model"
)

// CheckBoundaryContinuity 边界连续性检查：
// 每个关键区域（IsKeyArea=true）必须至少有一条未中断的边界凸线
// （is_boundary=true 且 broken=false），否则关键区域边界不可触知，
// 判定失败并产出 conflict（element_kind=region）。
func CheckBoundaryContinuity(g *TouchGraph) (model.CheckResult, []model.Conflict) {
	// 收集每个关键区域拥有的连续边界凸线
	covered := map[int64]bool{} // regionID -> 有连续边界线
	for _, l := range g.Lines {
		if !l.IsBoundary || l.Broken {
			continue
		}
		covered[l.FromRegion] = true
		covered[l.ToRegion] = true
	}

	var conflicts []model.Conflict
	var details []map[string]any
	fail := false
	for _, r := range g.Regions {
		if !r.IsKeyArea {
			continue
		}
		if !covered[r.ID] {
			fail = true
			conflicts = append(conflicts, model.Conflict{
				ProjectID:   g.ProjectID,
				CheckType:   model.CheckBoundaryContinuity,
				ElementKind: model.ElementKindRegion,
				TargetID:    r.ID,
				Message:     "关键区域缺少连续可触知的边界凸线",
				Severity:    "error",
			})
			details = append(details, map[string]any{
				"region_id": r.ID,
				"name":      r.Name,
			})
		}
	}
	res := model.CheckResult{
		ProjectID: g.ProjectID,
		CheckType: model.CheckBoundaryContinuity,
		Details:   toJSON(details),
	}
	if fail {
		res.Status = model.CheckFail
		res.Summary = "存在关键区域边界中断"
	} else {
		res.Status = model.CheckPass
		res.Summary = "全部关键区域边界连续可触知"
	}
	return res, conflicts
}
