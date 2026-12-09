package configs

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func modeOf(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

// withConfigMode sets the mode configs are written with, as an edition with a
// secrets provider does, for the length of one test.
func withConfigMode(t *testing.T, mode os.FileMode) {
	t.Helper()
	before := ConfigFilePermissions
	SetConfigFilePermissions(mode)
	t.Cleanup(func() { SetConfigFilePermissions(before) })
}

// The first time madock meets a project whose repository has a .madock/config.xml,
// it copies that file into the registry. The copy gets the mode madock writes
// configs with, not the umask's: every later write keeps whatever mode the file
// already has, so a loose first copy stays loose for good.
func TestAFirstRegistrationWritesTheConfigWithTheConfigMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no unix permissions")
	}
	withConfigMode(t, 0o600)

	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	execDir := filepath.Join(base, "exec")
	runDir := filepath.Join(base, "fresh")
	if err := os.MkdirAll(filepath.Join(runDir, ".madock"), 0o755); err != nil {
		t.Fatal(err)
	}
	projectFile := filepath.Join(runDir, ".madock", "config.xml")
	if err := os.WriteFile(projectFile, []byte(`<?xml version="1.0" encoding="UTF-8"?><config><activeScope>default</activeScope><scopes><default><platform>custom</platform></default></scopes></config>`), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("MADOCK_EXEC_DIR", execDir)
	t.Setenv("MADOCK_RUN_DIR", runDir)
	CleanCache()
	t.Cleanup(CleanCache)

	if !IsHasConfig("fresh") {
		t.Fatal("the project was not registered")
	}
	runtimeFile := filepath.Join(execDir, "projects", "fresh", "config.xml")
	if got := modeOf(t, runtimeFile); got != 0o600 {
		t.Errorf("registry config is %o, want 600", got)
	}
}

// The snapshot of the project's config is held to the same mode, and one an
// earlier madock left loose is narrowed when it is refreshed.
func TestTheConfigSnapshotIsWrittenWithTheConfigMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no unix permissions")
	}
	withConfigMode(t, 0o600)

	execDir := t.TempDir()
	runDir := t.TempDir()
	t.Setenv("MADOCK_EXEC_DIR", execDir)
	t.Setenv("MADOCK_RUN_DIR", runDir)
	CleanCache()
	t.Cleanup(CleanCache)

	projectDir := filepath.Join(execDir, "projects", "snap")
	for _, dir := range []string{projectDir, filepath.Join(runDir, ".madock")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	body := `<?xml version="1.0" encoding="UTF-8"?><config><activeScope>default</activeScope><scopes><default><php><version>8.3</version></php></default></scopes></config>`
	for _, file := range []string{filepath.Join(projectDir, "config.xml"), filepath.Join(runDir, ".madock", "config.xml")} {
		if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	SetParam("snap", "path", runDir, "default", MadockLevelConfigCode)
	CleanCache()

	snapshot := filepath.Join(projectDir, snapshotFileName)

	if _, err := ReconcileRemovedProjectKeys("snap"); err != nil {
		t.Fatal(err)
	}
	if got := modeOf(t, snapshot); got != 0o600 {
		t.Errorf("new snapshot is %o, want 600", got)
	}

	if err := os.Chmod(snapshot, 0o664); err != nil {
		t.Fatal(err)
	}
	if _, err := ReconcileRemovedProjectKeys("snap"); err != nil {
		t.Fatal(err)
	}
	if got := modeOf(t, snapshot); got != 0o600 {
		t.Errorf("refreshed snapshot is %o, want 600", got)
	}
}
