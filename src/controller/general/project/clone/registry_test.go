package clone

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/faradey/madock/v4/src/helper/configs"
)

// A clone's registry copy is never readable by more than the source's, and its
// configuration by no more than madock itself would write one.
func TestCopyRegistryKeepsPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no unix permissions")
	}

	cases := []struct {
		name    string
		allowed os.FileMode
		file    string
		source  os.FileMode
		want    os.FileMode
	}{
		{"owner-only config stays so", 0o644, "config.xml", 0o600, 0o600},
		{"loose config is held to what madock writes", 0o600, "config.xml", 0o664, 0o600},
		{"owner-only key stays so", 0o644, "backup-age.key", 0o600, 0o600},
		{"nested file keeps its own mode", 0o600, "backup/db/dump.sql.gz", 0o640, 0o640},
		{"the limit is for the configuration alone", 0o600, "notes.txt", 0o644, 0o644},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := configs.ConfigFilePermissions
			configs.SetConfigFilePermissions(tc.allowed)
			t.Cleanup(func() { configs.SetConfigFilePermissions(before) })

			from, to := t.TempDir(), t.TempDir()
			source := filepath.Join(from, tc.file)
			if err := os.MkdirAll(filepath.Dir(source), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(source, []byte("content"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(source, tc.source); err != nil {
				t.Fatal(err)
			}

			if err := copyRegistry(from, to); err != nil {
				t.Fatal(err)
			}

			copied := filepath.Join(to, tc.file)
			info, err := os.Stat(copied)
			if err != nil {
				t.Fatal(err)
			}
			if got := info.Mode().Perm(); got != tc.want {
				t.Errorf("mode %o, want %o", got, tc.want)
			}
			content, err := os.ReadFile(copied)
			if err != nil {
				t.Fatal(err)
			}
			if string(content) != "content" {
				t.Errorf("content %q", content)
			}
		})
	}
}
