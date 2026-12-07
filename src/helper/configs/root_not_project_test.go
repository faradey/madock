package configs

import (
	"os"
	"path/filepath"
	"testing"
)

// The filesystem root is not a project. Its base name is "/", which made the
// runtime config path projects///config.xml — the installation's own
// projects/config.xml, present on every installation — so every command run
// from `/` took the root for a registered project.
func TestTheRootDirectoryIsNotAProject(t *testing.T) {
	execDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(execDir, "projects"), 0o755); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(execDir, "projects", "config.xml")
	if err := os.WriteFile(shared, []byte(`<?xml version="1.0" encoding="UTF-8"?>
<config><scopes><default></default></scopes></config>
`), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("MADOCK_EXEC_DIR", execDir)
	t.Setenv("MADOCK_RUN_DIR", "/")
	CleanCache()
	t.Cleanup(CleanCache)

	if IsHasConfig("") {
		t.Errorf("run from /, IsHasConfig answered true (project name %q)", GetProjectName())
	}
	if _, err := os.Stat(filepath.Join(execDir, "projects", "docker")); err == nil {
		t.Error("asking from / created projects/docker in the installation")
	}
}

func TestIsProjectName(t *testing.T) {
	for name, want := range map[string]bool{
		"shop":       true,
		"extmag-com": true,
		"/":          false,
		`\`:          false,
		".":          false,
		"..":         false,
		"":           false,
	} {
		if got := isProjectName(name); got != want {
			t.Errorf("isProjectName(%q) = %v, want %v", name, got, want)
		}
	}
}
