package proxy

import (
	"strings"
	"testing"
)

func TestReloadRefusalSaysWhichFailureItIs(t *testing.T) {
	message, todo := reloadRefusal(true)
	if strings.Contains(message, "not running") || strings.Contains(todo, "proxy:start") || strings.Contains(todo, "rebuild") {
		t.Errorf("running: %q, %q", message, todo)
	}

	message, todo = reloadRefusal(false)
	if !strings.Contains(message, "not running") || !strings.Contains(todo, "proxy:start") {
		t.Errorf("not running: %q, %q", message, todo)
	}
}

// Inside a project the reload renders for that project and does not ask docker
// what runs; outside one it takes a running project; with none it refuses.
func TestReloadRendersForTheProjectItRunsInElseARunningOne(t *testing.T) {
	asked := false
	active := func() []string { asked = true; return []string{"shop", "blog"} }

	if name, ok := reloadTarget("here", active); !ok || name != "here" || asked {
		t.Errorf("in a project: %q %v, docker asked: %v", name, ok, asked)
	}
	if name, ok := reloadTarget("", active); !ok || name != "shop" {
		t.Errorf("outside a project: %q %v, want shop", name, ok)
	}
	if name, ok := reloadTarget("", func() []string { return nil }); ok {
		t.Errorf("nothing running answered %q", name)
	}
}
