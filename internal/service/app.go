// Package service 是应用编排层：组合 graph/element/legend/reach/report
// 各业务模块与 store 持久化层，向 HTTP 层暴露聚合操作与自检统计。
package service

import (
	"fmt"

	"task193-tactilegraph/internal/element"
	"task193-tactilegraph/internal/graph"
	"task193-tactilegraph/internal/legend"
	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/reach"
	"task193-tactilegraph/internal/report"
	"task193-tactilegraph/internal/store"
)

// App 是服务门面，持有全部模块与存储。
type App struct {
	Graph   *graph.Manager
	Element *element.Manager
	Legend  *legend.Manager
	Report  *report.Service

	Store    *store.DB
	Projects *store.ProjectStore
	Regions  *store.RegionStore
	Textures *store.TextureStore
	Lines    *store.LineStore
	Labels   *store.LabelStore
	Legends  *store.LegendStore
	Elements *store.ElementStore
	Checks   *store.CheckStore
	Reports  *store.ReportStore
	Packages *store.PackageStore
}

// New 构造应用服务。
func New(db *store.DB) *App {
	projects := store.NewProjectStore(db)
	regions := store.NewRegionStore(db)
	textures := store.NewTextureStore(db)
	lines := store.NewLineStore(db)
	labels := store.NewLabelStore(db)
	legends := store.NewLegendStore(db)
	elements := store.NewElementStore(db)
	checks := store.NewCheckStore(db)
	reports := store.NewReportStore(db)
	packages := store.NewPackageStore(db)

	return &App{
		Graph:    graph.NewManager(projects, regions, textures, lines, labels),
		Element:  element.NewManager(textures, elements, projects),
		Legend:   legend.NewManager(legends, textures, projects),
		Report:   report.NewService(reports, checks, projects, elements, packages, regions, textures, lines, labels, legends),
		Store:    db,
		Projects: projects,
		Regions:  regions,
		Textures: textures,
		Lines:    lines,
		Labels:   labels,
		Legends:  legends,
		Elements: elements,
		Checks:   checks,
		Reports:  reports,
		Packages: packages,
	}
}

// Stats 汇总全库统计。
func (a *App) Stats() (model.StatSummary, error) {
	var s model.StatSummary
	var err error
	if s.Projects, err = a.Projects.Count(); err != nil {
		return s, err
	}
	if s.Regions, err = a.Regions.Count(); err != nil {
		return s, err
	}
	if s.Textures, err = a.Textures.Count(); err != nil {
		return s, err
	}
	if s.Lines, err = a.Lines.Count(); err != nil {
		return s, err
	}
	if s.Labels, err = a.Labels.Count(); err != nil {
		return s, err
	}
	if s.Legends, err = a.Legends.Count(); err != nil {
		return s, err
	}
	if s.Elements, err = a.Elements.Count(); err != nil {
		return s, err
	}
	if s.Conflicts, err = a.Checks.CountAll(); err != nil {
		return s, err
	}
	if s.OpenBlocks, err = a.Checks.CountOpen(); err != nil {
		return s, err
	}
	if s.Reports, err = a.Reports.Count(); err != nil {
		return s, err
	}
	if s.Packages, err = a.Packages.Count(); err != nil {
		return s, err
	}
	return s, nil
}

// RunChecks 对项目执行全量可达性检查并返回汇总。
func (a *App) RunChecks(projectID int64) (reach.CheckReport, error) {
	g, err := reach.Build(projectID, a.Regions, a.Lines, a.Textures, a.Labels, a.Legends)
	if err != nil {
		return reach.CheckReport{}, err
	}
	return reach.RunAll(g, a.Checks, a.Elements)
}

// ListChecks 列出项目检查结果。
func (a *App) ListChecks(projectID int64) ([]model.CheckResult, error) {
	return a.Checks.ListByProject(projectID)
}

// ListConflicts 列出项目冲突详情。
func (a *App) ListConflicts(projectID int64) ([]model.Conflict, error) {
	return a.Checks.ListConflictsByProject(projectID)
}

// ListOpenConflicts 列出项目未解决冲突。
func (a *App) ListOpenConflicts(projectID int64) ([]model.Conflict, error) {
	return a.Checks.ListOpenByProject(projectID)
}

// ResolveConflict 解决一条冲突。
func (a *App) ResolveConflict(id int64) error {
	return a.Checks.MarkResolved(id)
}

// RepairBoundary 为两个区域之间补一条未中断的边界凸线（smoke 修复用）。
func (a *App) RepairBoundary(projectID, r1, r2 int64) error {
	_, err := a.Graph.AddLine(projectID, r1, r2, true, false, "")
	return err
}

// MoveLabelAway 把所有标签移离触摸路径（smoke 修复用）：
// 把标签整体右移 100 个单位，远离凸线。已发布项目不可编辑。
func (a *App) MoveLabelAway(projectID int64) error {
	p, err := a.Projects.ByID(projectID)
	if err != nil {
		return err
	}
	if p.Status == model.ProjectPublished {
		return model.ErrPublishedImmutable
	}
	labels, err := a.Labels.ListByProject(projectID)
	if err != nil {
		return err
	}
	for _, l := range labels {
		if err := a.Labels.UpdatePosition(l.ID, l.X+100, l.Y, l.Width, l.Height); err != nil {
			return err
		}
	}
	return nil
}

// formatFloat 浮点转字符串小工具。
func formatFloat(v float64) string {
	return fmt.Sprintf("%g", v)
}

// CreateVersion 从已发布项目创建新版本（复制基础数据，version+1）。
// 已发布图形不可直接编辑：任何修改只能创建新版本。
func (a *App) CreateVersion(projectID int64, name string) (model.GraphProject, error) {
	p, err := a.Projects.ByID(projectID)
	if err != nil {
		return model.GraphProject{}, err
	}
	if p.Status != model.ProjectPublished {
		return model.GraphProject{}, fmt.Errorf("%w: only published projects can fork version", model.ErrInvalidState)
	}
	np, err := a.Graph.CreateProject(name, p.Description)
	if err != nil {
		return model.GraphProject{}, err
	}
	// 先复制纹理并建立旧 ID -> 新 ID 映射，避免区域继续引用旧版本数据。
	textures, err := a.Textures.ListByProject(projectID)
	if err != nil {
		return model.GraphProject{}, err
	}
	textureIDs := make(map[int64]int64, len(textures))
	for _, t := range textures {
		nt, err := a.Element.AddTexture(np.ID, t.Name, t.Pattern, t.Semantics)
		if err != nil {
			return model.GraphProject{}, err
		}
		textureIDs[t.ID] = nt.ID
	}

	// 复制区域，并重写其纹理引用。
	regions, err := a.Regions.ListByProject(projectID)
	if err != nil {
		return model.GraphProject{}, err
	}
	for _, r := range regions {
		newTextureID := int64(0)
		if r.TextureID != 0 {
			var ok bool
			newTextureID, ok = textureIDs[r.TextureID]
			if !ok {
				return model.GraphProject{}, fmt.Errorf("%w: texture %d missing from source project", model.ErrConflict, r.TextureID)
			}
		}
		if _, err := a.Graph.AddRegion(np.ID, r.Name, r.Geometry, r.X, r.Y, newTextureID, r.Semantics, r.IsKeyArea, a.Elements); err != nil {
			return model.GraphProject{}, err
		}
	}

	// 复制区域、凸线、标签和图例，并重写所有跨实体引用。
	newRegions, err := a.Regions.ListByProject(np.ID)
	if err != nil {
		return model.GraphProject{}, err
	}
	regionIDs := make(map[int64]int64, len(regions))
	for i := range regions {
		regionIDs[regions[i].ID] = newRegions[i].ID
	}
	lines, err := a.Lines.ListByProject(projectID)
	if err != nil {
		return model.GraphProject{}, err
	}
	for _, l := range lines {
		if _, err := a.Graph.AddLine(np.ID, regionIDs[l.FromRegion], regionIDs[l.ToRegion], l.IsBoundary, l.Broken, l.BreakPoint); err != nil {
			return model.GraphProject{}, err
		}
	}
	labels, err := a.Labels.ListByProject(projectID)
	if err != nil {
		return model.GraphProject{}, err
	}
	for _, l := range labels {
		newRegionID := int64(0)
		if l.RegionID != 0 {
			newRegionID = regionIDs[l.RegionID]
		}
		if _, err := a.Graph.AddLabel(np.ID, newRegionID, l.Text, l.X, l.Y, l.Width, l.Height); err != nil {
			return model.GraphProject{}, err
		}
	}
	legends, err := a.Legends.ListByProject(projectID)
	if err != nil {
		return model.GraphProject{}, err
	}
	for _, l := range legends {
		newTextureID, ok := textureIDs[l.TextureID]
		if !ok {
			return model.GraphProject{}, fmt.Errorf("%w: texture %d missing from source legend", model.ErrConflict, l.TextureID)
		}
		if _, err := a.Legend.AddLegend(np.ID, newTextureID, l.Semantics); err != nil {
			return model.GraphProject{}, err
		}
	}
	_ = a.Projects.UpdateStatus(np.ID, model.ProjectDraft, 2)
	return np, nil
}
