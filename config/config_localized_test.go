package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPostgresDSNSourceLocalized(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("ARTEX_CONFIG", cfgPath)
	for _, lang := range []string{"en", "ja"} {
		t.Run(lang, func(t *testing.T) {
			t.Setenv("ARTEX_LANG", lang)
			t.Setenv("ARTEX_PG_DSN", "postgres://envwins/x")
			want := "environment variable ARTEX_PG_DSN"
			if lang == "ja" {
				want = "環境変数 ARTEX_PG_DSN"
			}
			if _, source, err := PostgresDSN(); err != nil || source != want {
				t.Fatalf("env source = %q, %v; want %q", source, err, want)
			}
			t.Setenv("ARTEX_PG_DSN", "")
			for _, fixture := range []struct{ data, suffix string }{
				{`{"database":{"dsn":"postgres://full/dsn"}}`, "database.dsn"},
				{`{"database":{"host":"10.1.2.3","dbname":"d","user":"u"}}`, "database fields"},
			} {
				if err := os.WriteFile(cfgPath, []byte(fixture.data), 0o644); err != nil {
					t.Fatal(err)
				}
				_, source, err := PostgresDSN()
				prefix := "config file "
				suffix := fixture.suffix
				if lang == "ja" {
					prefix = "設定ファイル "
					suffix = strings.ReplaceAll(suffix, "fields", "フィールド")
				}
				want := prefix + cfgPath + " (" + suffix + ")"
				if err != nil || source != want {
					t.Fatalf("file source = %q, %v; want %q", source, err, want)
				}
			}
		})
	}
}
