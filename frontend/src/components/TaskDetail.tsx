"use client";

import type { Task, Escalation } from "@/types";
import StatusBadge from "./StatusBadge";
import EscalationBanner from "./EscalationBanner";

interface TaskDetailProps {
  task: Task;
  escalation: Escalation | null;
  onRefresh: () => void;
}

function StepIcon({ status }: { status: string }) {
  switch (status) {
    case "done":
      return (
        <div className="w-6 h-6 rounded-full bg-emerald-500/20 flex items-center justify-center flex-shrink-0">
          <svg className="w-3.5 h-3.5 text-emerald-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2.5} d="M5 13l4 4L19 7" />
          </svg>
        </div>
      );
    case "running":
      return (
        <div className="w-6 h-6 rounded-full bg-indigo-500/20 flex items-center justify-center flex-shrink-0">
          <svg className="animate-spin w-3.5 h-3.5 text-indigo-400" fill="none" viewBox="0 0 24 24">
            <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
            <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
          </svg>
        </div>
      );
    case "failed":
      return (
        <div className="w-6 h-6 rounded-full bg-red-500/20 flex items-center justify-center flex-shrink-0">
          <svg className="w-3.5 h-3.5 text-red-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2.5} d="M6 18L18 6M6 6l12 12" />
          </svg>
        </div>
      );
    default:
      return (
        <div className="w-6 h-6 rounded-full bg-slate-700 border border-slate-600 flex-shrink-0" />
      );
  }
}

function LogLevelDot({ level }: { level: string }) {
  const classes: Record<string, string> = {
    info:  "bg-slate-500",
    warn:  "bg-yellow-500",
    error: "bg-red-500",
  };
  return <span className={`w-1.5 h-1.5 rounded-full flex-shrink-0 ${classes[level] ?? classes.info}`} />;
}

export default function TaskDetail({ task, escalation, onRefresh }: TaskDetailProps) {
  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="bg-slate-900 rounded-xl border border-slate-800 p-6">
        <div className="flex items-start justify-between gap-4 mb-3">
          <h1 className="text-lg font-semibold text-slate-100 leading-snug flex-1">{task.input}</h1>
          <StatusBadge status={task.status} />
        </div>
        <div className="flex items-center gap-4 text-xs text-slate-500">
          <span>ID: <span className="font-mono text-slate-400">{task.id.slice(0, 8)}…</span></span>
          <span>Created: {new Date(task.created_at).toLocaleString()}</span>
          {task.completed_at && (
            <span>Completed: {new Date(task.completed_at).toLocaleString()}</span>
          )}
        </div>
      </div>

      {/* Escalation Banner */}
      {task.status === "escalated" && escalation && escalation.status === "pending" && (
        <EscalationBanner escalation={escalation} onResolved={onRefresh} />
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Steps */}
        <div className="bg-slate-900 rounded-xl border border-slate-800 p-5">
          <h2 className="text-sm font-semibold text-slate-300 mb-4">
            Execution Steps
            <span className="ml-2 text-xs text-slate-500 font-normal">
              {task.steps?.filter((s) => s.status === "done").length ?? 0}/{task.steps?.length ?? 0} completed
            </span>
          </h2>
          <div className="space-y-3">
            {(task.steps ?? []).map((step) => (
              <div key={step.id} className="flex items-start gap-3">
                <StepIcon status={step.status} />
                <div className="flex-1 min-w-0">
                  <p className={`text-sm leading-snug ${
                    step.status === "done"
                      ? "text-slate-400 line-through"
                      : step.status === "running"
                      ? "text-indigo-300 font-medium"
                      : step.status === "failed"
                      ? "text-red-400"
                      : "text-slate-400"
                  }`}>
                    {step.description}
                  </p>
                  <p className="text-xs text-slate-600 mt-0.5">Step {step.order}</p>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Log Feed */}
        <div className="bg-slate-900 rounded-xl border border-slate-800 p-5">
          <h2 className="text-sm font-semibold text-slate-300 mb-4">Live Log</h2>
          <div className="space-y-2 max-h-96 overflow-y-auto">
            {(task.logs ?? []).length === 0 ? (
              <p className="text-xs text-slate-600">No log entries yet…</p>
            ) : (
              [...(task.logs ?? [])].reverse().map((log, i) => (
                <div key={i} className="flex items-start gap-2">
                  <LogLevelDot level={log.level} />
                  <div className="flex-1 min-w-0">
                    <p className="text-xs text-slate-400 leading-snug">{log.message}</p>
                    <p className="text-xs text-slate-600 mt-0.5">
                      {new Date(log.timestamp).toLocaleTimeString()}
                    </p>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
