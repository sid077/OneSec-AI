// Package api — tasks.go handles task CRUD and status endpoints.
package api

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"onesec-ai/backend/internal/agent"
	"onesec-ai/backend/internal/db"
	"onesec-ai/backend/internal/models"
)

// newTaskID generates a UUID-like identifier.
func newTaskID() string {
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		rand.Int63n(0xffffffff),
		rand.Int63n(0xffff),
		rand.Int63n(0xffff),
		rand.Int63n(0xffff),
		rand.Int63n(0xffffffffffff),
	)
}

// handleCreateTask handles POST /api/tasks
func handleCreateTask(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Input  string `json:"input"`
			UserID string `json:"user_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		body.Input = strings.TrimSpace(body.Input)
		if body.Input == "" {
			writeError(w, http.StatusBadRequest, "input is required")
			return
		}
		if body.UserID == "" {
			body.UserID = "default"
		}

		steps := agent.Plan(body.Input)
		now := time.Now()
		task := &models.Task{
			ID:        newTaskID(),
			UserID:    body.UserID,
			Input:     body.Input,
			Status:    models.StatusPending,
			Steps:     steps,
			Logs:      []models.LogEntry{},
			CreatedAt: now,
			UpdatedAt: now,
		}

		if err := store.CreateTask(task); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to create task")
			return
		}

		// Kick off async agent execution
		agent.Execute(store, task)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(task)
	}
}

// handleListTasks handles GET /api/tasks
func handleListTasks(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tasks := store.ListTasks()
		writeJSON(w, tasks)
	}
}

// handleGetTask handles GET /api/tasks/:id
func handleGetTask(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := extractPathParam(r.URL.Path, "/api/tasks/")
		if id == "" {
			writeError(w, http.StatusBadRequest, "task id required")
			return
		}
		task, err := store.GetTask(id)
		if err != nil {
			writeError(w, http.StatusNotFound, "task not found")
			return
		}
		writeJSON(w, task)
	}
}

// handleDeleteTask handles DELETE /api/tasks/:id
func handleDeleteTask(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := extractPathParam(r.URL.Path, "/api/tasks/")
		if id == "" {
			writeError(w, http.StatusBadRequest, "task id required")
			return
		}
		if err := store.DeleteTask(id); err != nil {
			writeError(w, http.StatusNotFound, "task not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// --- helpers ---

func extractPathParam(path, prefix string) string {
	trimmed := strings.TrimPrefix(path, prefix)
	// Remove any trailing slashes or sub-paths
	parts := strings.Split(trimmed, "/")
	if len(parts) > 0 && parts[0] != "" {
		return parts[0]
	}
	return ""
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
