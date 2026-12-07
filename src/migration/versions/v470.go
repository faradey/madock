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
// Where the pin goes, and why it is safe there, follows from how a project's
// config is put together (configs.GetProjectConfigOnly, then buildProjectConfig):
// each layer only fills keys the layers before it left unset, in this order —
//
//  1. the project's own .madock/config.xml (its active scope over its default)
//  2. the registry config (its active scope over its default)
//  3. projects/config.xml, then the installation's config.xml, then the
//     shipped defaults
//
// So a value in the registry's default scope cannot override anything the
// project states for itself — in its own file, or in an active registry scope
// — and every scope that states nothing inherits it. It only stands in for the
// defaults, which is exactly the job.
//
// A project is left alone only when the pin would change something:
//
//   - the registry's default scope already states os/version — that is
//     somebody's answer, and nothing to do must mean no diff
//   - projects/config.xml states it (`config:set --global`), or the
//     installation's config.xml says something other than the new default: the
//     installation decides for every project, and a registry pin would sit
//     above it and override it. A copy of the shipped file says the new default
//     after the upgrade and is nobody's choice
//
// 4.7.0 read the layer order backwards — as if the registry beat the project's
// own file — and so also left alone a project whose own file stated os/version
// in any scope, and a project whose registry records no path. Both were
// unnecessary, and two of those cases were harmful: a value kept only for a
// scope that is not active, and a project with no recorded path whose own file
// states nothing, both fell through to the new default and moved to 26.04.
// That is why this runs again for an installation already on 4.7.0.
//
// The project's own .madock/config.xml is never written. It is committed to
// the project's repository, and this is not a rename that has to follow a key.
func V470() {
	execDir := paths.GetExecDirPath()
	if installationStatesOSVersion(execDir) {
		return
	}

	for _, entry := range configs.ListProjectsIn(execDir) {
		if entry.State == configs.ProjectBrokenLink || entry.State == configs.ProjectBrokenConfig {
			continue
		}
		registry := filepath.Join(execDir, "projects", entry.Name, "config.xml")
		if registryDefaultStatesOSVersion(registry) {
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

// registryDefaultStatesOSVersion reports whether a registry config's default
// scope already sets os/version — the one place the pin would go.
func registryDefaultStatesOSVersion(path string) bool {
	parsed, err := configs.ParseXmlFileSafe(path)
	if err != nil {
		// Unreadable: writing it back would lose what it holds.
		return true
	}
	return strings.TrimSpace(parsed["scopes/default/os/version"]) != ""
}

// pinOSVersion writes the old default into a registry config's default scope,
// where it stands in for the defaults and for nothing else.
func pinOSVersion(path string) {
	parsed := configs.ParseXmlFile(path)
	parsed["scopes/default/os/version"] = osVersionBefore470

	generic := make(map[string]interface{}, len(parsed))
	for key, value := range parsed {
		generic[key] = value
	}
	_ = os.WriteFile(path, []byte(configs.RenderXml(generic)), configs.ConfigFilePermissions)
}
