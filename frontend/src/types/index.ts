export type TaskStatus =
  | "pending"
  | "planning"
  | "executing"
  | "waiting"
  | "escalated"
  | "completed"
  | "failed";

export type StepStatus = "pending" | "running" | "done" | "failed";

export type LogLevel = "info" | "warn" | "error";

export type EscalationStatus = "pending" | "approved" | "rejected";

export interface Step {
  id: string;
  description: string;
  status: StepStatus;
  order: number;
}

export interface LogEntry {
  timestamp: string;
  message: string;
  level: LogLevel;
}

export interface Task {
  id: string;
  user_id: string;
  input: string;
  status: TaskStatus;
  steps: Step[];
  logs: LogEntry[];
  created_at: string;
  updated_at: string;
  completed_at?: string;
}

export interface Escalation {
  id: string;
  task_id: string;
  reason: string;
  question: string;
  status: EscalationStatus;
  created_at: string;
}
