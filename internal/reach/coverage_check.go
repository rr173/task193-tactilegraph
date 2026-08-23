package reach

import (
	"task193-tactilegraph/internal/model"
)

// CheckLegendCoverage 图例覆盖检查：
// 每个被区域使用的纹理都必须在图例中有映射（mapped 状态），
// 且图例项不得引用不存在的纹理（缺少引用）、不得语义重复。
// 判定失败产出 conflict（element_kind=texture 或空）。
func CheckLegendCoverage(g *TouchGraph) (model.CheckResult, []model.Conflict) {
	// 被使用的纹理集合
	used := map[int64]bool{}
	for _, r := range g.Regions {
		if r.TextureID != 0 {
			used[r.TextureID] = true
		}
	}
	// 图例映射：textureID -> legend 状态
	mapped := map[int64]string{}
	for _, lg := range g.Legends {
		mapped[lg.TextureID] = lg.Status
	}

	var conflicts []model.Conflict
	var details []map[string]any
	fail := false

	// 1) 使用中纹理缺少图例映射
	for tid := range used {
		st, ok := mapped[tid]
		if !ok || st == model.LegendMissingReference {
			fail = true
			conflicts = append(conflicts, model.Conflict{
				ProjectID:   g.ProjectID,
				CheckType:   model.CheckLegendCoverage,
				ElementKind: model.ElementKindTexture,
				TargetID:    tid,
				Message:     "使用中的纹理缺少图例映射",
				Severity:    "error",
			})
			details = append(details, map[string]any{
				"texture_id": tid,
				"reason":     "missing_mapping",
			})
		}
	}

	// 2) 图例项引用不存在的纹理
	for _, lg := range g.Legends {
		if _, ok := g.TextureByID(lg.TextureID); !ok {
			fail = true
			conflicts = append(conflicts, model.Conflict{
				ProjectID:   g.ProjectID,
				CheckType:   model.CheckLegendCoverage,
				ElementKind: model.ElementKindTexture,
				TargetID:    lg.TextureID,
				Message:     "图例项引用不存在的纹理",
				Severity:    "error",
			})
			details = append(details, map[string]any{
				"legend_id":  lg.ID,
				"texture_id": lg.TextureID,
				"reason":     "missing_reference",
			})
		}
	}

	// 3) 图例语义重复
	seenSem := map[string]int64{}
	for _, lg := range g.Legends {
		key := normalizeSem(lg.Semantics)
		if key == "" {
			continue
		}
		if prev, dup := seenSem[key]; dup && prev != lg.ID {
			fail = true
			conflicts = append(conflicts, model.Conflict{
				ProjectID:   g.ProjectID,
				CheckType:   model.CheckLegendCoverage,
				ElementKind: model.ElementKindTexture,
				TargetID:    lg.TextureID,
				Message:     "图例项语义重复",
				Severity:    "error",
			})
			details = append(details, map[string]any{
				"legend_id":  lg.ID,
				"texture_id": lg.TextureID,
				"semantics":  lg.Semantics,
				"reason":     "duplicate_semantics",
			})
		} else if !dup {
			seenSem[key] = lg.ID
		}
	}

	res := model.CheckResult{
		ProjectID: g.ProjectID,
		CheckType: model.CheckLegendCoverage,
		Details:   toJSON(details),
	}
	if fail {
		res.Status = model.CheckFail
		res.Summary = "图例覆盖不完整或存在重复语义"
	} else {
		res.Status = model.CheckPass
		res.Summary = "全部使用中纹理均有唯一图例映射"
	}
	return res, conflicts
}

// normalizeSem 规范化图例语义用于比较。
func normalizeSem(s string) string {
	out := ""
	for _, r := range s {
		if r != ' ' && r != '\t' && r != '\n' {
			out += string(r)
		}
	}
	return out
}
