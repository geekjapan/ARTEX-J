package server

import (
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestChatMentionErrorsLocalized(t *testing.T) {
	for label, msg := range map[string]string{
		"badID":       errChatMentionBadID,
		"tooMany":     errChatMentionTooMany,
		"badSearch":   errChatMentionBadSearch,
		"dataUnavail": errChatMentionDataUnavail,
		"tooLarge":    errChatMentionTooLarge,
	} {
		assertEnglishMessage(t, label, msg)
	}

	if _, err := parseChatMentions("@[Finding#0]"); err == nil {
		t.Fatal("invalid mention ID must fail")
	} else {
		assertEnglishMessage(t, "parse.badID", err.Error())
	}

	var b strings.Builder
	for i := 1; i <= 11; i++ {
		fmt.Fprintf(&b, "@[Finding#%d] ", i)
	}
	if _, err := parseChatMentions(b.String()); err == nil {
		t.Fatal("too many mentions must fail")
	} else {
		assertEnglishMessage(t, "parse.tooMany", err.Error())
	}

	if _, err := composeChatMentionMessage(nil, "@[Finding#1]"); err == nil {
		t.Fatal("mention resolution must fail without a database")
	} else {
		assertEnglishMessage(t, "compose.dataUnavail", err.Error())
	}

	for _, q := range []string{"kind=unsupported", "q=" + url.QueryEscape(strings.Repeat("あ", 201))} {
		w := httptest.NewRecorder()
		(&Server{}).searchChatMentions(w, httptest.NewRequest("GET", "/api/chat/mentions?"+q, nil))
		if w.Code != 400 {
			t.Fatalf("expected validation failure (400), got %d (%s)", w.Code, q)
		}
		assertEnglishMessage(t, "search."+q, decodeErrorField(t, w.Body.Bytes()))
	}

	for _, kind := range []string{"finding", "asset", "company", "endpoint", "ip", "app", "root_domain", "subdomain", "service"} {
		if chatMentionKindLabel[kind] == "" {
			t.Fatalf("kind label is missing: %s", kind)
		}
	}
	assertEnglishMessage(t, "notFound", fmt.Sprintf(errChatMentionNotFoundFmt, chatMentionKindLabel["finding"], 7))
}
