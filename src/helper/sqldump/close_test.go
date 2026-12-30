package sqldump

import (
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFinishKeepsACompleteDump(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dump.sql.gz")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	if _, err := gz.Write([]byte("CREATE TABLE t (id int);\n")); err != nil {
		t.Fatal(err)
	}

	if err := Finish(path, f, gz, nil); err != nil {
		t.Fatalf("a dump that went well was reported as failed: %v", err)
	}

	in, err := os.Open(path)
	if err != nil {
		t.Fatalf("the dump is gone: %v", err)
	}
	defer in.Close()
	r, err := gzip.NewReader(in)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 64)
	n, _ := r.Read(buf)
	if string(buf[:n]) != "CREATE TABLE t (id int);\n" {
		t.Errorf("the dump reads back as %q", buf[:n])
	}
}

func TestFinishRemovesTheFileWhenTheDumpFailed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dump.sql.gz")
	f, _ := os.Create(path)
	gz := gzip.NewWriter(f)

	err := Finish(path, f, gz, errors.New("exit status 2"))

	if err == nil {
		t.Fatal("a failed dump was reported as done")
	}
	if _, statErr := os.Stat(path); statErr == nil {
		t.Error("the file of a failed dump was kept")
	}
}

// fullDisk takes the gzip header, then refuses every write, as a disk that
// fills up during the dump does.
type fullDisk struct{ writes int }

func (d *fullDisk) Write(p []byte) (int, error) {
	d.writes++
	if d.writes > 1 {
		return 0, errors.New("no space left on device")
	}
	return len(p), nil
}

// What a full disk looks like from here: the dump ran to the end, and the last
// flush of the gzip stream, which only Close writes, cannot be written. The
// file under it closes without complaint.
func TestFinishReportsALostTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dump.sql.gz")
	f, _ := os.Create(path)
	gz := gzip.NewWriter(&fullDisk{})
	if _, err := gz.Write([]byte("INSERT INTO t VALUES (1);\n")); err != nil {
		t.Fatal(err)
	}

	err := Finish(path, f, gz, nil)

	if err == nil {
		t.Fatal("a dump whose end was never written was reported as done")
	}
	if _, statErr := os.Stat(path); statErr == nil {
		t.Error("the cut file was kept")
	}
}

func TestFinishWithoutGzip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dump.archive.gz")
	f, _ := os.Create(path)
	f.Close()

	if err := Finish(path, f, nil, nil); err == nil {
		t.Error("a file that could not be closed was reported as done")
	}
}
