package versions

import (
	"path/filepath"
	"testing"

	"github.com/faradey/madock/v4/src/helper/configs"
)

// Every test here reads the outcome the way madock does — through
// configs.GetProjectConfig — and not by looking at which file was written.
// The 4.7.0 version of these tests asserted files under an assumed layer order
// (registry over the project's own file), the assumption was backwards, and the
// tests passed with it.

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

// effectiveOS is the os/version madock would build the project with.
func effectiveOS(t *testing.T, project string) string {
	t.Helper()
	configs.CleanCache()
	return configs.GetProjectConfig(project)["os/version"]
}

func shippedOS() string {
	return configs.ParseXmlBytes(configs.GetDefaultConfigXML())["scopes/default/os/version"]
}

// The control: without the migration a project that states nothing builds on
// the shipped default. If this ever reads 22.04 the other tests prove nothing.
func TestV470_WithoutTheMigrationAProjectFollowsTheShippedDefault(t *testing.T) {
	_, registry, projectDir := installation(t)
	write(t, filepath.Join(registry, "config.xml"), registryWithPath(projectDir))
	write(t, filepath.Join(projectDir, ".madock", "config.xml"), ownFileWithoutOS)

	if got, want := effectiveOS(t, "shop"), shippedOS(); got != want || got == osVersionBefore470 {
		t.Fatalf("unmigrated project builds on %q; want the shipped default %q, and it must differ from %q", got, want, osVersionBefore470)
	}
}

// A project that never chose an Ubuntu keeps the one it was built on, and its
// own .madock/config.xml is not written.
func TestV470_AProjectThatReliedOnTheDefaultKeepsIt(t *testing.T) {
	_, registry, projectDir := installation(t)
	ownConfig := filepath.Join(projectDir, ".madock", "config.xml")
	write(t, filepath.Join(registry, "config.xml"), registryWithPath(projectDir))
	write(t, ownConfig, ownFileWithoutOS)

	V470()

	if got := effectiveOS(t, "shop"); got != osVersionBefore470 {
		t.Errorf("project builds on %q after the migration, want %q", got, osVersionBefore470)
	}
	if after := read(t, ownConfig); after != ownFileWithoutOS {
		t.Errorf("the project's own .madock/config.xml was written:\n%s", after)
	}
}

// What the project states for itself still decides, pin or no pin.
func TestV470_TheProjectsOwnValueStillDecides(t *testing.T) {
	_, registry, projectDir := installation(t)
	write(t, filepath.Join(registry, "config.xml"), registryWithPath(projectDir))
	write(t, filepath.Join(projectDir, ".madock", "config.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<config><scopes><default><platform>custom</platform><os><version>24.04</version></os></default></scopes></config>
`)

	V470()

	if got := effectiveOS(t, "shop"); got != "24.04" {
		t.Errorf("project builds on %q, want its own 24.04", got)
	}
}

// The case 4.7.0 got wrong: a value kept only for a scope that is not active
// left the active one unpinned, and it moved to the new default.
func TestV470_AValueInAnInactiveScopeDoesNotStopThePin(t *testing.T) {
	_, registry, projectDir := installation(t)
	write(t, filepath.Join(registry, "config.xml"), registryWithPath(projectDir))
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

	V470()

	if got := effectiveOS(t, "shop"); got != osVersionBefore470 {
		t.Errorf("active scope builds on %q, want %q — it fell through to the new default", got, osVersionBefore470)
	}
}

// The other case 4.7.0 got wrong: a project whose registry records no path.
func TestV470_AProjectWithNoRecordedPathIsPinnedToo(t *testing.T) {
	_, registry, _ := installation(t)
	write(t, filepath.Join(registry, "config.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<config><scopes><default><platform>custom</platform></default></scopes></config>
`)

	V470()

	if got := effectiveOS(t, "shop"); got != osVersionBefore470 {
		t.Errorf("project with no recorded path builds on %q, want %q", got, osVersionBefore470)
	}
}

// What the registry's default scope already says is somebody's answer, and
// nothing to do must mean no diff.
func TestV470_ARegistryValueIsKeptAndTheFileUntouched(t *testing.T) {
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
	if got := effectiveOS(t, "shop"); got != "24.04" {
		t.Errorf("project builds on %q, want 24.04", got)
	}
}

// config:set --global decides for every project; a registry pin would sit above
// it and override it.
func TestV470_AGlobalValueStillDecides(t *testing.T) {
	execDir, registry, projectDir := installation(t)
	write(t, filepath.Join(registry, "config.xml"), registryWithPath(projectDir))
	write(t, filepath.Join(execDir, "projects", "config.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<config><scopes><default><os><version>24.04</version></os></default></scopes></config>
`)

	V470()

	if got := effectiveOS(t, "shop"); got != "24.04" {
		t.Errorf("project builds on %q, want the installation's 24.04", got)
	}
}

// The installation's config.xml is a copy of the shipped defaults on a cloned
// installation and says the new default after the upgrade: nobody's choice, so
// the project is pinned. Any other value is a choice, and it keeps deciding.
func TestV470_TheInstallationFileDecidesOnlyWhenItDisagreesWithTheShippedDefault(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value string
		want  string
	}{
		{"a copy of the shipped file", shippedOS(), osVersionBefore470},
		{"somebody's own value", "24.04", "24.04"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			execDir, registry, projectDir := installation(t)
			write(t, filepath.Join(registry, "config.xml"), registryWithPath(projectDir))
			write(t, filepath.Join(execDir, "config.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<config><scopes><default><os><version>`+tc.value+`</version></os></default></scopes></config>
`)

			V470()

			if got := effectiveOS(t, "shop"); got != tc.want {
				t.Errorf("installation config.xml says %q: project builds on %q, want %q", tc.value, got, tc.want)
			}
		})
	}
}

// It runs again on installations already on 4.7.0, so a second run over its
// own result must change nothing.
func TestV470_ASecondRunChangesNothing(t *testing.T) {
	_, registry, projectDir := installation(t)
	registryConfig := filepath.Join(registry, "config.xml")
	write(t, registryConfig, registryWithPath(projectDir))

	V470()
	first := read(t, registryConfig)
	V470()

	if second := read(t, registryConfig); second != first {
		t.Errorf("a second run rewrote the registry:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
}
