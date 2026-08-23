package reach

import (
	"task193-tactilegraph/internal/model"
)

// textureUsage 记录一种纹理被哪些区域使用、各区域语义。
type textureUsage struct {
	TextureID int64
	Pattern   string
	Semantics []string // 各使用区域的语义去重列表
	RegionIDs []int64
}

// CheckTextureDistinctness 纹理区分度检查：
// 每种纹理必须语义唯一——若两个使用同一纹理的区域语义不同
// （互斥语义），则判定为失败并产出 conflict（element_kind=texture）。
func CheckTextureDistinctness(g *TouchGraph) (model.CheckResult, []model.Conflict) {
	usage := map[int64]*textureUsage{}
	for _, r := range g.Regions {
		if r.TextureID == 0 {
			continue
		}
		u, ok := usage[r.TextureID]
		if !ok {
			u = &textureUsage{TextureID: r.TextureID}
			if t, found := g.TextureByID(r.TextureID); found {
				u.Pattern = t.Pattern
			}
			usage[r.TextureID] = u
		}
		u.Semantics = append(u.Semantics, r.Semantics)
		u.RegionIDs = append(u.RegionIDs, r.ID)
	}

	var conflicts []model.Conflict
	var details []map[string]any
	fail := false
	for tid, u := range usage {
		sem := distinct(u.Semantics)
		if len(sem) > 1 {
			fail = true
			conflicts = append(conflicts, model.Conflict{
				ProjectID:   g.ProjectID,
				CheckType:   model.CheckTextureDistinctness,
				ElementKind: model.ElementKindTexture,
				TargetID:    tid,
				Message:     "一纹理映射多个互斥语义",
				Severity:    "error",
			})
			details = append(details, map[string]any{
				"texture_id": tid,
				"pattern":    u.Pattern,
				"semantics":  sem,
				"regions":    u.RegionIDs,
			})
		}
	}
	res := model.CheckResult{
		ProjectID: g.ProjectID,
		CheckType: model.CheckTextureDistinctness,
		Details:   toJSON(details),
	}
	if fail {
		res.Status = model.CheckFail
		res.Summary = "存在纹理映射到多个互斥语义"
	} else {
		res.Status = model.CheckPass
		res.Summary = "全部纹理语义唯一"
	}
	return res, conflicts
}

// distinct 返回去重后的语义列表（保留顺序）。
func distinct(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s == "" {
			continue
		}
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
