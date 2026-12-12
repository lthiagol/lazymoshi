package gui

import (
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// typeCheckGUI type-checks the non-test files of this package against the
// export data `go list -export` builds for its imports.
func typeCheckGUI(t *testing.T) (*token.FileSet, []*ast.File, *types.Info) {
	t.Helper()
	out, err := exec.Command("go", "list", "-export", "-deps", "-json=ImportPath,Export", ".").Output()
	if err != nil {
		t.Fatalf("go list -export: %v", err)
	}
	exports := map[string]string{}
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for {
		var p struct{ ImportPath, Export string }
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		exports[p.ImportPath] = p.Export
	}
	fset := token.NewFileSet()
	names, _ := filepath.Glob("*.go")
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
	imp := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		return os.Open(exports[path])
	})
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	if _, err := (&types.Config{Importer: imp}).Check("gui", fset, files, info); err != nil {
		t.Fatalf("type-check: %v", err)
	}
	return fset, files, info
}

// isClientWrite reports whether fn is a moshi.Client method returning
// (moshi.WriteResult, error): a moshi-hook write.
func isClientWrite(fn *types.Func) bool {
	sig := fn.Type().(*types.Signature)
	recv := sig.Recv()
	if recv == nil || !strings.HasSuffix(recv.Type().String(), "/internal/moshi.Client") {
		return false
	}
	r := sig.Results()
	return r.Len() == 2 && strings.HasSuffix(r.At(0).Type().String(), "/internal/moshi.WriteResult")
}

// TestEveryWriteGoesThroughTheQueue enforces AGENTS.md's "every moshi write is a
// task through the task queue": the GUI may name a Client write only as a
// writeRun, either a method expression ((*moshi.Client).Unpair) or a call
// inside a func literal of writeRun's type, which queueWrite runs as a task.
func TestEveryWriteGoesThroughTheQueue(t *testing.T) {
	fset, files, info := typeCheckGUI(t)
	var writeRunType types.Type
	for e, tv := range info.Types {
		if id, ok := e.(*ast.Ident); ok && id.Name == "writeRun" && tv.IsType() {
			writeRunType = tv.Type.Underlying()
			break
		}
	}
	if writeRunType == nil {
		t.Fatal("type writeRun not found")
	}
	for _, f := range files {
		var lits []*ast.FuncLit
		var walk func(n ast.Node) bool
		walk = func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncLit:
				lits = append(lits, x)
				ast.Inspect(x.Body, walk)
				lits = lits[:len(lits)-1]
				return false
			case *ast.SelectorExpr:
				sel, ok := info.Selections[x]
				if !ok || sel.Kind() != types.MethodVal {
					return true
				}
				fn, ok := sel.Obj().(*types.Func)
				if !ok || !isClientWrite(fn) {
					return true
				}
				if len(lits) == 0 || !types.Identical(info.Types[lits[len(lits)-1]].Type, writeRunType) {
					t.Errorf("%s: %s called outside a writeRun; queue it with queueWrite/confirmWrite",
						fset.Position(x.Pos()), fn.Name())
				}
			}
			return true
		}
		ast.Inspect(f, walk)
	}
}
