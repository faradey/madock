package docker

import (
	"testing"
	"time"
)

// withDatabase scripts a lone db that is `running` in every sample: what it has
// logged in its current life, and docker's restart count, one value per sample.
func withDatabase(t *testing.T, grace time.Duration, logs []string, counts ...int) *int {
	t.Helper()
	asked := withStates(t, grace, []ServiceState{{Service: "db", Name: "p-db-1", State: "running"}})
	withCounts(counts...)
	prev := databaseLife
	t.Cleanup(func() { databaseLife = prev })
	looked := 0
	databaseLife = func(string) (time.Duration, string, bool) {
		log := logs[min(looked, len(logs)-1)]
		looked++
		return 0, log, true
	}
	return asked
}

const (
	recovering = "InnoDB: Starting crash recovery from checkpoint LSN=47629"
	ready      = "mariadbd: ready for connections."
)

// The reported loop: calm in the first two samples, dead at the fifth.
func TestADatabaseThatDiesAfterSomeSecondsIsNotUp(t *testing.T) {
	withDatabase(t, 30*time.Millisecond, []string{recovering}, 0, 0, 0, 0, 1)
	entries, err := settledStates("p")
	if err != nil {
		t.Fatal(err)
	}
	if !anyRestarting(entries) {
		t.Errorf("a database that never took a connection and restarted was reported up: %+v", entries)
	}
}

func TestADatabaseIsWaitedForUntilItTakesConnections(t *testing.T) {
	asked := withDatabase(t, longGrace, []string{recovering, recovering, recovering, ready}, 0)
	entries, err := settledStates("p")
	if err != nil {
		t.Fatal(err)
	}
	if anyRestarting(entries) {
		t.Errorf("reported %+v", entries)
	}
	if *asked != 5 {
		t.Errorf("took %d samples, want 5: the two of every start and one for each look until it was ready", *asked)
	}
}

// Recovery of a large database outlasts the wait. It is up and working on it.
func TestASlowDatabaseIsNotAFailure(t *testing.T) {
	withDatabase(t, 20*time.Millisecond, []string{recovering}, 0)
	entries, err := settledStates("p")
	if err != nil {
		t.Fatal(err)
	}
	if anyRestarting(entries) {
		t.Errorf("a database that never restarted was reported restarting: %+v", entries)
	}
}

// It restarted once and then came up: killed in recovery, say.
func TestADatabaseThatComesUpAtLastIsUp(t *testing.T) {
	withDatabase(t, longGrace, []string{recovering, recovering, recovering, recovering, ready}, 0, 0, 1)
	entries, err := settledStates("p")
	if err != nil {
		t.Fatal(err)
	}
	if anyRestarting(entries) {
		t.Errorf("reported %+v", entries)
	}
}

func TestWhatADatabaseIsNotWaitedFor(t *testing.T) {
	prev := databaseLife
	t.Cleanup(func() { databaseLife = prev })
	for name, c := range map[string]struct {
		up   time.Duration
		log  string
		ok   bool
		want bool
	}{
		"mariadb, mysql":            {0, ready, true, true},
		"postgresql":                {0, "LOG:  database system is ready to accept connections", true, true},
		"mongodb":                   {0, `{"s":"I","c":"NETWORK","msg":"Waiting for connections"}`, true, true},
		"creating its directory":    {0, "[Entrypoint]: Initializing database files", true, true},
		"up for longer than a wait": {restartGrace, "", true, true},
		"docker did not answer":     {0, "", false, true},
		"recovering":                {0, recovering, true, false},
		"nothing logged yet":        {0, "", true, false},
	} {
		databaseLife = func(string) (time.Duration, string, bool) { return c.up, c.log, c.ok }
		if got := databaseProven("p-db-1"); got != c.want {
			t.Errorf("%s: proven %v, want %v", name, got, c.want)
		}
	}
}
