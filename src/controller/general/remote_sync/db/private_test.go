//go:build !windows

package db

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/faradey/madock/v4/src/helper/sqldump"
	"github.com/pkg/sftp"
)

func modeOf(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

func TestADownloadedDumpIsReadableByItsOwnerOnly(t *testing.T) {
	old := syscall.Umask(0)
	defer syscall.Umask(old)

	near, far := net.Pipe()
	server, err := sftp.NewServer(far)
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = server.Serve() }()
	client, err := sftp.NewClientPipe(near, near)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = far.Close()
		_ = client.Close()
	}()

	remote := filepath.Join(t.TempDir(), "remote.sql.gz")
	if err := os.WriteFile(remote, []byte("dump"), 0o644); err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(t.TempDir(), "backup", "db", "remote.sql.gz")
	if err := saveDump(client, remote, local); err != nil {
		t.Fatal(err)
	}

	if b, _ := os.ReadFile(local); string(b) != "dump" {
		t.Errorf("the local dump holds %q", b)
	}
	if m := modeOf(t, local); m != 0o600 {
		t.Errorf("the local dump is %o, want 600", m)
	}
	if m := modeOf(t, filepath.Dir(local)); m != 0o700 {
		t.Errorf("its directory is %o, want 700", m)
	}
}

// The remote file is made by the shell, so the command itself is run here.
func TestTheRemoteDumpIsReadableByItsOwnerOnly(t *testing.T) {
	old := syscall.Umask(0)
	defer syscall.Umask(old)

	file := filepath.Join(t.TempDir(), "it's a dump.sql.gz")
	command := remoteDumpCommand(`echo "dump" | sed -e 's/x/y/' | gzip > ` + shellSingleQuote(file))
	if out, err := exec.Command("sh", "-c", command).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if m := modeOf(t, file); m != 0o600 {
		t.Errorf("the remote dump is %o, want 600", m)
	}

	// The reason for pipefail: a dumper that fails is not hidden by gzip.
	if err := exec.Command("sh", "-c", remoteDumpCommand("false | gzip > "+shellSingleQuote(file))).Run(); err == nil {
		t.Error("a failed dump reported success")
	}
}

// The definer filter is a quoted sed program inside a command that is quoted
// again for the remote shell. It has to arrive as the same program: a definer
// gone, the rows of the INSERT untouched.
func TestTheRemoteDumpFiltersDefinersAndKeepsRows(t *testing.T) {
	dump := "CREATE DEFINER=`root`@`%` PROCEDURE `p`()\n" +
		"INSERT INTO `t` VALUES (2,'DEFINER = kept text'),(3,'second row * star');\n"
	file := filepath.Join(t.TempDir(), "filtered.sql")
	command := remoteDumpCommand("printf '%s' " + shellSingleQuote(dump) + " | " + sqldump.DefinerFilter + " > " + shellSingleQuote(file))
	if out, err := exec.Command("sh", "-c", command).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	want := "CREATE PROCEDURE `p`()\n" +
		"INSERT INTO `t` VALUES (2,'DEFINER = kept text'),(3,'second row * star');\n"
	if string(got) != want {
		t.Errorf("the remote filter wrote\n%s\nwant\n%s", got, want)
	}
}
