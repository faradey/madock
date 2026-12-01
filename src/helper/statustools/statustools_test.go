package statustools

import "testing"

// The line that matters is the one for a tool the configuration turns on and
// nothing runs: after a reboot that was supervisord, and status said nothing.
func TestAnEnabledToolThatIsNotRunningIsAWarning(t *testing.T) {
	text, warning, show := Line("Supervisor", State{Enabled: true, Running: false})
	if !show || !warning || text != " Supervisor is enabled but not running" {
		t.Errorf("got %q warning=%v show=%v", text, warning, show)
	}

	text, warning, show = Line("Supervisor", State{Enabled: true, Running: true})
	if !show || warning || text != " Supervisor is running" {
		t.Errorf("got %q warning=%v show=%v", text, warning, show)
	}

	if _, _, show = Line("Supervisor", State{}); show {
		t.Error("a tool nobody enabled is printed")
	}
}

func TestToolsAreKeptInTheOrderTheyWereRegistered(t *testing.T) {
	orig := tools
	t.Cleanup(func() { tools = orig })
	tools = nil
	Register(Tool{Key: "a"})
	Register(Tool{Key: "b"})
	got := Registered()
	if len(got) != 2 || got[0].Key != "a" || got[1].Key != "b" {
		t.Errorf("got %+v", got)
	}
}
