package service

import (
	"errors"
	"path/filepath"
	"testing"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/store"
)

func TestBug05_RerunResolvesOldConflictsBeforePublish(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "bug05.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	app := New(db)
	project, err := app.Graph.CreateProject("冲突生命周期", "重跑清理")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	if err := app.Checks.SaveConflict(&model.Conflict{ProjectID: project.ID, CheckType: model.CheckBoundaryContinuity, ElementKind: model.ElementKindRegion, TargetID: 1, Message: "旧障碍", Severity: "error"}); err != nil {
		t.Fatalf("save old conflict: %v", err)
	}
	if _, err := app.RunChecks(project.ID); err != nil {
		t.Fatalf("rerun checks: %v", err)
	}
	open, err := app.ListOpenConflicts(project.ID)
	if err != nil {
		t.Fatalf("list open conflicts: %v", err)
	}
	if len(open) != 0 {
		t.Errorf("rerun left %d stale conflicts open", len(open))
	}
	if err := app.Projects.UpdateStatus(project.ID, model.ProjectPublishable, project.Version); err != nil {
		t.Fatalf("publishable fixture: %v", err)
	}
	report := model.ReviewReport{ProjectID: project.ID, Status: model.ReportFrozen, Summary: "已复核", Decisions: 0}
	if err := app.Reports.Create(&report); err != nil {
		t.Fatalf("create frozen report: %v", err)
	}
	if _, err := app.Report.Publish(project.ID); errors.Is(err, model.ErrUnresolvedBlocks) {
		t.Errorf("publish still sees an unresolved block after rerun: %v", err)
	}
}
