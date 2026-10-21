package notify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func replyServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestDoJSONClassifiesHTTPStatus(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		permanent bool
	}{
		{"200 success", 200, false},
		{"429 rate limit is retryable", 429, false},
		{"408 timeout is retryable", 408, false},
		{"500 server error is retryable", 500, false},
		{"502 gateway error is retryable", 502, false},
		{"503 unavailable is retryable", 503, false},
		{"400 bad request is permanent", 400, true},
		{"401 unauthorized is permanent", 401, true},
		{"403 forbidden is permanent", 403, true},
		{"404 missing endpoint is permanent", 404, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := replyServer(t, tc.status, `{"detail":"upstream says no"}`)
			_, err := doJSON(context.Background(), "GET", srv.URL, nil, nil)
			if tc.status < 300 {
				if err != nil {
					t.Fatalf("TestDoJSONClassifiesHTTPStatus: unexpected result (%v)", err)
				}
				return
			}
			if err == nil {
				t.Fatal("TestDoJSONClassifiesHTTPStatus: unexpected result")
			}
			if got := IsPermanent(err); got != tc.permanent {
				t.Fatalf("TestDoJSONClassifiesHTTPStatus: unexpected result (%d, %v, %v, %v)",
					tc.status, tc.permanent, got, err)
			}

			if !strings.Contains(err.Error(), strconv.Itoa(tc.status)) {
				t.Errorf("TestDoJSONClassifiesHTTPStatus: unexpected result (%d, %v)", tc.status, err)
			}
		})
	}
}

func TestDoJSONIncludesResponseSnippet(t *testing.T) {
	srv := replyServer(t, 400, `{"error":"invalid webhook token"}`)
	_, err := doJSON(context.Background(), "GET", srv.URL, nil, nil)
	if err == nil {
		t.Fatal("TestDoJSONIncludesResponseSnippet: unexpected result")
	}
	if !strings.Contains(err.Error(), "invalid webhook token") {
		t.Errorf("TestDoJSONIncludesResponseSnippet: unexpected result (%v)", err)
	}
}

func TestDoJSONSnippetIsSingleLineAndBounded(t *testing.T) {

	long := strings.Repeat("x", 5000)
	srv := replyServer(t, 500, "line1\nline2\r\n\tline3 "+long)
	_, err := doJSON(context.Background(), "GET", srv.URL, nil, nil)
	if err == nil {
		t.Fatal("TestDoJSONSnippetIsSingleLineAndBounded: unexpected result")
	}
	msg := err.Error()
	if strings.ContainsAny(msg, "\r\n\t") {
		t.Errorf("TestDoJSONSnippetIsSingleLineAndBounded: unexpected result (%q)", msg)
	}

	if len(msg) > 400 {
		t.Errorf("TestDoJSONSnippetIsSingleLineAndBounded: unexpected result (%d, %q)", len(msg), msg)
	}
}

func TestDoJSONRejectsOversizedResponse(t *testing.T) {
	huge := strings.Repeat("A", 1<<20) // 1 MiB
	srv := replyServer(t, 400, huge)
	_, err := doJSON(context.Background(), "GET", srv.URL, nil, nil)
	if err == nil {
		t.Fatal("TestDoJSONRejectsOversizedResponse: unexpected result")
	}
	if len(err.Error()) > 400 {
		t.Errorf("TestDoJSONRejectsOversizedResponse: unexpected result (%d)", len(err.Error()))
	}
}
