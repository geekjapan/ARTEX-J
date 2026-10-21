package notify

import (
	"context"
	"net/http"
	"net/http/httptest"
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

func TestTelegramBatchTitleLocalized(t *testing.T) {
	items := []Item{{Name: "a", Severity: "high"}, {Name: "b", Severity: "low"}}

	over := telegramBatchTitle(Message{WindowMinutes: 30}, items, 5)
	assertEnglish(t, "telegramBatchTitle(overflow)", over)
	for _, want := range []string{"Vulnerability summary · 5 total", "showing first 2", "remaining 3", "next message", "Last 30 minutes"} {
		if !strings.Contains(over, want) {
			t.Errorf("TestTelegramBatchTitleLocalized: unexpected result (%q, %q)", want, over)
		}
	}

	full := telegramBatchTitle(Message{}, items, 2)
	assertEnglish(t, "telegramBatchTitle(full)", full)
	if !strings.Contains(full, "Vulnerability summary · 2 total") {
		t.Errorf("TestTelegramBatchTitleLocalized: unexpected result (%q)", full)
	}
	if strings.Contains(full, "next message") {
		t.Errorf("TestTelegramBatchTitleLocalized: unexpected result (%q)", full)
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

func TestWebhookValidateLocalized(t *testing.T) {
	if err := (webhookChannel{}).Validate(map[string]any{}); err == nil {
		t.Fatal("TestWebhookValidateLocalized: unexpected result")
	} else {
		assertEnglish(t, "webhook Validate(url)", err.Error())
		if !strings.Contains(err.Error(), "Target URL") {
			t.Errorf("TestWebhookValidateLocalized: unexpected result (%q)", err.Error())
		}
	}

	if err := (webhookChannel{}).Validate(map[string]any{"url": "https://example.com/hook", "method": "DELETE"}); err == nil {
		t.Fatal("TestWebhookValidateLocalized: unexpected result")
	} else {
		assertEnglish(t, "webhook Validate(method)", err.Error())
		if !strings.Contains(err.Error(), "GET/POST/PUT/PATCH") {
			t.Errorf("TestWebhookValidateLocalized: unexpected result (%q)", err.Error())
		}
	}

	if err := (webhookChannel{}).Validate(map[string]any{"url": "https://example.com/hook", "body_template": "{{"}); err == nil {
		t.Fatal("TestWebhookValidateLocalized: unexpected result")
	} else {
		assertEnglish(t, "webhook Validate(template)", err.Error())
		if !strings.Contains(err.Error(), "template") {
			t.Errorf("TestWebhookValidateLocalized: unexpected result (%q)", err.Error())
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

func TestHTTPStatusErrorsLocalized(t *testing.T) {
	t.Setenv(AllowLocalTargetsEnv, "1")
	cases := []struct {
		code int
		want string
	}{
		{http.StatusForbidden, "rejected request"},
		{http.StatusInternalServerError, "server error"},
		{http.StatusTooManyRequests, "rate limited or timed out"},
	}
	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.code)
			_, _ = w.Write([]byte("body"))
		}))
		_, err := doJSON(context.Background(), http.MethodPost, srv.URL, nil, map[string]any{"a": 1})
		srv.Close()
		if err == nil {
			t.Fatalf("TestHTTPStatusErrorsLocalized: unexpected result (%d)", tc.code)
		}
		assertEnglish(t, "doJSON(HTTP status)", err.Error())
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("TestHTTPStatusErrorsLocalized: unexpected result (%d, %q, %q)", tc.code, tc.want, err.Error())
		}
	}
}
