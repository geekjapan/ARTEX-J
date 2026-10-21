package config

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestStartupMessageSwitchesLanguage pins that the DB-config startup error and
// source labels follow ARTEX_LANG: English by default, Japanese/Korean when
// configured (Korean via the bootstrap pin only). Identifiers an operator must
// act on stay verbatim.
func TestStartupMessageSwitchesLanguage(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ARTEX_PG_DSN", "")
	t.Setenv("ARTEX_CONFIG", filepath.Join(dir, "nope.json"))

	// Default (no ARTEX_LANG) → English (artex-global default).
	t.Setenv("ARTEX_LANG", "")
	def := mustDSNErr(t)
	if hasHangul(def) || containsStr(def, "データベース") {
		t.Errorf("default startup error should be English: %q", def)
	}
	for _, id := range []string{"ARTEX_PG_DSN", "database", "dsn", "host/user/dbname"} {
		if !containsStr(def, id) {
			t.Errorf("default startup error must keep identifier %q: %q", id, def)
		}
	}

	// Explicit Korean → Korean (the internal source language stays resolvable
	// through the bootstrap pin even though it is not user-selectable).
	t.Setenv("ARTEX_LANG", "ko")
	assertKorean(t, "ko startup error", mustDSNErr(t))

	// Explicit Japanese → Japanese, keeps identifiers.
	t.Setenv("ARTEX_LANG", "ja")
	ja := mustDSNErr(t)
	if hasHangul(ja) || !containsStr(ja, "データベース") {
		t.Errorf("ja startup error should be Japanese: %q", ja)
	}
	for _, id := range []string{"ARTEX_PG_DSN", "database", "dsn", "host/user/dbname"} {
		if !containsStr(ja, id) {
			t.Errorf("ja startup error must keep identifier %q: %q", id, ja)
		}
	}

	// Unsupported codes (zh/es/fr) → fall back to the English default.
	for _, lang := range []string{"zh", "es", "fr"} {
		t.Setenv("ARTEX_LANG", lang)
		if got := mustDSNErr(t); hasHangul(got) || containsStr(got, "データベース") {
			t.Errorf("%s startup error should fall back to the English default, got %q", lang, got)
		}
	}
}

func mustDSNErr(t *testing.T) string {
	t.Helper()
	_, _, err := PostgresDSN()
	if err == nil {
		t.Fatal("missing config should error")
	}
	return err.Error()
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// TestCatalogFormatVerbsMatch pins that every translation keeps the Korean
// template's format verbs in the same order. Callers wrap only the template
// (log.Printf(T(ko), args...)), so a dropped or reordered verb would print
// %!s(MISSING) or swap arguments in the operator's console.
func TestCatalogFormatVerbsMatch(t *testing.T) {
	verbs := regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z%]`)
	for name, cat := range map[string]map[string]map[string]string{"cfgCatalog": cfgCatalog, "logCatalog": logCatalog} {
		for ko, tr := range cat {
			want := strings.Join(verbs.FindAllString(ko, -1), " ")
			for lang, v := range tr {
				if got := strings.Join(verbs.FindAllString(v, -1), " "); got != want {
					t.Errorf("%s[%q][%s] verbs = %q, want %q", name, ko, lang, got, want)
				}
			}
		}
	}
}
