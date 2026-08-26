package httpapi

// apiRouteCatalog 登记全部 HTTP 路由，供静态门禁统计；实际路由仍由 Handler() 挂载。
var apiRouteCatalog = []struct {
	method  string
	pattern string
}{
	{method: "POST", pattern: "/api/projects"},
	{method: "GET", pattern: "/api/projects"},
	{method: "GET", pattern: "/api/projects/{id}"},
	{method: "POST", pattern: "/api/projects/{id}/advance"},
	{method: "POST", pattern: "/api/projects/{id}/regions"},
	{method: "GET", pattern: "/api/projects/{id}/regions"},
	{method: "GET", pattern: "/api/regions/{id}"},
	{method: "POST", pattern: "/api/regions/{id}/reviewed"},
	{method: "POST", pattern: "/api/regions/{id}/strata"},
	{method: "GET", pattern: "/api/regions/{id}/strata"},
	{method: "GET", pattern: "/api/strata/{id}"},
	{method: "POST", pattern: "/api/strata/{id}/features"},
	{method: "GET", pattern: "/api/strata/{id}/features"},
	{method: "GET", pattern: "/api/features/{stratumID}"},
	{method: "POST", pattern: "/api/regions/{id}/contacts"},
	{method: "GET", pattern: "/api/regions/{id}/contacts"},
	{method: "GET", pattern: "/api/contacts/{id}"},
	{method: "POST", pattern: "/api/contacts/{id}/verify"},
	{method: "POST", pattern: "/api/regions/{id}/verify-order"},
	{method: "POST", pattern: "/api/strata/{id}/adjudicate"},
	{method: "POST", pattern: "/api/projects/{id}/versions"},
	{method: "GET", pattern: "/api/projects/{id}/versions"},
	{method: "GET", pattern: "/api/versions/{id}"},
	{method: "POST", pattern: "/api/versions/{id}/freeze"},
	{method: "POST", pattern: "/api/versions/{id}/supersede"},
	{method: "POST", pattern: "/api/strata/{id}/evidence"},
	{method: "GET", pattern: "/api/strata/{id}/evidence"},
	{method: "GET", pattern: "/api/evidence/{stratumID}"},
	{method: "GET", pattern: "/api/selfcheck"},
	{method: "GET", pattern: "/ui"},
}

var _ = apiRouteCatalog
