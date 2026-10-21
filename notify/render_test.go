package notify

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTruncateBytesKeepsValidUTF8(t *testing.T) {

	inputs := []string{
		"あいうえおか",
		"かな mixed テキスト content",
		"aあbいcうdえe",
		"🔴🟠🟡🔵",
		strings.Repeat("vulnerability", 100),
	}
	for _, in := range inputs {
		for max := 1; max <= len(in)+2; max++ {
			got := TruncateBytes(in, max)
			if !utf8.ValidString(got) {
				t.Fatalf("TestTruncateBytesKeepsValidUTF8: unexpected result (%q, %d, %q)", in, max, got)
			}
			if len(got) > max {
				t.Fatalf("TestTruncateBytesKeepsValidUTF8: unexpected result (%q, %d, %d)", in, max, len(got))
			}

			if len(in) <= max && got != in {
				t.Fatalf("TestTruncateBytesKeepsValidUTF8: unexpected result (%q, %d, %q)", in, max, got)
			}
		}
	}
}

func TestTruncateBytesZeroMeansUnlimited(t *testing.T) {
	long := strings.Repeat("x", 10000)
	if got := TruncateBytes(long, 0); got != long {
		t.Fatal("TestTruncateBytesZeroMeansUnlimited: unexpected result")
	}
	if got := TruncateBytes(long, -5); got != long {
		t.Fatal("TestTruncateBytesZeroMeansUnlimited: unexpected result")
	}
}

func TestTruncateBytesEllipsisBudget(t *testing.T) {

	got := TruncateBytes("abcdefgh", 1)
	if len(got) > 1 {
		t.Fatalf("TestTruncateBytesEllipsisBudget: unexpected result (%q, %d)", got, len(got))
	}

	if got := TruncateBytes("abcdefgh", 5); !strings.HasSuffix(got, ellipsis) {
		t.Fatalf("TestTruncateBytesEllipsisBudget: unexpected result (%q)", got)
	}
}

func TestTruncateRunesCountsCharactersNotBytes(t *testing.T) {

	s := "あいうえおかきくけこ"
	got := TruncateRunes(s, 5)
	if n := utf8.RuneCountInString(got); n != 5 {
		t.Fatalf("TestTruncateRunesCountsCharactersNotBytes: unexpected result (%d, %q)", n, got)
	}

	if utf8.RuneCountInString(TruncateBytes(s, 5)) >= 5 {
		t.Fatal("TestTruncateRunesCountsCharactersNotBytes: unexpected result")
	}
}

func TestOneLineCollapsesWhitespace(t *testing.T) {
	got := OneLine("first line\n\nsecond line\ttabbed   multiple spaces", 0)
	if strings.ContainsAny(got, "\n\t") {
		t.Fatalf("TestOneLineCollapsesWhitespace: unexpected result (%q)", got)
	}
	if strings.Contains(got, "  ") {
		t.Fatalf("TestOneLineCollapsesWhitespace: unexpected result (%q)", got)
	}

	got = OneLine("あいうえおかきくけこ", 4)
	if n := utf8.RuneCountInString(got); n != 4 {
		t.Fatalf("TestOneLineCollapsesWhitespace: unexpected result (%d, %q)", n, got)
	}
}

func TestTruncateHTMLNeverCutsTagInHalf(t *testing.T) {

	s := `<b>title</b>body body body<a href="https://example.com/very/long/path">View details</a>`
	for max := 1; max <= utf8.RuneCountInString(s)+2; max++ {
		got := TruncateHTML(s, max)
		if n := utf8.RuneCountInString(got); max > 0 && n > max {
			t.Fatalf("TestTruncateHTMLNeverCutsTagInHalf: unexpected result (%d, %d)", max, n)
		}

		if lt := strings.LastIndex(got, "<"); lt >= 0 && !strings.Contains(got[lt:], ">") {
			t.Fatalf("TestTruncateHTMLNeverCutsTagInHalf: unexpected result (%d, %q)", max, got)
		}
	}
}

func TestAssetLineOmitsExcess(t *testing.T) {
	if got := assetLine(nil, 3); got != "" {
		t.Fatalf("TestAssetLineOmitsExcess: unexpected result (%q)", got)
	}
	if got := assetLine([]string{"a", "b"}, 3); got != "a, b" {
		t.Fatalf("TestAssetLineOmitsExcess: unexpected result (%q)", got)
	}

	got := assetLine([]string{"a", "b", "c", "d", "e"}, 2)
	if !strings.Contains(got, "5 total") {
		t.Fatalf("TestAssetLineOmitsExcess: unexpected result (%q)", got)
	}
}

func TestSeverityAndStatusLabels(t *testing.T) {
	if AtLeast("", "low") {
		t.Fatal("TestSeverityAndStatusLabels: unexpected result")
	}
	if !AtLeast("critical", "") {
		t.Fatal("TestSeverityAndStatusLabels: unexpected result")
	}
	if got := StatusLabel("fixed"); got != "Fixed" {
		t.Fatalf("TestSeverityAndStatusLabels: unexpected result (%q)", got)
	}

	if got := StatusLabel("weird_status"); got != "weird_status" {
		t.Fatalf("TestSeverityAndStatusLabels: unexpected result (%q)", got)
	}
}

func TestTruncateHTMLNeverCutsEntity(t *testing.T) {
	s := "aaaa&amp;bbbb&lt;cccc&quot;dddd"
	for max := 1; max <= utf8.RuneCountInString(s)+2; max++ {
		got := TruncateHTML(s, max)

		if amp := strings.LastIndex(got, "&"); amp >= 0 && !strings.Contains(got[amp:], ";") {
			t.Fatalf("TestTruncateHTMLNeverCutsEntity: unexpected result (%d, %q)", max, got[amp:])
		}
		if strings.Contains(got, "&amp\x00") {
			t.Fatalf("TestTruncateHTMLNeverCutsEntity: unexpected result (%d)", max)
		}
	}
}
