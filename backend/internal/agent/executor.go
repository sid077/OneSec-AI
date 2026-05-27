// Package agent — executor.go runs task steps asynchronously,
// updating the store as each step progresses and triggering escalations.
package agent

import (
	"fmt"
	"math/rand"
	"time"

	"onesec-ai/backend/internal/db"
	"onesec-ai/backend/internal/models"
)

// newID generates a simple UUID-like unique identifier.
func newID() string {
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		rand.Int63n(0xffffffff),
		rand.Int63n(0xffff),
		rand.Int63n(0xffff),
		rand.Int63n(0xffff),
		rand.Int63n(0xffffffffffff),
	)
}

// Execute runs the task asynchronously in a goroutine. It advances steps one
// by one with realistic delays and has a 20% chance of triggering an escalation
// on any given step. If an escalation is created the task pauses until the
// escalation is resolved (approve resumes, reject fails the task).
func Execute(store *db.Store, task *models.Task) {
	go func() {
		// Brief delay before planning starts
		time.Sleep(300 * time.Millisecond)

		// Transition to planning
		_ = store.UpdateTaskStatus(task.ID, models.StatusPlanning)
		_ = store.AppendLog(task.ID, models.LogEntry{
			Timestamp: time.Now(),
			Message:   "Agent is analysing the task and decomposing it into steps…",
			Level:     models.LogInfo,
		})

		time.Sleep(700 * time.Millisecond)

		_ = store.AppendLog(task.ID, models.LogEntry{
			Timestamp: time.Now(),
			Message:   fmt.Sprintf("Plan created: %d steps identified", len(task.Steps)),
			Level:     models.LogInfo,
		})

		time.Sleep(300 * time.Millisecond)

		// Transition to executing
		_ = store.UpdateTaskStatus(task.ID, models.StatusExecuting)
		_ = store.AppendLog(task.ID, models.LogEntry{
			Timestamp: time.Now(),
			Message:   "Starting execution…",
			Level:     models.LogInfo,
		})

		for i, step := range task.Steps {
			// Mark step as running
			_ = store.UpdateStep(task.ID, step.ID, models.StepRunning)
			_ = store.AppendLog(task.ID, models.LogEntry{
				Timestamp: time.Now(),
				Message:   fmt.Sprintf("[Step %d/%d] Starting: %s", i+1, len(task.Steps), step.Description),
				Level:     models.LogInfo,
			})

			// Simulate work (100-600ms per step)
			delay := time.Duration(100+rand.Intn(500)) * time.Millisecond
			time.Sleep(delay)

			// 20% chance of escalation on any step (except the first — let tasks start cleanly)
			if i > 0 && rand.Float32() < 0.20 {
				scenario := GenerateEscalation(task.Input, step.Description)
				esc := &models.Escalation{
					ID:        newID(),
					TaskID:    task.ID,
					Reason:    scenario.Reason,
					Question:  scenario.Question,
					Status:    models.EscalationPending,
					CreatedAt: time.Now(),
				}
				_ = store.CreateEscalation(esc)
				_ = store.UpdateTaskStatus(task.ID, models.StatusEscalated)
				_ = store.AppendLog(task.ID, models.LogEntry{
					Timestamp: time.Now(),
					Message:   fmt.Sprintf("Escalation raised: %s — waiting for human decision", scenario.Reason),
					Level:     models.LogWarn,
				})

				// Poll until escalation is resolved (max ~5 minutes)
				resolved := false
				for poll := 0; poll < 300; poll++ {
					time.Sleep(time.Second)
					e, err := store.GetEscalation(esc.ID)
					if err != nil {
						break
					}
					if e.Status == models.EscalationApproved {
						_ = store.UpdateTaskStatus(task.ID, models.StatusExecuting)
						_ = store.AppendLog(task.ID, models.LogEntry{
							Timestamp: time.Now(),
							Message:   "Escalation approved — resuming execution",
							Level:     models.LogInfo,
						})
						resolved = true
						break
					}
					if e.Status == models.EscalationRejected {
						_ = store.UpdateStep(task.ID, step.ID, models.StepFailed)
						_ = store.UpdateTaskStatus(task.ID, models.StatusFailed)
						_ = store.AppendLog(task.ID, models.LogEntry{
							Timestamp: time.Now(),
							Message:   "Escalation rejected — task aborted",
							Level:     models.LogError,
						})
						return
					}
				}

				if !resolved {
					_ = store.UpdateTaskStatus(task.ID, models.StatusFailed)
					_ = store.AppendLog(task.ID, models.LogEntry{
						Timestamp: time.Now(),
						Message:   "Escalation timed out — task failed",
						Level:     models.LogError,
					})
					return
				}
			}

			// Mark step as done
			_ = store.UpdateStep(task.ID, step.ID, models.StepDone)
			_ = store.AppendLog(task.ID, models.LogEntry{
				Timestamp: time.Now(),
				Message:   fmt.Sprintf("[Step %d/%d] Completed: %s", i+1, len(task.Steps), step.Description),
				Level:     models.LogInfo,
			})
		}

		// All steps done
		_ = store.UpdateTaskStatus(task.ID, models.StatusCompleted)
		_ = store.AppendLog(task.ID, models.LogEntry{
			Timestamp: time.Now(),
			Message:   "Task completed successfully. All steps executed.",
			Level:     models.LogInfo,
		})
	}()
}
