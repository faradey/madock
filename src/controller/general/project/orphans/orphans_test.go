package orphans

import (
	"testing"

	"github.com/faradey/madock/v4/src/helper/docker"
)

// --json exited 0 with sources it could not read, while the text listing
// exited 1: a caller checking the status took "could not tell" for "clean".
func TestJSONExitsNonZeroWhenASourceCouldNotTell(t *testing.T) {
	cases := []struct {
		name string
		out  Output
		want int
	}{
		{"nothing", Output{}, 0},
		{"orphans only", Output{Orphans: []docker.Orphan{{Project: "p", Kind: "volume", Name: "madock_p_dbdata"}}}, 0},
		{"unknown", Output{Unknown: []docker.OrphanUnknown{{Source: "zfs", Error: "no answer"}}}, 1},
		{"both", Output{
			Orphans: []docker.Orphan{{Project: "p", Kind: "volume", Name: "madock_p_dbdata"}},
			Unknown: []docker.OrphanUnknown{{Source: "zfs", Error: "no answer"}},
		}, 1},
	}
	for _, c := range cases {
		if got := c.out.ExitCode(); got != c.want {
			t.Errorf("%s: exit %d, want %d", c.name, got, c.want)
		}
	}
}
