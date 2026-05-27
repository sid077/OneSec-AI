"use client";

import { useState } from "react";
import Link from "next/link";
import type { Task, TaskStatus } from "@/types";
import StatusBadge from "./StatusBadge";
import { deleteTask } from "@/lib/api";

type FilterTab = "all" | "active" | "completed" | "failed";

const tabs: { key: FilterTab; label: string }[] = [
  { key: "all",       label: "All" },
  { key: "active",    label: "Active" },
  { key: "completed", label: "Completed" },
  { key: "failed",    label: "Failed" },
];

const activeStatuses: TaskStatus[] = ["pending", "planning", "executing", "waiting", "escalated"];

function filterTasks(tasks: Task[], tab: FilterTab): Task[] {
  switch (tab) {
    case "active":    return tasks.filter((t) => activeStatuses.includes(t.status));
    case "completed": return tasks.filter((t) => t.status === "completed");
    case "failed":    return tasks.filter((t) => t.status === "failed");
    default:          return tasks;
  }
}

interface TaskListProps {
  tasks: Task[];
  onRefresh: () => void;
}

export default function TaskList({ tasks, onRefresh }: TaskListProps) {
  const [activeTab, setActiveTab] = useState<FilterTab>("all");
  const [deleting, setDeleting] = useState<string | null>(null);

  const filtered = filterTasks(tasks, activeTab);

  const handleDelete = async (e: React.MouseEvent, id: string) => {
    e.preventDefault();
    e.stopPropagation();
    setDeleting(id);
    try {
      await deleteTask(id);
      onRefresh();
    } finally {
      setDeleting(null);
    }
  };

  return (
    <div className="bg-slate-900 rounded-xl border border-slate-800 overflow-hidden">
      {/* Tabs */}
      <div className="flex border-b border-slate-800">
        {tabs.map((tab) => (
          <button
            key={tab.key}
            onClick={() => setActiveTab(tab.key)}
            className={`px-5 py-3 text-sm font-medium transition-colors ${
              activeTab === tab.key
                ? "text-indigo-400 border-b-2 border-indigo-400"
                : "text-slate-500 hover:text-slate-300"
            }`}
          >
            {tab.label}
            <span className="ml-1.5 text-xs">
              ({filterTasks(tasks, tab.key).length})
            </span>
          </button>
        ))}
      </div>

      {/* Table */}
      {filtered.length === 0 ? (
        <div className="p-12 text-center text-slate-500 text-sm">
          No tasks found.
        </div>
      ) : (
        <table className="w-full">
          <thead>
            <tr className="text-xs text-slate-500 border-b border-slate-800">
              <th className="text-left px-5 py-3 font-medium">Task</th>
              <th className="text-left px-5 py-3 font-medium">Status</th>
              <th className="text-left px-5 py-3 font-medium">Steps</th>
              <th className="text-left px-5 py-3 font-medium">Created</th>
              <th className="px-5 py-3" />
            </tr>
          </thead>
          <tbody>
            {filtered.map((task) => (
              <tr
                key={task.id}
                className="border-b border-slate-800/50 hover:bg-slate-800/30 transition-colors"
              >
                <td className="px-5 py-3.5">
                  <Link href={`/tasks/${task.id}`} className="text-sm text-slate-200 hover:text-indigo-400 transition-colors line-clamp-1 max-w-xs block">
                    {task.input}
                  </Link>
                </td>
                <td className="px-5 py-3.5">
                  <StatusBadge status={task.status} />
                </td>
                <td className="px-5 py-3.5 text-xs text-slate-500">
                  {task.steps?.filter((s) => s.status === "done").length ?? 0}/{task.steps?.length ?? 0}
                </td>
                <td className="px-5 py-3.5 text-xs text-slate-500 whitespace-nowrap">
                  {new Date(task.created_at).toLocaleString()}
                </td>
                <td className="px-5 py-3.5 text-right">
                  <button
                    onClick={(e) => handleDelete(e, task.id)}
                    disabled={deleting === task.id}
                    className="text-slate-600 hover:text-red-400 transition-colors disabled:opacity-50"
                    title="Cancel task"
                  >
                    <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2}
                        d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
                      />
                    </svg>
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
