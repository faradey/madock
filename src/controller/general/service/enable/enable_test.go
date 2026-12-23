package enable

import (
	"reflect"
	"strings"
	"testing"

	"github.com/faradey/madock/v4/src/helper/cli/arg_struct"
)

// The help of --service-version names the services it works for. For a service
// without a prompt the flag is read by nobody: the command succeeds, and the
// container comes up on the default version.
func TestEveryServiceTheVersionFlagNamesTakesAVersion(t *testing.T) {
	field, ok := reflect.TypeOf(arg_struct.ControllerGeneralServiceEnable{}).FieldByName("Version")
	if !ok {
		t.Fatal("service:enable has no Version argument")
	}
	_, list, found := strings.Cut(field.Tag.Get("help"), "e.g. ")
	if !found {
		t.Fatalf("the help names no services: %q", field.Tag.Get("help"))
	}

	names := strings.Split(strings.TrimSuffix(list, ")"), ", ")
	if len(names) < 5 {
		t.Fatalf("only %v read from the help, so this test checks almost nothing", names)
	}
	for _, name := range names {
		if versionPrompts[name] == nil {
			t.Errorf("the help offers --service-version for %q, and service:enable ignores it there", name)
		}
	}
}
