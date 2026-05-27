# OneSec AI — Product Vision

## What is OneSec AI?

OneSec AI is an autonomous digital action agent that executes repetitive online tasks for users. Think of it as a tireless digital assistant that handles the tedious, time-consuming tasks you don't want to do — navigating websites, filling forms, tracking orders, talking to customer support — all on your behalf.

## Core Value Proposition

Users delegate tasks using plain language:
- "Return my headphones to Amazon"
- "Track my refund from Best Buy"
- "Talk to customer support about my delayed package"
- "Book me the cheapest flight to NYC next Friday"
- "Cancel my gym membership"

The agent plans the task, executes it step-by-step, monitors progress, and escalates to the user when it needs a decision or hits an obstacle.

## How It Works

1. **User submits a task** — plain English instruction
2. **Planner decomposes** — breaks the task into executable steps
3. **Executor runs steps** — navigates interfaces, fills forms, reads pages
4. **Monitor tracks progress** — logs every action, updates status in real-time
5. **Escalator asks for help** — when the agent hits ambiguity or needs a human decision, it pauses and asks the user a specific question
6. **Completion** — task marked done, summary provided

## Task States

- `pending` — submitted, not yet picked up
- `planning` — agent is decomposing the task into steps
- `executing` — agent is actively working on steps
- `waiting` — paused, waiting for external event
- `escalated` — paused, needs human input
- `completed` — all steps done successfully
- `failed` — could not complete after retries

## Escalation Flow

When the agent needs human input (e.g., "Should I accept a $15 partial refund or push for a full $49 refund?"), it:
1. Pauses the task
2. Sets status to `escalated`
3. Creates an escalation record with a specific question
4. Notifies the user
5. Waits for approve/reject/answer
6. Resumes execution based on user decision

## Tech Stack

- **Frontend**: Next.js 14 + TypeScript + Tailwind CSS
- **Backend**: Go (net/http standard library)
- **Database**: PostgreSQL (persistent storage)
- **Cache/Queue**: Redis (task queue, real-time updates)
- **Agent**: Simulated execution engine (stubbed for MVP)

## MVP Scope

The MVP demonstrates the full workflow:
- Submit a task
- Watch it get planned into steps
- Watch steps execute in real-time
- Handle escalations with approve/reject
- View task history and logs

Real browser automation (Playwright, CDP) would be layered in after the MVP validates the UX and agent loop.

## Future Roadmap

1. Real browser automation with Playwright
2. LLM-powered planner (OpenAI/Claude for step decomposition)
3. User authentication and multi-tenancy
4. Webhooks and notifications (email, SMS, Slack)
5. Task templates and quick-actions
6. Audit logs and compliance features
7. API access for programmatic task submission
8. Mobile app
