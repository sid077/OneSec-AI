// Package api — escalations.go handles approve/reject of escalations.
package api

import (
	"net/http"
	"strings"

	"onesec-ai/backend/internal/db"
	"onesec-ai/backend/internal/models"
)

// handleListEscalations handles GET /api/escalations
func handleListEscalations(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		escalations := store.ListPendingEscalations()
		writeJSON(w, escalations)
	}
}

// handleApproveEscalation handles POST /api/escalations/:id/approve
func handleApproveEscalation(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := extractEscalationID(r.URL.Path, "approve")
		if id == "" {
			writeError(w, http.StatusBadRequest, "escalation id required")
			return
		}
		if err := store.UpdateEscalationStatus(id, models.EscalationApproved); err != nil {
			writeError(w, http.StatusNotFound, "escalation not found")
			return
		}
		e, _ := store.GetEscalation(id)
		writeJSON(w, e)
	}
}

// handleRejectEscalation handles POST /api/escalations/:id/reject
func handleRejectEscalation(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := extractEscalationID(r.URL.Path, "reject")
		if id == "" {
			writeError(w, http.StatusBadRequest, "escalation id required")
			return
		}
		if err := store.UpdateEscalationStatus(id, models.EscalationRejected); err != nil {
			writeError(w, http.StatusNotFound, "escalation not found")
			return
		}
		e, _ := store.GetEscalation(id)
		writeJSON(w, e)
	}
}

// extractEscalationID parses /api/escalations/:id/approve|reject
func extractEscalationID(path, action string) string {
	// path looks like: /api/escalations/abc-123/approve
	prefix := "/api/escalations/"
	trimmed := strings.TrimPrefix(path, prefix)
	suffix := "/" + action
	trimmed = strings.TrimSuffix(trimmed, suffix)
	if strings.Contains(trimmed, "/") {
		return ""
	}
	return trimmed
}
