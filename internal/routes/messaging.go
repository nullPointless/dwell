package routes

import "net/http"

func registerMessagingRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/conversations", notImplemented)
	mux.HandleFunc("GET /api/v1/conversations", notImplemented)
	mux.HandleFunc("GET /api/v1/conversations/{conversationId}/messages", notImplemented)
	mux.HandleFunc("POST /api/v1/conversations/{conversationId}/messages", notImplemented)
}
