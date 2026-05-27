"use client";

import { useEffect, useState, useCallback } from "react";
import { useParams, useRouter } from "next/navigation";
import type { Task, Escalation } from "@/types";
import { getTask, listEscalations } from "@/lib/api";
import TaskDetail from "@/components/TaskDetail";
import Link from "next/link";

const TERMINAL_STATUSES = new Set(["completed", "failed"]);

export default function TaskDetailPage() {
  const params = useParams();
  const router = useRouter();
  const id = params.id as string;

  const [task, setTask] = useState<Task | null>(null);
  const [escalation, setEscalation] = useState<Escalation | null>(null);
  const [error, setError] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    try {
      const [t, escs] = await Promise.all([getTask(id), listEscalations()]);
      setTask(t);
      // Find the escalation that belongs to this task (if any)
      const taskEsc = escs.find((e) => e.task_id === id && e.status === "pending") ?? null;
      setEscalation(taskEsc);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load task");
    }
  }, [id]);

  useEffect(() => {
    refresh();

    // Stop polling once task reaches a terminal state
    const interval = setInterval(() => {
      if (task && TERMINAL_STATUSES.has(task.status)) {
        clearInterval(interval);
        return;
      }
      refresh();
    }, 3000);

    return () => clearInterval(interval);
  }, [refresh, task?.status]); // eslint-disable-line react-hooks/exhaustive-deps

  if (error) {
    return (
      <div className="p-6 max-w-4xl mx-auto">
        <div className="bg-red-500/10 border border-red-500/30 rounded-xl p-6 text-center">
          <p className="text-red-400 text-sm mb-4">{error}</p>
          <button
            onClick={() => router.push("/tasks")}
            className="text-slate-400 hover:text-slate-200 text-sm underline"
          >
            Back to Tasks
          </button>
        </div>
      </div>
    );
  }

  if (!task) {
    return (
      <div className="p-6 max-w-4xl mx-auto">
        <div className="animate-pulse space-y-4">
          <div className="h-8 bg-slate-800 rounded w-1/3" />
          <div className="h-32 bg-slate-800 rounded" />
          <div className="h-48 bg-slate-800 rounded" />
        </div>
      </div>
    );
  }

  return (
    <div className="p-6 max-w-5xl mx-auto">
      {/* Breadcrumb */}
      <div className="flex items-center gap-2 text-sm text-slate-500 mb-5">
        <Link href="/tasks" className="hover:text-slate-300 transition-colors">Tasks</Link>
        <span>/</span>
        <span className="text-slate-400 font-mono text-xs">{task.id.slice(0, 8)}…</span>
      </div>

      <TaskDetail task={task} escalation={escalation} onRefresh={refresh} />
    </div>
  );
}
