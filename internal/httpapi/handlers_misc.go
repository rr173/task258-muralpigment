package httpapi

import (
	"net/http"
	"strings"

	"task258-muralpigment/internal/model"
)

// handleEvidenceByStratum 处理 /api/evidence/{stratumID}（GET 列出该层证据）。
// 证据登记挂在 /api/strata/{id}/evidence 下。
func (a *API) handleEvidenceByStratum(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/evidence/")
	if id == "" {
		writeError(w, model.ErrInvalidInput)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, model.ErrInvalidInput)
		return
	}
	evs, err := a.svc.ListEvidenceByStratum(id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, map[string]any{"evidence": evs})
}

// handleSelfCheck 返回服务健康与能力概览。
func (a *API) handleSelfCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, model.ErrInvalidInput)
		return
	}
	writeJSON(w, map[string]any{
		"service": "task258-muralpigment",
		"status":  "ok",
		"note":    "古壁画颜料层覆盖关系复核后端服务",
	})
}

// handleRoot 返回可用端点清单（非前端页面，仅便捷入口）。
func (a *API) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	examples := []string{
		"POST /api/projects",
		"GET /api/projects",
		"POST /api/projects/{id}/regions",
		"POST /api/projects/{id}/versions",
		"POST /api/projects/{id}/advance",
		"POST /api/regions/{id}/strata",
		"POST /api/regions/{id}/contacts",
		"POST /api/regions/{id}/verify-order",
		"POST /api/strata/{id}/features",
		"POST /api/strata/{id}/adjudicate",
		"POST /api/versions/{id}/freeze",
		"GET /api/selfcheck",
		"GET /ui",
	}
	writeJSON(w, map[string]any{
		"service": "task258-muralpigment",
		"note":    "古壁画颜料层覆盖关系复核后端服务，端点前缀 /api",
		"examples": examples,
	})
}
