import Link from "next/link";
import type { Task } from "@/types";
import StatusBadge from "./StatusBadge";

interface TaskCardProps {
  task: Task;
}

function progressFromTask(task: Task): number {
  if (!task.steps || task.steps.length === 0) return 0;
  const done = task.steps.filter((s) => s.status === "done").length;
  return Math.round((done / task.steps.length) * 100);
}

export default function TaskCard({ task }: TaskCardProps) {
  const progress = progressFromTask(task);
  const isActive = ["planning", "executing", "waiting", "escalated"].includes(task.status);

  return (
    <Link href={`/tasks/${task.id}`} className="block">
      <div className="bg-slate-800/60 border border-slate-700 rounded-xl p-4 hover:border-indigo-500/50 transition-colors cursor-pointer">
        <div className="flex items-start justify-between gap-3 mb-3">
          <p className="text-sm text-slate-200 font-medium line-clamp-2 flex-1">{task.input}</p>
          <StatusBadge status={task.status} />
        </div>

        {isActive && (
          <div className="mb-3">
            <div className="flex justify-between text-xs text-slate-500 mb-1">
              <span>Progress</span>
              <span>{progress}%</span>
            </div>
            <div className="w-full bg-slate-700 rounded-full h-1.5">
              <div
                className="bg-indigo-500 h-1.5 rounded-full transition-all duration-500"
                style={{ width: `${progress}%` }}
              />
            </div>
          </div>
        )}

        <div className="flex items-center justify-between text-xs text-slate-500">
          <span>
            {task.steps?.filter((s) => s.status === "done").length ?? 0} / {task.steps?.length ?? 0} steps
          </span>
          <span>{new Date(task.created_at).toLocaleTimeString()}</span>
        </div>
      </div>
    </Link>
  );
}
