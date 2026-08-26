package httpapi

import (
	"net/http"
	"strings"

	"task258-muralpigment/internal/model"
)

// handleVersionByID 处理 /api/versions/{id} 与 /api/versions/{id}/freeze、/supersede。
func (a *API) handleVersionByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/versions/")
	base := id
	if idx := strings.Index(id, "/"); idx >= 0 {
		base = id[:idx]
	}
	if base == "" {
		writeError(w, model.ErrInvalidInput)
		return
	}
	if idx := strings.Index(id, "/"); idx >= 0 {
		sub := id[idx+1:]
		switch sub {
		case "freeze":
			a.handleVersionFreeze(w, r, base)
			return
		case "supersede":
			a.handleVersionSupersede(w, r, base)
			return
		}
	}
	if r.Method != http.MethodGet {
		writeError(w, model.ErrInvalidInput)
		return
	}
	v, err := a.svc.GetVersion(base)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, v)
}

func (a *API) handleVersionFreeze(w http.ResponseWriter, r *http.Request, versionID string) {
	if r.Method != http.MethodPost {
		writeError(w, model.ErrInvalidInput)
		return
	}
	if err := a.svc.FreezeVersion(versionID); err != nil {
		writeError(w, err)
		return
	}
	v, err := a.svc.GetVersion(versionID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, v)
}

func (a *API) handleVersionSupersede(w http.ResponseWriter, r *http.Request, versionID string) {
	if r.Method != http.MethodPost {
		writeError(w, model.ErrInvalidInput)
		return
	}
	if err := a.svc.SupersedeVersion(versionID); err != nil {
		writeError(w, err)
		return
	}
	v, err := a.svc.GetVersion(versionID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, v)
}
