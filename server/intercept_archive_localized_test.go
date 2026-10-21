package server

import (
	"net/url"
	"testing"
	"unicode"
)

func assertEnglishMessage(t *testing.T, label, msg string) {
	t.Helper()
	if msg == "" {
		t.Fatalf("%s: empty message", label)
	}
	hasLetter := false
	for _, r := range msg {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hangul, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) {
			t.Fatalf("%s: non-English default message: %q", label, msg)
		}
		if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' {
			hasLetter = true
		}
	}
	if !hasLetter {
		t.Fatalf("%s: no English text: %q", label, msg)
	}
}

func TestInterceptArchiveErrorsLocalized(t *testing.T) {
	if _, err := interceptFilterParams(url.Values{"status": {"bogus"}}); err == nil {
		t.Fatal("status validation must fail")
	} else {
		assertEnglishMessage(t, "filter.status", err.Error())
	}
	if _, err := interceptFilterParams(url.Values{"decision_source": {"bogus"}}); err == nil {
		t.Fatal("decision_source validation must fail")
	} else {
		assertEnglishMessage(t, "filter.decision_source", err.Error())
	}

	ruleCases := []struct {
		label string
		req   interceptRuleReq
	}{
		{"rule.name", interceptRuleReq{Name: ""}},
		{"rule.match_target", interceptRuleReq{Name: "r", MatchTarget: "bad"}},
		{"rule.match_type", interceptRuleReq{Name: "r", MatchTarget: "tool_name", MatchType: "bad"}},
		{"rule.pattern_empty", interceptRuleReq{Name: "r", MatchTarget: "tool_name", MatchType: "string", Pattern: ""}},
		{"rule.action", interceptRuleReq{Name: "r", MatchTarget: "tool_name", MatchType: "string", Pattern: "p", Action: "bad"}},
		{"rule.regex", interceptRuleReq{Name: "r", MatchTarget: "tool_name", MatchType: "regex", Pattern: "(", Action: "allow"}},
	}
	for _, tc := range ruleCases {
		err := validateInterceptRuleReq(tc.req)
		if err == nil {
			t.Fatalf("%s: validation must fail", tc.label)
		}
		assertEnglishMessage(t, tc.label, err.Error())
	}

	if _, err := normalizeArchiveIDs(nil); err == nil {
		t.Fatal("empty archive_ids validation must fail")
	} else {
		assertEnglishMessage(t, "archive_ids.empty", err.Error())
	}
	tooMany := make([]int64, 101)
	for i := range tooMany {
		tooMany[i] = int64(i + 1)
	}
	if _, err := normalizeArchiveIDs(tooMany); err == nil {
		t.Fatal("101 archive_ids validation must fail")
	} else {
		assertEnglishMessage(t, "archive_ids.too_many", err.Error())
	}
	if _, err := normalizeArchiveIDs([]int64{0}); err == nil {
		t.Fatal("0 archive id validation must fail")
	} else {
		assertEnglishMessage(t, "archive_ids.nonpositive", err.Error())
	}

	if err := validateArchivePath("/tmp/artex-data", ""); err == nil {
		t.Fatal("empty archive path validation must fail")
	} else {
		assertEnglishMessage(t, "archive_path.empty", err.Error())
	}
	if err := validateArchivePath("/tmp/artex-data", "/etc/passwd"); err == nil {
		t.Fatal("path outside managed directory validation must fail")
	} else {
		assertEnglishMessage(t, "archive_path.outside", err.Error())
	}
}
