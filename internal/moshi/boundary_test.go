package moshi

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestBoundaries enforces two AGENTS.md/DESIGN.md rules over the repo's Go files:
//   - internal/moshi (the domain) never imports internal/gui;
//   - no test reaches the real moshi-hook: tests never call NewClient, and an
//     ExecRunner in a test runs only "sh" or a /nonexistent/ binary.
func TestBoundaries(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		if strings.HasPrefix(filepath.ToSlash(rel), "internal/moshi/") {
			for _, im := range f.Imports {
				if p, _ := strconv.Unquote(im.Path.Value); strings.Contains(p, "/internal/gui") {
					t.Errorf("%s: internal/moshi imports %s", fset.Position(im.Pos()), p)
				}
			}
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if name(x.Fun) == "NewClient" {
					t.Errorf("%s: test calls NewClient (real moshi-hook); use moshitest.FakeRunner", fset.Position(x.Pos()))
				}
			case *ast.CompositeLit:
				if name(x.Type) != "ExecRunner" {
					return true
				}
				ok := false
				for _, el := range x.Elts {
					kv, isKV := el.(*ast.KeyValueExpr)
					if !isKV || name(kv.Key) != "Bin" {
						continue
					}
					if lit, isLit := kv.Value.(*ast.BasicLit); isLit {
						bin, _ := strconv.Unquote(lit.Value)
						ok = bin == "sh" || strings.HasPrefix(bin, "/nonexistent/")
					}
				}
				if !ok {
					t.Errorf("%s: test ExecRunner must run \"sh\" or a /nonexistent/ binary; use moshitest.FakeRunner", fset.Position(x.Pos()))
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// name is the identifier e names: f for f or pkg.f.
func name(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	}
	return ""
}
