// Package httpapi 提供 HTTP 接口层：路由注册、JSON 编解码与领域错误映射。
// 所有 API 以 /api 前缀暴露，供复核界面与自动化调用。
package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"task193-tactilegraph/internal/model"
	"task193-tactilegraph/internal/service"
)

// Server 是 HTTP 服务。
type Server struct {
	app *service.App
	mux *http.ServeMux
}

// New 构造 HTTP 服务并注册全部路由。
func New(app *service.App) *Server {
	s := &Server{app: app, mux: http.NewServeMux()}
	s.routes()
	return s
}

// Handler 返回根 handler。
func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	// 浏览器复核页面
	s.mux.HandleFunc("GET /", s.reviewPage)

	// 图形项目
	s.mux.HandleFunc("POST /api/projects", s.createProject)
	s.mux.HandleFunc("GET /api/projects", s.listProjects)
	s.mux.HandleFunc("GET /api/projects/{id}", s.getProject)
	s.mux.HandleFunc("POST /api/projects/{id}/fork", s.forkProject)

	// 区域
	s.mux.HandleFunc("POST /api/projects/{id}/regions", s.addRegion)
	s.mux.HandleFunc("GET /api/projects/{id}/regions", s.listRegions)
	s.mux.HandleFunc("PATCH /api/regions/{rid}", s.updateRegion)

	// 纹理
	s.mux.HandleFunc("POST /api/projects/{id}/textures", s.addTexture)
	s.mux.HandleFunc("GET /api/projects/{id}/textures", s.listTextures)

	// 凸线
	s.mux.HandleFunc("POST /api/projects/{id}/lines", s.addLine)
	s.mux.HandleFunc("GET /api/projects/{id}/lines", s.listLines)

	// 标签
	s.mux.HandleFunc("POST /api/projects/{id}/labels", s.addLabel)
	s.mux.HandleFunc("GET /api/projects/{id}/labels", s.listLabels)

	// 图例
	s.mux.HandleFunc("POST /api/projects/{id}/legends", s.addLegend)
	s.mux.HandleFunc("GET /api/projects/{id}/legends", s.listLegends)

	// 可达性检查与冲突
	s.mux.HandleFunc("POST /api/projects/{id}/check", s.runChecks)
	s.mux.HandleFunc("GET /api/projects/{id}/checks", s.listChecks)
	s.mux.HandleFunc("GET /api/projects/{id}/conflicts", s.listConflicts)
	s.mux.HandleFunc("POST /api/conflicts/{cid}/resolve", s.resolveConflict)

	// 复核报告
	s.mux.HandleFunc("POST /api/projects/{id}/reports", s.generateReport)
	s.mux.HandleFunc("GET /api/projects/{id}/reports", s.listReports)
	s.mux.HandleFunc("GET /api/reports/{rid}", s.getReport)
	s.mux.HandleFunc("GET /api/reports/{rid}/decisions", s.getDecisions)
	s.mux.HandleFunc("POST /api/reports/{rid}/decide", s.decide)
	s.mux.HandleFunc("POST /api/reports/{rid}/freeze", s.freeze)

	// 规范包
	s.mux.HandleFunc("POST /api/projects/{id}/publish", s.publish)
	s.mux.HandleFunc("GET /api/projects/{id}/packages", s.listPackages)
	s.mux.HandleFunc("GET /api/projects/{id}/packages/{ver}", s.getPackage)
	s.mux.HandleFunc("GET /api/projects/{id}/compare", s.compare)

	// 自检
	s.mux.HandleFunc("GET /api/stats", s.stats)
	s.mux.HandleFunc("GET /api/health", s.health)
}

// writeJSON 写出 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

// writeErr 写出错误响应并映射领域错误到 HTTP 状态码。
func writeErr(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, model.ErrNotFound):
		status = http.StatusBadRequest
	case errors.Is(err, model.ErrFingerprintExists):
		status = http.StatusConflict
	case errors.Is(err, model.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, model.ErrInvalidState):
		status = http.StatusConflict
	case errors.Is(err, model.ErrPublishedImmutable):
		status = http.StatusConflict
	case errors.Is(err, model.ErrBoundaryBroken):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, model.ErrLabelOverlap):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, model.ErrLegendMissing):
		status = http.StatusUnprocessableEntity
	case errors.Is(err, model.ErrDuplicateSemantic):
		status = http.StatusConflict
	case errors.Is(err, model.ErrUnresolvedBlocks):
		status = http.StatusConflict
	case errors.Is(err, model.ErrElementMismatch):
		status = http.StatusUnprocessableEntity
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

// pathID 解析路径参数中的整数。
func pathID(w http.ResponseWriter, r *http.Request, key string) (int64, bool) {
	raw := r.PathValue(key)
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		writeErr(w, model.ErrNotFound)
		return 0, false
	}
	return v, true
}

// decodeBody 解码请求体 JSON。
func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeErr(w, errors.New("invalid request body: "+err.Error()))
		return false
	}
	return true
}

// trimID 兼容无 {id} 模式时的路径解析（保留备用）。
func trimID(s string) string {
	parts := strings.Split(s, "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}
