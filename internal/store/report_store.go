package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task193-tactilegraph/internal/model"
)

// ReportStore 负责 review_reports 与 review_decisions 表读写。
type ReportStore struct{ db *DB }

func NewReportStore(db *DB) *ReportStore { return &ReportStore{db: db} }

const reportCols = "id, project_id, status, summary, decisions, created_at, updated_at"

func scanReport(row interface{ Scan(...any) error }) (model.ReviewReport, error) {
	var r model.ReviewReport
	var ca, ua string
	if err := row.Scan(&r.ID, &r.ProjectID, &r.Status, &r.Summary, &r.Decisions, &ca, &ua); err != nil {
		return r, err
	}
	r.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	r.UpdatedAt, _ = time.Parse(time.RFC3339, ua)
	return r, nil
}

// Create 创建复核报告。
func (s *ReportStore) Create(r *model.ReviewReport) error {
	now := time.Now().UTC().Format(time.RFC3339)
	r.CreatedAt, r.UpdatedAt = time.Now().UTC(), time.Now().UTC()
	res, err := s.db.Conn().Exec(
		`INSERT INTO review_reports (project_id, status, summary, decisions, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		r.ProjectID, r.Status, r.Summary, r.Decisions, now, now,
	)
	if err != nil {
		return fmt.Errorf("insert report: %w", err)
	}
	r.ID, _ = res.LastInsertId()
	return nil
}

// ByID 按 ID 查询报告。
func (s *ReportStore) ByID(id int64) (model.ReviewReport, error) {
	row := s.db.Conn().QueryRow(`SELECT `+reportCols+` FROM review_reports WHERE id = ?`, id)
	r, err := scanReport(row)
	if errors.Is(err, sql.ErrNoRows) {
		return r, model.ErrNotFound
	}
	return r, err
}

// ListByProject 列出项目下全部报告（倒序）。
func (s *ReportStore) ListByProject(projectID int64) ([]model.ReviewReport, error) {
	rows, err := s.db.Conn().Query(`SELECT `+reportCols+` FROM review_reports WHERE project_id = ? ORDER BY id DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 初始化为空切片而非 nil，确保空集合的 JSON 响应为 [] 而非 null。
	out := make([]model.ReviewReport, 0)
	for rows.Next() {
		r, err := scanReport(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UpdateStatus 更新报告状态与决定数。
func (s *ReportStore) UpdateStatus(id int64, status string, decisions int) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Conn().Exec(
		`UPDATE review_reports SET status = ?, decisions = ?, updated_at = ? WHERE id = ?`,
		status, decisions, now, id,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// Count 统计全部报告。
func (s *ReportStore) Count() (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM review_reports`).Scan(&n)
	return n, err
}

const decisionCols = "id, report_id, element_id, decision, comment, created_at"

func scanDecision(row interface{ Scan(...any) error }) (model.ReviewDecision, error) {
	var d model.ReviewDecision
	var ca string
	if err := row.Scan(&d.ID, &d.ReportID, &d.ElementID, &d.Decision, &d.Comment, &ca); err != nil {
		return d, err
	}
	d.CreatedAt, _ = time.Parse(time.RFC3339, ca)
	return d, nil
}

// AddDecision 添加一条复核决定（同一报告对同一元素只能有一条）。
func (s *ReportStore) AddDecision(d *model.ReviewDecision) error {
	now := time.Now().UTC().Format(time.RFC3339)
	d.CreatedAt = time.Now().UTC()
	_, err := s.db.Conn().Exec(
		`INSERT OR REPLACE INTO review_decisions (report_id, element_id, decision, comment, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		d.ReportID, d.ElementID, d.Decision, d.Comment, now,
	)
	if err != nil {
		return fmt.Errorf("insert decision: %w", err)
	}
	return nil
}

// ListByReport 列出报告下的全部决定。
func (s *ReportStore) ListByReport(reportID int64) ([]model.ReviewDecision, error) {
	rows, err := s.db.Conn().Query(`SELECT `+decisionCols+` FROM review_decisions WHERE report_id = ? ORDER BY id`, reportID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// 初始化为空切片而非 nil，确保空集合的 JSON 响应为 [] 而非 null。
	out := make([]model.ReviewDecision, 0)
	for rows.Next() {
		d, err := scanDecision(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// CountDecisions 统计报告决定数。
func (s *ReportStore) CountDecisions(reportID int64) (int, error) {
	var n int
	err := s.db.Conn().QueryRow(`SELECT COUNT(*) FROM review_decisions WHERE report_id = ?`, reportID).Scan(&n)
	return n, err
}
