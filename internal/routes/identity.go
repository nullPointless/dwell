package routes

import "net/http"

func registerIdentityRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/register", notImplemented)
	mux.HandleFunc("POST /api/v1/auth/login", notImplemented)
	mux.HandleFunc("POST /api/v1/auth/refresh", notImplemented)
	mux.HandleFunc("POST /api/v1/auth/logout", notImplemented)

	mux.HandleFunc("GET /api/v1/users/me", notImplemented)
	mux.HandleFunc("PATCH /api/v1/users/me", notImplemented)
	mux.HandleFunc("GET /api/v1/users/me/settings", notImplemented)
	mux.HandleFunc("PUT /api/v1/users/me/settings", notImplemented)
}
