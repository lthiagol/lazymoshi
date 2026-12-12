package gui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// declared is every top-level name (func, method, type, const, var) in the
// non-test files of internal/gui and internal/moshi.
func declared(t *testing.T) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	for _, dir := range []string{".", filepath.Join("..", "moshi")} {
		pkgs, err := parser.ParseDir(token.NewFileSet(), dir, func(fi os.FileInfo) bool {
			return !strings.HasSuffix(fi.Name(), "_test.go")
		}, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range pkgs {
			for _, f := range p.Files {
				for _, d := range f.Decls {
					switch x := d.(type) {
					case *ast.FuncDecl:
						names[x.Name.Name] = true
					case *ast.GenDecl:
						for _, s := range x.Specs {
							switch s := s.(type) {
							case *ast.TypeSpec:
								names[s.Name.Name] = true
							case *ast.ValueSpec:
								for _, n := range s.Names {
									names[n.Name] = true
								}
							}
						}
					}
				}
			}
		}
	}
	return names
}

var (
	backtick  = regexp.MustCompile("`([^`\n]+)`")
	repoPath  = regexp.MustCompile(`^(cmd|internal|testdata|work|docs)/[\w./-]*$`)
	camel     = regexp.MustCompile(`^[a-z]+[A-Z]\w*$`)
	method    = regexp.MustCompile(`^([A-Z]\w*)\(n?\)$`)
	mdLink    = regexp.MustCompile(`\]\(([^)#]+)\)`)
	typesLine = regexp.MustCompile(`(?m)^\s*types\.go\s+(.+)$`)
)

// TestDocsReferToRealCode keeps the agent docs from drifting: every repo path,
// relative link, lowerCamel identifier and `Method()` that AGENTS.md and
// DESIGN.md name in backticks exists, as do the types DESIGN.md lists for
// types.go.
func TestDocsReferToRealCode(t *testing.T) {
	root := filepath.Join("..", "..")
	names := declared(t)
	for _, doc := range []string{"AGENTS.md", "DESIGN.md"} {
		b, err := os.ReadFile(filepath.Join(root, doc))
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		for _, m := range mdLink.FindAllStringSubmatch(text, -1) {
			if !strings.Contains(m[1], "://") {
				if _, err := os.Stat(filepath.Join(root, m[1])); err != nil {
					t.Errorf("%s: link %s does not exist", doc, m[1])
				}
			}
		}
		for _, m := range backtick.FindAllStringSubmatch(text, -1) {
			tok := m[1]
			switch {
			case repoPath.MatchString(tok):
				if _, err := os.Stat(filepath.Join(root, tok)); err != nil {
					t.Errorf("%s: path %s does not exist", doc, tok)
				}
			case camel.MatchString(tok):
				if !names[tok] {
					t.Errorf("%s: identifier %s is not declared in internal/gui or internal/moshi", doc, tok)
				}
			case method.MatchString(tok):
				if n := method.FindStringSubmatch(tok)[1]; !names[n] {
					t.Errorf("%s: %s is not declared", doc, tok)
				}
			}
		}
		if m := typesLine.FindStringSubmatch(text); m != nil {
			for _, n := range strings.Split(m[1], ",") {
				if n = strings.TrimSpace(n); !names[n] {
					t.Errorf("%s: type %s listed for types.go is not declared", doc, n)
				}
			}
		}
	}
}
