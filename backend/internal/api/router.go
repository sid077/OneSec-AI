// Package api — router.go wires up all HTTP routes using the standard library.
package api

import (
	"net/http"

	"onesec-ai/backend/internal/db"
)

// NewRouter creates and returns the root http.Handler with all routes registered.
func NewRouter(store *db.Store) http.Handler {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})

	// Task routes
	mux.HandleFunc("POST /api/tasks", handleCreateTask(store))
	mux.HandleFunc("GET /api/tasks", handleListTasks(store))

	// Individual task — dispatch on method inside the handler
	mux.HandleFunc("/api/tasks/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handleGetTask(store)(w, r)
		case http.MethodDelete:
			handleDeleteTask(store)(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	// Escalation routes
	mux.HandleFunc("GET /api/escalations", handleListEscalations(store))

	mux.HandleFunc("/api/escalations/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		switch {
		case hasPathSuffix(path, "/approve"):
			handleApproveEscalation(store)(w, r)
		case hasPathSuffix(path, "/reject"):
			handleRejectEscalation(store)(w, r)
		default:
			writeError(w, http.StatusNotFound, "not found")
		}
	})

	// Apply middleware stack: logging then CORS
	return loggingMiddleware(corsMiddleware(mux))
}

func hasPathSuffix(path, suffix string) bool {
	return len(path) > len(suffix) && path[len(path)-len(suffix):] == suffix
}
