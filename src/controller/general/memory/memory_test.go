package memory

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/faradey/madock/v4/src/helper/docker"
)

func i64(v int64) *int64 { return &v }

func TestParseReadingTakesTheKernelFigures(t *testing.T) {
	r, err := parseReading("max 4294967296\ns 1073741824 4290000000 2\n")
	if err != nil {
		t.Fatal(err)
	}
	if r.Current != 1073741824 {
		t.Errorf("current = %d", r.Current)
	}
	if r.Peak == nil || *r.Peak != 4290000000 {
		t.Errorf("peak = %v, want the kernel's memory.peak", r.Peak)
	}
	if r.Limit == nil || *r.Limit != 4294967296 {
		t.Errorf("limit = %v", r.Limit)
	}
	if r.OOMKills != 2 {
		t.Errorf("oom kills = %d", r.OOMKills)
	}
}

// "max" in memory.max is no limit, and must not read as zero: a zero limit
// next to a running container says it cannot have any memory at all.
func TestParseReadingUnlimitedIsNoLimitNotZero(t *testing.T) {
	r, err := parseReading("max max\ns 125566976 128999424 0\n")
	if err != nil {
		t.Fatal(err)
	}
	if r.Limit != nil {
		t.Errorf("limit = %d, want none", *r.Limit)
	}
}

// A kernel older than 5.19 has no memory.peak. Unknown, not zero: a zero peak
// under a non-zero current is a contradiction, and a peak copied from current
// is the sampled figure the command exists to replace.
func TestParseReadingWithoutPeakSaysUnknown(t *testing.T) {
	r, err := parseReading("max max\ns 100 - 0\n")
	if err != nil {
		t.Fatal(err)
	}
	if r.Peak != nil {
		t.Errorf("peak = %d, want unknown", *r.Peak)
	}
}

func TestParseReadingRefusesWhatItCannotRead(t *testing.T) {
	cases := map[string]string{
		"cgroup v1":        "nocgroup2\n",
		"nothing":          "",
		"no sample":        "max max\n",
		"no limit line":    "s 1 2 0\n",
		"garbage current":  "max max\ns abc 2 0\n",
		"garbage peak":     "max max\ns 1 x 0\n",
		"short sample":     "max max\ns 1 2\n",
		"garbage limit":    "max 4g\ns 1 2 0\n",
		"sh: error output": "sh: can't open /sys/fs/cgroup/memory.max\n",
	}
	for name, out := range cases {
		if _, err := parseReading(out); err == nil {
			t.Errorf("%s: %q was accepted", name, out)
		}
	}
	if _, err := parseReading("nocgroup2\n"); !errors.Is(err, errNoCgroup2) {
		t.Errorf("cgroup v1 must say so, got %v", err)
	}
}

func TestPickTargetsEveryRunningServiceWhenNoneNamed(t *testing.T) {
	states := []docker.ServiceState{
		{Service: "php", Name: "shop-php-1", State: "running"},
		{Service: "db", Name: "shop-db-1", State: "running"},
		{Service: "cron", Name: "shop-cron-1", State: "exited"},
	}
	got, err := pickTargets(states, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Service != "db" || got[1].Service != "php" {
		t.Errorf("got %+v, want db and php, sorted, without the exited cron", got)
	}
	if got[0].Container != "shop-db-1" {
		t.Errorf("container = %q: it must be compose's own name, not one built here", got[0].Container)
	}
}

func TestPickTargetsOneService(t *testing.T) {
	states := []docker.ServiceState{
		{Service: "opensearch", Name: "shop-opensearch-1", State: "running"},
		{Service: "db", Name: "shop-db-1", State: "running"},
	}
	got, err := pickTargets(states, "opensearch")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Container != "shop-opensearch-1" {
		t.Errorf("got %+v", got)
	}
}

func TestPickTargetsSaysWhyNot(t *testing.T) {
	states := []docker.ServiceState{
		{Service: "db", Name: "shop-db-1", State: "running"},
		{Service: "opensearch", Name: "shop-opensearch-1", State: "exited"},
	}

	_, err := pickTargets(states, "valkey")
	if err == nil || !strings.Contains(err.Error(), "db, opensearch") {
		t.Errorf("an unknown service must list the project's services, got %v", err)
	}

	// The OOM-killed container is exactly the one somebody asks about next.
	_, err = pickTargets(states, "opensearch")
	if err == nil || !strings.Contains(err.Error(), "exited") {
		t.Errorf("a stopped service must say it is stopped, got %v", err)
	}

	_, err = pickTargets(nil, "")
	if err == nil {
		t.Error("a project with nothing running must not answer with an empty table")
	}
}

// The point of the window: a spike between two samples is missed by the
// samples, and the kernel's peak still has it.
func TestSummarizeCatchesASpikeBetweenSamples(t *testing.T) {
	now := time.Now()
	samples := []Sample{
		{At: now, Current: 1 << 30, Peak: i64(2 << 30), OOMKills: 0},
		{At: now.Add(500 * time.Millisecond), Current: 1 << 30, Peak: i64(4 << 30), OOMKills: 1},
		{At: now.Add(time.Second), Current: 1 << 30, Peak: i64(4 << 30), OOMKills: 1},
	}
	s := summarize(samples)
	if s.HighestSampled != 1<<30 {
		t.Errorf("highest sampled = %d", s.HighestSampled)
	}
	if !s.NewPeak || *s.PeakAtEnd != 4<<30 {
		t.Errorf("the kernel's new peak must be reported: %+v", s)
	}
	if s.OOMKillsWindow != 1 {
		t.Errorf("oom kills in window = %d", s.OOMKillsWindow)
	}
}

func TestSummarizeNoNewPeakWhenTheKernelsDidNotMove(t *testing.T) {
	samples := []Sample{
		{Current: 10, Peak: i64(50)},
		{Current: 20, Peak: i64(50)},
	}
	if s := summarize(samples); s.NewPeak {
		t.Errorf("no new peak happened: %+v", s)
	}
	if s := summarize([]Sample{{Current: 10}, {Current: 20}}); s.NewPeak {
		t.Error("without memory.peak there is nothing to call a new peak")
	}
}

// The loop must end on its own count: a client that goes away — Ctrl+C, a
// dropped ssh — leaves no sampler running in the container.
func TestProbeScriptIsBounded(t *testing.T) {
	script := probeScript(121, 500*time.Millisecond)
	if !strings.Contains(script, "[ $i -ge 121 ] && break") {
		t.Errorf("the loop is not bounded by its count:\n%s", script)
	}
	if !strings.Contains(script, "sleep 0.500") {
		t.Errorf("the interval is not the container's sleep:\n%s", script)
	}
	// Killing the client leaves the loop running; an interrupted watch kills it
	// by this pid, so it has to be said before anything else.
	if !strings.HasPrefix(script, `echo "pid $$"`) {
		t.Errorf("the sampler does not say its pid first:\n%s", script)
	}
	if _, err := parseReading("pid 42\nmax max\ns 1 2 0\n"); err != nil {
		t.Errorf("the pid line must not upset a one-shot reading: %v", err)
	}
}

func TestFormatBytesIsBinary(t *testing.T) {
	cases := map[int64]string{
		4 << 30:   "4.00 GiB",
		512 << 20: "512.0 MiB",
		2048:      "2.0 KiB",
		12:        "12 B",
	}
	for in, want := range cases {
		if got := formatBytes(in); got != want {
			t.Errorf("formatBytes(%d) = %q, want %q", in, got, want)
		}
	}
}
