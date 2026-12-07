package versions

import (
	"path/filepath"
	"testing"

	"github.com/faradey/madock/v4/src/helper/configs"
)

func registryWithPath(projectDir string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<config>
    <scopes>
        <default>
            <platform>custom</platform>
            <path>` + projectDir + `</path>
        </default>
    </scopes>
</config>
`
}

const ownFileWithoutOS = `<?xml version="1.0" encoding="UTF-8"?>
<config>
    <scopes>
        <default>
            <platform>custom</platform>
            <language>php</language>
        </default>
    </scopes>
</config>
`

func osVersionIn(t *testing.T, path string) string {
	t.Helper()
	return configs.ParseXmlFile(path)["scopes/default/os/version"]
}

// A project that never chose an Ubuntu keeps the one it was built on. Without
// the pin its next rebuild would produce a different operating system under
// the same application, with nothing in its configuration having changed.
func TestV470_PinsAProjectThatReliedOnTheDefault(t *testing.T) {
	_, registry, projectDir := installation(t)
	registryConfig := filepath.Join(registry, "config.xml")
	ownConfig := filepath.Join(projectDir, ".madock", "config.xml")
	write(t, registryConfig, registryWithPath(projectDir))
	write(t, ownConfig, ownFileWithoutOS)

	V470()

	if got := osVersionIn(t, registryConfig); got != "22.04" {
		t.Errorf("registry os/version is %q, want \"22.04\" — the project would move to the new default on its next rebuild", got)
	}
	if got := configs.ParseXmlFile(registryConfig)["scopes/default/path"]; got != projectDir {
		t.Errorf("the registry lost its path while being pinned: %q", got)
	}
	if after := read(t, ownConfig); after != ownFileWithoutOS {
		t.Errorf("the project's own .madock/config.xml was written; it belongs to the project's repository:\n%s", after)
	}
}

// A value the project keeps for a scope it is not on now still has to win when
// it switches. The registry layer wins over the project's own file, so a pin
// there would silently override it.
func TestV470_LeavesAProjectThatStatesItsOSInAnyScope(t *testing.T) {
	_, registry, projectDir := installation(t)
	registryConfig := filepath.Join(registry, "config.xml")
	write(t, registryConfig, registryWithPath(projectDir))
	write(t, filepath.Join(projectDir, ".madock", "config.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<config>
    <scopes>
        <default>
            <platform>custom</platform>
        </default>
        <staging>
            <os><version>24.04</version></os>
        </staging>
    </scopes>
</config>
`)
	before := read(t, registryConfig)

	V470()

	if after := read(t, registryConfig); after != before {
		t.Errorf("a project that states os/version in its own file was pinned:\n%s", after)
	}
}

// What the registry already says is somebody's answer, and nothing to do must
// mean no diff.
func TestV470_LeavesARegistryThatAlreadyStatesIt(t *testing.T) {
	_, registry, projectDir := installation(t)
	registryConfig := filepath.Join(registry, "config.xml")
	body := `<?xml version="1.0" encoding="UTF-8"?>
<config>
    <scopes>
        <default>
            <path>` + projectDir + `</path>
            <os><version>24.04</version></os>
        </default>
    </scopes>
</config>
`
	write(t, registryConfig, body)

	V470()

	if after := read(t, registryConfig); after != body {
		t.Errorf("a registry that already states os/version was rewritten:\n%s", after)
	}
}

// config:set --global decides for every project, and keeps deciding after the
// upgrade, so no project falls through to the new default and none needs a pin.
func TestV470_LeavesProjectsAloneWhenTheInstallationDecides(t *testing.T) {
	execDir, registry, projectDir := installation(t)
	registryConfig := filepath.Join(registry, "config.xml")
	write(t, registryConfig, registryWithPath(projectDir))
	write(t, filepath.Join(execDir, "projects", "config.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<config><scopes><default><os><version>24.04</version></os></default></scopes></config>
`)

	V470()

	if got := osVersionIn(t, registryConfig); got != "" {
		t.Errorf("registry got os/version %q although projects/config.xml decides it", got)
	}
}

// The installation's config.xml is a copy of the shipped defaults on a cloned
// installation, and says the new default after the upgrade: that is nobody's
// choice and must not stop the pin. Any other value is a choice.
func TestV470_TheInstallationFileCountsOnlyWhenItDisagreesWithTheShippedDefault(t *testing.T) {
	shipped := configs.ParseXmlBytes(configs.GetDefaultConfigXML())["scopes/default/os/version"]

	for _, tc := range []struct {
		name    string
		value   string
		wantPin bool
	}{
		{"a copy of the shipped file", shipped, true},
		{"somebody's own value", "24.04", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			execDir, registry, projectDir := installation(t)
			registryConfig := filepath.Join(registry, "config.xml")
			write(t, registryConfig, registryWithPath(projectDir))
			write(t, filepath.Join(execDir, "config.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<config><scopes><default><os><version>`+tc.value+`</version></os></default></scopes></config>
`)

			V470()

			pinned := osVersionIn(t, registryConfig) == "22.04"
			if pinned != tc.wantPin {
				t.Errorf("installation config.xml says %q: pinned=%v, want %v", tc.value, pinned, tc.wantPin)
			}
		})
	}
}

// Without a recorded path the project's own file cannot be read, and a pin in
// the registry would win over whatever it says.
func TestV470_LeavesAProjectWhoseOwnFileCannotBeFound(t *testing.T) {
	_, registry, _ := installation(t)
	registryConfig := filepath.Join(registry, "config.xml")
	body := `<?xml version="1.0" encoding="UTF-8"?>
<config><scopes><default><platform>custom</platform></default></scopes></config>
`
	write(t, registryConfig, body)

	V470()

	if after := read(t, registryConfig); after != body {
		t.Errorf("a project with no recorded path was pinned:\n%s", after)
	}
}
