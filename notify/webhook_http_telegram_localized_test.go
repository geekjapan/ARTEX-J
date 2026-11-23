package notify

import (
	"net/url"
	"strings"
	"testing"
)

func TestTelegramItemLabelsLocalized(t *testing.T) {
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
	out, kept := telegramHTML(m)
	if kept != 1 {
		t.Fatalf("TestTelegramItemLabelsLocalized: unexpected result (%d)", kept)
	}
	if hasHan(out) {
		t.Errorf("TestTelegramItemLabelsLocalized: unexpected result (%s)", out)
	}
	for _, want := range []string{"Status change", "Type", "Assets", "Summary", "View details"} {
		if !strings.Contains(out, want) {
			t.Errorf("TestTelegramItemLabelsLocalized: unexpected result (%q, %s)", want, out)
		}
	}
}

func TestTelegramValidateLocalized(t *testing.T) {
	if err := (telegramChannel{}).Validate(map[string]any{}); err == nil {
		t.Fatal("TestTelegramValidateLocalized: unexpected result")
	} else {
		assertEnglish(t, "telegram Validate(bot_token)", err.Error())
		if !strings.Contains(err.Error(), "Bot Token") {
			t.Errorf("TestTelegramValidateLocalized: unexpected result (%q)", err.Error())
		}
	}
	if err := (telegramChannel{}).Validate(map[string]any{"bot_token": "t"}); err == nil {
		t.Fatal("TestTelegramValidateLocalized: unexpected result")
	} else {
		assertEnglish(t, "telegram Validate(chat_id)", err.Error())
		if !strings.Contains(err.Error(), "Chat ID") {
			t.Errorf("TestTelegramValidateLocalized: unexpected result (%q)", err.Error())
		}
	}
}

func TestValidateHTTPURLLocalized(t *testing.T) {

	if err := validateHTTPURL("ftp://example.com/x"); err == nil {
		t.Fatal("TestValidateHTTPURLLocalized: unexpected result")
	} else {
		assertEnglish(t, "validateHTTPURL(scheme)", err.Error())
		if !strings.Contains(err.Error(), "http") {
			t.Errorf("TestValidateHTTPURLLocalized: unexpected result (%q)", err.Error())
		}
	}

	if err := validateHTTPURL("http://"); err == nil {
		t.Fatal("TestValidateHTTPURLLocalized: unexpected result")
	} else {
		assertEnglish(t, "validateHTTPURL(host)", err.Error())
	}
}

func TestHTTPLocalTargetBlockedLocalized(t *testing.T) {
	t.Setenv(AllowLocalTargetsEnv, "")
	err := blockInternalDial("tcp", "127.0.0.1:25", nil)
	if err == nil {
		t.Fatal("TestHTTPLocalTargetBlockedLocalized: unexpected result")
	}
	assertEnglish(t, "blockInternalDial", err.Error())
	if !strings.Contains(err.Error(), AllowLocalTargetsEnv) {
		t.Errorf("TestHTTPLocalTargetBlockedLocalized: unexpected result (%s, %q)", AllowLocalTargetsEnv, err.Error())
	}
}

func TestHTTPRedactHelpersLocalized(t *testing.T) {
	if got := redactRequestTarget(""); !strings.Contains(got, "unparseable") {
		t.Errorf("TestHTTPRedactHelpersLocalized: unexpected result (%q)", got)
	}

	got := redactTransportError(&url.Error{Op: "Get", URL: "http://api.example", Err: nil})
	if hasHan(got) {
		t.Errorf("TestHTTPRedactHelpersLocalized: unexpected result (%q)", got)
	}
	if !strings.Contains(got, "unknown error") {
		t.Errorf("TestHTTPRedactHelpersLocalized: unexpected result (%q)", got)
	}
}
