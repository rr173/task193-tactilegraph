package report_test

import (
	"errors"
	"path/filepath"
	"testing"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/service"
	"task193-tactilegraph/internal/store"
)

func TestPublishRequiresFrozenPassedReport(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "report.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	app := service.New(db)
	project, err := app.Graph.CreateProject("发布约束", "报告必须冻结")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	if _, err := app.Report.Publish(project.ID); !errors.Is(err, model.ErrInvalidState) {
		t.Fatalf("publish without report error=%v, want ErrInvalidState", err)
	}
	report, err := app.Report.Generate(project.ID)
	if err != nil {
		t.Fatalf("generate report: %v", err)
	}
	if err := app.Report.Freeze(report.ID); !errors.Is(err, model.ErrInvalidState) {
		t.Fatalf("freeze pending report error=%v, want ErrInvalidState", err)
	}
}
