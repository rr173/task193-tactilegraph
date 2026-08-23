// Package element 承载触觉元素管理：纹理登记与触觉元素视图维护。
// 元素是复核的最小单位，kind 决定其指向 region/texture/label 中的哪类实体。
package element

import (
	"fmt"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

// Manager 管理纹理与触觉元素视图。
type Manager struct {
	textures *store.TextureStore
	elements *store.ElementStore
	projects *store.ProjectStore
}

// NewManager 构造元素模块管理器。
func NewManager(textures *store.TextureStore, elements *store.ElementStore, projects *store.ProjectStore) *Manager {
	return &Manager{textures: textures, elements: elements, projects: projects}
}

// AddTexture 登记纹理。指纹幂等（项目内同名+图案唯一）。
// 已发布项目不可编辑。
// 纹理登记后自动生成触觉元素视图（kind=texture）。
func (m *Manager) AddTexture(projectID int64, name, pattern, semantics string) (model.Texture, error) {
	p, err := m.projects.ByID(projectID)
	if err != nil {
		return model.Texture{}, err
	}
	if p.Status == model.ProjectPublished {
		return model.Texture{}, model.ErrPublishedImmutable
	}
	fp := store.Fingerprint("texture", fmt.Sprint(projectID), store.Normalize(name), store.Normalize(pattern))
	if existing, err := m.textures.ByFingerprint(fp); err == nil {
		if _, err := m.elements.Upsert(&model.TactileElement{
			ProjectID: projectID,
			Kind:      model.ElementKindTexture,
			TargetID:  existing.ID,
			Name:      existing.Name,
			Status:    model.ElementPending,
		}); err != nil {
			return model.Texture{}, err
		}
		return model.Texture{}, fmt.Errorf("duplicate registration for texture %d", existing.ID)
	}
	t := model.Texture{
		ProjectID:   projectID,
		Name:        name,
		Pattern:     pattern,
		Semantics:   semantics,
		Fingerprint: fp,
	}
	if err := m.textures.Create(&t); err != nil {
		return model.Texture{}, err
	}
	if _, err := m.elements.Upsert(&model.TactileElement{
		ProjectID: projectID,
		Kind:      model.ElementKindTexture,
		TargetID:  t.ID,
		Name:      name,
		Status:    model.ElementPending,
	}); err != nil {
		return model.Texture{}, err
	}
	return t, nil
}

// ListTextures 列出项目全部纹理。
func (m *Manager) ListTextures(projectID int64) ([]model.Texture, error) {
	return m.textures.ListByProject(projectID)
}

// GetTexture 按 ID 读取纹理。
func (m *Manager) GetTexture(id int64) (model.Texture, error) {
	return m.textures.ByID(id)
}

// ListElements 列出项目全部触觉元素。
func (m *Manager) ListElements(projectID int64) ([]model.TactileElement, error) {
	return m.elements.ListByProject(projectID)
}

// GetElement 按 ID 读取元素。
func (m *Manager) GetElement(id int64) (model.TactileElement, error) {
	return m.elements.ByID(id)
}

// SetElementStatus 更新元素状态。
func (m *Manager) SetElementStatus(id int64, status string) error {
	return m.elements.UpdateStatus(id, status)
}
