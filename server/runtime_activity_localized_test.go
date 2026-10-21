package server

import (
	"fmt"
	"strings"
	"testing"
)

func TestRuntimeActivitySummariesLocalized(t *testing.T) {
	plain := map[string]string{
		"goalless_task_done": goallessTaskDoneSummary,
		"goal_breakdown_r0":  goalBreakdownRound0Summary,
		"queued_no_llm":      queuedNoLLMSummary,
		"queued_fifo":        queuedFIFOSummary,
	}
	for label, msg := range plain {
		assertEnglishMessage(t, label, msg)
	}

	fmtCases := map[string]string{
		"planner_round":       plannerRoundSummaryFmt,
		"timeout_final_round": timeoutFinalRoundSummaryFmt,
		"queued_conc_limit":   queuedConcurrencyLimitSummaryFmt,
	}
	for label, f := range fmtCases {
		if !strings.Contains(f, "%d") {
			t.Fatalf("%s: format argument %%d is missing: %q", label, f)
		}
		got := fmt.Sprintf(f, 7)
		assertEnglishMessage(t, label, got)
		if !strings.Contains(got, "7") {
			t.Fatalf("%s: format argument is absent from result: %q", label, got)
		}
	}
}
