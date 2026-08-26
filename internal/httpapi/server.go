// Package httpapi 暴露 /api 形态的 JSON 复核接口，并提供一个极简 Web 侧栏。
package httpapi

import (
	"net/http"

	"task258-muralpigment/internal/service"
)

// API 聚合所有 HTTP 处理器。
type API struct {
	svc *service.Service
}

// New 构造 API。
func New(svc *service.Service) *API {
	return &API{svc: svc}
}

// Handler 返回挂载了全部 /api 路由的 *http.ServeMux。
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/projects", a.handleProjects)
	mux.HandleFunc("/api/projects/", a.handleProjectByID)
	mux.HandleFunc("/api/regions/", a.handleRegionByID)
	mux.HandleFunc("/api/strata/", a.handleStratumByID)
	mux.HandleFunc("/api/features/", a.handleFeatureByStratum)
	mux.HandleFunc("/api/contacts/", a.handleContactByID)
	mux.HandleFunc("/api/versions/", a.handleVersionByID)
	mux.HandleFunc("/api/evidence/", a.handleEvidenceByStratum)
	mux.HandleFunc("/api/selfcheck", a.handleSelfCheck)
	mux.HandleFunc("/ui", a.handleUI)
	mux.HandleFunc("/", a.handleRoot)
	return mux
}
