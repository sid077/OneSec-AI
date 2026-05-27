"use client";

import { useEffect, useState, useCallback } from "react";
import type { Task, Escalation } from "@/types";
import { listTasks, listEscalations, approveEscalation, rejectEscalation } from "@/lib/api";
import TaskInput from "@/components/TaskInput";
import TaskCard from "@/components/TaskCard";
import StatusBadge from "@/components/StatusBadge";
import Link from "next/link";

const ACTIVE_STATUSES = new Set(["pending", "planning", "executing", "waiting", "escalated"]);

function formatDuration(created: string, completed?: string): string {
  const start = new Date(created).getTime();
  const end = completed ? new Date(completed).getTime() : Date.now();
  const sec = Math.round((end - start) / 1000);
  if (sec < 60) return `${sec}s`;
  return `${Math.round(sec / 60)}m`;
}

export default function DashboardPage() {
  const [tasks, setTasks] = useState<Task[]>([]);
  const [escalations, setEscalations] = useState<Escalation[]>([]);
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    try {
      const [t, e] = await Promise.all([listTasks(), listEscalations()]);
      setTasks(t ?? []);
      setEscalations(e ?? []);
    } catch {
      // silently retry on next tick
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    refresh();
    const interval = setInterval(refresh, 3000);
    return () => clearInterval(interval);
  }, [refresh]);

  const activeTasks = tasks.filter((t) => ACTIVE_STATUSES.has(t.status));
  const completedTasks = tasks.filter((t) => t.status === "completed");
  const failedTasks = tasks.filter((t) => t.status === "failed");
  const successRate =
    tasks.length > 0
      ? Math.round(((completedTasks.length) / tasks.length) * 100)
      : 0;
  const avgTime =
    completedTasks.length > 0
      ? Math.round(
          completedTasks.reduce((sum, t) => {
            const ms = t.completed_at
              ? new Date(t.completed_at).getTime() - new Date(t.created_at).getTime()
              : 0;
            return sum + ms;
          }, 0) /
            completedTasks.length /
            1000
        )
      : 0;

  const handleEscalation = async (id: string, action: "approve" | "reject") => {
    try {
      if (action === "approve") await approveEscalation(id);
      else await rejectEscalation(id);
      refresh();
    } catch {
      // ignore
    }
  };

  return (
    <div className="p-6 max-w-7xl mx-auto">
      {/* Header */}
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-100 mb-1">Dashboard</h1>
        <p className="text-sm text-slate-500">Delegate tasks and watch your AI agent work.</p>
      </div>

      {/* Task Input */}
      <div className="mb-8">
        <TaskInput onTaskCreated={() => refresh()} />
      </div>

      {/* Stats Row */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4 mb-8">
        {[
          { label: "Active Tasks",  value: activeTasks.length,  color: "text-indigo-400" },
          { label: "Completed",     value: completedTasks.length, color: "text-emerald-400" },
          { label: "Success Rate",  value: `${successRate}%`,  color: "text-blue-400" },
          { label: "Avg Duration",  value: avgTime > 0 ? `${avgTime}s` : "—", color: "text-yellow-400" },
        ].map((stat) => (
          <div key={stat.label} className="bg-slate-900 border border-slate-800 rounded-xl p-4">
            <p className="text-xs text-slate-500 mb-1">{stat.label}</p>
            <p className={`text-2xl font-bold ${stat.color}`}>{stat.value}</p>
          </div>
        ))}
      </div>

      <div className="grid grid-cols-1 xl:grid-cols-3 gap-6">
        {/* Left: Active Tasks + Escalations */}
        <div className="xl:col-span-2 space-y-6">
          {/* Active Tasks */}
          <section>
            <div className="flex items-center justify-between mb-3">
              <h2 className="text-sm font-semibold text-slate-300">Active Tasks</h2>
              <Link href="/tasks" className="text-xs text-indigo-400 hover:text-indigo-300 transition-colors">
                View all →
              </Link>
            </div>
            {loading ? (
              <div className="text-slate-500 text-sm p-4">Loading…</div>
            ) : activeTasks.length === 0 ? (
              <div className="bg-slate-900 border border-slate-800 rounded-xl p-8 text-center">
                <p className="text-slate-500 text-sm">No active tasks. Delegate something above!</p>
              </div>
            ) : (
              <div className="grid gap-3">
                {activeTasks.slice(0, 6).map((task) => (
                  <TaskCard key={task.id} task={task} />
                ))}
              </div>
            )}
          </section>

          {/* Escalations */}
          {escalations.length > 0 && (
            <section>
              <h2 className="text-sm font-semibold text-slate-300 mb-3">
                Pending Escalations
                <span className="ml-2 bg-orange-500/20 text-orange-400 text-xs px-2 py-0.5 rounded-full">
                  {escalations.length}
                </span>
              </h2>
              <div className="space-y-3">
                {escalations.map((esc) => (
                  <div key={esc.id} className="bg-orange-500/10 border border-orange-500/30 rounded-xl p-4">
                    <p className="text-xs text-orange-400 font-medium mb-1">{esc.reason}</p>
                    <p className="text-sm text-slate-200 mb-3 leading-relaxed">{esc.question}</p>
                    <div className="flex gap-2">
                      <button
                        onClick={() => handleEscalation(esc.id, "approve")}
                        className="px-4 py-1.5 bg-emerald-500 hover:bg-emerald-600 text-white text-xs font-semibold rounded-lg transition-colors"
                      >
                        Approve
                      </button>
                      <button
                        onClick={() => handleEscalation(esc.id, "reject")}
                        className="px-4 py-1.5 bg-slate-700 hover:bg-slate-600 text-slate-300 text-xs font-semibold rounded-lg border border-slate-600 transition-colors"
                      >
                        Reject
                      </button>
                      <Link
                        href={`/tasks/${esc.task_id}`}
                        className="px-4 py-1.5 text-slate-500 hover:text-slate-300 text-xs transition-colors"
                      >
                        View Task →
                      </Link>
                    </div>
                  </div>
                ))}
              </div>
            </section>
          )}
        </div>

        {/* Right: Recent Activity */}
        <div>
          <h2 className="text-sm font-semibold text-slate-300 mb-3">Recent Activity</h2>
          <div className="bg-slate-900 border border-slate-800 rounded-xl divide-y divide-slate-800">
            {tasks.length === 0 ? (
              <p className="p-4 text-sm text-slate-600">No activity yet.</p>
            ) : (
              tasks.slice(0, 10).map((task) => (
                <Link key={task.id} href={`/tasks/${task.id}`} className="block p-3.5 hover:bg-slate-800/40 transition-colors">
                  <div className="flex items-start justify-between gap-2 mb-1">
                    <p className="text-xs text-slate-300 line-clamp-1 flex-1">{task.input}</p>
                    <StatusBadge status={task.status} />
                  </div>
                  <p className="text-xs text-slate-600">
                    {formatDuration(task.created_at, task.completed_at ?? undefined)} ago
                  </p>
                </Link>
              ))
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
