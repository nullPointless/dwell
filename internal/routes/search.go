package routes

import "net/http"

func registerSearchRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/search/listings", notImplemented)
	mux.HandleFunc("GET /api/v1/amenities", notImplemented)
}
