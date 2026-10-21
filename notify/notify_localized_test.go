package notify

import (
	"strings"
	"testing"
)

func hasHan(s string) bool {
	for _, r := range s {
		if r >= 0x4E00 && r <= 0x9FFF {
			return true
		}
	}
	return false
}

func hasHangul(s string) bool {
	for _, r := range s {
		if r >= 0xAC00 && r <= 0xD7A3 {
			return true
		}
	}
	return false
}

func assertEnglish(t *testing.T, where, got string) {
	t.Helper()
	if hasHan(got) {
		t.Errorf("%s: unexpected ideographs in English output: %q", where, got)
	}
	if got == "" || hasHangul(got) {
		t.Errorf("%s: expected nonempty English output without Hangul: %q", where, got)
	}
}

func TestSeverityLabelLocalized(t *testing.T) {

	want := map[string]string{
		"critical": "Critical",
		"high":     "High",
		"medium":   "Medium",
		"low":      "Low",
	}
	for sev, label := range want {
		got := SeverityLabel(sev)
		assertEnglish(t, "SeverityLabel("+sev+")", got)
		if !strings.Contains(got, label) {
			t.Errorf("TestSeverityLabelLocalized: unexpected result (%q, %q, %q)", sev, got, label)
		}
	}

	if got := SeverityLabel("made_up"); got != "made_up" {
		t.Errorf("TestSeverityLabelLocalized: unexpected result (%q)", got)
	}
}

func TestStatusLabelLocalized(t *testing.T) {
	want := map[string]string{
		"pending":        "Pending",
		"in_progress":    "In progress",
		"confirmed":      "Confirmed",
		"resolved":       "Resolved",
		"fixed":          "Fixed",
		"false_positive": "False positive",
		"ignored":        "Ignored",
		"duplicate":      "Duplicate",
		"risk_accepted":  "Risk accepted",
	}
	for status, label := range want {
		got := StatusLabel(status)
		assertEnglish(t, "StatusLabel("+status+")", got)
		if got != label {
			t.Errorf("TestStatusLabelLocalized: unexpected result (%q, %q, %q)", status, got, label)
		}
	}

	if got := StatusLabel("weird_status"); got != "weird_status" {
		t.Errorf("TestStatusLabelLocalized: unexpected result (%q)", got)
	}
}

func TestItemTitlePlaceholderLocalized(t *testing.T) {
	got := Item{}.Title()
	assertEnglish(t, "Item{}.Title()", got)

	if n := (Item{Name: "Login SQLi"}).Title(); n != "Login SQLi" {
		t.Errorf("TestItemTitlePlaceholderLocalized: unexpected result (%q)", n)
	}
	if v := (Item{VulnClass: "XSS"}).Title(); v != "XSS" {
		t.Errorf("TestItemTitlePlaceholderLocalized: unexpected result (%q)", v)
	}
}

func TestAssetLineLocalized(t *testing.T) {

	if got := assetLine([]string{"a.example.com", "b.example.com"}, 3); got != "a.example.com, b.example.com" {
		t.Errorf("TestAssetLineLocalized: unexpected result (%q)", got)
	}

	got := assetLine([]string{"a", "b", "c", "d", "e"}, 2)
	if hasHan(got) {
		t.Errorf("TestAssetLineLocalized: unexpected result (%q)", got)
	}
	if !strings.Contains(got, "5 total") {
		t.Errorf("TestAssetLineLocalized: unexpected result (%q)", got)
	}
}

func TestLabelLanguageSelection(t *testing.T) {
	original := Lang
	t.Cleanup(func() { Lang = original })
	cases := []struct {
		name     string
		language func() string
		severity string
		status   string
	}{
		{"unset", nil, "🟠 High", "Pending"},
		{"English", func() string { return "en" }, "🟠 High", "Pending"},
		{"Japanese", func() string { return "ja" }, "🟠 高", "対応待ち"},
		{"unsupported", func() string { return "unsupported" }, "🟠 High", "Pending"},
		{"empty", func() string { return "" }, "🟠 High", "Pending"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			Lang = tc.language
			if got := SeverityLabel("high"); got != tc.severity {
				t.Errorf("SeverityLabel(high) = %q, want %q", got, tc.severity)
			}
			if got := StatusLabel("pending"); got != tc.status {
				t.Errorf("StatusLabel(pending) = %q, want %q", got, tc.status)
			}
			if got := StatusLabel("custom"); got != "custom" {
				t.Errorf("unknown status = %q, want custom", got)
			}
		})
	}
}
