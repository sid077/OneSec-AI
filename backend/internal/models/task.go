package models

import "time"

// TaskStatus represents the current state of a task.
type TaskStatus string

const (
	StatusPending   TaskStatus = "pending"
	StatusPlanning  TaskStatus = "planning"
	StatusExecuting TaskStatus = "executing"
	StatusWaiting   TaskStatus = "waiting"
	StatusEscalated TaskStatus = "escalated"
	StatusCompleted TaskStatus = "completed"
	StatusFailed    TaskStatus = "failed"
)

// StepStatus represents the state of an individual step.
type StepStatus string

const (
	StepPending StepStatus = "pending"
	StepRunning StepStatus = "running"
	StepDone    StepStatus = "done"
	StepFailed  StepStatus = "failed"
)

// LogLevel represents the severity of a log entry.
type LogLevel string

const (
	LogInfo  LogLevel = "info"
	LogWarn  LogLevel = "warn"
	LogError LogLevel = "error"
)

// Step is a single executable unit within a task.
type Step struct {
	ID          string     `json:"id"`
	Description string     `json:"description"`
	Status      StepStatus `json:"status"`
	Order       int        `json:"order"`
}

// LogEntry records a timestamped event during task execution.
type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
	Level     LogLevel  `json:"level"`
}

// Task is the primary entity representing a user-submitted job.
type Task struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	Input       string     `json:"input"`
	Status      TaskStatus `json:"status"`
	Steps       []Step     `json:"steps"`
	Logs        []LogEntry `json:"logs"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}
