package db

import (
	"strings"
	"testing"
	"unicode"
)

func assertRetestReasonEnglish(t *testing.T, name, s string) {
	t.Helper()
	if strings.TrimSpace(s) == "" {
		t.Fatalf("%s: empty reason", name)
	}
	for _, r := range s {
		if r > unicode.MaxASCII {
			t.Fatalf("%s: expected English reason, got %q", name, s)
		}
	}
	if strings.ContainsRune(s, '\'') {
		t.Fatalf("%s: reason is unsafe for its SQL literal: %q", name, s)
	}
}

func TestFindingRetestReasonsLocalized(t *testing.T) {
	assertRetestReasonEnglish(t, "retestNoConclusionReason", retestNoConclusionReason)
	assertRetestReasonEnglish(t, "retestServiceRestartReason", retestServiceRestartReason)
}
