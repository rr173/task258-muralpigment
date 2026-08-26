package httpapi

import (
	"net/http"
	"strings"

	"task258-muralpigment/internal/model"
)

// handleContactByID 处理 /api/contacts/{id} 与 /api/contacts/{id}/verify。
func (a *API) handleContactByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/contacts/")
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
		if sub == "verify" {
			a.handleContactVerify(w, r, base)
			return
		}
	}
	if r.Method != http.MethodGet {
		writeError(w, model.ErrInvalidInput)
		return
	}
	c, err := a.svc.GetContact(base)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, c)
}

func (a *API) handleContactVerify(w http.ResponseWriter, r *http.Request, contactID string) {
	if r.Method != http.MethodPost {
		writeError(w, model.ErrInvalidInput)
		return
	}
	var body struct {
		Kind model.ContactKind `json:"kind"`
		Note string            `json:"note"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, model.ErrInvalidInput)
		return
	}
	if err := a.svc.VerifyContact(contactID, body.Kind, body.Note); err != nil {
		writeError(w, err)
		return
	}
	c, err := a.svc.GetContact(contactID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, c)
}
