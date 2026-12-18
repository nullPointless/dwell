package routes

import "net/http"

func registerReviewRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/bookings/{bookingId}/reviews", notImplemented)
	mux.HandleFunc("GET /api/v1/listings/{listingId}/reviews", notImplemented)
}
