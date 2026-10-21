package server

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/config"
)

func TestLogTTemplatesHaveTranslations(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var keys []string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", f, err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			if id, ok := call.Fun.(*ast.Ident); !ok || id.Name != "logT" {
				return true
			}

			found := 0
			mapKeys := map[token.Pos]bool{}
			ast.Inspect(call.Args[0], func(n ast.Node) bool {
				if pair, ok := n.(*ast.KeyValueExpr); ok {
					mapKeys[pair.Key.Pos()] = true
				}
				return true
			})
			ast.Inspect(call.Args[0], func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING || mapKeys[lit.Pos()] {
					return true
				}
				s, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatalf("%s: %v", fset.Position(lit.Pos()), err)
				}
				if s != "" {
					keys = append(keys, s)
					found++
				}
				return true
			})
			if found == 0 {
				t.Errorf("%s: no English template literal found in logT argument", fset.Position(call.Pos()))
			}
			return true
		})
	}
	if len(keys) == 0 {
		t.Fatal("found no logT call sites; the scan is broken")
	}
	for _, lang := range []string{"ja"} {
		t.Setenv("ARTEX_LANG", lang)
		for _, k := range keys {
			if config.T(k) == k {
				t.Errorf("logT template has no %s translation: %q", lang, k)
			}
		}
	}
}

func TestErrCatalogFormatVerbsMatch(t *testing.T) {
	verbs := regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z%]`)
	for source, tr := range errCatalog {
		want := strings.Join(verbs.FindAllString(source, -1), " ")
		for lang, v := range tr {
			if got := strings.Join(verbs.FindAllString(v, -1), " "); got != want {
				t.Errorf("errCatalog[%q][%s] verbs = %q, want %q", source, lang, got, want)
			}
		}
	}
}

func TestAuthErrorsTranslated(t *testing.T) {
	t.Cleanup(func() { config.CurrentLanguage = nil })
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "auth.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var msgs []string
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs := spec.(*ast.ValueSpec)
			for i, name := range vs.Names {
				if !strings.HasPrefix(name.Name, "authErr") || i >= len(vs.Values) {
					continue
				}
				if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					s, _ := strconv.Unquote(lit.Value)
					msgs = append(msgs, s)
				}
			}
		}
	}
	if len(msgs) == 0 {
		t.Fatal("found no authErr constants; the scan is broken")
	}
	for _, lang := range []string{"ja"} {
		config.CurrentLanguage = func() string { return lang }
		for _, m := range msgs {
			if trMsg(m) == m {
				t.Errorf("auth error has no %s translation: %q", lang, m)
			}
		}
	}
}
