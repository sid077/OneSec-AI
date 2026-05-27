// Package db — queries.go is the in-memory store used by the MVP.
// It satisfies the same interface that a real PostgreSQL implementation would.
package db

import (
	"fmt"
	"sync"
	"time"

	"onesec-ai/backend/internal/models"
)

// Store is a thread-safe in-memory database for the MVP.
type Store struct {
	mu           sync.RWMutex
	tasks        map[string]*models.Task
	escalations  map[string]*models.Escalation
	// taskEscalation maps task_id -> escalation_id for quick lookup
	taskEscalation map[string]string
}

// NewStore creates an empty in-memory store.
func NewStore() *Store {
	return &Store{
		tasks:          make(map[string]*models.Task),
		escalations:    make(map[string]*models.Escalation),
		taskEscalation: make(map[string]string),
	}
}

// --- Task queries ---

// CreateTask inserts a new task and returns it.
func (s *Store) CreateTask(t *models.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[t.ID] = t
	return nil
}

// GetTask retrieves a task by ID.
func (s *Store) GetTask(id string) (*models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	if !ok {
		return nil, fmt.Errorf("task %s not found", id)
	}
	// Return a shallow copy to avoid data races in the HTTP handlers.
	cp := *t
	steps := make([]models.Step, len(t.Steps))
	copy(steps, t.Steps)
	cp.Steps = steps
	logs := make([]models.LogEntry, len(t.Logs))
	copy(logs, t.Logs)
	cp.Logs = logs
	return &cp, nil
}

// ListTasks returns all tasks sorted by creation time (newest first).
func (s *Store) ListTasks() []*models.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*models.Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		cp := *t
		steps := make([]models.Step, len(t.Steps))
		copy(steps, t.Steps)
		cp.Steps = steps
		logs := make([]models.LogEntry, len(t.Logs))
		copy(logs, t.Logs)
		cp.Logs = logs
		out = append(out, &cp)
	}
	// Sort newest first
	for i := 0; i < len(out)-1; i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].CreatedAt.After(out[i].CreatedAt) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// UpdateTaskStatus updates the status field and bumps UpdatedAt.
func (s *Store) UpdateTaskStatus(id string, status models.TaskStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tasks[id]
	if !ok {
		return fmt.Errorf("task %s not found", id)
	}
	t.Status = status
	t.UpdatedAt = time.Now()
	if status == models.StatusCompleted || status == models.StatusFailed {
		now := time.Now()
		t.CompletedAt = &now
	}
	return nil
}

// UpdateStep updates a step's status within a task.
func (s *Store) UpdateStep(taskID, stepID string, status models.StepStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tasks[taskID]
	if !ok {
		return fmt.Errorf("task %s not found", taskID)
	}
	for i := range t.Steps {
		if t.Steps[i].ID == stepID {
			t.Steps[i].Status = status
			t.UpdatedAt = time.Now()
			return nil
		}
	}
	return fmt.Errorf("step %s not found in task %s", stepID, taskID)
}

// AppendLog adds a log entry to a task.
func (s *Store) AppendLog(taskID string, entry models.LogEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tasks[taskID]
	if !ok {
		return fmt.Errorf("task %s not found", taskID)
	}
	t.Logs = append(t.Logs, entry)
	t.UpdatedAt = time.Now()
	return nil
}

// DeleteTask removes a task and any associated escalation.
func (s *Store) DeleteTask(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[id]; !ok {
		return fmt.Errorf("task %s not found", id)
	}
	delete(s.tasks, id)
	if eid, ok := s.taskEscalation[id]; ok {
		delete(s.escalations, eid)
		delete(s.taskEscalation, id)
	}
	return nil
}

// --- Escalation queries ---

// CreateEscalation inserts a new escalation.
func (s *Store) CreateEscalation(e *models.Escalation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.escalations[e.ID] = e
	s.taskEscalation[e.TaskID] = e.ID
	return nil
}

// GetEscalation retrieves an escalation by ID.
func (s *Store) GetEscalation(id string) (*models.Escalation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.escalations[id]
	if !ok {
		return nil, fmt.Errorf("escalation %s not found", id)
	}
	cp := *e
	return &cp, nil
}

// GetEscalationByTaskID finds a pending escalation for a task.
func (s *Store) GetEscalationByTaskID(taskID string) (*models.Escalation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	eid, ok := s.taskEscalation[taskID]
	if !ok {
		return nil, fmt.Errorf("no escalation for task %s", taskID)
	}
	e, ok := s.escalations[eid]
	if !ok {
		return nil, fmt.Errorf("escalation %s not found", eid)
	}
	cp := *e
	return &cp, nil
}

// ListPendingEscalations returns all escalations with status=pending.
func (s *Store) ListPendingEscalations() []*models.Escalation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*models.Escalation, 0)
	for _, e := range s.escalations {
		if e.Status == models.EscalationPending {
			cp := *e
			out = append(out, &cp)
		}
	}
	return out
}

// UpdateEscalationStatus sets the status on an escalation.
func (s *Store) UpdateEscalationStatus(id string, status models.EscalationStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.escalations[id]
	if !ok {
		return fmt.Errorf("escalation %s not found", id)
	}
	e.Status = status
	return nil
}
