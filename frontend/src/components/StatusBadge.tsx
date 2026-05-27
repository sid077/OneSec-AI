import type { TaskStatus } from "@/types";

const statusConfig: Record<TaskStatus, { label: string; classes: string }> = {
  pending:   { label: "Pending",   classes: "bg-slate-700 text-slate-300" },
  planning:  { label: "Planning",  classes: "bg-blue-500/20 text-blue-400" },
  executing: { label: "Executing", classes: "bg-indigo-500/20 text-indigo-400" },
  waiting:   { label: "Waiting",   classes: "bg-yellow-500/20 text-yellow-400" },
  escalated: { label: "Escalated", classes: "bg-orange-500/20 text-orange-400" },
  completed: { label: "Completed", classes: "bg-emerald-500/20 text-emerald-400" },
  failed:    { label: "Failed",    classes: "bg-red-500/20 text-red-400" },
};

export default function StatusBadge({ status }: { status: TaskStatus }) {
  const cfg = statusConfig[status] ?? statusConfig.pending;
  return (
    <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${cfg.classes}`}>
      {cfg.label}
    </span>
  );
}
