package db

import "testing"

func TestManualTaskScopeSummaryLocalized(t *testing.T) {
	const want = "Added directly by the user on the test assets page"
	if manualTaskScopeSummary != want {
		t.Fatalf("manualTaskScopeSummary = %q, want %q", manualTaskScopeSummary, want)
	}
}
