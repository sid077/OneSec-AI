"use client";

import { useState } from "react";
import type { Escalation } from "@/types";
import { approveEscalation, rejectEscalation } from "@/lib/api";

interface EscalationBannerProps {
  escalation: Escalation;
  onResolved?: () => void;
}

export default function EscalationBanner({ escalation, onResolved }: EscalationBannerProps) {
  const [loading, setLoading] = useState<"approve" | "reject" | null>(null);

  const handle = async (action: "approve" | "reject") => {
    setLoading(action);
    try {
      if (action === "approve") {
        await approveEscalation(escalation.id);
      } else {
        await rejectEscalation(escalation.id);
      }
      onResolved?.();
    } finally {
      setLoading(null);
    }
  };

  return (
    <div className="bg-orange-500/10 border border-orange-500/40 rounded-xl p-5">
      <div className="flex items-start gap-3 mb-4">
        <div className="w-8 h-8 bg-orange-500/20 rounded-lg flex items-center justify-center flex-shrink-0 mt-0.5">
          <svg className="w-4 h-4 text-orange-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2}
              d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
            />
          </svg>
        </div>
        <div className="flex-1">
          <h3 className="font-semibold text-orange-300 text-sm mb-1">Human Input Required</h3>
          <p className="text-xs text-orange-400/70 mb-2">{escalation.reason}</p>
          <p className="text-sm text-slate-200 leading-relaxed">{escalation.question}</p>
        </div>
      </div>
      <div className="flex gap-3">
        <button
          onClick={() => handle("approve")}
          disabled={loading !== null}
          className="flex-1 py-2.5 px-4 bg-emerald-500 hover:bg-emerald-600 disabled:opacity-50 disabled:cursor-not-allowed text-white text-sm font-semibold rounded-lg transition-colors"
        >
          {loading === "approve" ? "Processing…" : "Approve & Continue"}
        </button>
        <button
          onClick={() => handle("reject")}
          disabled={loading !== null}
          className="flex-1 py-2.5 px-4 bg-slate-700 hover:bg-red-500/20 hover:border-red-500/50 disabled:opacity-50 disabled:cursor-not-allowed text-slate-300 hover:text-red-400 text-sm font-semibold rounded-lg border border-slate-600 transition-colors"
        >
          {loading === "reject" ? "Processing…" : "Reject & Abort"}
        </button>
      </div>
    </div>
  );
}
