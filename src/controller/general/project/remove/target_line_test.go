package remove

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// The confirmation of a registry-only removal said volumes and images would go,
// and the call behind it keeps both. The line that says it and the call that does
// it now take the same flag; this holds every removal in the file to that.
func TestEveryRemovalSaysWhatItsDockerDownTakes(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "remove.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}

	checked := 0
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		var said, done []string
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			ident, ok := call.Fun.(*ast.Ident)
			if !ok {
				return true
			}
			switch {
			case ident.Name == "dockerTargetLine" && len(call.Args) == 1:
				said = append(said, exprText(call.Args[0]))
			case ident.Name == "removeRegistered" && len(call.Args) == 3:
				done = append(done, exprText(call.Args[2]))
			}
			return true
		})
		if len(done) == 0 {
			continue
		}
		if len(said) != len(done) {
			t.Errorf("%s: %d removeRegistered call(s), %d dockerTargetLine line(s) — every removal says what it takes", fn.Name.Name, len(done), len(said))
			continue
		}
		for i := range done {
			if said[i] != done[i] {
				t.Errorf("%s: prints dockerTargetLine(%s) and removes with withVolumes=%s", fn.Name.Name, said[i], done[i])
			}
		}
		checked++
	}
	if checked < 3 {
		t.Fatalf("checked %d removals, want the three in remove.go", checked)
	}
}

func TestTheRegistryOnlyLineSaysVolumesStay(t *testing.T) {
	kept := dockerTargetLine(false)
	if !strings.Contains(kept, "volumes and images stay") || !strings.Contains(kept, "project:orphans") {
		t.Errorf("without volumes: %q", kept)
	}
	if gone := dockerTargetLine(true); strings.Contains(gone, "stay") {
		t.Errorf("with volumes: %q", gone)
	}
}

func exprText(e ast.Expr) string {
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return "<expr>"
}
