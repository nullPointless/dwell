package routes

import "net/http"

func registerReportRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/reports", notImplemented)
	mux.HandleFunc("GET /api/v1/reports", notImplemented)
	mux.HandleFunc("PATCH /api/v1/reports/{reportId}", notImplemented)
}
