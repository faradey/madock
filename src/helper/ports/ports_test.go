package ports

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// RemoveProject is called from undos — project:clone's, madock Pro's
// snapshot:import's — and ended the process when the registry could not be
// written, half way through the undo and before it answered. It says so
// instead, and the caller decides.
func TestRemoveProjectSaysWhenTheRegistryCannotBeWritten(t *testing.T) {
	dir := t.TempDir()
	// A directory where the file should be: no write succeeds, as root too.
	path := filepath.Join(dir, "ports.conf")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	r := &Registry{ports: map[string]int{"gone/php": 17001, "kept/php": 17002}, filePath: path}

	if err := r.RemoveProject("gone"); err == nil {
		t.Fatal("RemoveProject answered nil over a registry it could not write")
	}
}

func TestRemoveProjectWritesTheRest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "aruntime", "ports.conf")
	r := &Registry{ports: map[string]int{"gone/php": 17001, "kept/php": 17002}, filePath: path}

	if err := r.RemoveProject("gone"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "gone/") || !strings.Contains(string(data), "kept/php=17002") {
		t.Errorf("ports.conf:\n%s", data)
	}
}
