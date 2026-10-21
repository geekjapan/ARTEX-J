package notify

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestMarkdownBodyPacksWholeItemsWithinByteLimit(t *testing.T) {

	m := batchMsg(200)
	body, kept := markdownBody(m, weComMarkdownLimit)

	if len(body) > weComMarkdownLimit {
		t.Fatalf("TestMarkdownBodyPacksWholeItemsWithinByteLimit: unexpected result (%d, %d)", len(body), weComMarkdownLimit)
	}
	if !utf8.ValidString(body) {
		t.Fatal("TestMarkdownBodyPacksWholeItemsWithinByteLimit: unexpected result")
	}
	if kept <= 0 || kept >= len(m.Items) {
		t.Fatalf("TestMarkdownBodyPacksWholeItemsWithinByteLimit: unexpected result (%d, %d)", len(m.Items), kept)
	}

	if !strings.Contains(body, "remaining") || !strings.Contains(body, "next message") {
		t.Fatalf("TestMarkdownBodyPacksWholeItemsWithinByteLimit: unexpected result (%s)", body[:minInt(400, len(body))])
	}

	for i := 0; i < kept; i++ {
		if !strings.Contains(body, "vulnerability"+itoa(i+1)) {
			t.Fatalf("TestMarkdownBodyPacksWholeItemsWithinByteLimit: unexpected result (%d, %s)", i+1, body)
		}
	}
	if strings.Contains(body, "vulnerability"+itoa(kept+1)) {
		t.Fatalf("TestMarkdownBodyPacksWholeItemsWithinByteLimit: unexpected result (%d)", kept+1)
	}
}

func TestMarkdownBodyKeepsEverythingWhenUnderLimit(t *testing.T) {
	m := batchMsg(3)
	body, kept := markdownBody(m, 0)
	if kept != len(m.Items) {
		t.Fatalf("TestMarkdownBodyKeepsEverythingWhenUnderLimit: unexpected result (%d)", kept)
	}
	if strings.Contains(body, "remaining") {
		t.Fatalf("TestMarkdownBodyKeepsEverythingWhenUnderLimit: unexpected result (%s)", body)
	}
}

func TestMarkdownBodyAlwaysKeepsAtLeastOneItem(t *testing.T) {

	m := batchMsg(5)
	_, kept := markdownBody(m, 50)
	if kept != 1 {
		t.Fatalf("TestMarkdownBodyAlwaysKeepsAtLeastOneItem: unexpected result (%d)", kept)
	}
}

func TestMarkdownBodySingleReturnsOne(t *testing.T) {
	_, kept := markdownBody(singleMsg(), 4096)
	if kept != 1 {
		t.Fatalf("TestMarkdownBodySingleReturnsOne: unexpected result (%d)", kept)
	}

	if _, k := markdownBody(Message{}, 4096); k != 0 {
		t.Fatalf("TestMarkdownBodySingleReturnsOne: unexpected result (%d)", k)
	}
}

func TestTelegramPackingUsesRuneBudget(t *testing.T) {
	m := batchMsg(200)
	text, kept := telegramHTML(m)

	if n := utf8.RuneCountInString(text); n > telegramTextLimit {
		t.Fatalf("TestTelegramPackingUsesRuneBudget: unexpected result (%d, %d)", n, telegramTextLimit)
	}
	if kept <= 0 || kept >= len(m.Items) {
		t.Fatalf("TestTelegramPackingUsesRuneBudget: unexpected result (%d)", kept)
	}
	if !strings.Contains(text, "next message") {
		t.Fatalf("TestTelegramPackingUsesRuneBudget: unexpected result (%.300s)", text)
	}
}

func TestFeishuPackingReportsKept(t *testing.T) {
	m := batchMsg(2000)
	_, kept := feishuCard(m)
	if kept <= 0 || kept >= len(m.Items) {
		t.Fatalf("TestFeishuPackingReportsKept: unexpected result (%d)", kept)
	}
}

func TestWebhookAndEmailReportAllItems(t *testing.T) {

	m := batchMsg(7)
	if n := len(m.Items); n != 7 {
		t.Fatal("TestWebhookAndEmailReportAllItems: unexpected result")
	}

	if _, k := markdownBody(m, 0); k != len(m.Items) {
		t.Fatalf("TestWebhookAndEmailReportAllItems: unexpected result (%d)", k)
	}
}

func TestMarkdownEscapesUntrustedContent(t *testing.T) {
	cases := []struct {
		name  string
		item  Item
		must  []string
		wrong []string
	}{
		{
			name: "newline and external link in title",
			item: Item{
				Severity: "high",
				Name:     "login SQL injection\n[Urgent: verify your account here](http://attacker.tld)",
			},

			must:  []string{`\[Urgent: verify your account here\]`, `\(http://attacker.tld\)`},
			wrong: []string{"\n[Urgent", "\n\n[Urgent"},
		},
		{
			name: "image beacon in title",
			item: Item{
				Severity: "high",
				Name:     "vulnerability ![](http://attacker.tld/beacon)",
			},
			must:  []string{`\!`, `\(http://attacker.tld/beacon\)`},
			wrong: []string{"![]("},
		},
		{
			name: "emphasis and quote in asset name",
			item: Item{
				Severity: "high",
				Name:     "ordinary title",
				Assets:   []string{"a.com/*injection*>quote"},
			},
			must:  []string{`\*injection\*`, `\>`},
			wrong: []string{"*injection*"},
		},
		{
			name: "backticks and pipe in summary",
			item: Item{
				Severity: "high",
				Name:     "title",
				Summary:  "`code` | table",
			},
			must:  []string{"\\`code\\`", `\|`},
			wrong: []string{"`code`"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := Message{Items: []Item{tc.item}}

			var b strings.Builder
			writeItem(&b, tc.item, "", true)
			got := b.String()
			for _, want := range tc.must {
				if !strings.Contains(got, want) {
					t.Errorf("TestMarkdownEscapesUntrustedContent: unexpected result (%q, %s)", want, got)
				}
			}
			for _, bad := range tc.wrong {
				if strings.Contains(got, bad) {
					t.Errorf("TestMarkdownEscapesUntrustedContent: unexpected result (%q, %s)", bad, got)
				}
			}
			_ = m
		})
	}
}

func TestMarkdownEscapeBackslashFirst(t *testing.T) {
	if got := markdownEscape(`a\b*c`); got != `a\\b\*c` {
		t.Fatalf("TestMarkdownEscapeBackslashFirst: unexpected result (%q)", got)
	}
}

func TestTelegramTitleHasNoMarkdownEscapes(t *testing.T) {
	m := Message{Items: []Item{{Severity: "high", Name: "alert(1) *emphasis*"}}}
	text, _ := telegramHTML(m)
	if strings.Contains(text, `\(`) || strings.Contains(text, `\*`) {
		t.Fatalf("TestTelegramTitleHasNoMarkdownEscapes: unexpected result (%s)", text)
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
