package versions

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/paths"
)

// osVersionBefore470 is what os/version defaulted to until 4.7.0.
//
// It is written here rather than read from anywhere, because by the time this
// migration runs the shipped defaults already say the new value. This constant
// is the only place the old answer still exists.
const osVersionBefore470 = "22.04"

// V470 keeps every existing project on the Ubuntu it was built on.
//
// 4.7.0 moves the default base image from ubuntu:22.04 to ubuntu:26.04. For a
// new project that is the point. For an existing one it would be a surprise:
// nothing in its configuration changed, and its next rebuild would quietly
// produce a different operating system underneath the same application —
// different library versions, different package names, on a server as much as
// on a laptop. Moving a project is the owner's decision, made by setting
// os/version, not something an upgrade does for them.
//
// So every project that relies on the default gets the old default written into
// its registry config, where `config:set` writes too, and keeps it until
// somebody changes it.
//
// A project is left alone when anything already states its os/version:
//
//   - projects/config.xml — `config:set --global` put it there for the whole
//     installation, and it goes on applying to every project
//   - the installation's config.xml, when it says something other than the new
//     default. A copy of the shipped file says the new default after the
//     upgrade and is not anybody's choice; any other value is
//   - the project's registry config or its own .madock/config.xml, in any scope.
//     Any scope, not just the active one: the registry layer wins over the
//     project's own file, so a pin written into the registry would silently
//     override a value the project keeps for a scope it switches to later
//
// The project's own .madock/config.xml is never written. It is committed to
// the project's repository, and this is not a rename that has to follow a key.
func V470() {
	execDir := paths.GetExecDirPath()
	if installationStatesOSVersion(execDir) {
		return
	}

	for _, entry := range configs.ListProjectsIn(execDir) {
		switch entry.State {
		case configs.ProjectBrokenLink, configs.ProjectBrokenConfig:
			continue
		case configs.ProjectNoPath:
			// Its own .madock/config.xml cannot be found, so whether it states
			// os/version cannot be known — and a pin in the registry would win
			// over a value it does state. Following the new default is what
			// happens without this migration; overriding a deliberate value is
			// worse than that.
			continue
		}
		registry := filepath.Join(execDir, "projects", entry.Name, "config.xml")
		if statesOSVersion(registry) {
			continue
		}
		if entry.Path != "" && statesOSVersion(filepath.Join(entry.Path, ".madock", "config.xml")) {
			continue
		}
		pinOSVersion(registry)
	}
}

// installationStatesOSVersion reports whether the installation as a whole
// already decides os/version, so that no project falls through to the default.
func installationStatesOSVersion(execDir string) bool {
	shared := filepath.Join(execDir, "projects", "config.xml")
	if paths.IsFileExist(shared) && configs.ParseXmlFile(shared)["scopes/default/os/version"] != "" {
		return true
	}

	install := filepath.Join(execDir, "config.xml")
	if !paths.IsFileExist(install) {
		return false
	}
	value := strings.TrimSpace(configs.ParseXmlFile(install)["scopes/default/os/version"])
	shipped := strings.TrimSpace(configs.ParseXmlBytes(configs.GetDefaultConfigXML())["scopes/default/os/version"])
	return value != "" && value != shipped
}

// statesOSVersion reports whether a config file sets os/version in any scope.
func statesOSVersion(path string) bool {
	if !paths.IsFileExist(path) {
		return false
	}
	parsed, err := configs.ParseXmlFileSafe(path)
	if err != nil {
		// Unreadable: nothing can be known about it, and writing next to a
		// broken file is not this migration's business.
		return true
	}
	for key, value := range parsed {
		_, rest, ok := scopeOf(key)
		if ok && rest == "os/version" && strings.TrimSpace(value) != "" {
			return true
		}
	}
	return false
}

// pinOSVersion writes the old default into a registry config's default scope.
// The default scope reaches every other scope that does not set its own, and
// none does — statesOSVersion checked.
func pinOSVersion(path string) {
	parsed := configs.ParseXmlFile(path)
	parsed["scopes/default/os/version"] = osVersionBefore470

	generic := make(map[string]interface{}, len(parsed))
	for key, value := range parsed {
		generic[key] = value
	}
	_ = os.WriteFile(path, []byte(configs.RenderXml(generic)), configs.ConfigFilePermissions)
}
