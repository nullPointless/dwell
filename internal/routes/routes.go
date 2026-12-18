package routes

import "net/http"

// NewMux registers all application routes on a standard net/http ServeMux.
func NewMux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	registerIdentityRoutes(mux)
	registerOrganizationRoutes(mux)
	registerListingRoutes(mux)
	registerSearchRoutes(mux)
	registerBookingRoutes(mux)
	registerPaymentRoutes(mux)
	registerReviewRoutes(mux)
	registerMessagingRoutes(mux)
	registerAuditRoutes(mux)
	registerReportRoutes(mux)

	return mux
}

func notImplemented(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	_, _ = w.Write([]byte(`{"error":"not implemented"}`))
}
