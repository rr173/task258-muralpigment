package httpapi

import (
	"net/http"
	"strings"

	"task258-muralpigment/internal/model"
)

// handleRegionByID 处理 /api/regions/{id} 及其子资源（strata / contacts / verify-order / reviewed）。
func (a *API) handleRegionByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/regions/")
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
		switch {
		case strings.HasPrefix(sub, "strata"):
			a.handleRegionStrata(w, r, base)
			return
		case strings.HasPrefix(sub, "contacts"):
			a.handleRegionContacts(w, r, base)
			return
		case sub == "verify-order":
			a.handleRegionVerifyOrder(w, r, base)
			return
		case sub == "reviewed":
			a.handleRegionReviewed(w, r, base)
			return
		}
	}
	if r.Method != http.MethodGet {
		writeError(w, model.ErrInvalidInput)
		return
	}
	reg, err := a.svc.GetRegion(base)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, reg)
}

func (a *API) handleRegionStrata(w http.ResponseWriter, r *http.Request, regionID string) {
	if r.Method != http.MethodPost {
		ss, err := a.svc.ListStrata(regionID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, map[string]any{"strata": ss})
		return
	}
	var body struct {
		Label        string  `json:"label"`
		ZOrder       int     `json:"z_order"`
		TopDepth     float64 `json:"top_depth"`
		BottomDepth  float64 `json:"bottom_depth"`
		Color        string  `json:"color"`
		Material     string  `json:"material"`
		BoundaryType string  `json:"boundary_type"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, model.ErrInvalidInput)
		return
	}
	s, err := a.svc.AddStratum(regionID, body.Label, body.ZOrder, body.TopDepth, body.BottomDepth, body.Color, body.Material, body.BoundaryType)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, s)
}

func (a *API) handleRegionContacts(w http.ResponseWriter, r *http.Request, regionID string) {
	if r.Method != http.MethodPost {
		cs, err := a.svc.ListContacts(regionID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, map[string]any{"contacts": cs})
		return
	}
	var body struct {
		UpperID string             `json:"upper_stratum_id"`
		LowerID string             `json:"lower_stratum_id"`
		Kind    model.ContactKind  `json:"kind"`
		Note    string             `json:"note"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, model.ErrInvalidInput)
		return
	}
	c, err := a.svc.CreateContact(regionID, body.UpperID, body.LowerID, body.Kind, body.Note)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, c)
}

func (a *API) handleRegionVerifyOrder(w http.ResponseWriter, r *http.Request, regionID string) {
	if r.Method != http.MethodPost {
		writeError(w, model.ErrInvalidInput)
		return
	}
	rep, err := a.svc.VerifyRegionOrder(regionID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, rep)
}

func (a *API) handleRegionReviewed(w http.ResponseWriter, r *http.Request, regionID string) {
	if r.Method != http.MethodPost {
		writeError(w, model.ErrInvalidInput)
		return
	}
	if err := a.svc.MarkRegionReviewed(regionID); err != nil {
		writeError(w, err)
		return
	}
	reg, err := a.svc.GetRegion(regionID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, reg)
}
