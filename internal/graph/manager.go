// Package graph 承载图形项目管理：创建项目、登记区域、维护触摸可达图
// 的节点（区域）与边（凸线），并负责项目状态机流转与幂等登记。
package graph

import (
	"fmt"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

// Manager 是图形模块的门面：组合项目、区域与凸线存储。
type Manager struct {
	projects *store.ProjectStore
	regions  *store.RegionStore
	textures *store.TextureStore
	lines    *store.LineStore
	labels   *store.LabelStore
}

// NewManager 构造图形模块管理器。
func NewManager(projects *store.ProjectStore, regions *store.RegionStore, textures *store.TextureStore, lines *store.LineStore, labels *store.LabelStore) *Manager {
	return &Manager{projects: projects, regions: regions, textures: textures, lines: lines, labels: labels}
}

// CreateProject 创建图形项目（幂等：同名+同描述指纹已存在时返回既有项目）。
func (m *Manager) CreateProject(name, description string) (model.GraphProject, error) {
	fp := store.Fingerprint("project", store.Normalize(name), store.Normalize(description))
	existing, err := m.projects.ByFingerprint(fp)
	if err == nil {
		return existing, nil
	}
	if err != model.ErrNotFound {
		return model.GraphProject{}, err
	}
	p := model.GraphProject{
		Name:        name,
		Description: description,
		Fingerprint: fp,
		Status:      model.ProjectDraft,
		Version:     1,
	}
	if err := m.projects.Create(&p); err != nil {
		return model.GraphProject{}, err
	}
	return p, nil
}

// GetProject 按 ID 读取项目。
func (m *Manager) GetProject(id int64) (model.GraphProject, error) {
	return m.projects.ByID(id)
}

// ListProjects 列出全部项目。
func (m *Manager) ListProjects() ([]model.GraphProject, error) {
	return m.projects.List()
}

// AddRegion 登记区域。指纹幂等；禁止把已存在语义绑定到其他区域的重用
// 约束在 reach 包检查（跨图形复用由 project_id 隔离天然阻断）。
// 已发布项目不可编辑。
// 区域登记后自动生成对应触觉元素视图（kind=region）。
func (m *Manager) AddRegion(projectID int64, name, geometry string, x, y float64, textureID int64, semantics string, isKey bool, elements *store.ElementStore) (model.Region, error) {
	p, err := m.projects.ByID(projectID)
	if err != nil {
		return model.Region{}, err
	}
	if p.Status == model.ProjectPublished {
		return model.Region{}, model.ErrPublishedImmutable
	}
	if textureID != 0 {
		texture, err := m.textures.ByID(textureID)
		if err != nil {
			return model.Region{}, err
		}
		if texture.ProjectID != projectID {
			return model.Region{}, fmt.Errorf("%w: texture belongs to project %d", model.ErrConflict, texture.ProjectID)
		}
	}
	fp := store.Fingerprint("region", fmt.Sprint(projectID), store.Normalize(name), store.Normalize(geometry))
	if existing, err := m.regions.ByFingerprint(fp); err == nil {
		if _, err := elements.Upsert(&model.TactileElement{
			ProjectID: projectID,
			Kind:      model.ElementKindRegion,
			TargetID:  existing.ID,
			Name:      existing.Name,
			Status:    model.ElementPending,
		}); err != nil {
			return model.Region{}, err
		}
		return existing, nil
	}
	r := model.Region{
		ProjectID:   projectID,
		Name:        name,
		Geometry:    geometry,
		X:           x,
		Y:           y,
		TextureID:   textureID,
		Semantics:   semantics,
		IsKeyArea:   isKey,
		Fingerprint: fp,
		Status:      model.ElementPending,
	}
	if err := m.regions.Create(&r); err != nil {
		return model.Region{}, err
	}
	if _, err := elements.Upsert(&model.TactileElement{
		ProjectID: projectID,
		Kind:      model.ElementKindRegion,
		TargetID:  r.ID,
		Name:      name,
		Status:    model.ElementPending,
	}); err != nil {
		return model.Region{}, err
	}
	return r, nil
}

// ListRegions 列出项目全部区域。
func (m *Manager) ListRegions(projectID int64) ([]model.Region, error) {
	return m.regions.ListByProject(projectID)
}

// GetRegion 按 ID 读取区域。
func (m *Manager) GetRegion(id int64) (model.Region, error) {
	return m.regions.ByID(id)
}

// UpdateRegionTexture 更新区域纹理与语义（修订路径，不产生新版本）。
// 已发布项目不可编辑：发布后的区域修订只能通过 fork 新版本进行。
func (m *Manager) UpdateRegionTexture(id int64, textureID int64, semantics string) error {
	region, err := m.regions.ByID(id)
	if err != nil {
		return err
	}
	p, err := m.projects.ByID(region.ProjectID)
	if err != nil {
		return err
	}
	if p.Status == model.ProjectPublished {
		return model.ErrPublishedImmutable
	}
	texture, err := m.textures.ByID(textureID)
	if err != nil {
		return err
	}
	if texture.ProjectID != region.ProjectID {
		return fmt.Errorf("%w: texture belongs to project %d", model.ErrConflict, texture.ProjectID)
	}
	return m.regions.UpdateTexture(id, textureID, semantics)
}

// AddLine 登记凸线。端点区域必须存在；禁止自我连接；已发布项目不可编辑。
func (m *Manager) AddLine(projectID int64, fromRegion, toRegion int64, isBoundary, broken bool, breakPoint string) (model.RaisedLine, error) {
	p, err := m.projects.ByID(projectID)
	if err != nil {
		return model.RaisedLine{}, err
	}
	if p.Status == model.ProjectPublished {
		return model.RaisedLine{}, model.ErrPublishedImmutable
	}
	if fromRegion == toRegion {
		return model.RaisedLine{}, fmt.Errorf("%w: line cannot self-connect", model.ErrInvalidState)
	}
	from, err := m.regions.ByID(fromRegion)
	if err != nil {
		return model.RaisedLine{}, err
	}
	to, err := m.regions.ByID(toRegion)
	if err != nil {
		return model.RaisedLine{}, err
	}
	if from.ProjectID != projectID || to.ProjectID != projectID {
		return model.RaisedLine{}, fmt.Errorf("%w: line endpoints must belong to project %d", model.ErrConflict, projectID)
	}
	fp := store.Fingerprint("line", fmt.Sprint(projectID), fmt.Sprint(fromRegion), fmt.Sprint(toRegion),
		fmt.Sprint(isBoundary), fmt.Sprint(broken))
	if existing, err := m.lines.ByFingerprint(fp); err == nil {
		return existing, nil
	}
	l := model.RaisedLine{
		ProjectID:   projectID,
		FromRegion:  fromRegion,
		ToRegion:    toRegion,
		IsBoundary:  isBoundary,
		Broken:      broken,
		BreakPoint:  breakPoint,
		Fingerprint: fp,
	}
	if err := m.lines.Create(&l); err != nil {
		return model.RaisedLine{}, err
	}
	return l, nil
}

// ListLines 列出项目全部凸线。
func (m *Manager) ListLines(projectID int64) ([]model.RaisedLine, error) {
	return m.lines.ListByProject(projectID)
}

// AddLabel 登记标签。标签需归属项目内已存在区域（region_id 可传 0 表示全局）。
// 已发布项目不可编辑：发布后的标签变更只能通过 fork 新版本进行。
func (m *Manager) AddLabel(projectID int64, regionID int64, text string, x, y, w, h float64) (model.Label, error) {
	p, err := m.projects.ByID(projectID)
	if err != nil {
		return model.Label{}, err
	}
	if p.Status == model.ProjectPublished {
		return model.Label{}, model.ErrPublishedImmutable
	}
	if regionID != 0 {
		region, err := m.regions.ByID(regionID)
		if err != nil {
			return model.Label{}, err
		}
		if region.ProjectID != projectID {
			return model.Label{}, fmt.Errorf("%w: label region belongs to project %d", model.ErrConflict, region.ProjectID)
		}
	}
	fp := store.Fingerprint("label", fmt.Sprint(projectID), store.Normalize(text),
		formatFloat(x), formatFloat(y), formatFloat(w), formatFloat(h))
	if existing, err := m.labels.ByFingerprint(fp); err == nil {
		return existing, nil
	}
	l := model.Label{
		ProjectID:   projectID,
		RegionID:    regionID,
		Text:        text,
		X:           x,
		Y:           y,
		Width:       w,
		Height:      h,
		Fingerprint: fp,
	}
	if err := m.labels.Create(&l); err != nil {
		return model.Label{}, err
	}
	return l, nil
}

// ListLabels 列出项目全部标签。
func (m *Manager) ListLabels(projectID int64) ([]model.Label, error) {
	return m.labels.ListByProject(projectID)
}

// formatFloat 复用小工具：浮点转字符串。
func formatFloat(v float64) string {
	return fmt.Sprintf("%g", v)
}
