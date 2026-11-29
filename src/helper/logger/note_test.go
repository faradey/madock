package logger

import (
	"bytes"
	"strings"
	"testing"
)

// Note is for routine lines that are worth finding later: the debug log only,
// without the stack trace an error carries.
func TestNoteWritesOneLineWithoutAStack(t *testing.T) {
	var buf bytes.Buffer
	SetWriter(&buf)
	t.Cleanup(func() { SetWriter(nil) })

	Note("proxy: written into the container from inside: /etc/nginx/nginx.conf")

	got := buf.String()
	if !strings.Contains(got, "written into the container from inside: /etc/nginx/nginx.conf") {
		t.Fatalf("the note is not in the log: %q", got)
	}
	if strings.Contains(got, "goroutine") || strings.Count(strings.TrimSpace(got), "\n") != 0 {
		t.Fatalf("the note carries more than its own line: %q", got)
	}
}
