export default function SettingsPage() {
  return (
    <div className="p-6 max-w-4xl mx-auto">
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-100 mb-1">Settings</h1>
        <p className="text-sm text-slate-500">Configure your OneSec AI agent preferences.</p>
      </div>

      <div className="bg-slate-900 border border-slate-800 rounded-xl p-6 space-y-6">
        <div>
          <h2 className="text-sm font-semibold text-slate-300 mb-4">Agent Configuration</h2>
          <div className="space-y-4">
            <div className="flex items-center justify-between py-3 border-b border-slate-800">
              <div>
                <p className="text-sm text-slate-200">Backend API URL</p>
                <p className="text-xs text-slate-500 mt-0.5">The OneSec AI backend endpoint</p>
              </div>
              <code className="text-xs text-indigo-400 bg-slate-800 px-3 py-1.5 rounded-lg">
                {process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"}
              </code>
            </div>
            <div className="flex items-center justify-between py-3 border-b border-slate-800">
              <div>
                <p className="text-sm text-slate-200">Auto-refresh Interval</p>
                <p className="text-xs text-slate-500 mt-0.5">How often the dashboard polls for updates</p>
              </div>
              <span className="text-sm text-slate-400">3 seconds</span>
            </div>
            <div className="flex items-center justify-between py-3">
              <div>
                <p className="text-sm text-slate-200">Escalation Timeout</p>
                <p className="text-xs text-slate-500 mt-0.5">How long the agent waits for human input</p>
              </div>
              <span className="text-sm text-slate-400">5 minutes</span>
            </div>
          </div>
        </div>

        <div className="bg-indigo-500/10 border border-indigo-500/20 rounded-lg p-4">
          <p className="text-xs text-indigo-400">
            Settings persistence, credential vault, and notification preferences are coming in v0.2.
          </p>
        </div>
      </div>
    </div>
  );
}
