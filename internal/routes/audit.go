package routes

import "net/http"

func registerAuditRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/organizations/{orgId}/audit-logs", notImplemented)
}
