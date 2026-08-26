package httpapi

import (
	"net/http"
	"strings"

	"task258-muralpigment/internal/model"
)

// handleStratumByID 处理 /api/strata/{id} 及其子资源（features / adjudicate / evidence）。
func (a *API) handleStratumByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/strata/")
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
		case strings.HasPrefix(sub, "features"):
			a.handleStratumFeatures(w, r, base)
			return
		case strings.HasPrefix(sub, "adjudicate"):
			a.handleStratumAdjudicate(w, r, base)
			return
		case strings.HasPrefix(sub, "evidence"):
			a.handleEvidenceByStratum(w, r)
			return
		}
	}
	if r.Method != http.MethodGet {
		writeError(w, model.ErrInvalidInput)
		return
	}
	s, err := a.svc.GetStratum(base)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, s)
}

func (a *API) handleStratumFeatures(w http.ResponseWriter, r *http.Request, stratumID string) {
	if r.Method != http.MethodPost {
		fs, err := a.svc.ListFeatures(stratumID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, map[string]any{"features": fs})
		return
	}
	var body struct {
		Element   string  `json:"element"`
		WeightPct float64 `json:"weight_pct"`
		Unit      string  `json:"unit"`
		Method    string  `json:"method"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, model.ErrInvalidInput)
		return
	}
	f, err := a.svc.AddFeature(stratumID, body.Element, body.WeightPct, body.Unit, body.Method)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, f)
}

func (a *API) handleStratumAdjudicate(w http.ResponseWriter, r *http.Request, stratumID string) {
	if r.Method != http.MethodPost {
		writeError(w, model.ErrInvalidInput)
		return
	}
	var body struct {
		VersionID string `json:"version_id"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, model.ErrInvalidInput)
		return
	}
	adj, err := a.svc.AdjudicateStratum(stratumID, body.VersionID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, adj)
}
