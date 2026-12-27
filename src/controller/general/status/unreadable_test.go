package status

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A docker whose ps prints an object it cut short. A line that is no object
// at all is passed over by parseJson, as docker talking rather than
// answering; a broken object is an answer madock cannot read.
func fakeDocker(t *testing.T) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte("#!/bin/sh\necho '{\"Name\": \"p-php-1\", \"State\": '\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// Under --json a status madock cannot read fails the command: the document
// would otherwise say nothing runs.
func TestAnUnreadableStatusFailsUnderJSON(t *testing.T) {
	if os.Getenv("STATUS_UNREADABLE_CHILD") == "1" {
		fakeDocker(t)
		getContainerStatus("compose.yml", true, true)
		return // the child passes, and exits 0
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestAnUnreadableStatusFailsUnderJSON$")
	cmd.Env = append(os.Environ(), "STATUS_UNREADABLE_CHILD=1")
	if err := cmd.Run(); err == nil {
		t.Fatal("an unreadable status answered, want madock to fail")
	}
}

// The human output warns and goes on, with no services listed.
func TestAnUnreadableStatusWarnsInText(t *testing.T) {
	fakeDocker(t)
	if got := getContainerStatus("compose.yml", true, false); len(got) != 0 {
		t.Errorf("services %+v, want none", got)
	}
}

func TestReadStatusRefusesWhatIsNotJSON(t *testing.T) {
	if got, err := readStatus([]byte(`{"Name": "p-php-1", "State": `)); err == nil {
		t.Errorf("read %+v, want an error", got)
	}
	got, err := readStatus([]byte(`{"Name":"p-php-1","Service":"php","State":"running"}`))
	if err != nil || len(got) != 1 || !got[0].Running {
		t.Errorf("read %+v, %v", got, err)
	}
}
