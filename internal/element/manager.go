// Package element 承载触觉元素管理：纹理登记与触觉元素视图维护。
// 元素是复核的最小单位，kind 决定其指向 region/texture/label 中的哪类实体。
package element

import (
	"fmt"
	"sync"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

// Manager 管理纹理与触觉元素视图。
type Manager struct {
	textures *store.TextureStore
	elements *store.ElementStore
	projects *store.ProjectStore

	// regMu 保护 regLocks map；regLocks 对每个纹理指纹分片一把锁，
	// 使"用完全相同纹理内容并发登记"的请求串行化到同一登记点，
	// 从而全部收敛到同一纹理与同一元素视图，而非互相竞争失败。
	regMu    sync.Mutex
	regLocks map[string]*sync.Mutex
}

// NewManager 构造元素模块管理器。
func NewManager(textures *store.TextureStore, elements *store.ElementStore, projects *store.ProjectStore) *Manager {
	return &Manager{textures: textures, elements: elements, projects: projects, regLocks: make(map[string]*sync.Mutex)}
}

// lockForFingerprint 返回某纹理指纹专属的登记锁，按需创建。
// 不同指纹的请求互不阻塞；同指纹的并发请求在此排队，串行执行登记。
func (m *Manager) lockForFingerprint(fp string) *sync.Mutex {
	m.regMu.Lock()
	defer m.regMu.Unlock()
	l, ok := m.regLocks[fp]
	if !ok {
		l = &sync.Mutex{}
		m.regLocks[fp] = l
	}
	return l
}

// AddTexture 登记纹理。指纹幂等（项目内同名+图案唯一）。
// 并发安全：多个请求用完全相同纹理内容并发登记时，全部成功收敛到
// 同一纹理与同一元素视图，无任一请求失败。
// 已发布项目不可编辑。纹理登记后自动维护触觉元素视图（kind=texture）。
func (m *Manager) AddTexture(projectID int64, name, pattern, semantics string) (model.Texture, error) {
	p, err := m.projects.ByID(projectID)
	if err != nil {
		return model.Texture{}, err
	}
	if p.Status == model.ProjectPublished {
		return model.Texture{}, model.ErrPublishedImmutable
	}
	fp := store.Fingerprint("texture", fmt.Sprint(projectID), store.Normalize(name), store.Normalize(pattern))
	// 串行化同指纹登记：命中既有或并发竞争，都收敛到同一行。
	m.lockForFingerprint(fp).Lock()
	defer m.lockForFingerprint(fp).Unlock()

	t := model.Texture{
		ProjectID:   projectID,
		Name:        name,
		Pattern:     pattern,
		Semantics:   semantics,
		Fingerprint: fp,
	}
	// 纹理登记并发幂等：新建或命中既有指纹均回填 t 并返回 nil。
	// 撞 UNIQUE（另一并发请求已抢先建立）时 Upsert 回查既有纹理回填 t。
	if _, err := m.textures.Upsert(&t); err != nil {
		return model.Texture{}, err
	}
	// 元素视图幂等：新建或命中既有纹理，都保证存在一条 kind=texture 视图，
	// 且并发请求经 ElementStore.Upsert 收敛到同一行。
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
