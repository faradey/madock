package docker

import (
	"os/exec"
	"slices"
	"strings"
	"time"
)

// databaseLife is how long the container has been up since its last start, and
// what it has logged since. ok is false when docker cannot say. Replaceable in
// tests.
var databaseLife = func(container string) (up time.Duration, log string, ok bool) {
	out, err := exec.Command("docker", "inspect", "--format", "{{.State.StartedAt}}", container).Output()
	if err != nil {
		return 0, "", false
	}
	started := strings.TrimSpace(string(out))
	at, err := time.Parse(time.RFC3339Nano, started)
	if err != nil {
		return 0, "", false
	}
	up = time.Since(at)
	if up >= restartGrace {
		return up, "", true // its log is not needed, and may be long
	}
	lines, err := exec.Command("docker", "logs", "--since", started, container).CombinedOutput()
	if err != nil {
		return 0, "", false
	}
	return up, string(lines), true
}

// takesConnections reads the log of one life of a database container: MySQL and
// MariaDB, PostgreSQL, MongoDB, in their own words.
func takesConnections(log string) bool {
	return strings.Contains(log, "ready for connections") ||
		strings.Contains(log, "ready to accept connections") ||
		strings.Contains(log, "Waiting for connections")
}

// databaseProven reports whether there is nothing to wait for: the database
// takes connections, or has been up long enough that this start is not what
// would break it. One that is creating its data directory is not waited for
// either: start never did, and whatever stops the container waits for it
// (WaitForDatabaseInit). Neither is one docker cannot tell about.
func databaseProven(container string) bool {
	up, log, ok := databaseLife(container)
	return !ok || up >= restartGrace || takesConnections(log) || initInProgress(log)
}

// unprovenDatabases are the database services in entries still to be waited for.
func unprovenDatabases(entries []ServiceState) map[string]bool {
	waiting := map[string]bool{}
	for _, entry := range entries {
		if entry.State == "running" && entry.Name != "" && slices.Contains(dbServices, entry.Service) && !databaseProven(entry.Name) {
			waiting[entry.Service] = true
		}
	}
	return waiting
}
