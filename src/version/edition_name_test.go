package version

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Projects that drive madock from outside are private. Nothing in this
// repository names them or their tickets, comments included: every tracked
// file is read by anyone who clones it. Say what was found and when ("found by
// a tool that drives madock, 2026-10-25"), not who found it.
var privateProject = regexp.MustCompile(`(?i)\bindemorio\b|\bIND-\d+\b`)

func TestNoTrackedFileNamesAPrivateProject(t *testing.T) {
	out, err := exec.Command("git", "-C", repoRoot, "ls-files", "-z").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v — cannot tell which files are tracked", err)
	}
	self := filepath.ToSlash(filepath.Join("src", "version", "edition_name_test.go"))
	checked := 0
	for _, rel := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		if rel == "" || rel == self {
			continue
		}
		body, rerr := os.ReadFile(filepath.Join(repoRoot, rel))
		if rerr != nil {
			if os.IsNotExist(rerr) {
				continue // deleted in the working tree, not yet committed
			}
			t.Errorf("%s: %v", rel, rerr)
			continue
		}
		if bytes.IndexByte(body[:min(len(body), 8000)], 0) >= 0 {
			continue // binary
		}
		checked++
		for i, line := range strings.Split(string(body), "\n") {
			if privateProject.MatchString(line) {
				t.Errorf("%s:%d names a private project: %s", rel, i+1, strings.TrimSpace(line))
			}
		}
	}
	if checked == 0 {
		t.Fatal("no tracked text file was read: the test is not looking where the repository is")
	}
}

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
