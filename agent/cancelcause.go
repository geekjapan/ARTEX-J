package agent

import (
	"context"
	"errors"
	"fmt"
)

// AbortCause names why an agent run's context was cancelled. Every cancellation
// site should attach one so the activity trace can report the real initiator.
type AbortCause struct {
	Code  string
	Short string
	Text  string
}

func (c *AbortCause) Error() string { return c.Text }

func cause(code, short, text string) *AbortCause {
	return &AbortCause{Code: code, Short: short, Text: text}
}

// Causef builds a cause that includes runtime-specific detail.
func Causef(code, short, format string, args ...any) *AbortCause {
	return &AbortCause{Code: code, Short: short, Text: fmt.Sprintf(format, args...)}
}

var (
	// Task-level execution context.
	AbortPausedByUser = cause("paused_by_user", "User paused the task",
		"The user paused the task through POST /api/tasks/{id}/control with action=pause. This Planner/Worker run was canceled; running intents return to frontier(open) and are claimed again and executed from the start when the task resumes.")
	AbortPausedByOrchestrator = cause("paused_by_orchestrator", "Orchestrator paused the task",
		"The orchestrator called pause_task. This Planner/Worker run was canceled; running intents return to frontier(open) and execute again after resuming.")
	AbortTaskDeleted = cause("task_deleted", "Task deleted",
		"The task is being deleted (DELETE /api/tasks/{id}). The deletion barrier canceled its running Planner, Worker, and main Agent; results from this run will no longer be used.")
	AbortPausedOnReload = cause("paused_on_reload", "Backend restored the paused task state",
		"At startup, the backend restored the task's persisted paused state and canceled this run. Normally, no agents are running during restoration.")
	AbortGoalMet = cause("goal_met", "Planner marked the task goal met",
		"The planner determined that the task goal was met, marked the task done, and canceled remaining Workers. These intents are marked stopped, not failed.")
	AbortSettleDrainTimeout = cause("settle_drain_timeout", "Task settlement drain period expired",
		"After task timeout, running Workers were given 90 seconds to settle gracefully. The drain period expired, so they were forcibly canceled. Intents are marked exhausted; facts and assets already saved during settlement are retained.")

	// Per-work context.
	AbortKilledByPlanner = cause("killed_by_planner", "Planner terminated this intent",
		"The planner called kill_work to terminate this intent, usually because it had drifted off course or was no longer useful. The intent is marked stopped and will not be claimed again automatically.")
	AbortWorkPausedByUser = cause("work_paused_by_user", "User paused this Worker intent",
		"The user paused the running Worker. This call was canceled and the intent became paused. Registered intents, facts, findings, and activity records are retained; execution restarts from the beginning after resuming.")
	AbortWorkCancelledByUser = cause("work_cancelled_by_user", "User deleted this Worker intent",
		"The user deleted the running Worker. This call was canceled. After the Worker leaves its write section, the server applies the selected deletion mode: soft deletion marks the intent deleted and retains all output; hard deletion cascades to the intent and downstream nodes supported only by it.")
	AbortWorkFinished = cause("work_finished", "Worker finished normally",
		"The Worker finished normally and the engine released its context in detachWork. This is not an interruption; if shown as one, cancellation raced with completion.")
	AbortPausedRaceGuard = cause("paused_race_guard", "New run rejected during task pause",
		"The engine refused to issue a new execution context while the task was paused, preventing a claim/pause race from starting a Worker. Claimed intents return to the frontier.")

	// Main Agent and standalone conversation contexts.
	AbortChatStoppedByUser = cause("chat_stopped_by_user", "User stopped this chat turn",
		"The user clicked Stop, canceling this main Agent or chat Agent turn. Existing activity records are retained, and another message can be sent.")
	AbortChatPausedWithTask = cause("chat_paused_with_task", "Task pause interrupted main Agent chat",
		"Pausing the task also canceled the running main Agent chat. Existing activity records are retained; resuming the task does not automatically replay this message.")
	AbortChatTurnFinished = cause("chat_turn_finished", "Chat turn finished normally",
		"The chat turn finished normally and the server is releasing its context. This is not an interruption; if shown as one, cancellation raced with completion.")

	// Process-level and per-run hard backstop.
	AbortShutdown = cause("shutdown", "Backend process is shutting down",
		"The backend received SIGINT or SIGTERM and is restarting, updating, or shutting down. All running Agents are canceled; remaining running intents reset to open and execute again after restart.")
	AbortRunHardTimeout = cause("run_hard_timeout", "Run hard timeout triggered",
		"The run exceeded its soft wall-clock budget and grace period. A model request or tool did not return in time, preventing normal turn-boundary settlement. Inspect the last tool call that had not returned before interruption.")
)

// AbortReason resolves the named cause attached to a cancelled run context.
func AbortReason(ctx context.Context) (code, short, text string, ok bool) {
	c := context.Cause(ctx)
	if c == nil {
		return "", "", "", false
	}
	var ac *AbortCause
	if errors.As(c, &ac) {
		return ac.Code, ac.Short, ac.Text, true
	}
	switch {
	case errors.Is(c, context.DeadlineExceeded):
		return "deadline_exceeded", "Upstream context reached its deadline",
			"The upstream context reached its deadline without a named cause from WithTimeoutCause: " + c.Error(), true
	case errors.Is(c, context.Canceled):
		return "canceled_no_cause", "Cancellation has no named cause",
			"The upstream context was canceled without a named cause from context.WithCancelCause. Register a cause in agent/cancelcause.go and wire it to this cancellation point.", true
	default:
		return "other", firstLine(c.Error(), 80), c.Error(), true
	}
}
