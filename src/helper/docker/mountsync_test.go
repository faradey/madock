package docker

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/faradey/madock/v4/src/helper/configs/aruntime/project"
)

// fakeContainer answers the two commands syncMounts runs: the view script and
// the write from inside. Each target has the content the container would read
// and, separately, the size it reports — the two were seen apart on OrbStack.
type fakeContainer struct {
	content  map[string][]byte
	size     map[string]int64 // overrides len(content) when set: a stale size
	readOnly map[string]bool
	// ignoreWrites makes writes succeed and change nothing.
	ignoreWrites bool
	// noView makes the view script fail, as in an image without sha256sum.
	noView bool
	// catchUpAfter makes a target show its content's true size after n views.
	catchUpAfter map[string]int
	views        int
	writes       []string
}

func (c *fakeContainer) run(stdin []byte, args ...string) ([]byte, error) {
	if len(args) >= 4 && args[0] == "sh" && args[2] == viewScript {
		if c.noView {
			return nil, errors.New("sha256sum: not found")
		}
		c.views++
		var out strings.Builder
		for _, t := range args[4:] {
			data, ok := c.content[t]
			if !ok {
				out.WriteString("- -\n")
				continue
			}
			size := int64(len(data))
			if s, stale := c.size[t]; stale {
				if n, ok := c.catchUpAfter[t]; !ok || c.views <= n {
					size = s
				}
			}
			fmt.Fprintf(&out, "%d %s\n", size, hostView(data).hash)
		}
		return []byte(out.String()), nil
	}
	if len(args) == 5 && args[0] == "sh" && args[2] == `cat > "$1"` {
		t := args[4]
		if c.readOnly[t] {
			return nil, fmt.Errorf("sh: can't create %s: Read-only file system", t)
		}
		c.writes = append(c.writes, t)
		if !c.ignoreWrites {
			c.content[t] = append([]byte(nil), stdin...)
			delete(c.size, t)
		}
		return nil, nil
	}
	return nil, fmt.Errorf("unexpected command %q", args)
}

func hostFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSyncLeavesAFileTheContainerAlreadySeesAlone(t *testing.T) {
	src := hostFile(t, "server {}\n")
	c := &fakeContainer{content: map[string][]byte{"/etc/nginx/nginx.conf": []byte("server {}\n")}}

	written, err := syncMounts(c.run, []project.FileMount{{Source: src, Target: "/etc/nginx/nginx.conf"}}, time.Second)

	if err != nil || len(written) != 0 || len(c.writes) != 0 {
		t.Fatalf("written %v, writes %v, err %v; want nothing written", written, c.writes, err)
	}
}

func TestSyncWritesAFileWhoseContentIsOld(t *testing.T) {
	src := hostFile(t, "server { listen 80; }\n")
	c := &fakeContainer{content: map[string][]byte{"/etc/nginx/nginx.conf": []byte("server {}\n")}}

	written, err := syncMounts(c.run, []project.FileMount{{Source: src, Target: "/etc/nginx/nginx.conf"}}, time.Second)

	if err != nil || len(written) != 1 {
		t.Fatalf("written %v, err %v; want the file written", written, err)
	}
	if got := string(c.content["/etc/nginx/nginx.conf"]); got != "server { listen 80; }\n" {
		t.Fatalf("container holds %q", got)
	}
}

// The state measured on OrbStack: the content already new, the size still the
// old one. nginx reads up to that size, so this file must count as different.
func TestSyncWritesAFileWhoseContentIsNewButSizeIsOld(t *testing.T) {
	src := hostFile(t, "server { listen 80; }\n")
	c := &fakeContainer{
		content: map[string][]byte{"/etc/nginx/nginx.conf": []byte("server { listen 80; }\n")},
		size:    map[string]int64{"/etc/nginx/nginx.conf": 10},
	}

	written, err := syncMounts(c.run, []project.FileMount{{Source: src, Target: "/etc/nginx/nginx.conf"}}, time.Second)

	if err != nil || len(written) != 1 {
		t.Fatalf("written %v, err %v; a stale size with new content was taken as the same file", written, err)
	}
}

func TestSyncFailsWhenTheWriteFromInsideDoesNotTake(t *testing.T) {
	src := hostFile(t, "server { listen 80; }\n")
	c := &fakeContainer{content: map[string][]byte{"/etc/nginx/nginx.conf": []byte("server {}\n")}, ignoreWrites: true}

	_, err := syncMounts(c.run, []project.FileMount{{Source: src, Target: "/etc/nginx/nginx.conf"}}, time.Second)

	if err == nil || !strings.Contains(err.Error(), "still sees a different /etc/nginx/nginx.conf") {
		t.Fatalf("err %v; want the file named as still different", err)
	}
}

// A minimal image without sh, stat or sha256sum can neither be compared nor
// written into. It is left as it was before the check existed, and the caller
// is told so with errCannotCompare rather than an error that stops a restart.
func TestSyncLeavesAContainerItCannotCompareAlone(t *testing.T) {
	a := hostFile(t, "a\n")
	c := &fakeContainer{content: map[string][]byte{"/a": []byte("old\n")}, noView: true}

	written, err := syncMounts(c.run, []project.FileMount{{Source: a, Target: "/a"}}, time.Second)

	if !errors.Is(err, errCannotCompare) {
		t.Fatalf("err %v; want errCannotCompare", err)
	}
	if len(written) != 0 || len(c.writes) != 0 {
		t.Fatalf("written %v, writes %v; want nothing written", written, c.writes)
	}
}

func TestSyncWaitsForAReadOnlyFileAndNeverWritesIt(t *testing.T) {
	src := hostFile(t, "allow\n")
	c := &fakeContainer{
		content:      map[string][]byte{"/etc/users": []byte("allow\n")},
		size:         map[string]int64{"/etc/users": 2},
		readOnly:     map[string]bool{"/etc/users": true},
		catchUpAfter: map[string]int{"/etc/users": 2},
	}

	written, err := syncMounts(c.run, []project.FileMount{{Source: src, Target: "/etc/users", ReadOnly: true}}, 5*time.Second)

	if err != nil || len(written) != 0 || len(c.writes) != 0 {
		t.Fatalf("written %v, writes %v, err %v; want a wait and no write", written, c.writes, err)
	}
}

func TestSyncNamesAReadOnlyFileThatNeverCatchesUp(t *testing.T) {
	src := hostFile(t, "allow\n")
	c := &fakeContainer{
		content:  map[string][]byte{"/etc/users": []byte("deny\n")},
		readOnly: map[string]bool{"/etc/users": true},
	}

	_, err := syncMounts(c.run, []project.FileMount{{Source: src, Target: "/etc/users", ReadOnly: true}}, 600*time.Millisecond)

	if err == nil || !strings.Contains(err.Error(), "/etc/users") || !strings.Contains(err.Error(), "read-only") {
		t.Fatalf("err %v; want the read-only file named", err)
	}
	if len(c.writes) != 0 {
		t.Fatalf("a read-only file was written: %v", c.writes)
	}
}
