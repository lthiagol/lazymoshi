package gui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// guiFiles parses the non-test Go files of this package.
func guiFiles(t *testing.T) (*token.FileSet, []*ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, n := range names {
		if strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, n, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	return fset, files
}

// rootIdent is the identifier a selector chain starts from: m for m.a.f().
func rootIdent(e ast.Expr) *ast.Ident {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x
		case *ast.SelectorExpr:
			e = x.X
		case *ast.CallExpr:
			e = x.Fun
		case *ast.IndexExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		default:
			return nil
		}
	}
}

// TestBubbleTeaRules enforces AGENTS.md's Bubble Tea rule mechanically: state
// changes only in Update, so the GUI starts no goroutine, never sends to a
// tea.Program, and never writes `return m, m.f()` (Go does not order the read
// of m against the call, so f's changes to m may be lost).
func TestBubbleTeaRules(t *testing.T) {
	fset, files := guiFiles(t)
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.GoStmt:
				t.Errorf("%s: go statement; return a tea.Cmd instead", fset.Position(x.Pos()))
			case *ast.SelectorExpr:
				if id, ok := x.X.(*ast.Ident); ok && id.Name == "tea" && (x.Sel.Name == "Program" || x.Sel.Name == "NewProgram") {
					t.Errorf("%s: tea.%s in internal/gui; state changes only in Update", fset.Position(x.Pos()), x.Sel.Name)
				}
			case *ast.ReturnStmt:
				for i, r := range x.Results {
					id, ok := r.(*ast.Ident)
					if !ok {
						continue
					}
					for j, o := range x.Results {
						if j == i {
							continue
						}
						if call, ok := o.(*ast.CallExpr); ok {
							if root := rootIdent(call.Fun); root != nil && root.Name == id.Name {
								t.Errorf("%s: `return %s, %s.…()`; call first: cmd := %s.…(); return %s, cmd",
									fset.Position(x.Pos()), id.Name, id.Name, id.Name, id.Name)
							}
						}
					}
				}
			}
			return true
		})
	}
}
