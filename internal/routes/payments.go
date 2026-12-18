package routes

import "net/http"

func registerPaymentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/bookings/{bookingId}/pay", notImplemented)
	mux.HandleFunc("POST /api/v1/payments/webhook", notImplemented)
	mux.HandleFunc("GET /api/v1/organizations/{orgId}/payouts", notImplemented)
	mux.HandleFunc("GET /api/v1/organizations/{orgId}/ledger", notImplemented)
}
