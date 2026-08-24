package report_test

import (
	"encoding/json"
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

// TestCompareVersionsEmptyArrays 验证版本比较在无元素差异时，
// VersionDiff 的各 slice 字段序列化为 [] 而非 null。
func TestCompareVersionsEmptyArrays(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "compare.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	app := service.New(db)
	project, err := app.Graph.CreateProject("版本比较", "空数组")
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	// 直接插入两个空元素快照的规范包版本，避免驱动完整发布流程。
	for _, ver := range []int{1, 2} {
		pkg := model.SpecPackage{
			ProjectID:   project.ID,
			Version:     ver,
			Status:      "published",
			ElementJSON: "[]",
			LegendJSON:  "[]",
		}
		if err := app.Packages.Create(&pkg); err != nil {
			t.Fatalf("create package v%d: %v", ver, err)
		}
	}

	diff, err := app.Report.CompareVersions(project.ID, 1, 2)
	if err != nil {
		t.Fatalf("compare versions: %v", err)
	}
	raw, err := json.Marshal(diff)
	if err != nil {
		t.Fatalf("marshal diff: %v", err)
	}
	want := `{"base_version":1,"head_version":2,"added_elements":[],"removed_elements":[],"changed_elements":[]}`
	if got := string(raw); got != want {
		t.Fatalf("compare diff=%s, want %s", got, want)
	}
}
