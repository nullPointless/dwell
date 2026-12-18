package routes

import "net/http"

func registerListingRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/organizations/{orgId}/listings", notImplemented)
	mux.HandleFunc("GET /api/v1/listings/{listingId}", notImplemented)
	mux.HandleFunc("PATCH /api/v1/listings/{listingId}", notImplemented)
	mux.HandleFunc("DELETE /api/v1/listings/{listingId}", notImplemented)

	mux.HandleFunc("POST /api/v1/listings/{listingId}/photos", notImplemented)
	mux.HandleFunc("DELETE /api/v1/listings/{listingId}/photos/{photoId}", notImplemented)

	mux.HandleFunc("GET /api/v1/listings/{listingId}/calendar", notImplemented)
	mux.HandleFunc("PUT /api/v1/listings/{listingId}/calendar", notImplemented)
}
