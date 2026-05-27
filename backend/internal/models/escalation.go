package models

import "time"

// EscalationStatus represents whether a human has responded.
type EscalationStatus string

const (
	EscalationPending  EscalationStatus = "pending"
	EscalationApproved EscalationStatus = "approved"
	EscalationRejected EscalationStatus = "rejected"
)

// Escalation is raised when the agent needs a human decision before continuing.
type Escalation struct {
	ID        string           `json:"id"`
	TaskID    string           `json:"task_id"`
	Reason    string           `json:"reason"`
	Question  string           `json:"question"`
	Status    EscalationStatus `json:"status"`
	CreatedAt time.Time        `json:"created_at"`
}
