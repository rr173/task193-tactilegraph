// Package smoke 实现 --smoke-test 自检流程：真实创建图形项目、区域、
// 纹理、凸线、标签、图例，运行全量可达性检查，模拟复核决定，关闭并
// 重新打开数据库验证持久化与重启恢复，最后以 0 退出码结束。
package smoke

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/service"
	"task193-tactilegraph/internal/store"
)

// Run 执行端到端自检。dbPath 为数据库文件路径；返回 nil 表示全部通过。
func Run(dbPath string) error {
	step := func(n int, name string, fn func() error) error {
		fmt.Printf("[smoke %d/7] %s ...\n", n, name)
		if err := fn(); err != nil {
			return fmt.Errorf("smoke step %d (%s): %w", n, name, err)
		}
		return nil
	}

	var projectID int64
	var reportID int64
	var textureID int64

	// 第一步：创建项目与全部实体
	if err := step(1, "创建图形项目与实体", func() error {
		db, err := store.Open(dbPath)
		if err != nil {
			return err
		}
		defer db.Close()
		app := service.New(db)

		p, err := app.Graph.CreateProject("触觉地图样例", "验证纹理语义可达性复核闭环")
		if err != nil {
			return err
		}
		projectID = p.ID

		// 两块区域使用同一纹理但语义不同（触发纹理区分度冲突）
		t1, err := app.Element.AddTexture(projectID, "斜线纹理", "diagonal", "水体")
		if err != nil {
			return err
		}
		textureID = t1.ID

		r1, err := app.Graph.AddRegion(projectID, "湖泊区域", "poly(0,0,10,0,10,10,0,10)", 5, 5, t1.ID, "水体", true, app.Elements)
		if err != nil {
			return err
		}
		r2, err := app.Graph.AddRegion(projectID, "森林区域", "poly(20,0,30,0,30,10,20,10)", 25, 5, t1.ID, "森林", true, app.Elements)
		if err != nil {
			return err
		}
		// 关键区域边界凸线：湖泊到森林，但中断（触发边界连续性冲突）
		if _, err := app.Graph.AddLine(projectID, r1.ID, r2.ID, true, true, "x:15,y:5"); err != nil {
			return err
		}
		// 标签越过触摸路径（标签中心靠近凸线线段）
		if _, err := app.Graph.AddLabel(projectID, r1.ID, "湖", 14, 4.5, 2, 1); err != nil {
			return err
		}
		// 图例：为纹理登记映射
		if _, err := app.Legend.AddLegend(projectID, t1.ID, "水体"); err != nil {
			return err
		}
		// 获取一个元素视图用于复核
		els, err := app.Element.ListElements(projectID)
		if err != nil {
			return err
		}
		if len(els) == 0 {
			return fmt.Errorf("no elements created")
		}
		return nil
	}); err != nil {
		return err
	}

	// 第二步：运行可达性检查，预期存在障碍
	if err := step(2, "运行可达性检查（预期存在障碍）", func() error {
		db, err := store.Open(dbPath)
		if err != nil {
			return err
		}
		defer db.Close()
		app := service.New(db)
		rep, err := app.RunChecks(projectID)
		if err != nil {
			return err
		}
		if !rep.HasFail() {
			return fmt.Errorf("expected check failures, got none")
		}
		// 检查四类检查均已落库
		results, err := app.ListChecks(projectID)
		if err != nil {
			return err
		}
		if len(results) != 4 {
			return fmt.Errorf("expected 4 check results, got %d", len(results))
		}
		open, err := app.ListOpenConflicts(projectID)
		if err != nil {
			return err
		}
		if len(open) == 0 {
			return fmt.Errorf("expected open conflicts")
		}
		return nil
	}); err != nil {
		return err
	}

	// 第三步：修复障碍（更换纹理语义 + 修复边界 + 移动标签）
	if err := step(3, "修复障碍后重新检查", func() error {
		db, err := store.Open(dbPath)
		if err != nil {
			return err
		}
		defer db.Close()
		app := service.New(db)

		// 查区域并修订：森林区域换新纹理
		regions, err := app.Graph.ListRegions(projectID)
		if err != nil {
			return err
		}
		// 登记第二个纹理并绑定到森林区域
		t2, err := app.Element.AddTexture(projectID, "网点纹理", "dots", "森林")
		if err != nil {
			return err
		}
		for _, r := range regions {
			if r.Name == "森林区域" {
				if err := app.Graph.UpdateRegionTexture(r.ID, t2.ID, "森林"); err != nil {
					return err
				}
			}
		}
		// 修复边界：新增一条未中断的边界线
		if err := app.RepairBoundary(projectID, regions[0].ID, regions[1].ID); err != nil {
			return err
		}
		// 移动标签远离路径
		if err := app.MoveLabelAway(projectID); err != nil {
			return err
		}
		// 为森林纹理补图例
		if _, err := app.Legend.AddLegend(projectID, t2.ID, "森林"); err != nil {
			return err
		}
		rep, err := app.RunChecks(projectID)
		if err != nil {
			return err
		}
		if rep.HasFail() {
			return fmt.Errorf("checks still failing after repair: %s", rep.Results[0].Summary)
		}
		return nil
	}); err != nil {
		return err
	}

	// 第四步：生成复核报告并作出接受决定
	if err := step(4, "生成复核报告并复核", func() error {
		db, err := store.Open(dbPath)
		if err != nil {
			return err
		}
		defer db.Close()
		app := service.New(db)
		rep, err := app.Report.Generate(projectID)
		if err != nil {
			return err
		}
		reportID = rep.ID
		if rep.Status != model.ReportPending {
			return fmt.Errorf("expected pending report, got %s", rep.Status)
		}
		// 接受全部元素
		els, err := app.Element.ListElements(projectID)
		if err != nil {
			return err
		}
		for _, e := range els {
			if _, err := app.Report.Decide(reportID, e.ID, model.DecisionAccept, "可达性满足"); err != nil {
				return err
			}
		}
		// 冻结报告
		if err := app.Report.Freeze(reportID); err != nil {
			return err
		}
		rep, err = app.Report.Get(reportID)
		if err != nil {
			return err
		}
		if rep.Status != model.ReportFrozen {
			return fmt.Errorf("expected frozen report, got %s", rep.Status)
		}
		return nil
	}); err != nil {
		return err
	}

	// 第五步：发布规范包
	if err := step(5, "发布规范包", func() error {
		db, err := store.Open(dbPath)
		if err != nil {
			return err
		}
		defer db.Close()
		app := service.New(db)
		pkg, err := app.Report.Publish(projectID)
		if err != nil {
			return err
		}
		if pkg.Version != 1 {
			return fmt.Errorf("expected version 1, got %d", pkg.Version)
		}
		// 解析快照验证元素与图例绑定（element_json 为元素数组）
		var els []model.TactileElement
		if err := json.Unmarshal([]byte(pkg.ElementJSON), &els); err != nil {
			return err
		}
		if len(els) == 0 {
			return fmt.Errorf("package element snapshot empty")
		}
		return nil
	}); err != nil {
		return err
	}

	// 第六步：验证已发布项目不可直接编辑
	if err := step(6, "验证已发布项目不可直接编辑", func() error {
		db, err := store.Open(dbPath)
		if err != nil {
			return err
		}
		defer db.Close()
		app := service.New(db)
		p, err := app.Graph.GetProject(projectID)
		if err != nil {
			return err
		}
		if p.Status != model.ProjectPublished {
			return fmt.Errorf("expected published project, got %s", p.Status)
		}
		// 尝试在已发布项目登记区域应被拒绝
		if _, err := app.Graph.AddRegion(projectID, "非法区域", "poly(0,0,1,1)", 0, 0, textureID, "非法", false, app.Elements); err == nil {
			return fmt.Errorf("expected error adding region to published project")
		}
		return nil
	}); err != nil {
		return err
	}

	// 第七步：关闭并重新打开数据库验证重启恢复
	if err := step(7, "重启恢复验证", func() error {
		// 先关闭（此前每步 defer 已关闭）
		db, err := store.Open(dbPath)
		if err != nil {
			return err
		}
		app := service.New(db)
		// 从同一数据库恢复：项目、报告、规范包、统计
		p, err := app.Graph.GetProject(projectID)
		if err != nil {
			db.Close()
			return err
		}
		if p.Status != model.ProjectPublished {
			db.Close()
			return fmt.Errorf("recovered project status mismatch")
		}
		rep, err := app.Report.Get(reportID)
		if err != nil {
			db.Close()
			return err
		}
		if rep.Status != model.ReportFrozen {
			db.Close()
			return fmt.Errorf("recovered report status mismatch")
		}
		pkgs, err := app.Report.ListPackages(projectID)
		if err != nil {
			db.Close()
			return err
		}
		if len(pkgs) != 1 {
			db.Close()
			return fmt.Errorf("recovered packages mismatch")
		}
		st, err := app.Stats()
		if err != nil {
			db.Close()
			return err
		}
		fmt.Printf("[smoke 7/7] 恢复统计: %+v\n", st)
		db.Close()
		return nil
	}); err != nil {
		return err
	}

	fmt.Println("[smoke] 全部自检通过")
	return nil
}

// Main 是 smoke 命令入口：参数为数据库路径。
func Main(args []string) {
	dbPath := "smoke.db"
	if len(args) > 0 && args[0] != "" {
		dbPath = args[0]
	}
	start := time.Now()
	if err := Run(dbPath); err != nil {
		fmt.Fprintf(os.Stderr, "[smoke] FAIL: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("[smoke] 耗时 %s\n", time.Since(start).Round(time.Millisecond))
}
