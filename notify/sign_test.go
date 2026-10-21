package notify

import (
	"net/url"
	"testing"
	"time"
)

const (
	signTestTSMillis = int64(1700000000000)
	signTestSecret   = "SECtest123"
	dingTalkExpected = "w3RMHXzixTMdzr8OHJUmVLS4IoPJVdu+Ut1LE48MePE="
	feishuExpected   = "Hd4xFWQU6R6ad4nzy4ETIznzlqebqH7xcTFVmONTudo="
)

func TestDingTalkSignMatchesReference(t *testing.T) {
	got, err := dingTalkSignedURL("https://oapi.dingtalk.com/robot/send?access_token=tok", signTestSecret, time.UnixMilli(signTestTSMillis))
	if err != nil {
		t.Fatalf("TestDingTalkSignMatchesReference: unexpected result (%v)", err)
	}
	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("TestDingTalkSignMatchesReference: unexpected result (%v)", err)
	}
	q := u.Query()
	if q.Get("sign") != dingTalkExpected {
		t.Errorf("TestDingTalkSignMatchesReference: unexpected result (%s, %s)", dingTalkExpected, q.Get("sign"))
	}
	if q.Get("timestamp") != "1700000000000" {
		t.Errorf("TestDingTalkSignMatchesReference: unexpected result (%q)", q.Get("timestamp"))
	}

	if q.Get("access_token") != "tok" {
		t.Errorf("TestDingTalkSignMatchesReference: unexpected result (%q)", q.Get("access_token"))
	}
}

func TestFeishuSignMatchesReference(t *testing.T) {
	got := feishuSign("1700000000000", signTestSecret)
	if got != feishuExpected {
		t.Errorf("TestFeishuSignMatchesReference: unexpected result (%s, %s)", feishuExpected, got)
	}
}

func TestSignAlgorithmsDiffer(t *testing.T) {
	ts := "1700000000000"
	dingURL, err := dingTalkSignedURL("https://example.com/hook", signTestSecret, time.UnixMilli(signTestTSMillis))
	if err != nil {
		t.Fatal(err)
	}
	dq, _ := url.Parse(dingURL)
	if dq.Query().Get("sign") == feishuSign(ts, signTestSecret) {
		t.Fatal("TestSignAlgorithmsDiffer: unexpected result")
	}
}

func TestDingTalkNoSecretLeavesURLUntouched(t *testing.T) {

	const hook = "https://oapi.dingtalk.com/robot/send?access_token=tok"
	got, err := dingTalkSignedURL(hook, "", time.UnixMilli(signTestTSMillis))
	if err != nil {
		t.Fatal(err)
	}
	if got != hook {
		t.Fatalf("TestDingTalkNoSecretLeavesURLUntouched: unexpected result (%q)", got)
	}
}

func TestValidateHTTPURL(t *testing.T) {
	ok := []string{"https://example.com/hook", "http://10.0.0.1:8080/x?y=1"}
	for _, s := range ok {
		if err := validateHTTPURL(s); err != nil {
			t.Errorf("TestValidateHTTPURL: unexpected result (%q, %v)", s, err)
		}
	}

	bad := []string{"", "file:///etc/passwd", "ftp://example.com", "https://", "gopher://x"}
	for _, s := range bad {
		if err := validateHTTPURL(s); err == nil {
			t.Errorf("TestValidateHTTPURL: unexpected result (%q)", s)
		}
	}
}
