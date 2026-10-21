package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func asciiStatusChangeItem() Item {
	return Item{
		FindingID:  7,
		Name:       "login-flaw",
		VulnClass:  "SQLi",
		Severity:   "high",
		Summary:    "SQL injection via q param",
		Assets:     []string{"a.example.com"},
		DetailURL:  "https://platform.example/finding/7",
		FromStatus: "pending",
		ToStatus:   "fixed",
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("mustJSON: unexpected result (%v)", err)
	}
	return string(b)
}

func TestFeishuItemLinesLocalized(t *testing.T) {
	got := feishuItemLines(asciiStatusChangeItem())
	assertEnglish(t, "feishuItemLines", got)
	for _, want := range []string{
		"**Status change**: Pending → Fixed",
		"**Type**: SQLi",
		"**Assets**: a.example.com",
		"**Summary**: SQL injection via q param",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("TestFeishuItemLinesLocalized: unexpected result (%q, %s)", want, got)
		}
	}
}

func TestFeishuCardButtonsLocalized(t *testing.T) {

	single, _ := feishuCard(Message{Items: []Item{asciiStatusChangeItem()}})
	singleJSON := mustJSON(t, single)
	if hasHan(singleJSON) {
		t.Errorf("TestFeishuCardButtonsLocalized: unexpected result (%s)", singleJSON)
	}
	if !strings.Contains(singleJSON, "View details") {
		t.Errorf("TestFeishuCardButtonsLocalized: unexpected result (%s)", singleJSON)
	}

	batch, _ := feishuCard(Message{Batch: true, HomeURL: "https://platform.example", Items: hanFreeItems(2)})
	batchJSON := mustJSON(t, batch)
	if hasHan(batchJSON) {
		t.Errorf("TestFeishuCardButtonsLocalized: unexpected result (%s)", batchJSON)
	}
	if !strings.Contains(batchJSON, "View all in platform") {
		t.Errorf("TestFeishuCardButtonsLocalized: unexpected result (%s)", batchJSON)
	}
}

func TestDingTalkActionCardButtonLocalized(t *testing.T) {
	var singleTitle string
	srv := capturePost(t, `{"errcode":0,"errmsg":"ok"}`, func(_ *testing.T, body map[string]any, _ *http.Request) {
		card, _ := body["actionCard"].(map[string]any)
		singleTitle, _ = card["singleTitle"].(string)
	})
	m := Message{Items: []Item{asciiStatusChangeItem()}}
	if _, err := (dingTalkChannel{}).Send(context.Background(), map[string]any{"webhook": srv.URL}, m); err != nil {
		t.Fatalf("TestDingTalkActionCardButtonLocalized: unexpected result (%v)", err)
	}
	if singleTitle != "View details" {
		t.Errorf("TestDingTalkActionCardButtonLocalized: unexpected result (%q)", singleTitle)
	}
}

func TestChinaPlatformValidateLocalized(t *testing.T) {
	for _, kind := range []string{KindDingTalk, KindFeishu, KindWeCom} {
		ch, ok := Get(kind)
		if !ok {
			t.Fatalf("TestChinaPlatformValidateLocalized: unexpected result (%s)", kind)
		}

		missing := ch.Validate(map[string]any{})
		if missing == nil {
			t.Fatalf("TestChinaPlatformValidateLocalized: unexpected result (%s)", kind)
		}
		assertEnglish(t, kind+" missing", missing.Error())
		if !strings.Contains(missing.Error(), "Webhook") || !strings.Contains(missing.Error(), "required") {
			t.Errorf("TestChinaPlatformValidateLocalized: unexpected result (%s, %q)", kind, missing)
		}

		bad := ch.Validate(map[string]any{"webhook": "ftp://x"})
		if bad == nil {
			t.Fatalf("TestChinaPlatformValidateLocalized: unexpected result (%s)", kind)
		}
		if hasHan(bad.Error()) {
			t.Errorf("TestChinaPlatformValidateLocalized: unexpected result (%s, %q)", kind, bad)
		}
		if !strings.Contains(bad.Error(), "Invalid Webhook URL") {
			t.Errorf("TestChinaPlatformValidateLocalized: unexpected result (%s, %q)", kind, bad)
		}
	}
}

func TestChinaPlatformSendErrorsLocalized(t *testing.T) {

	bizCases := []struct {
		kind     string
		resp     string
		wantSubs []string
	}{
		{KindDingTalk, `{"errcode":310000,"errmsg":"keyword not matched"}`, []string{"DingTalk error", "310000"}},
		{KindFeishu, `{"code":19021,"msg":"sign error"}`, []string{"Feishu error", "19021"}},
		{KindWeCom, `{"errcode":45009,"errmsg":"freq out of limit"}`, []string{"WeCom rate limit exceeded", "45009"}},
		{KindWeCom, `{"errcode":93000,"errmsg":"invalid webhook"}`, []string{"WeCom error", "93000"}},
	}
	for _, tc := range bizCases {
		srv := capturePost(t, tc.resp, nil)
		ch, ok := Get(tc.kind)
		if !ok {
			t.Fatalf("TestChinaPlatformSendErrorsLocalized: unexpected result (%s)", tc.kind)
		}
		_, err := ch.Send(context.Background(), map[string]any{"webhook": srv.URL}, singleMsg())
		if err == nil {
			t.Fatalf("TestChinaPlatformSendErrorsLocalized: unexpected result (%s, %s)", tc.kind, tc.resp)
		}
		if hasHan(err.Error()) {
			t.Errorf("TestChinaPlatformSendErrorsLocalized: unexpected result (%s, %q)", tc.kind, err)
		}
		for _, sub := range tc.wantSubs {
			if !strings.Contains(err.Error(), sub) {
				t.Errorf("TestChinaPlatformSendErrorsLocalized: unexpected result (%s, %q, %q)", tc.kind, sub, err)
			}
		}
	}

	parseCases := []struct {
		kind     string
		platform string
	}{
		{KindDingTalk, "DingTalk"},
		{KindFeishu, "Feishu"},
		{KindWeCom, "WeCom"},
	}
	for _, pc := range parseCases {
		srv := capturePost(t, `not-json`, nil)
		ch, ok := Get(pc.kind)
		if !ok {
			t.Fatalf("TestChinaPlatformSendErrorsLocalized: unexpected result (%s)", pc.kind)
		}
		_, err := ch.Send(context.Background(), map[string]any{"webhook": srv.URL}, singleMsg())
		if err == nil {
			t.Fatalf("TestChinaPlatformSendErrorsLocalized: unexpected result (%s)", pc.kind)
		}
		want := pc.platform + " Failed to parse response"
		if !strings.Contains(err.Error(), want) {
			t.Errorf("TestChinaPlatformSendErrorsLocalized: unexpected result (%s, %q, %q)", pc.kind, want, err)
		}
	}
}
