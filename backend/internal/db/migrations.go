// Package db — migrations.go contains the SQL schema for future PostgreSQL use.
package db

// Schema holds the DDL statements that would be applied in order when
// connecting to a real PostgreSQL instance.
var Schema = []string{
	`CREATE EXTENSION IF NOT EXISTS "pgcrypto";`,

	`CREATE TABLE IF NOT EXISTS tasks (
		id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id      TEXT        NOT NULL DEFAULT 'default',
		input        TEXT        NOT NULL,
		status       TEXT        NOT NULL DEFAULT 'pending',
		created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		completed_at TIMESTAMPTZ
	);`,

	`CREATE TABLE IF NOT EXISTS steps (
		id          UUID  PRIMARY KEY DEFAULT gen_random_uuid(),
		task_id     UUID  NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
		description TEXT  NOT NULL,
		status      TEXT  NOT NULL DEFAULT 'pending',
		"order"     INT   NOT NULL,
		created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`,

	`CREATE TABLE IF NOT EXISTS task_logs (
		id         BIGSERIAL   PRIMARY KEY,
		task_id    UUID        NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
		message    TEXT        NOT NULL,
		level      TEXT        NOT NULL DEFAULT 'info',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`,

	`CREATE TABLE IF NOT EXISTS escalations (
		id         UUID  PRIMARY KEY DEFAULT gen_random_uuid(),
		task_id    UUID  NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
		reason     TEXT  NOT NULL,
		question   TEXT  NOT NULL,
		status     TEXT  NOT NULL DEFAULT 'pending',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`,

	`CREATE INDEX IF NOT EXISTS idx_tasks_status       ON tasks(status);`,
	`CREATE INDEX IF NOT EXISTS idx_steps_task_id      ON steps(task_id);`,
	`CREATE INDEX IF NOT EXISTS idx_task_logs_task_id  ON task_logs(task_id);`,
	`CREATE INDEX IF NOT EXISTS idx_escalations_status ON escalations(status);`,
}

// Migrate would apply all schema migrations to a real DB connection.
// Stub implementation — logs intent only.
func Migrate(db *DB) error {
	// In production, iterate over Schema and exec each statement.
	// For MVP, the in-memory store needs no migration.
	return nil
}
