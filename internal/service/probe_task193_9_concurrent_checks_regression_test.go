package service_test

import (
	"path/filepath"
	"sync"
	"testing"

	"task193-tactilegraph/internal/service"
	"task193-tactilegraph/internal/store"
)

func TestBug09_ConcurrentChecksDoNotShareMutableState(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "bug09.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	app := service.New(db)
	left, err := app.Graph.CreateProject("左图", "并发检查 A")
	if err != nil {
		t.Fatalf("create left project: %v", err)
	}
	right, err := app.Graph.CreateProject("右图", "并发检查 B")
	if err != nil {
		t.Fatalf("create right project: %v", err)
	}
	start := make(chan struct{})
	var group sync.WaitGroup
	errs := make(chan error, 40)
	for i := 0; i < 20; i++ {
		for _, projectID := range []int64{left.ID, right.ID} {
			group.Add(1)
			go func(projectID int64) {
				defer group.Done()
				<-start
				rep, err := app.RunChecks(projectID)
				if err != nil {
					errs <- err
					return
				}
			if rep.HasFail() || len(rep.Results) != 4 {
					errs <- &checkReportError{projectID: projectID}
				}
			}(projectID)
		}
	}
	close(start)
	group.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("concurrent check error: %v", err)
	}
}

type checkReportError struct{ projectID int64 }

func (e *checkReportError) Error() string { return "invalid check report for project" }
