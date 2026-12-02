package paths

import (
	"os"
	"path/filepath"
	"testing"
)

// The boot script of madock Pro brings up every project that has no marker
// saying it was left down. A marker that is not written leaves a stopped
// project to be started by the next reboot; one that is not removed leaves a
// started project down after it.
func TestDownMarkerIsWrittenAndCleared(t *testing.T) {
	execDir := t.TempDir()
	t.Setenv("MADOCK_EXEC_DIR", execDir)

	marker := filepath.Join(execDir, "aruntime", "projects", "shop", "down")
	if got := NewProjectPaths("shop").DownFile(); got != marker {
		t.Fatalf("DownFile() = %q, want %q", got, marker)
	}

	// No runtime directory yet: a clone writes the marker for a project that
	// has never been started.
	if err := MarkDown("shop"); err != nil {
		t.Fatalf("MarkDown: %v", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("after MarkDown the marker is not there: %v", err)
	}

	// Twice is fine: `stop` of a stopped project.
	if err := MarkDown("shop"); err != nil {
		t.Fatalf("second MarkDown: %v", err)
	}

	if err := ClearDown("shop"); err != nil {
		t.Fatalf("ClearDown: %v", err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("after ClearDown the marker is still there (stat: %v)", err)
	}

	// A project that was never stopped has no marker; starting it is not an error.
	if err := ClearDown("shop"); err != nil {
		t.Fatalf("ClearDown without a marker: %v", err)
	}

	// The proxy's marker is a different file and is left alone.
	if NewProjectPaths("shop").StoppedFile() == marker {
		t.Fatal("DownFile and StoppedFile are the same file")
	}
}
