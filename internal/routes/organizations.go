package routes

import "net/http"

func registerOrganizationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/organizations", notImplemented)
	mux.HandleFunc("GET /api/v1/organizations", notImplemented)
	mux.HandleFunc("GET /api/v1/organizations/{orgId}", notImplemented)
	mux.HandleFunc("PATCH /api/v1/organizations/{orgId}", notImplemented)

	mux.HandleFunc("GET /api/v1/organizations/{orgId}/members", notImplemented)
	mux.HandleFunc("POST /api/v1/organizations/{orgId}/members", notImplemented)
	mux.HandleFunc("PATCH /api/v1/organizations/{orgId}/members/{userId}", notImplemented)
	mux.HandleFunc("DELETE /api/v1/organizations/{orgId}/members/{userId}", notImplemented)
}
