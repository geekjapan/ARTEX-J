package intercept

import (
	"fmt"
	"strings"
	"testing"
	"unicode"

	"github.com/Autumn-27/artex/config"
)

func TestInterceptMessagesUseEnglish(t *testing.T) {
	for name, message := range map[string]string{
		"review context":            msgReviewContextIncomplete,
		"model failure":             msgModelApprovalFailed,
		"model output":              msgModelOutputUnparsable,
		"canceled":                  reasonWorkCanceled,
		"canceled before execution": reasonWorkCanceledPreExec,
		"timeout":                   reasonApprovalTimeout,
		"manual deny":               reasonManualDeny,
		"manual allow":              reasonManualAllow,
		"already decided":           ErrAlreadyDecided.Error(),
	} {
		if message == "" {
			t.Errorf("%s is empty", name)
		}
		for _, r := range message {
			if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hangul, r) {
				t.Errorf("%s is not English: %q", name, message)
				break
			}
		}
	}
}

func TestJudgeActionLabelLocalized(t *testing.T) {
	previous := config.CurrentLanguage
	t.Cleanup(func() { config.CurrentLanguage = previous })
	t.Setenv("ARTEX_CONFIG", t.TempDir()+"/missing.json")
	t.Setenv("ARTEX_LANG", "")
	for _, tc := range []struct {
		lang   string
		labels []string
	}{
		{"", []string{"allow", "deny", "ask"}},
		{"en", []string{"allow", "deny", "ask"}},
		{"ja", []string{"許可", "ブロック", "確認"}},
		{"unsupported", []string{"allow", "deny", "ask"}},
	} {
		config.CurrentLanguage = func() string { return tc.lang }
		for index, action := range []string{"allow", "deny", "ask"} {
			if got := judgeActionLabel(action); got != tc.labels[index] {
				t.Errorf("%s/%s = %q, want %q", tc.lang, action, got, tc.labels[index])
			}
		}
		if got := judgeActionLabel("weird"); got != "weird" {
			t.Errorf("unknown action = %q", got)
		}
	}
}

func TestDefaultMessageLocalized(t *testing.T) {
	for _, action := range []string{"deny", "ask"} {
		if message := defaultMessage(action, "R1"); !strings.HasPrefix(message, "Intercept rule [R1]") {
			t.Errorf("%s message = %q", action, message)
		}
	}
	if got := defaultMessage("allow", "R1"); got != "" {
		t.Errorf("allow message = %q", got)
	}
}

func TestToolApprovalSummaryLocalized(t *testing.T) {
	if got := fmt.Sprintf(msgToolApprovalRequestFmt, "Bash", 42); got != "Tool Bash approval request (#42)" {
		t.Errorf("approval summary = %q", got)
	}
}
