package setup

import (
	"os"
	"testing"

	"github.com/faradey/madock/v4/src/helper/cli/arg_struct"
	"github.com/faradey/madock/v4/src/model/versions"
)

// A version given on the command line is the one written, and nothing is
// asked. Before 4.7.0 there was no flag for these three, and `setup -y` wrote
// the default whatever the caller wanted.
//
// Stdin is closed for the duration: a handler that went to the prompt anyway
// would read EOF and keep the default, which the assertion then catches.
func TestTheLanguageVersionFlagsAreTaken(t *testing.T) {
	devnull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer devnull.Close()
	stdin := os.Stdin
	os.Stdin = devnull
	defer func() { os.Stdin = stdin }()

	for _, tc := range []struct {
		name  string
		run   func(*versions.ToolsVersions, *arg_struct.ControllerGeneralSetup)
		args  arg_struct.ControllerGeneralSetup
		field func(versions.ToolsVersions) string
		want  string
	}{
		{"python", setupPythonTools, arg_struct.ControllerGeneralSetup{Python: "3.11"}, func(v versions.ToolsVersions) string { return v.Python }, "3.11"},
		{"ruby", setupRubyTools, arg_struct.ControllerGeneralSetup{Ruby: "3.2"}, func(v versions.ToolsVersions) string { return v.Ruby }, "3.2"},
		{"go", setupGolangTools, arg_struct.ControllerGeneralSetup{Go: "1.24"}, func(v versions.ToolsVersions) string { return v.Golang }, "1.24"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got versions.ToolsVersions
			args := tc.args
			tc.run(&got, &args)
			if tc.field(got) != tc.want {
				t.Errorf("--%s %s wrote %q", tc.name, tc.want, tc.field(got))
			}
		})
	}
}
