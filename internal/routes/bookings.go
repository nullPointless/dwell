package routes

import "net/http"

func registerBookingRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/bookings", notImplemented)
	mux.HandleFunc("GET /api/v1/bookings", notImplemented)
	mux.HandleFunc("GET /api/v1/bookings/{bookingId}", notImplemented)
	mux.HandleFunc("POST /api/v1/bookings/{bookingId}/cancel", notImplemented)
}
