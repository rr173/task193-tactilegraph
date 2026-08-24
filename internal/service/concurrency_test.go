package service

import (
	"path/filepath"
	"sync"
	"testing"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

// TestConcurrentIdempotentTextureRegistration 验证并发幂等登记：
// 多个请求用完全相同的纹理内容同时登记时，全部成功收敛到同一个纹理和
// 同一个触觉元素视图，不出现任一请求失败、重复纹理或多条元素视图。
func TestConcurrentIdempotentTextureRegistration(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "concurrent.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	app := New(db)
	p, err := app.Graph.CreateProject("并发登记项目", "验证并发幂等")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	const goroutines = 32
	var wg sync.WaitGroup
	results := make([]model.Texture, goroutines)
	errs := make([]error, goroutines)
	start := make(chan struct{})
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func(i int) {
			defer wg.Done()
			<-start // 同时起跑，最大化竞争窗口
			results[i], errs[i] = app.Element.AddTexture(p.ID, "斜线纹理", "diagonal", "水体")
		}(i)
	}
	close(start)
	wg.Wait()

	// 全部请求成功
	for i, err := range errs {
		if err != nil {
			t.Fatalf("goroutine %d failed: %v", i, err)
		}
	}
	// 全部收敛到同一纹理 id
	want := results[0].ID
	if want == 0 {
		t.Fatalf("expected non-zero texture id")
	}
	for i, r := range results {
		if r.ID != want {
			t.Fatalf("goroutine %d texture id %d != %d (not converged)", i, r.ID, want)
		}
	}

	// 纹理表该指纹仅一行
	textures, err := app.Element.ListTextures(p.ID)
	if err != nil || len(textures) != 1 {
		t.Fatalf("expected exactly 1 texture, got %d err=%v", len(textures), err)
	}
	if textures[0].ID != want || textures[0].Fingerprint != results[0].Fingerprint {
		t.Fatalf("texture row mismatch: got %+v want id=%d fp=%s", textures[0], want, results[0].Fingerprint)
	}

	// 元素表 (kind=texture, target_id=want) 仅一行
	elements, err := app.Element.ListElements(p.ID)
	if err != nil {
		t.Fatalf("list elements: %v", err)
	}
	var texElements []model.TactileElement
	for _, e := range elements {
		if e.Kind == model.ElementKindTexture && e.TargetID == want {
			texElements = append(texElements, e)
		}
	}
	if len(texElements) != 1 {
		t.Fatalf("expected exactly 1 texture element view, got %d", len(texElements))
	}

	// 再次幂等登记（无并发）仍返回同一纹理，且不新增行
	replay, err := app.Element.AddTexture(p.ID, "斜线纹理", "diagonal", "水体")
	if err != nil {
		t.Fatalf("idempotent replay: %v", err)
	}
	if replay.ID != want {
		t.Fatalf("replay texture id %d != %d", replay.ID, want)
	}
	if n, err := app.Textures.CountByProject(p.ID); err != nil || n != 1 {
		t.Fatalf("expected 1 texture after replay, got %d err=%v", n, err)
	}
}
