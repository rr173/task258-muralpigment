package httpapi

import (
	"net/http"
	"strings"

	"task258-muralpigment/internal/model"
)

// handleProjects 处理 POST /api/projects 与 GET /api/projects。
func (a *API) handleProjects(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var body struct {
			Name     string `json:"name"`
			WallSite string `json:"wall_site"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeError(w, model.ErrInvalidInput)
			return
		}
		p, err := a.svc.CreateProject(body.Name, body.WallSite)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, p)
	case http.MethodGet:
		ps, err := a.svc.ListProjects()
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, map[string]any{"projects": ps})
	default:
		writeError(w, model.ErrInvalidInput)
	}
}

// handleProjectByID 处理 /api/projects/{id} 及其子资源路由。
func (a *API) handleProjectByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/projects/")
	// 去掉可能的子路径（regions / versions / advance）。
	base := id
	if idx := strings.Index(id, "/"); idx >= 0 {
		base = id[:idx]
	}
	if base == "" {
		writeError(w, model.ErrInvalidInput)
		return
	}
	// 子资源：regions / versions / advance。
	if idx := strings.Index(id, "/"); idx >= 0 {
		sub := id[idx+1:]
		switch {
		case strings.HasPrefix(sub, "regions"):
			a.handleProjectRegions(w, r, base)
			return
		case strings.HasPrefix(sub, "versions"):
			a.handleProjectVersions(w, r, base)
			return
		case sub == "advance":
			a.handleProjectAdvance(w, r, base)
			return
		}
	}

	if r.Method != http.MethodGet {
		writeError(w, model.ErrInvalidInput)
		return
	}
	p, err := a.svc.GetProject(base)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, p)
}

func (a *API) handleProjectRegions(w http.ResponseWriter, r *http.Request, projectID string) {
	if r.Method != http.MethodPost {
		regs, err := a.svc.ListRegions(projectID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, map[string]any{"regions": regs})
		return
	}
	var body struct {
		Label     string `json:"label"`
		DepthGrid string `json:"depth_grid"`
		Geom      string `json:"geom"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, model.ErrInvalidInput)
		return
	}
	reg, _, err := a.svc.ImportRegion(projectID, body.Label, body.DepthGrid, body.Geom)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, reg)
}

func (a *API) handleProjectVersions(w http.ResponseWriter, r *http.Request, projectID string) {
	if r.Method != http.MethodPost {
		vs, err := a.svc.ListVersions(projectID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, map[string]any{"versions": vs})
		return
	}
	var body struct {
		Label string `json:"label"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, model.ErrInvalidInput)
		return
	}
	v, err := a.svc.CreateVersion(projectID, body.Label)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, v)
}

func (a *API) handleProjectAdvance(w http.ResponseWriter, r *http.Request, projectID string) {
	if r.Method != http.MethodPost {
		writeError(w, model.ErrInvalidInput)
		return
	}
	if err := a.svc.AdvanceProject(projectID); err != nil {
		writeError(w, err)
		return
	}
	p, err := a.svc.GetProject(projectID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, p)
}
