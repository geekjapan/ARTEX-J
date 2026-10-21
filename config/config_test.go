package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPostgresDSNPrecedence(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	os.WriteFile(cfgPath, []byte(`{"database":{"host":"10.1.2.3","port":6000,"user":"u","password":"p","dbname":"d","sslmode":"require"}}`), 0o644)
	t.Setenv("ARTEX_CONFIG", cfgPath)

	// no env DSN → built from config file fields
	t.Setenv("ARTEX_PG_DSN", "")
	got, _, err := PostgresDSN()
	want := "postgres://u:p@10.1.2.3:6000/d?sslmode=require"
	if err != nil || got != want {
		t.Fatalf("from file: got %q err %v want %q", got, err, want)
	}

	// env wins over config file
	t.Setenv("ARTEX_PG_DSN", "postgres://envwins/x")
	if got, _, err := PostgresDSN(); err != nil || got != "postgres://envwins/x" {
		t.Fatalf("env should win, got %q err %v", got, err)
	}

	// no env, no file → error (no built-in default)
	t.Setenv("ARTEX_PG_DSN", "")
	t.Setenv("ARTEX_CONFIG", filepath.Join(dir, "nope.json"))
	if got, _, err := PostgresDSN(); err == nil {
		t.Fatalf("missing config should error, got %q", got)
	}

	// full dsn in config file is used verbatim
	os.WriteFile(cfgPath, []byte(`{"database":{"dsn":"postgres://full/dsn"}}`), 0o644)
	t.Setenv("ARTEX_CONFIG", cfgPath)
	if got, _, err := PostgresDSN(); err != nil || got != "postgres://full/dsn" {
		t.Fatalf("file dsn verbatim, got %q err %v", got, err)
	}
}

func TestLanguageSelection(t *testing.T) {
	t.Setenv("ARTEX_CONFIG", filepath.Join(t.TempDir(), "config.json"))
	t.Setenv("ARTEX_LANG", "")
	previous := CurrentLanguage
	t.Cleanup(func() { CurrentLanguage = previous })
	CurrentLanguage = nil
	if got := ActiveLanguage(); got != "en" {
		t.Fatalf("default language = %q", got)
	}
	for input, want := range map[string]string{"en": "en", " EN ": "en", "ja": "ja", " JA ": "ja", "ko": "", "zh": "", "es": "", "": ""} {
		if got := NormalizeLanguage(input); got != want {
			t.Errorf("NormalizeLanguage(%q) = %q, want %q", input, got, want)
		}
	}
	if err := os.WriteFile(Path(), []byte(`{"language":"ja"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ActiveLanguage(); got != "ja" {
		t.Errorf("configured language = %q", got)
	}
	t.Setenv("ARTEX_LANG", "en")
	if got := ActiveLanguage(); got != "en" {
		t.Errorf("environment language = %q", got)
	}
	CurrentLanguage = func() string { return "ja" }
	if got := ActiveLanguage(); got != "ja" {
		t.Errorf("runtime language = %q", got)
	}
	CurrentLanguage = func() string { return "unsupported" }
	if got := ActiveLanguage(); got != "en" {
		t.Errorf("invalid runtime language fallback = %q", got)
	}
}
