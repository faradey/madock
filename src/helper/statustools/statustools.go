// Package statustools lets another edition add a line to the Tools block of
// `madock status`, in the text and in --json alike.
//
// The block knew cron and the debugger and nothing else. madock Pro runs queue
// workers under supervisord, and after a server reboot on 2026-12-01 supervisord
// stayed down while `madock status` said nothing about it: only
// `supervisor:status` showed the gap. A line printed after status by a hook
// would have broken --json, which must stay one document for the programs that
// parse it, so the tool is asked here and status prints it with its own.
package statustools

// State is what a tool reports for one project.
//
// Enabled is what the configuration asks for; Running is what the containers
// have. Both are asked, because they disagree exactly when it matters.
type State struct {
	Enabled bool
	Running bool
}

// Tool is one line of the Tools block.
type Tool struct {
	// Key names the fields in --json: <key>_enabled and <key>_running.
	Key string
	// Label starts the line of text: "<Label> is running".
	Label string
	// Check answers for one project. It is called with the project's name and
	// configuration, and only when the project is the one status is run for.
	Check func(projectName string, conf map[string]string) State
}

var tools []Tool

// Register adds a tool. Called from an init function; the order of
// registration is the order of the lines.
func Register(t Tool) {
	tools = append(tools, t)
}

// Registered returns the tools in the order they were registered.
func Registered() []Tool {
	return append([]Tool(nil), tools...)
}

// Line is the text status prints for a state, and whether it is a warning.
// A tool the configuration does not enable prints nothing: an optional feature
// nobody turned on is not news.
func Line(label string, s State) (text string, warning, show bool) {
	switch {
	case !s.Enabled:
		return "", false, false
	case s.Running:
		return " " + label + " is running", false, true
	default:
		return " " + label + " is enabled but not running", true, true
	}
}
