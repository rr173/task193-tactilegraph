package reach

import (
	"task193-tactilegraph/internal/model"
)

// CheckLegendCoverage 图例覆盖检查：
// 每个被区域使用的纹理都必须在图例中有有效映射（mapped 状态），
// 且图例项不得引用不存在的纹理（缺少引用）、不得语义重复。
// duplicate_semantic / missing_reference 状态的图例项不算有效映射，
// 也必须判定为失败，避免重复语义状态在检查链路中丢失。
// 判定失败产出 conflict（element_kind=texture）。
func CheckLegendCoverage(g *TouchGraph) (model.CheckResult, []model.Conflict) {
	// 被使用的纹理集合
	used := map[int64]bool{}
	for _, r := range g.Regions {
		if r.TextureID != 0 {
			used[r.TextureID] = true
		}
	}

	var conflicts []model.Conflict
	var details []map[string]any
	fail := false

	// 记录每个图例项是否已产出冲突，避免同一项被多条规则重复报告。
	reported := map[int64]bool{}

	// 1) 图例项引用不存在的纹理 -> missing_reference
	for _, lg := range g.Legends {
		if _, ok := g.TextureByID(lg.TextureID); ok {
			continue
		}
		fail = true
		reported[lg.ID] = true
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

	// 2) 图例语义重复：把语义相同的每个有效图例项都标记为冲突。
	// 只统计引用存在的图例项（缺失引用已在分支 1 处理）。
	semGroup := map[string][]model.LegendItem{}
	for _, lg := range g.Legends {
		if _, ok := g.TextureByID(lg.TextureID); !ok {
			continue
		}
		key := normalizeSem(lg.Semantics)
		if key == "" {
			continue
		}
		semGroup[key] = append(semGroup[key], lg)
	}
	for _, group := range semGroup {
		if len(group) < 2 {
			continue
		}
		for _, lg := range group {
			if reported[lg.ID] {
				continue
			}
			fail = true
			reported[lg.ID] = true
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
		}
	}

	// 3) 图例项处于障碍状态（duplicate_semantic / missing_reference）。
	// 即便未被语义重复分支命中（如孤立重复项被同步为 duplicate_semantic），
	// 也必须阻断覆盖通过，保证重复语义状态不丢失。
	for _, lg := range g.Legends {
		if lg.Status == model.LegendMapped || lg.Status == model.LegendDraft {
			continue
		}
		if reported[lg.ID] {
			continue
		}
		if _, ok := g.TextureByID(lg.TextureID); !ok {
			continue // 缺失引用已在分支 1 处理
		}
		fail = true
		reported[lg.ID] = true
		conflicts = append(conflicts, model.Conflict{
			ProjectID:   g.ProjectID,
			CheckType:   model.CheckLegendCoverage,
			ElementKind: model.ElementKindTexture,
			TargetID:    lg.TextureID,
			Message:     "图例项处于障碍状态",
			Severity:    "error",
		})
		details = append(details, map[string]any{
			"legend_id":  lg.ID,
			"texture_id": lg.TextureID,
			"semantics":  lg.Semantics,
			"status":     lg.Status,
			"reason":     "blocked_status",
		})
	}

	// 4) 使用中纹理缺少图例映射：仅在纹理完全没有图例项时报告。
	// 存在障碍状态图例项的纹理已由分支 1-3 以图例维度报告，不再重复产出。
	for tid := range used {
		if hasLegendItem(g.Legends, tid) {
			continue
		}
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

// hasLegendItem 判断纹理是否至少存在一个图例项（无论状态）。
// 存在图例项时不再以"缺少映射"重复报告，覆盖失败由图例维度冲突承载。
func hasLegendItem(legends []model.LegendItem, textureID int64) bool {
	for _, lg := range legends {
		if lg.TextureID == textureID {
			return true
		}
	}
	return false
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
