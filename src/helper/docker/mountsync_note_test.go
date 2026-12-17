package docker

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/faradey/madock/v4/src/helper/configs/aruntime/project"
	"github.com/faradey/madock/v4/src/helper/logger"
)

// The log has to tell the usual lag of a second or two from a view that is
// stuck, so the age of the host's write and both sizes are in the line.
func TestAnInsideWriteSaysWhatTheContainerSawAndForHowLong(t *testing.T) {
	const fresh = "server { listen 80; }\n" // 22 bytes
	for name, tc := range map[string]struct {
		content map[string][]byte
		size    map[string]int64
		want    string
	}{
		"old content":   {map[string][]byte{"/c": []byte("server {}\n")}, nil, "(old content, size 10 -> 22, 2m3"},
		"old size only": {map[string][]byte{"/c": []byte(fresh)}, map[string]int64{"/c": 10}, "(new content with the old size, size 10 -> 22, 2m3"},
		"no file":       {map[string][]byte{}, nil, "(unreadable in the container, size ? -> 22, 2m3"},
	} {
		t.Run(name, func(t *testing.T) {
			src := hostFile(t, fresh)
			rewritten := time.Now().Add(-2*time.Minute - 30*time.Second)
			if err := os.Chtimes(src, rewritten, rewritten); err != nil {
				t.Fatal(err)
			}
			c := &fakeContainer{content: tc.content, size: tc.size}

			written, err := syncMounts(c.run, []project.FileMount{{Source: src, Target: "/c"}}, time.Second)

			if err != nil || len(written) != 1 {
				t.Fatalf("written %v, err %v; want the file written", written, err)
			}
			if got := describeWrites(written); !strings.Contains(got, "/c "+tc.want) {
				t.Fatalf("got %q; want %q in it", got, tc.want)
			}
		})
	}
}

func TestTheLogSaysHowTheReloadEnded(t *testing.T) {
	for name, tc := range map[string]struct {
		wrote bool
		err   error
		want  string // empty: nothing in the log
	}{
		"reloaded after a write": {true, nil, "proxy: nginx reloaded after the write from inside"},
		"failed after a write":   {true, errors.New("exit status 1"), "proxy: nginx reload failed: exit status 1: unexpected end of file"},
		"failed without a write": {false, errors.New("exit status 1"), "proxy: nginx reload failed"},
		"an ordinary reload":     {false, nil, ""},
	} {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			logger.SetWriter(&buf)
			t.Cleanup(func() { logger.SetWriter(nil) })

			noteReload("proxy", tc.wrote, []byte("unexpected end of file\n"), tc.err)

			got := buf.String()
			if tc.want == "" && got != "" {
				t.Fatalf("an ordinary reload is in the log: %q", got)
			}
			if !strings.Contains(got, tc.want) {
				t.Fatalf("got %q; want %q in it", got, tc.want)
			}
		})
	}
}
