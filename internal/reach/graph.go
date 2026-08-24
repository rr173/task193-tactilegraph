// Package reach 构建触摸可达图并执行四类可达性检查：
// 纹理区分度、边界连续性、标签间距、图例覆盖。
// 触摸可达图以区域为节点、凸线为边；检查结果写入 check_results 与
// conflicts，供复核报告与发布门禁使用。
package reach

import (
	"encoding/json"
	"fmt"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

// TouchGraph 是触摸可达图：节点=区域，边=凸线。
// 也聚合项目全部纹理、标签与图例，供检查算法读取。
type TouchGraph struct {
	ProjectID int64
	Regions   []model.Region
	Lines     []model.RaisedLine
	Textures  []model.Texture
	Labels    []model.Label
	Legends   []model.LegendItem
}

// Build 从存储加载项目数据并构建触摸可达图。
func Build(projectID int64, regions *store.RegionStore, lines *store.LineStore,
	textures *store.TextureStore, labels *store.LabelStore, legends *store.LegendStore) (*TouchGraph, error) {
	rs, err := regions.ListByProject(projectID)
	if err != nil {
		return nil, err
	}
	ls, err := lines.ListByProject(projectID)
	if err != nil {
		return nil, err
	}
	ts, err := textures.ListByProject(projectID)
	if err != nil {
		return nil, err
	}
	lb, err := labels.ListByProject(projectID)
	if err != nil {
		return nil, err
	}
	lg, err := legends.ListByProject(projectID)
	if err != nil {
		return nil, err
	}
	return &TouchGraph{
		ProjectID: projectID,
		Regions:   rs,
		Lines:     ls,
		Textures:  ts,
		Labels:    lb,
		Legends:   lg,
	}, nil
}

// RegionByID 在图中查找区域。
func (g *TouchGraph) RegionByID(id int64) (model.Region, bool) {
	for _, r := range g.Regions {
		if r.ID == id {
			return r, true
		}
	}
	return model.Region{}, false
}

// TextureByID 在图中查找纹理。
func (g *TouchGraph) TextureByID(id int64) (model.Texture, bool) {
	for _, t := range g.Textures {
		if t.ID == id {
			return t, true
		}
	}
	return model.Texture{}, false
}

// BoundaryLines 返回标记为边界的关键凸线。
func (g *TouchGraph) BoundaryLines() []model.RaisedLine {
	var out []model.RaisedLine
	for _, l := range g.Lines {
		if l.IsBoundary {
			out = append(out, l)
		}
	}
	return out
}

// CheckReport 是一次全量检查的汇总：四类检查结果 + 冲突列表。
// 空切片字段在无内容时序列化为 [] 而非 null，保持集合响应格式一致。
type CheckReport struct {
	Results   []model.CheckResult `json:"results"`
	Conflicts []model.Conflict     `json:"conflicts"`
}

// RunAll 顺序执行四类检查并持久化结果与冲突。
// 每次全量检查前先把该项目既有的未解决冲突标记为已解决，
// 再写入本次新冲突，保证 conflicts 反映最新可达性状态。
func RunAll(g *TouchGraph, checks *store.CheckStore, elements *store.ElementStore) (CheckReport, error) {
	if err := checks.ResolveAllOpen(g.ProjectID); err != nil {
		return CheckReport{}, err
	}
	// 初始化为空切片而非 nil，确保无冲突时 JSON 响应为 [] 而非 null。
	rep := CheckReport{
		Results:   make([]model.CheckResult, 0, 4),
		Conflicts: make([]model.Conflict, 0),
	}
	type checkFn func(*TouchGraph) (model.CheckResult, []model.Conflict)
	fns := []checkFn{
		CheckTextureDistinctness,
		CheckBoundaryContinuity,
		CheckLabelSpacing,
		CheckLegendCoverage,
	}
	for _, fn := range fns {
		res, conflicts := fn(g)
		if err := checks.SaveCheck(&res); err != nil {
			return rep, err
		}
		rep.Results = append(rep.Results, res)
		for i := range conflicts {
			if err := checks.SaveConflict(&conflicts[i]); err != nil {
				return rep, err
			}
			rep.Conflicts = append(rep.Conflicts, conflicts[i])
		}
		// 同步元素状态：冲突所在元素标记为对应障碍状态
		for _, c := range conflicts {
			if c.ElementKind == "" {
				continue
			}
			_ = elements.UpdateStatus(c.TargetID, elementStatusFor(c.CheckType))
		}
	}
	return rep, nil
}

// elementStatusFor 把检查类型映射到元素障碍状态。
func elementStatusFor(checkType string) string {
	switch checkType {
	case model.CheckTextureDistinctness:
		return model.ElementSemanticConflict
	case model.CheckBoundaryContinuity:
		return model.ElementBoundaryBroken
	default:
		return model.ElementPending
	}
}

// HasFail 判断检查汇总是否存在失败项。
func (rep CheckReport) HasFail() bool {
	for _, r := range rep.Results {
		if r.Status == model.CheckFail {
			return true
		}
	}
	return false
}

// toJSON 序列化细节为 JSON 字符串。
func toJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("{}")
	}
	return string(b)
}
