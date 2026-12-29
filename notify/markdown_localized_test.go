package notify

import (
	"strings"
	"testing"
)

func hanFreeItems(n int) []Item {
	items := make([]Item, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, Item{
			FindingID: int64(i + 1),
			Name:      "login-flaw",
			VulnClass: "SQLi",
			Severity:  "high",
			Summary:   "SQL injection via q param",
			Assets:    []string{"a.example.com"},
		})
	}
	return items
}

func TestWriteItemLabelsLocalized(t *testing.T) {
	it := Item{
		Name:       "login-flaw",
		VulnClass:  "SQLi",
		Severity:   "high",
		Summary:    "SQL injection via q param",
		Assets:     []string{"a.example.com"},
		DetailURL:  "https://platform.example/finding/1",
		FromStatus: "pending",
		ToStatus:   "fixed",
	}
	var b strings.Builder
	writeItem(&b, it, "", true, Limits{})
	got := b.String()

	assertEnglish(t, "writeItem(single)", got)
	for _, want := range []string{
		"**Status change**: Pending → Fixed",
		"**Type**: SQLi",
		"**Assets**: a.example.com",
		"**Summary**: SQL injection via q param",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("TestWriteItemLabelsLocalized: unexpected result (%q, %s)", want, got)
		}
	}

	// The detail link is the footer of a single message, not part of the item.
	body, _ := markdownBody(Message{Items: []Item{it}}, 0)
	assertEnglish(t, "markdownBody(single)", body)
	if want := "[View details](https://platform.example/finding/1)"; !strings.Contains(body, want) {
		t.Errorf("TestWriteItemLabelsLocalized: unexpected result (%q, %s)", want, body)
	}
}
