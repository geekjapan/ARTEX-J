package server

import (
	"github.com/Autumn-27/artex/config"
	"testing"
)

func TestTrMsgSwitchesLanguage(t *testing.T) {
	t.Cleanup(func() { config.CurrentLanguage = nil })
	const english = "asset_id is required"
	if errAssetIDRequired != english {
		t.Fatalf("source message = %q, want %q", errAssetIDRequired, english)
	}
	for _, lang := range []string{"", "en", "fr", "ko", "zh"} {
		config.CurrentLanguage = func() string { return lang }
		if got := trMsg(errAssetIDRequired); got != english {
			t.Fatalf("%q: got %q, want %q", lang, got, english)
		}
	}
	config.CurrentLanguage = nil
	if got := trMsg(errAssetIDRequired); got != english {
		t.Fatalf("unwired: got %q, want %q", got, english)
	}
	config.CurrentLanguage = func() string { return "ja" }
	if got, want := trMsg(errAssetIDRequired), errCatalog[errAssetIDRequired]["ja"]; got == "" || got == english || got != want {
		t.Fatalf("Japanese message = %q, want %q", got, want)
	}
	const unknown = "some-lower-layer-error: connection refused"
	if got := trMsg(unknown); got != unknown {
		t.Fatalf("unknown message = %q, want %q", got, unknown)
	}
}
