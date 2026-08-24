package element_test

import (
	"path/filepath"
	"sync"
	"testing"

	"task193-tactilegraph/internal/service"
	"task193-tactilegraph/internal/store"
)

func TestBug08_ConcurrentTextureRegistrationConverges(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "bug08.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	app := service.New(db)
	project, err := app.Graph.CreateProject("并发登记", "幂等收敛")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	const workers = 20
	start := make(chan struct{})
	ids := make(chan int64, workers)
	errs := make(chan error, workers)
	var group sync.WaitGroup
	for i := 0; i < workers; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			texture, err := app.Element.AddTexture(project.ID, "共享纹理", "dots", "共享语义")
			if err != nil {
				errs <- err
				return
			}
			ids <- texture.ID
		}()
	}
	close(start)
	group.Wait()
	close(ids)
	close(errs)
	if len(errs) != 0 {
		for err := range errs {
			t.Errorf("concurrent registration error: %v", err)
		}
	}
	if len(ids) != workers {
		t.Fatalf("successful registrations=%d, want %d", len(ids), workers)
	}
	var first int64
	for id := range ids {
		if first == 0 {
			first = id
		} else if id != first {
			t.Errorf("registration IDs diverged: %d and %d", first, id)
		}
	}
	textures, err := app.Textures.ListByProject(project.ID)
	if err != nil {
		t.Fatalf("list textures: %v", err)
	}
	if len(textures) != 1 {
		t.Fatalf("stored textures=%d, want 1", len(textures))
	}
}
