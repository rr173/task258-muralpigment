package httpapi

import (
	"encoding/json"
	"net/http"

	"task258-muralpigment/internal/model"
)

// writeJSON 以 200 写回 JSON。
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

// writeError 按领域错误映射 HTTP 状态码。
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case model.Is(err, model.ErrNotFound):
		status = http.StatusNotFound
	case model.Is(err, model.ErrInvalidInput),
		model.Is(err, model.ErrFeatureUnitMissing),
		model.Is(err, model.ErrContactSelfLoop),
		model.Is(err, model.ErrBoundarySelfIntersect):
		status = http.StatusBadRequest
	case model.Is(err, model.ErrDuplicate):
		status = http.StatusConflict
	case model.Is(err, model.ErrIllegalTransition),
		model.Is(err, model.ErrVersionNotDraft),
		model.Is(err, model.ErrFrozenVersion):
		status = http.StatusConflict
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error":  err.Error(),
		"status": status,
	})
}

// decodeJSON 解析请求体到 v。
func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	return dec.Decode(v)
}
