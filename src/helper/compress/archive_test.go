package compress

import (
	"archive/zip"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// tree builds a project with what an archive used to lose: an executable, a
// private file, a link to a file, a link to a directory and an empty directory.
func tree(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(base, "bin"), 0o755))
	must(os.MkdirAll(filepath.Join(base, "app", "etc"), 0o755))
	must(os.MkdirAll(filepath.Join(base, "var", "empty"), 0o750))
	must(os.WriteFile(filepath.Join(base, "bin", "run"), []byte("#!/bin/sh\necho ok\n"), 0o755))
	must(os.Chmod(filepath.Join(base, "bin", "run"), 0o755))
	must(os.WriteFile(filepath.Join(base, "app", "etc", "env.php"), []byte("<?php return [];"), 0o600))
	must(os.Chmod(filepath.Join(base, "app", "etc", "env.php"), 0o600))
	must(os.WriteFile(filepath.Join(base, "composer.json"), []byte("{}"), 0o644))
	must(os.Chmod(filepath.Join(base, "composer.json"), 0o644))
	must(os.Symlink("bin/run", filepath.Join(base, "run-link")))
	must(os.Symlink("app/etc", filepath.Join(base, "etc-link")))
	must(os.Chmod(filepath.Join(base, "var", "empty"), 0o750))
	return base
}

// listing is every path under base with its type, permissions and, for a
// link, its target.
func listing(t *testing.T, base string) []string {
	t.Helper()
	var out []string
	err := filepath.Walk(base, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(base, path)
		if rel == "." {
			return nil
		}
		line := rel + " " + info.Mode().String()
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			line = rel + " -> " + target
		}
		out = append(out, line)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(out)
	return out
}

func TestACompressedProjectComesBackAsItWas(t *testing.T) {
	base := tree(t)
	before := listing(t, base)

	if err := compressDir(base); err != nil {
		t.Fatalf("compress: %v", err)
	}
	left, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 1 || left[0].Name() != archiveName {
		t.Fatalf("after compress the directory holds %v, want only %s", left, archiveName)
	}

	if err := uncompressDir(base); err != nil {
		t.Fatalf("uncompress: %v", err)
	}
	after := listing(t, base)
	if len(before) != len(after) {
		t.Fatalf("before:\n%v\nafter:\n%v", before, after)
	}
	for i := range before {
		if before[i] != after[i] {
			t.Errorf("was %q, came back %q", before[i], after[i])
		}
	}
	body, err := os.ReadFile(filepath.Join(base, "bin", "run"))
	if err != nil || string(body) != "#!/bin/sh\necho ok\n" {
		t.Errorf("bin/run came back as %q, %v", body, err)
	}
}

func TestNothingIsDeletedWhenAFileCannotBeArchived(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	base := tree(t)
	locked := filepath.Join(base, "app", "etc", "env.php")
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o600) })
	before := listing(t, base)

	if err := compressDir(base); err == nil {
		t.Fatal("compress reported success with a file it could not read")
	}

	after := listing(t, base)
	if len(before) != len(after) {
		t.Fatalf("the project lost files to a failed compress.\nbefore:\n%v\nafter:\n%v", before, after)
	}
	for _, name := range []string{archiveName, partName} {
		if _, err := os.Lstat(filepath.Join(base, name)); err == nil {
			t.Errorf("%s was left behind by a failed compress", name)
		}
	}
}

func TestCompressRefusesAProjectAlreadyCompressed(t *testing.T) {
	base := tree(t)
	if err := compressDir(base); err != nil {
		t.Fatal(err)
	}
	size := func() int64 {
		info, err := os.Stat(filepath.Join(base, archiveName))
		if err != nil {
			t.Fatal(err)
		}
		return info.Size()
	}
	was := size()

	if err := compressDir(base); err == nil {
		t.Fatal("a second compress wrote over the archive of the project")
	}
	if size() != was {
		t.Fatalf("the archive changed from %d to %d bytes", was, size())
	}
}

func TestUncompressRefusesAnEntryLeadingOutOfTheProject(t *testing.T) {
	root := t.TempDir()
	base := filepath.Join(root, "project")
	if err := os.Mkdir(base, 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(filepath.Join(base, archiveName))
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(out)
	entry, err := w.Create("../escaped.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("outside")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out.Close()

	if err := uncompressDir(base); err == nil {
		t.Fatal("an entry named ../escaped.txt was accepted")
	}
	if _, err := os.Stat(filepath.Join(root, "escaped.txt")); err == nil {
		t.Fatal("a file was written outside the project directory")
	}
	if _, err := os.Stat(filepath.Join(base, archiveName)); err != nil {
		t.Fatal("the archive was removed after a failed uncompress")
	}
}
