// Package report 承载复核报告与规范包发布：聚合可达性检查结果生成
// 复核报告，接受复核决定，冻结通过的报告，并发布绑定元素与图例版本
// 的不可变规范包。已发布图形不可直接编辑，修改只能创建新版本。
package report

import (
	"encoding/json"
	"fmt"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/reach"
	"task193-tactilegraph/internal/store"
)

// Service 是报告模块的核心编排。
type Service struct {
	reports  *store.ReportStore
	checks   *store.CheckStore
	projects *store.ProjectStore
	elements *store.ElementStore
	packages *store.PackageStore
	regions  *store.RegionStore
	textures *store.TextureStore
	lines    *store.LineStore
	labels   *store.LabelStore
	legends  *store.LegendStore
}

// NewService 构造报告模块服务。
func NewService(reports *store.ReportStore, checks *store.CheckStore, projects *store.ProjectStore,
	elements *store.ElementStore, packages *store.PackageStore, regions *store.RegionStore,
	textures *store.TextureStore, lines *store.LineStore, labels *store.LabelStore, legends *store.LegendStore) *Service {
	return &Service{
		reports:  reports,
		checks:   checks,
		projects: projects,
		elements: elements,
		packages: packages,
		regions:  regions,
		textures: textures,
		lines:    lines,
		labels:   labels,
		legends:  legends,
	}
}

// Generate 为项目生成复核报告：运行全量可达性检查并聚合结果。
// 报告初始状态 pending（待确认），summary 记录失败项数量。
func (s *Service) Generate(projectID int64) (model.ReviewReport, error) {
	p, err := s.projects.ByID(projectID)
	if err != nil {
		return model.ReviewReport{}, err
	}
	if p.Status == model.ProjectPublished {
		return model.ReviewReport{}, fmt.Errorf("%w: cannot review published project", model.ErrPublishedImmutable)
	}
	g, err := reach.Build(projectID, s.regions, s.lines, s.textures, s.labels, s.legends)
	if err != nil {
		return model.ReviewReport{}, err
	}
	rep, err := reach.RunAll(g, s.checks, s.elements)
	if err != nil {
		return model.ReviewReport{}, err
	}
	summary := "可达性检查通过"
	if rep.HasFail() {
		summary = fmt.Sprintf("存在 %d 项可达性障碍", len(rep.Conflicts))
		// 项目状态流转：存在障碍 -> blocked
		if p.Status != model.ProjectBlocked {
			_ = s.projects.UpdateStatus(projectID, model.ProjectBlocked, p.Version)
		}
	} else {
		// 无障碍 -> 可发布
		if p.Status != model.ProjectPublishable {
			_ = s.projects.UpdateStatus(projectID, model.ProjectPublishable, p.Version)
		}
	}
	r := model.ReviewReport{
		ProjectID: projectID,
		Status:    model.ReportPending,
		Summary:   summary,
	}
	if err := s.reports.Create(&r); err != nil {
		return model.ReviewReport{}, err
	}
	return r, nil
}

// List 列出项目全部报告。
func (s *Service) List(projectID int64) ([]model.ReviewReport, error) {
	return s.reports.ListByProject(projectID)
}

// Get 读取报告。
func (s *Service) Get(id int64) (model.ReviewReport, error) {
	return s.reports.ByID(id)
}

// Decisions 读取报告全部决定。
func (s *Service) Decisions(reportID int64) ([]model.ReviewDecision, error) {
	return s.reports.ListByReport(reportID)
}

// Decide 复核者对元素做出决定。同一报告对同一元素只能有一条决定
// （UNIQUE(report_id, element_id)）；决定落定后按规则推进报告状态：
// 全部决定为 accept -> passed；存在 reject/revise -> failed。
func (s *Service) Decide(reportID, elementID int64, decision, comment string) (model.ReviewDecision, error) {
	r, err := s.reports.ByID(reportID)
	if err != nil {
		return model.ReviewDecision{}, err
	}
	if r.Status == model.ReportFrozen {
		return model.ReviewDecision{}, fmt.Errorf("%w: frozen report", model.ErrInvalidState)
	}
	element, err := s.elements.ByID(elementID)
	if err != nil {
		return model.ReviewDecision{}, err
	}
	if element.ProjectID != r.ProjectID {
		return model.ReviewDecision{}, fmt.Errorf("%w: element belongs to project %d", model.ErrElementMismatch, element.ProjectID)
	}
	switch decision {
	case model.DecisionAccept, model.DecisionReject, model.DecisionRevise:
	default:
		return model.ReviewDecision{}, fmt.Errorf("%w: bad decision %q", model.ErrInvalidState, decision)
	}
	d := model.ReviewDecision{
		ReportID:  reportID,
		ElementID: elementID,
		Decision:  decision,
		Comment:   comment,
	}
	if err := s.reports.AddDecision(&d); err != nil {
		return model.ReviewDecision{}, err
	}
	// 元素状态联动：accept -> reachable；revise -> revised；reject 保持障碍
	switch decision {
	case model.DecisionAccept:
		_ = s.elements.UpdateStatus(elementID, model.ElementReachable)
	case model.DecisionRevise:
		_ = s.elements.UpdateStatus(elementID, model.ElementRevised)
	}
	// 重新评估报告状态
	decisions, err := s.reports.ListByReport(reportID)
	if err != nil {
		return model.ReviewDecision{}, err
	}
	allAccept := true
	for _, dd := range decisions {
		if dd.Decision != model.DecisionAccept {
			allAccept = false
			break
		}
	}
	status := model.ReportPending
	if allAccept {
		status = model.ReportPassed
	} else {
		status = model.ReportFailed
	}
	_ = s.reports.UpdateStatus(reportID, status, len(decisions))
	return d, nil
}

// Freeze 冻结已通过的报告：状态 passed -> frozen。
func (s *Service) Freeze(reportID int64) error {
	r, err := s.reports.ByID(reportID)
	if err != nil {
		return err
	}
	if r.Status != model.ReportPassed {
		return fmt.Errorf("%w: only passed report can be frozen", model.ErrInvalidState)
	}
	return s.reports.UpdateStatus(reportID, model.ReportFrozen, r.Decisions)
}

// Snapshot 采集项目元素与图例快照，用于规范包。
type Snapshot struct {
	Elements []model.TactileElement `json:"elements"`
	Legends  []model.LegendItem     `json:"legends"`
}

// Publish 发布规范包：项目必须处于 publishable 且存在已通过并冻结的
// 复核报告；快照绑定当前元素与图例版本；发布后项目状态置 published，
// 后续修改只能创建新版本（由 service 层派生新项目实现）。
func (s *Service) Publish(projectID int64) (model.SpecPackage, error) {
	p, err := s.projects.ByID(projectID)
	if err != nil {
		return model.SpecPackage{}, err
	}
	if p.Status != model.ProjectPublishable && p.Status != model.ProjectPendingReview {
		return model.SpecPackage{}, fmt.Errorf("%w: project %s", model.ErrInvalidState, p.Status)
	}
	open, err := s.checks.ListOpenByProject(projectID)
	if err != nil {
		return model.SpecPackage{}, err
	}
	if len(open) > 0 {
		return model.SpecPackage{}, model.ErrUnresolvedBlocks
	}
	// 必须有已冻结的通过报告
	reports, err := s.reports.ListByProject(projectID)
	if err != nil {
		return model.SpecPackage{}, err
	}
	hasFrozen := false
	for _, r := range reports {
		if r.Status == model.ReportFrozen {
			hasFrozen = true
			break
		}
	}
	if !hasFrozen {
		return model.SpecPackage{}, fmt.Errorf("%w: no frozen passed report", model.ErrInvalidState)
	}
	elements, err := s.elements.ListByProject(projectID)
	if err != nil {
		return model.SpecPackage{}, err
	}
	legends, err := s.legends.ListByProject(projectID)
	if err != nil {
		return model.SpecPackage{}, err
	}
	snap := Snapshot{Elements: elements, Legends: legends}
	elJSON, _ := json.Marshal(snap.Elements)
	lgJSON, _ := json.Marshal(snap.Legends)
	version := p.Version
	pkg := model.SpecPackage{
		ProjectID:   projectID,
		Version:     version,
		Status:      "published",
		ElementJSON: string(elJSON),
		LegendJSON:  string(lgJSON),
	}
	if err := s.packages.Create(&pkg); err != nil {
		return model.SpecPackage{}, err
	}
	if err := s.projects.UpdateStatus(projectID, model.ProjectPublished, version); err != nil {
		return model.SpecPackage{}, err
	}
	return pkg, nil
}

// ListPackages 列出项目规范包。
func (s *Service) ListPackages(projectID int64) ([]model.SpecPackage, error) {
	return s.packages.ListByProject(projectID)
}

// GetPackage 按版本读取规范包。
func (s *Service) GetPackage(projectID int64, version int) (model.SpecPackage, error) {
	return s.packages.ByVersion(projectID, version)
}

// CompareVersions 比较两个规范包版本的元素差异。
func (s *Service) CompareVersions(projectID int64, base, head int) (model.VersionDiff, error) {
	b, err := s.packages.ByVersion(projectID, base)
	if err != nil {
		return model.VersionDiff{}, err
	}
	h, err := s.packages.ByVersion(projectID, head)
	if err != nil {
		return model.VersionDiff{}, err
	}
	bSet := elementSet(b.ElementJSON)
	hSet := elementSet(h.ElementJSON)
	// 初始化为空切片而非 nil，确保无差异时 JSON 响应为 [] 而非 null。
	diff := model.VersionDiff{
		BaseVersion:     base,
		HeadVersion:     head,
		AddedElements:   make([]string, 0),
		RemovedElements: make([]string, 0),
		ChangedElements: make([]string, 0),
	}
	for k, v := range hSet {
		if _, ok := bSet[k]; !ok {
			diff.AddedElements = append(diff.AddedElements, v)
		}
	}
	for k, v := range bSet {
		if _, ok := hSet[k]; !ok {
			diff.RemovedElements = append(diff.RemovedElements, v)
		}
	}
	// 同名同 kind 元素视为未变化（简单版本比较）
	for k := range bSet {
		if _, ok := hSet[k]; ok {
			diff.ChangedElements = append(diff.ChangedElements, bSet[k])
		}
	}
	return diff, nil
}

// elementSet 把元素快照 JSON 解析为 kind:targetID -> name 的映射。
func elementSet(raw string) map[string]string {
	out := map[string]string{}
	var els []model.TactileElement
	if err := json.Unmarshal([]byte(raw), &els); err != nil {
		return out
	}
	for _, e := range els {
		out[fmt.Sprintf("%s:%d", e.Kind, e.TargetID)] = e.Name
	}
	return out
}
