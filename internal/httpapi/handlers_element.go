package httpapi

import (
	"net/http"
	"strings"

	"task258-muralpigment/internal/model"
)

// handleFeatureByStratum 处理 /api/features/{stratumID}（GET 列出特征）。
// 元素特征的新增挂在 /api/strata/{id}/features 下。
func (a *API) handleFeatureByStratum(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/features/")
	if id == "" {
		writeError(w, model.ErrInvalidInput)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, model.ErrInvalidInput)
		return
	}
	fs, err := a.svc.ListFeatures(id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, map[string]any{"features": fs})
}
