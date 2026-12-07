package version

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// madock describes what madock does. Builds made on top of it are not named
// in anything this repository shows a user: not a message, not a help text,
// not the changelog, not the docs.
//
// Comments are not checked: they are read by whoever works on the code, and
// they mark the extension points other builds use.
var editionName = regexp.MustCompile(`(?i)madock[ _-]pro\b|\bpaid edition\b`)

const repoRoot = "../.."

func TestNoUserFacingTextNamesAnotherEdition(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir(filepath.Join(repoRoot, "src"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, perr := parser.ParseFile(fset, path, nil, 0) // no comments
		if perr != nil {
			t.Errorf("%s: %v", path, perr)
			return nil
		}
		ast.Inspect(file, func(n ast.Node) bool {
			// String literals and struct tags (help texts) are both BasicLit.
			lit, ok := n.(*ast.BasicLit)
			if ok && lit.Kind == token.STRING && editionName.MatchString(lit.Value) {
				t.Errorf("%s names another edition: %s", fset.Position(lit.Pos()), lit.Value)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	docs := []string{filepath.Join(repoRoot, "CHANGELOG.md"), filepath.Join(repoRoot, "README.md")}
	mds, _ := filepath.Glob(filepath.Join(repoRoot, "docs", "*.md"))
	if len(mds) == 0 {
		t.Fatal("no docs/*.md found: the test is not looking where the docs are")
	}
	for _, path := range append(docs, mds...) {
		body, rerr := os.ReadFile(path)
		if rerr != nil {
			t.Errorf("%s: %v", path, rerr)
			continue
		}
		for i, line := range strings.Split(string(body), "\n") {
			if editionName.MatchString(line) {
				t.Errorf("%s:%d names another edition: %s", path, i+1, strings.TrimSpace(line))
			}
		}
	}
}
