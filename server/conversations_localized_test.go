package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConversationErrorConstantsLocalized(t *testing.T) {
	cases := []struct {
		name string
		msg  string
	}{
		{"request_too_large", convErrRequestTooLarge},
		{"agent_key_empty", convErrAgentKeyEmpty},
		{"agent_key_too_long", fmt.Sprintf(convErrAgentKeyTooLong, maxConversationAgentKeyRunes)},
		{"agent_not_found", convErrAgentNotFound},
		{"llm_profile", convErrLLMProfile},
		{"title_too_long", fmt.Sprintf(convErrTitleTooLong, maxConversationTitleRunes)},
		{"title_or_pinned", convErrTitleOrPinned},
		{"title_empty", convErrTitleEmpty},
		{"bad_conv_id", convErrBadConvID},
		{"ids_count", fmt.Sprintf(convErrIDsCount, maxConversationDeleteBatch)},
		{"message_empty", convErrMessageEmpty},
		{"busy", convErrBusy},
	}
	for _, c := range cases {
		assertEnglishMessage(t, c.name, c.msg)
	}
}

func TestDecodeConversationRequestTooLargeLocalized(t *testing.T) {
	body := `{"title":"` + strings.Repeat("a", maxConversationRequestBytes+1024) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/conversations", strings.NewReader(body))
	rec := httptest.NewRecorder()
	var dst struct {
		Title string `json:"title"`
	}
	if decodeConversationRequest(rec, req, &dst) {
		t.Fatal("decodeConversationRequest accepted an oversized body")
	}
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status code = %d, want = %d", rec.Code, http.StatusRequestEntityTooLarge)
	}
	var resp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response JSON parse failed: %v (body=%q)", err, rec.Body.String())
	}
	if resp.Error != convErrRequestTooLarge {
		t.Fatalf("response error = %q, want = %q", resp.Error, convErrRequestTooLarge)
	}
	assertEnglishMessage(t, "decode.too_large.response", resp.Error)
}

func TestConversationDefaultTitlesLocalized(t *testing.T) {
	assertEnglishMessage(t, "default_title", convDefaultTitle)
	assertEnglishMessage(t, "attachment_title", convAttachmentTitle)
	if convDefaultTitle == convAttachmentTitle {
		t.Fatal("default title and attachment title must differ")
	}
}

func TestIsDefaultConversationTitle(t *testing.T) {
	if !isDefaultConversationTitle("") {
		t.Fatal("empty title should be eligible for automatic naming")
	}
	if !isDefaultConversationTitle(convDefaultTitle) {
		t.Fatalf("generated default %q should be eligible for automatic naming", convDefaultTitle)
	}
	if isDefaultConversationTitle("Custom title") {
		t.Fatal("custom title must not be renamed automatically")
	}
}

func TestConversationRetestReasonsLocalized(t *testing.T) {
	assertEnglishMessage(t, "retest_failed_to_start", convRetestFailedToStart)
	assertEnglishMessage(t, "retest_status_read_failed", convRetestStatusReadFailed)
	assertEnglishMessage(t, "retest_stopped_or_closed", convRetestStoppedOrClosed)
}

func TestTranscriptErrorSummaryLocalized(t *testing.T) {
	cases := []struct {
		name  string
		label string
		errm  string
		want  string
	}{
		{"chat_turn", "", "connection reset", "(Error: connection reset)"},
		{"main_agent", "Main agent", "connection reset", "(Main agent error: connection reset)"},
	}
	for _, c := range cases {
		got := transcriptErrorSummary(c.label, c.errm)
		if got != c.want {
			t.Fatalf("%s: transcriptErrorSummary = %q, want = %q", c.name, got, c.want)
		}
		if !strings.Contains(got, c.errm) {
			t.Fatalf("%s: original error was not preserved: %q", c.name, got)
		}
		if strings.ContainsAny(got, "（）：") {
			t.Fatalf("%s: full-width punctuation remains: %q", c.name, got)
		}
		wrapper := strings.ReplaceAll(got, c.errm, "")
		assertEnglishMessage(t, c.name+".wrapper", wrapper)
	}
}
