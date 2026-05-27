import type { Task, Escalation } from "@/types";

const BASE_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, {
    headers: { "Content-Type": "application/json", ...init?.headers },
    ...init,
  });
  if (!res.ok) {
    const text = await res.text();
    throw new Error(`API error ${res.status}: ${text}`);
  }
  // DELETE returns 204 No Content
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

// Tasks
export function createTask(input: string, userId = "default"): Promise<Task> {
  return request<Task>("/api/tasks", {
    method: "POST",
    body: JSON.stringify({ input, user_id: userId }),
  });
}

export function listTasks(): Promise<Task[]> {
  return request<Task[]>("/api/tasks");
}

export function getTask(id: string): Promise<Task> {
  return request<Task>(`/api/tasks/${id}`);
}

export function deleteTask(id: string): Promise<void> {
  return request<void>(`/api/tasks/${id}`, { method: "DELETE" });
}

// Escalations
export function listEscalations(): Promise<Escalation[]> {
  return request<Escalation[]>("/api/escalations");
}

export function approveEscalation(id: string): Promise<Escalation> {
  return request<Escalation>(`/api/escalations/${id}/approve`, {
    method: "POST",
  });
}

export function rejectEscalation(id: string): Promise<Escalation> {
  return request<Escalation>(`/api/escalations/${id}/reject`, {
    method: "POST",
  });
}
