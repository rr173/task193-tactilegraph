package httpapi

import (
	"net/http"

	"task193-tactilegraph/internal/model"
)

// projectReq 创建项目的请求体。
type projectReq struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// createProject POST /api/projects
func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
	var req projectReq
	if !decodeBody(w, r, &req) {
		return
	}
	if req.Name == "" {
		writeErr(w, model.ErrInvalidState)
		return
	}
	p, err := s.app.Graph.CreateProject(req.Name, req.Description)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// listProjects GET /api/projects
func (s *Server) listProjects(w http.ResponseWriter, r *http.Request) {
	ps, err := s.app.Graph.ListProjects()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ps)
}

// getProject GET /api/projects/{id}
func (s *Server) getProject(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	p, err := s.app.Graph.GetProject(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// forkProject POST /api/projects/{id}/fork
func (s *Server) forkProject(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req projectReq
	if !decodeBody(w, r, &req) {
		return
	}
	if req.Name == "" {
		req.Name = "fork"
	}
	np, err := s.app.CreateVersion(id, req.Name)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, np)
}

// regionReq 登记区域的请求体。
type regionReq struct {
	Name      string  `json:"name"`
	Geometry  string  `json:"geometry"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	TextureID int64   `json:"texture_id"`
	Semantics string  `json:"semantics"`
	IsKeyArea bool    `json:"is_key_area"`
}

// addRegion POST /api/projects/{id}/regions
func (s *Server) addRegion(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req regionReq
	if !decodeBody(w, r, &req) {
		return
	}
	reg, err := s.app.Graph.AddRegion(id, req.Name, req.Geometry, req.X, req.Y, req.TextureID, req.Semantics, req.IsKeyArea, s.app.Elements)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, reg)
}

// listRegions GET /api/projects/{id}/regions
func (s *Server) listRegions(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	rs, err := s.app.Graph.ListRegions(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rs)
}

// updateRegion PATCH /api/regions/{rid}
func (s *Server) updateRegion(w http.ResponseWriter, r *http.Request) {
	rid, ok := pathID(w, r, "rid")
	if !ok {
		return
	}
	var req regionReq
	if !decodeBody(w, r, &req) {
		return
	}
	if err := s.app.Graph.UpdateRegionTexture(rid, req.TextureID, req.Semantics); err != nil {
		writeErr(w, err)
		return
	}
	reg, err := s.app.Graph.GetRegion(rid)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, reg)
}

// textureReq 登记纹理的请求体。
type textureReq struct {
	Name      string `json:"name"`
	Pattern   string `json:"pattern"`
	Semantics string `json:"semantics"`
}

// addTexture POST /api/projects/{id}/textures
func (s *Server) addTexture(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req textureReq
	if !decodeBody(w, r, &req) {
		return
	}
	t, err := s.app.Element.AddTexture(id, req.Name, req.Pattern, req.Semantics)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

// listTextures GET /api/projects/{id}/textures
func (s *Server) listTextures(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ts, err := s.app.Element.ListTextures(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ts)
}

// lineReq 登记凸线的请求体。
type lineReq struct {
	FromRegion int64  `json:"from_region"`
	ToRegion   int64  `json:"to_region"`
	IsBoundary bool   `json:"is_boundary"`
	Broken     bool   `json:"broken"`
	BreakPoint string `json:"break_point"`
}

// addLine POST /api/projects/{id}/lines
func (s *Server) addLine(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req lineReq
	if !decodeBody(w, r, &req) {
		return
	}
	l, err := s.app.Graph.AddLine(id, req.FromRegion, req.ToRegion, req.IsBoundary, req.Broken, req.BreakPoint)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, l)
}

// listLines GET /api/projects/{id}/lines
func (s *Server) listLines(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ls, err := s.app.Graph.ListLines(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ls)
}

// labelReq 登记标签的请求体。
type labelReq struct {
	RegionID int64   `json:"region_id"`
	Text     string  `json:"text"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Width    float64 `json:"width"`
	Height   float64 `json:"height"`
}

// addLabel POST /api/projects/{id}/labels
func (s *Server) addLabel(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req labelReq
	if !decodeBody(w, r, &req) {
		return
	}
	l, err := s.app.Graph.AddLabel(id, req.RegionID, req.Text, req.X, req.Y, req.Width, req.Height)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, l)
}

// listLabels GET /api/projects/{id}/labels
func (s *Server) listLabels(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ls, err := s.app.Graph.ListLabels(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ls)
}

// legendReq 登记图例项的请求体。
type legendReq struct {
	TextureID int64  `json:"texture_id"`
	Semantics string `json:"semantics"`
}

// addLegend POST /api/projects/{id}/legends
func (s *Server) addLegend(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req legendReq
	if !decodeBody(w, r, &req) {
		return
	}
	lg, err := s.app.Legend.AddLegend(id, req.TextureID, req.Semantics)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, lg)
}

// listLegends GET /api/projects/{id}/legends
func (s *Server) listLegends(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	lgs, err := s.app.Legend.ListLegends(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, lgs)
}
