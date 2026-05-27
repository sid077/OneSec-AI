"use client";

import { useEffect, useState, useCallback } from "react";
import type { Task } from "@/types";
import { listTasks } from "@/lib/api";
import TaskList from "@/components/TaskList";
import TaskInput from "@/components/TaskInput";

export default function TasksPage() {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    try {
      const data = await listTasks();
      setTasks(data ?? []);
    } catch {
      // silent retry
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    refresh();
    const interval = setInterval(refresh, 3000);
    return () => clearInterval(interval);
  }, [refresh]);

  return (
    <div className="p-6 max-w-6xl mx-auto">
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-100 mb-1">Tasks</h1>
        <p className="text-sm text-slate-500">All delegated tasks and their current status.</p>
      </div>

      <div className="mb-6">
        <TaskInput onTaskCreated={() => refresh()} />
      </div>

      {loading ? (
        <div className="text-slate-500 text-sm p-4">Loading…</div>
      ) : (
        <TaskList tasks={tasks} onRefresh={refresh} />
      )}
    </div>
  );
}
