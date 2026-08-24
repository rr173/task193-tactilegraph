// Package legend 承载图例语义管理：把纹理绑定到语义，维护图例项状态机
// （draft -> mapped / duplicate_semantic / missing_reference）。
// 图例覆盖检查依赖本模块：每个项目内被区域使用的纹理都应有映射。
package legend

import (
	"fmt"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

// Manager 管理图例项。
type Manager struct {
	legends  *store.LegendStore
	textures *store.TextureStore
	projects *store.ProjectStore
}

// NewManager 构造图例模块管理器。
func NewManager(legends *store.LegendStore, textures *store.TextureStore, projects *store.ProjectStore) *Manager {
	return &Manager{legends: legends, textures: textures, projects: projects}
}

// AddLegend 登记图例项：把纹理绑定语义。
// 约束：纹理必须存在（否则 missing_reference）；项目内语义不得与
// 其他图例项重复（否则 duplicate_semantic）；已发布项目不可编辑。
// 语义重复时新图例项落库为 duplicate_semantic，并把语义相同的既有
// 图例项一并刷新为 duplicate_semantic，避免重复语义状态在检查链路中丢失。
func (m *Manager) AddLegend(projectID int64, textureID int64, semantics string) (model.LegendItem, error) {
	p, err := m.projects.ByID(projectID)
	if err != nil {
		return model.LegendItem{}, err
	}
	if p.Status == model.ProjectPublished {
		return model.LegendItem{}, model.ErrPublishedImmutable
	}
	texture, err := m.textures.ByID(textureID)
	if err != nil {
		return model.LegendItem{}, fmt.Errorf("%w: texture %d", model.ErrLegendMissing, textureID)
	}
	if texture.ProjectID != projectID {
		return model.LegendItem{}, fmt.Errorf("%w: texture belongs to project %d", model.ErrConflict, texture.ProjectID)
	}
	fp := store.Fingerprint("legend", fmt.Sprint(projectID), fmt.Sprint(textureID), store.Normalize(semantics))
	if existing, err := m.legends.ByFingerprint(fp); err == nil {
		return existing, nil
	}
	status := model.LegendMapped
	// 语义重复检查：项目内既有图例项与本次语义相同时，新项落库为
	// duplicate_semantic，并把所有同语义既有项刷新为 duplicate_semantic。
	list, err := m.legends.ListByProject(projectID)
	if err != nil {
		return model.LegendItem{}, err
	}
	for _, it := range list {
		if store.Normalize(it.Semantics) == store.Normalize(semantics) {
			status = model.LegendDuplicateSemantic
			break
		}
	}
	li := model.LegendItem{
		ProjectID:   projectID,
		TextureID:   textureID,
		Semantics:   semantics,
		Status:      status,
		Fingerprint: fp,
	}
	if err := m.legends.Create(&li); err != nil {
		return model.LegendItem{}, err
	}
	if status == model.LegendDuplicateSemantic {
		for _, it := range list {
			if store.Normalize(it.Semantics) == store.Normalize(semantics) {
				_ = m.legends.UpdateStatus(it.ID, model.LegendDuplicateSemantic)
			}
		}
	}
	return li, nil
}

// ListLegends 列出项目全部图例项。
func (m *Manager) ListLegends(projectID int64) ([]model.LegendItem, error) {
	return m.legends.ListByProject(projectID)
}

// GetLegend 按 ID 读取图例项。
func (m *Manager) GetLegend(id int64) (model.LegendItem, error) {
	return m.legends.ByID(id)
}

// UpdateStatus 更新图例项状态。
func (m *Manager) UpdateStatus(id int64, status string) error {
	return m.legends.UpdateStatus(id, status)
}
