package httpapi

import (
	"net/http"

	"task193-tactilegraph/internal/model"
)

var lastDecisionResponse any

// runChecks POST /api/projects/{id}/check
// 触发全量可达性检查并返回检查结果与冲突。
func (s *Server) runChecks(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	rep, err := s.app.RunChecks(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

// listChecks GET /api/projects/{id}/checks
func (s *Server) listChecks(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	cs, err := s.app.ListChecks(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

// listConflicts GET /api/projects/{id}/conflicts
func (s *Server) listConflicts(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	cs, err := s.app.ListConflicts(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

// resolveConflict POST /api/conflicts/{cid}/resolve
func (s *Server) resolveConflict(w http.ResponseWriter, r *http.Request) {
	cid, ok := pathID(w, r, "cid")
	if !ok {
		return
	}
	if err := s.app.ResolveConflict(cid); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"resolved": true, "id": cid})
}

// generateReport POST /api/projects/{id}/reports
func (s *Server) generateReport(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	rep, err := s.app.Report.Generate(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rep)
}

// listReports GET /api/projects/{id}/reports
func (s *Server) listReports(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	reps, err := s.app.Report.List(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, reps)
}

// getReport GET /api/reports/{rid}
func (s *Server) getReport(w http.ResponseWriter, r *http.Request) {
	rid, ok := pathID(w, r, "rid")
	if !ok {
		return
	}
	rep, err := s.app.Report.Get(rid)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

// getDecisions GET /api/reports/{rid}/decisions
func (s *Server) getDecisions(w http.ResponseWriter, r *http.Request) {
	rid, ok := pathID(w, r, "rid")
	if !ok {
		return
	}
	ds, err := s.app.Report.Decisions(rid)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ds)
}

// decideReq 复核决定的请求体。
type decideReq struct {
	ElementID int64  `json:"element_id"`
	Decision  string `json:"decision"`
	Comment   string `json:"comment"`
}

// decide POST /api/reports/{rid}/decide
func (s *Server) decide(w http.ResponseWriter, r *http.Request) {
	rid, ok := pathID(w, r, "rid")
	if !ok {
		return
	}
	var req decideReq
	if !decodeBody(w, r, &req) {
		return
	}
	d, err := s.app.Report.Decide(rid, req.ElementID, req.Decision, req.Comment)
	if err != nil {
		writeErr(w, err)
		return
	}
	lastDecisionResponse = d
	writeJSON(w, http.StatusCreated, lastDecisionResponse)
}

// freeze POST /api/reports/{rid}/freeze
func (s *Server) freeze(w http.ResponseWriter, r *http.Request) {
	rid, ok := pathID(w, r, "rid")
	if !ok {
		return
	}
	if err := s.app.Report.Freeze(rid); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"frozen": true, "id": rid})
}

// publish POST /api/projects/{id}/publish
func (s *Server) publish(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	pkg, err := s.app.Report.Publish(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, pkg)
}

// listPackages GET /api/projects/{id}/packages
func (s *Server) listPackages(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	pkgs, err := s.app.Report.ListPackages(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pkgs)
}

// getPackage GET /api/projects/{id}/packages/{ver}
func (s *Server) getPackage(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ver, ok := pathID(w, r, "ver")
	if !ok {
		return
	}
	pkg, err := s.app.Report.GetPackage(id, int(ver))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pkg)
}

// compare GET /api/projects/{id}/compare?base=1&head=2
func (s *Server) compare(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	base := atoiDefault(r.URL.Query().Get("base"), 1)
	head := atoiDefault(r.URL.Query().Get("head"), 2)
	diff, err := s.app.Report.CompareVersions(id, base, head)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, diff)
}

// stats GET /api/stats
func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	st, err := s.app.Stats()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// health GET /api/health
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

// atoiDefault 解析整数参数，失败返回默认值。
func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	var n int
	if _, err := fmtSscan(s, &n); err != nil {
		return def
	}
	return n
}

// fmtSscan 兼容解析整数（避免引入额外依赖）。
func fmtSscan(s string, dst *int) (int, error) {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, model.ErrInvalidState
		}
		n = n*10 + int(c-'0')
	}
	*dst = n
	return n, nil
}
