package logger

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

// The standard library's log.Fatal, Fatalf and Fatalln end the process on the
// spot: no OnFatal hooks, and no waiting for a signal's undo that is running on
// another goroutine. project:clone, interrupted by SIGTERM, met a log.Fatalf in
// the runtime writer while the undo was removing the clone and exited before
// the undo reached its storage. Every Fatal outside this package goes through
// logger, which waits.
func TestNothingEndsThroughTheStandardLogFatal(t *testing.T) {
	src, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	here, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}

	var found []string
	fset := token.NewFileSet()
	err = filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path == here {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		name := stdLogName(file)
		if name == "" {
			return nil
		}
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if ok && pkg.Name == name && strings.HasPrefix(sel.Sel.Name, "Fatal") {
				found = append(found, fset.Position(sel.Pos()).String())
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range found {
		t.Errorf("%s: the standard log.Fatal ends the process without waiting; use logger.Fatal", at)
	}
}

// stdLogName is the name a file calls the standard "log" package by, or "" if
// it does not import it.
func stdLogName(file *ast.File) string {
	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || path != "log" {
			continue
		}
		if imp.Name != nil {
			return imp.Name.Name
		}
		return "log"
	}
	return ""
}
