package paths

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// The copy gets exactly the mode asked for: a new file is not left to the
// umask, and an existing looser file is narrowed.
func TestCopyWithModeSetsTheModeExactly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no unix permissions")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := os.WriteFile(src, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}

	existing := filepath.Join(dir, "existing")
	if err := os.WriteFile(existing, []byte("old, longer content"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(existing, 0o664); err != nil {
		t.Fatal(err)
	}

	for name, dst := range map[string]string{"new file": filepath.Join(dir, "new"), "existing file": existing} {
		t.Run(name, func(t *testing.T) {
			if err := CopyWithMode(src, dst, 0o600); err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(dst)
			if err != nil {
				t.Fatal(err)
			}
			if got := info.Mode().Perm(); got != 0o600 {
				t.Errorf("mode %o, want 600", got)
			}
			content, err := os.ReadFile(dst)
			if err != nil {
				t.Fatal(err)
			}
			if string(content) != "secret" {
				t.Errorf("content %q, want the source's", content)
			}
		})
	}
}
