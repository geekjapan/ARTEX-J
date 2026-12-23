package server

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"strconv"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/config"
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

func TestTrMsgTranslatesLeadIn(t *testing.T) {
	t.Cleanup(func() { config.CurrentLanguage = nil })
	const msg = "failed to read chunk: unexpected EOF"
	config.CurrentLanguage = func() string { return "en" }
	if got := trMsg(msg); got != msg {
		t.Fatalf("en: got %q, want %q", got, msg)
	}
	config.CurrentLanguage = func() string { return "ja" }
	want := errCatalog["failed to read chunk: "]["ja"] + "unexpected EOF"
	if got := trMsg(msg); got != want {
		t.Fatalf("ja: got %q, want %q", got, want)
	}
	// An exact entry wins over a shorter lead-in.
	if got, want := trMsg("invalid JSON: multiple values"), errCatalog["invalid JSON: multiple values"]["ja"]; got != want {
		t.Fatalf("exact: got %q, want %q", got, want)
	}
}

// TestWriteErrLiteralsAreInCatalog keeps a message that upstream adds from
// staying English-only: every string literal handed to writeErr needs a
// catalog entry (a literal followed by "+ detail" needs one ending in ": ").
func TestWriteErrLiteralsAreInCatalog(t *testing.T) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi fs.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range pkgs {
		for _, f := range pkg.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 3 {
					return true
				}
				if id, ok := call.Fun.(*ast.Ident); !ok || id.Name != "writeErr" {
					return true
				}
				arg, leadIn := call.Args[2], false
				for {
					b, ok := arg.(*ast.BinaryExpr)
					if !ok {
						break
					}
					arg, leadIn = b.X, true
				}
				lit, ok := arg.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				msg, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatalf("%s: %v", fset.Position(lit.Pos()), err)
				}
				if _, ok := errCatalog[msg]; !ok || (leadIn && !strings.HasSuffix(msg, ": ")) {
					t.Errorf("%s: %q has no errCatalog entry", fset.Position(lit.Pos()), msg)
				}
				return true
			})
		}
	}
}
