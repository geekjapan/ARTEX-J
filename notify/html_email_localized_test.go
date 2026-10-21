package notify

import (
	"strings"
	"testing"
)

func TestHTMLItemLabelsLocalized(t *testing.T) {
	m := Message{
		HomeURL: "https://example.com/panel",
		Items: []Item{{
			Name:       "sqli-login", // Title() = Name
			VulnClass:  "injection",
			Severity:   "high",
			Summary:    "login form is injectable",
			Assets:     []string{"host-a.example.com"},
			DetailURL:  "https://example.com/f/1",
			FromStatus: "pending",
			ToStatus:   "fixed",
		}},
	}
	out := htmlBody(m, 0)
	if hasHan(out) {
		t.Errorf("TestHTMLItemLabelsLocalized: unexpected result (%s)", out)
	}
	for _, want := range []string{
		"Status change", "Type", "Assets", "Summary", "View details", "View all in platform",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("TestHTMLItemLabelsLocalized: unexpected result (%q, %s)", want, out)
		}
	}
}

func TestHTMLBatchIntroLocalized(t *testing.T) {
	items := []Item{{Name: "a", Severity: "high"}, {Name: "b", Severity: "low"}}

	withWindow := htmlBatchIntro(Message{Batch: true, WindowMinutes: 30, Items: items})
	assertEnglish(t, "htmlBatchIntro(window)", withWindow)
	for _, want := range []string{"In the last 30 minutes", "new vulnerabilities", "2 new vulnerabilities"} {
		if !strings.Contains(withWindow, want) {
			t.Errorf("TestHTMLBatchIntroLocalized: unexpected result (%q, %q)", want, withWindow)
		}
	}

	noWindow := htmlBatchIntro(Message{Batch: true, WindowMinutes: 0, Items: items})
	assertEnglish(t, "htmlBatchIntro(without window)", noWindow)
	if !strings.Contains(noWindow, "2 new vulnerabilities") {
		t.Errorf("TestHTMLBatchIntroLocalized: unexpected result (%q, %q)", "TestHTMLBatchIntroLocalized: unexpected result", noWindow)
	}
	if strings.Contains(noWindow, "minutes") {
		t.Errorf("TestHTMLBatchIntroLocalized: unexpected result (%q)", noWindow)
	}
}

func TestEmailValidateLocalized(t *testing.T) {
	cases := []struct {
		name   string
		cfg    map[string]any
		substr string
	}{
		{"missing host", map[string]any{"port": float64(25), "from": "a@b.c", "to": []any{"d@e.f"}}, "SMTP"},
		{"port out of range", map[string]any{"host": "h"}, "port"},
		{"missing sender", map[string]any{"host": "h", "port": float64(25), "to": []any{"d@e.f"}}, "Sender"},
		{"missing recipient", map[string]any{"host": "h", "port": float64(25), "from": "a@b.c"}, "recipient"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := (emailChannel{}).Validate(tc.cfg)
			if err == nil {
				t.Fatalf("TestEmailValidateLocalized: unexpected result (%v)", tc.cfg)
			}
			assertEnglish(t, "Validate("+tc.name+")", err.Error())
			if !strings.Contains(err.Error(), tc.substr) {
				t.Errorf("TestEmailValidateLocalized: unexpected result (%q, %q)", tc.substr, err.Error())
			}
		})
	}
}
