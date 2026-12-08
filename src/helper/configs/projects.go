package configs

import (
	"bytes"
	_ "embed"
	"encoding/xml"
	"github.com/faradey/madock/v4/src/helper/logger"
	"github.com/faradey/madock/v4/src/helper/paths"
	"github.com/faradey/madock/v4/src/model/versions"
	"github.com/go-xmlfmt/xmlfmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

//go:embed config_defaults.xml
var defaultConfigXML []byte

var generalConfig map[string]string
var projectConfig map[string]string
var nameOfProject string

// ProjectNameResolver allows enterprise to customize how project names are derived.
// For example, to include git branch name for per-branch environments.
type ProjectNameResolver func() string

var projectNameResolver ProjectNameResolver

// SetProjectNameResolver sets a custom resolver for project name derivation.
func SetProjectNameResolver(r ProjectNameResolver) {
	projectNameResolver = r
}

// defaultOverrides lets an edition disagree with a built-in default.
var defaultOverrides = map[string]string{}

// SetDefaultOverride changes what a setting defaults to, for editions whose
// answer differs from the community one.
//
// It applies after the embedded defaults and before the user's config.xml, which
// is the only layering that works: the edition gets to choose the default, and
// whoever edits the file still overrides it. Turning something back on must
// never require a different binary.
//
// The case it was written for is mailpit. It is a mail interceptor with no
// authentication, which is what a developer wants and the opposite of what a
// server wants — and madock-pro is the edition that runs on servers.
func SetDefaultOverride(key, value string) {
	defaultOverrides[key] = value
}

// GetDefaultConfigXML returns the raw embedded config_defaults.xml bytes.
//
// Extension point for madock-pro, which reads the shipped defaults to tell an
// edition's own values apart from the ones a machine has changed. Unreachable
// from this module by design.
func GetDefaultConfigXML() []byte {
	return defaultConfigXML
}

func CleanCache() {
	generalConfig = nil
	projectConfig = nil
	nameOfProject = ""
}

func GetGeneralConfig() map[string]string {
	if len(generalConfig) == 0 {
		generalConfig = GetProjectsGeneralConfig()
		origGeneralConfig := GetOriginalGeneralConfig()
		GeneralConfigMapping(origGeneralConfig, generalConfig)
	}

	return generalConfig
}

func GetOriginalGeneralConfig() map[string]string {
	origGeneralConfig := make(map[string]string)

	// Always start with embedded defaults
	if len(defaultConfigXML) > 0 {
		origGeneralConfig = ParseXmlBytes(defaultConfigXML)
		origGeneralConfig = getConfigByScope(origGeneralConfig, "default")
	}

	// Then whatever this edition decided differs. Before the file below, so a
	// user who wants the community answer back can simply say so.
	for key, value := range defaultOverrides {
		origGeneralConfig[key] = value
	}

	// Overlay filesystem config.xml — file values win, embedded fills gaps
	configPath := paths.GetExecDirPath() + "/config.xml"
	if _, err := os.Stat(configPath); !os.IsNotExist(err) && err == nil {
		fileConfig := ParseXmlFile(configPath)
		fileConfig = getConfigByScope(fileConfig, "default")
		GeneralConfigMapping(origGeneralConfig, fileConfig)
		origGeneralConfig = fileConfig
	}

	return origGeneralConfig
}

func GetProjectsGeneralConfig() map[string]string {
	generalProjectsConfig := make(map[string]string)
	configPath := paths.GetExecDirPath() + "/projects/config.xml"
	if _, err := os.Stat(configPath); !os.IsNotExist(err) && err == nil {
		generalProjectsConfig = ParseXmlFile(configPath)
		generalProjectsConfig = getConfigByScope(generalProjectsConfig, "default")
	}

	return generalProjectsConfig
}

func GetCurrentProjectConfig() map[string]string {
	return GetProjectConfig(GetProjectName())
}

func SetCurrentProjectConfig(conf map[string]string) {
	projectConfig = conf
}

func GetProjectConfig(projectName string) map[string]string {
	if projectName == GetProjectName() {
		if len(projectConfig) == 0 {
			projectConfig = buildProjectConfig(projectName)
			reportCiphertextOf(projectName, projectConfig)
		}
		return projectConfig
	}
	return buildProjectConfig(projectName)
}

// ProjectConfigParses reports the first unparsable file among those
// GetProjectConfig reads for projectName — the installation's runtime config for
// the project and the project's own `.madock/config.xml` — without the Fatalln
// GetProjectConfig takes on one. The shared proxy.conf builder reads every
// project's config; one project's broken file used to abort the render, and with
// it the start, clone or stop of every other project. The builder calls this
// first and skips the project it names.
//
// It finds those files through the same functions GetProjectConfigOnly does —
// runtimeConfigPath, activeLayer, ownConfigDir, ownConfigFile — and must go on
// doing so. A first version found them its own way, read `path` unscoped where
// the runtime file only ever holds `scopes/<scope>/path`, never reached the
// project's own file, and passed every broken .madock/config.xml: the very case
// it was written for. TestTheCheckFailsExactlyWhenTheReadWould holds the two
// together.
func ProjectConfigParses(projectName string) error {
	active := make(map[string]string)
	if runtimePath := runtimeConfigPath(projectName); paths.IsFileExist(runtimePath) {
		raw, err := ParseXmlFileSafe(runtimePath)
		if err != nil {
			return err
		}
		active = activeLayer(raw)
	}
	dir, _ := ownConfigDir(projectName, active)
	if own := ownConfigFile(dir); paths.IsFileExist(own) {
		if _, err := ParseXmlFileSafe(own); err != nil {
			return err
		}
	}
	return nil
}

// runtimeConfigPath is the installation's copy of a project's config.
func runtimeConfigPath(projectName string) string {
	return paths.GetExecDirPath() + "/projects/" + projectName + "/config.xml"
}

// ownConfigFile is the project's own config under its source directory.
func ownConfigFile(projectPath string) string {
	return projectPath + "/.madock/config.xml"
}

// activeLayer is a parsed config file as madock uses it: the `default` scope,
// with the active scope's values over it, and the active scope's name recorded.
func activeLayer(config map[string]string) map[string]string {
	activeConfig := make(map[string]string)
	activeScope := "default"
	defaultConfig := getConfigByScope(config, activeScope)
	if v, ok := config["activeScope"]; ok {
		activeScope = v
		activeConfig = getConfigByScope(config, activeScope)
	}
	ConfigMapping(defaultConfig, activeConfig)
	activeConfig["activeScope"] = activeScope
	return activeConfig
}

// ownPathSource says where ownConfigDir found the project's source directory.
type ownPathSource int

const (
	ownPathRecorded ownPathSource = iota // the runtime config's `path`
	ownPathFromCWD                       // the current directory, for the current project
	ownPathUnknown                       // neither: another project with no `path`
)

// ownConfigDir is the directory whose .madock/config.xml belongs to projectName,
// given the active layer of its runtime config.
//
// The current directory stands in only for the current project. For another
// project it is meaningless: falling back to it would read the current project's
// .madock/config.xml as if it belonged to projectName, and persist a wrong `path`
// into its runtime config, corrupting cross-project regenerators such as the
// shared proxy.conf builder.
func ownConfigDir(projectName string, active map[string]string) (string, ownPathSource) {
	if val, ok := active["path"]; ok {
		return val, ownPathRecorded
	}
	if projectName == GetProjectName() {
		return paths.GetRunDirPath(), ownPathFromCWD
	}
	return "", ownPathUnknown
}

func buildProjectConfig(projectName string) map[string]string {
	config := GetProjectConfigOnly(projectName)
	explicit := explicitKeys(config, GetProjectsGeneralConfig())
	ConfigMapping(GetGeneralConfig(), config)
	applyPlatformBudgets(config, explicit)
	applyDerived(config)
	return config
}

// explicitKeys are the keys somebody set: in the project — its runtime config
// or its .madock/config.xml — or in projects/config.xml, where config:set
// writes for the whole installation. What is left came from madock's defaults.
func explicitKeys(layers ...map[string]string) map[string]bool {
	out := map[string]bool{}
	for _, layer := range layers {
		for k := range layer {
			out[k] = true
		}
	}
	return out
}

// platformBudgets is replaceable so a test can give a platform its own
// values without shipping them.
var platformBudgets = versions.PlatformBudgets

// applyPlatformBudgets lays a platform's own budgets from the version matrix
// — the memory a program takes inside its container — over madock's defaults,
// under everything anybody set.
//
// Never written into the project: a value pinned there would stop following
// the defaults, and a change to them has to reach every project at its next
// rebuild. The order is madock's defaults, then the platform's, then
// projects/config.xml, then the project.
func applyPlatformBudgets(config map[string]string, explicit map[string]bool) {
	for key, value := range platformBudgets(config["platform"]) {
		if !explicit[key] {
			config[key] = value
		}
	}
}

// GetProjectConfigOnly finds its files through the functions ProjectConfigParses
// uses too — see there for why the two must not find them differently.
func GetProjectConfigOnly(projectName string) map[string]string {
	activeConfig := make(map[string]string)
	if runtimePath := runtimeConfigPath(projectName); paths.IsFileExist(runtimePath) {
		activeConfig = activeLayer(ParseXmlFile(runtimePath))
	}
	projectPath, source := ownConfigDir(projectName, activeConfig)
	switch source {
	case ownPathFromCWD:
		activeConfig["path"] = projectPath
	case ownPathUnknown:
		// Skip the release-side defaults; the runtime config alone drives.
		// GetProjectConfigInProject("") returns an empty map.
		warnMissingProjectPath(projectName)
	}
	projectFileConfig := GetProjectConfigInProject(projectPath)

	// Old names first, per layer: renamed after the merge, the default of the
	// new name would already have won over a project's value under the old one.
	applyRenamed(projectFileConfig)
	applyRenamed(activeConfig)

	// The last moment the layers are separate. See layers.go: an extension may
	// remove from one of them here, and after the merge below nothing outside
	// this function can tell which file a value came from.
	adjustLayers(projectFileConfig, activeConfig, GetGeneralConfig())

	activeProjectConfig := make(map[string]string)
	ConfigMapping(projectFileConfig, activeProjectConfig)
	ConfigMapping(activeConfig, activeProjectConfig)
	return activeProjectConfig
}

// warnedMissingPath dedupes the missing-`path` warning so a single rebuild that
// reads a foreign project's config many times logs it only once per project.
var warnedMissingPath sync.Map

func warnMissingProjectPath(projectName string) {
	if _, loaded := warnedMissingPath.LoadOrStore(projectName, true); loaded {
		return
	}
	logger.Println("warning: project \"" + projectName + "\" has no 'path' key in runtime config; its release .madock/config.xml will not be merged (cross-project read)")
}

func GetCurrentProjectConfigPath(projectName string) string {
	if projectName == "" {
		projectName = GetProjectName()
	}
	return paths.MakeDirsByPath(paths.GetExecDirPath()+"/projects/"+projectName) + "/config.xml"
}

func GetProjectConfigInProject(projectPath string) map[string]string {
	configPath := ownConfigFile(projectPath)
	if !paths.IsFileExist(configPath) {
		return make(map[string]string)
	}
	return activeLayer(ParseXmlFile(configPath))
}

// StoredValue reports a setting that something a person stored still gives,
// and the file it is stored in. Defaults are not stored values: madock's own
// and an edition's are never reported, whichever layer they arrive through.
//
// The merged configuration cannot answer this, because the defaults are in it.
// A key that every file has dropped still reads back, at its default, and
// asking the merged configuration says it is still set.
func StoredValue(projectName, name string) (value, file string, ok bool) {
	projectFile := paths.GetRunDirPath() + "/.madock/config.xml"
	if v, found := GetProjectConfigInProject(paths.GetRunDirPath())[name]; found {
		return v, projectFile, true
	}

	runtimeFile := paths.GetExecDirPath() + "/projects/" + projectName + "/config.xml"
	if v, found := GetProjectConfigOnly(projectName)[name]; found {
		return v, runtimeFile, true
	}

	sharedFile := paths.GetExecDirPath() + "/projects/config.xml"
	if v, found := GetProjectsGeneralConfig()[name]; found {
		return v, sharedFile, true
	}

	installationFile := paths.GetExecDirPath() + "/config.xml"
	if paths.IsFileExist(installationFile) {
		if v, found := getConfigByScope(ParseXmlFile(installationFile), "default")[name]; found {
			return v, installationFile, true
		}
	}

	return "", "", false
}

func GetOption(name string, generalConf, projectConf map[string]string) string {
	if val, ok := projectConf[name]; ok && val != "" {
		return strings.TrimSpace(val)
	} else if val, ok := generalConf[name]; ok && val != "" {
		return strings.TrimSpace(val)
	}

	return ""
}

func PrepareDirsForProject(projectName string) {
	projectPath := paths.GetExecDirPath() + "/projects/" + projectName
	paths.MakeDirsByPath(projectPath)
	paths.MakeDirsByPath(projectPath + "/docker")
	paths.MakeDirsByPath(projectPath + "/docker/nginx")
	paths.MakeDirsByPath(projectPath + "/docker/php")
}

func GetProjectName() string {
	if nameOfProject == "" && projectNameResolver != nil {
		nameOfProject = projectNameResolver()
	}
	if nameOfProject != "" {
		return nameOfProject
	}

	currentPath := canonicalProjectPath(paths.GetRunDirPath())
	suffix := ""
	for i := 2; i < 1000; i++ {
		nameOfProject = paths.GetRunDirName() + suffix
		configPath := paths.GetExecDirPath() + "/projects/" + nameOfProject + "/config.xml"
		if !paths.IsFileExist(configPath) {
			// No clash — this name is free for the current directory.
			break
		}
		if ProjectConfigParses(nameOfProject) != nil {
			// The entry exists but its config.xml does not parse, so its `path`
			// cannot be read to tell whether it is this directory's. Reading it
			// here would Fatalln on the way to every command — `stop` included —
			// of a project whose own config is broken. The name is taken as this
			// directory's: a broken config is still this project's entry.
			break
		}
		projectConf := GetProjectConfigOnly(nameOfProject)
		stored, ok := projectConf["path"]
		if !ok {
			// Legacy project without `path` recorded — assume it owns this name.
			break
		}
		if canonicalProjectPath(stored) == currentPath {
			// Same project (just running it from a possibly different
			// path representation, e.g. /tmp vs /private/tmp on macOS).
			break
		}
		suffix = "-" + strconv.Itoa(i)
	}

	return nameOfProject
}

// canonicalProjectPath normalises a project path for comparison: trim
// whitespace and trailing slashes, then resolve symlinks when the path
// still exists on disk. On macOS `/tmp` is a symlink to `/private/tmp`,
// so two recordings of "the same" directory can differ textually; we
// want them to compare equal so GetProjectName doesn't auto-suffix a
// project that's actually the user's current one.
// RegistrationRefusal answers whether a directory may become a new project, and
// returns the refusal to print when it may not.
//
// Registration is silent and automatic: madock takes the project name from the
// name of the working directory and records that directory as the source the
// first time it sees a .madock/config.xml there. Run it inside a Deployer release
// and the result is a project called `current`, pointing into a live application.
// Three of those were found on one server, holding ports and blocks in the shared
// proxy for applications that already had entries of their own.
//
// Two refusals, and the second is not a tidiness rule:
//
//   - the directory resolves inside a project that is already registered. There
//     is nothing to register: the application is here already, under its own name.
//   - the directory is itself a symlink. The recorded path would then be a name
//     that moves — a Deployer `current` points at the next release after the next
//     deploy, and the entry silently comes to describe a directory nobody chose.
//
// It refuses rather than guessing an owner. Deciding by itself that a command
// typed in a release directory was meant for the application would make every
// other command in madock act on a project the caller did not name — including
// the one that deletes it.
//
// Returns nil when registration is fine, so the caller reads as a guard.
func RegistrationRefusal(runDir string) []string {
	if runDir == "" {
		return nil
	}

	resolved := canonicalProjectPath(runDir)

	owner, ownerPath := "", ""
	for _, entry := range ListProjects() {
		if entry.Path == "" {
			continue
		}
		entryPath := canonicalProjectPath(entry.Path)
		if !paths.IsFileExist(entryPath) {
			continue
		}
		if !strings.HasPrefix(resolved, strings.TrimRight(entryPath, "/")+string(filepath.Separator)) {
			continue
		}
		// The deepest registered project is the one the caller is standing in.
		if len(entryPath) > len(ownerPath) {
			owner, ownerPath = entry.Name, entryPath
		}
	}

	if owner != "" {
		lines := []string{
			"This directory is inside project '" + owner + "', which is already registered.",
			"  here:       " + runDir,
		}
		if resolved != runDir {
			lines = append(lines, "  resolves to "+resolved)
		}
		lines = append(lines,
			"  project:    "+owner+" at "+ownerPath,
			"",
			"Registering it would create a second project for the same application, named after this",
			"directory — which is how an installation ends up with entries called 'current'. They hold",
			"ports and a block in the shared proxy, and nothing they hold belongs to them.",
			"",
			"Run madock from the project itself:",
			"  cd "+ownerPath,
		)
		return lines
	}

	if info, err := os.Lstat(runDir); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return []string{
			"This directory is a symlink, so the path recorded for the project would be a name that moves.",
			"  here:       " + runDir,
			"  resolves to " + resolved,
			"",
			"A deploy layout repoints such a link at the next release, and the entry then describes a",
			"directory nobody chose — while every command that reads it keeps reporting success.",
			"",
			"Run madock from the directory the project actually lives in, and if that is a release of a",
			"deployed application, from the application rather than from the release:",
			"  madock project:list",
		}
	}

	return nil
}

// IsSamePath reports whether two recorded paths mean the same directory, with the
// same normalisation GetProjectName uses. Exported for callers that destroy things
// and must be sure the directory in front of them is the one they think it is.
func IsSamePath(a, b string) bool {
	return canonicalProjectPath(a) == canonicalProjectPath(b)
}

func canonicalProjectPath(p string) string {
	p = strings.TrimSpace(p)
	p = strings.TrimRight(p, "/")
	if resolved, err := filepath.EvalSymlinks(p); err == nil {
		return strings.TrimRight(resolved, "/")
	}
	return p
}

func IsProjectNameExists(name string) bool {
	currentPath := canonicalProjectPath(paths.GetRunDirPath())
	suffix := ""
	for i := 2; i < 1000; i++ {
		nameOfProject = paths.GetRunDirName() + suffix
		configPath := paths.GetExecDirPath() + "/projects/" + nameOfProject + "/config.xml"
		if !paths.IsFileExist(configPath) {
			break
		}
		projectConf := GetProjectConfigOnly(nameOfProject)
		stored, ok := projectConf["path"]
		if !ok {
			break
		}
		if canonicalProjectPath(stored) == currentPath {
			break
		}
		suffix = "-" + strconv.Itoa(i)
	}

	return false
}

func getConfigByScope(originConfig map[string]string, activeScope string) map[string]string {
	config := make(map[string]string)
	for key, val := range originConfig {
		if strings.Index(key, "scopes/"+activeScope+"/") == 0 {
			config[key[len("scopes/"+activeScope+"/"):]] = val
		}
		if key == "scopes/activeScope" {
			config[key] = val
		}
	}

	return config
}

func GetScopes(projectName string) map[string]string {
	scopes := make(map[string]string)
	configPath := GetCurrentProjectConfigPath(projectName)
	if _, err := os.Stat(configPath); os.IsNotExist(err) && err != nil {
		return scopes
	}

	config := ParseXmlFile(configPath)

	var parts []string
	for key, _ := range config {
		parts = strings.Split(key, "/")
		if len(parts) > 1 && parts[0] == "scopes" {
			if val, ok := config["activeScope"]; !ok || val == parts[1] {
				scopes[parts[1]] = "1"
				continue
			}

			scopes[parts[1]] = "0"
		}
	}

	return scopes
}

// saveProjectConfig writes back a config read with ParseXmlFile. That read
// decrypts, so every secret is encrypted again here: without it `scope:set`
// and `scope:add` wrote the project's passwords into its registry config in
// plain text, the same fault as the 4.7.0 migration (found 2026-12-08).
func saveProjectConfig(configPath string, config map[string]string) bool {
	resultData := make(map[string]any)
	for key, value := range config {
		resultData[key] = encryptIfSecret(key, value)
	}
	resultMapData := SetXmlMap(resultData)
	w := &bytes.Buffer{}
	w.WriteString(xml.Header)
	encoder := xml.NewEncoder(w)
	defer func() { _ = encoder.Close() }()
	err := MarshalXML(resultMapData, encoder, "config")
	if err != nil {
		logger.Fatalln(err)
	}
	err = os.WriteFile(configPath, []byte(xmlfmt.FormatXML(w.String(), "", "    ", true)), ConfigFilePermissions)
	if err != nil {
		return false
	}
	return true
}

func SetScope(projectName, scope string) bool {
	configPath := GetCurrentProjectConfigPath(projectName)
	if _, err := os.Stat(configPath); os.IsNotExist(err) && err != nil {
		return false
	}

	config := ParseXmlFile(configPath)
	config["activeScope"] = scope
	return saveProjectConfig(configPath, config)
}

func AddScope(projectName, scope string) bool {
	configPath := GetCurrentProjectConfigPath(projectName)
	if _, err := os.Stat(configPath); os.IsNotExist(err) && err != nil {
		return false
	}

	config := ParseXmlFile(configPath)
	config["activeScope"] = scope
	config["scopes/"+scope] = ""
	return saveProjectConfig(configPath, config)
}

// Project states as ListProjectsIn reports them.
const (
	// ProjectOk — the directory the project was set up in is still there.
	ProjectOk = "ok"
	// ProjectMissingSource — the recorded path points at a directory that is
	// gone. The entry keeps being resolved: it holds its ports, and the shared
	// proxy keeps a server block routing its hosts at containers that cannot
	// exist. Two such entries were found on this machine, both still in the
	// generated proxy configuration.
	ProjectMissingSource = "missing-source"
	// ProjectNoPath — a legacy entry from before the path was recorded. The
	// self-heal in IsHasConfig backfills it, but only when madock runs from the
	// project's own directory, which is exactly what nobody does for a project
	// they have forgotten about.
	ProjectNoPath = "no-path"
	// ProjectBrokenLink — the registry entry is a symlink to a directory that no
	// longer exists, so nothing about the project can be read at all.
	//
	// It used to be skipped, on the reasoning that an entry pointing at nothing
	// is not a project. True, and the wrong conclusion: it is still a name in
	// the registry, and the commands written to find exactly this said the
	// opposite of it. Measured on the BigCommerce cluster VM on 2026-08-27 —
	// four entries linked into a /tmp directory a reboot had cleared, and
	// `project:list` answered "No projects are registered" while
	// `project:list --stale`, which exists for "the source is gone", answered
	// "Every registered project still has its source directory". A confident
	// wrong answer from the check written for the case.
	ProjectBrokenLink = "broken-link"
	// ProjectNestedPath — the recorded path resolves inside another registered
	// project. Nothing about it is missing, which is exactly why every check
	// written for a bad entry said it was fine.
	//
	// It is how a registry grows ghosts. The project name is the name of the
	// working directory, so running madock inside a Deployer release registers
	// `current`, and three such entries were found on one server: `current`,
	// `current-2` and `current-3`, pointing into three different applications.
	// They hold ports and a block in the shared proxy on behalf of a project
	// that does not exist, and `project:list --stale` answered "Every registry
	// entry resolves" about all three, because the path was there.
	//
	// Removing one must never be done by standing in it — project:remove ends
	// with a recursive delete of the working directory, and that directory is a
	// live release. --registry-only is the way out.
	ProjectNestedPath = "nested-path"
	// ProjectBrokenConfig — the entry's config.xml does not parse. Reported
	// rather than fatal: ListProjectsIn reads every project, and the shared
	// proxy.conf builder reads it on every start, so a Fatalln here turned one
	// project's broken config into a failed start, clone or stop for every other
	// project. Nothing else about such an entry can be trusted, so it is routed
	// nowhere and resolves to no path.
	ProjectBrokenConfig = "broken-config"
)

// ProjectEntry is one registry entry and what is true about it.
type ProjectEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	State string `json:"state"`
	// Owner is set for ProjectNestedPath: the registered project whose directory
	// this entry's path sits inside. Named rather than merely flagged, because
	// the whole risk of this state is that the reader does not know whose
	// directory they are about to be told to cd into.
	Owner string `json:"owner,omitempty"`
}

// ListProjectsIn reads the registry under an installation directory.
//
// A project is a directory under projects/ that has a config.xml — not merely a
// directory. That distinction matters: aruntime/projects/ also holds `composer`
// and `ssh`, which are shared support directories rather than projects, and
// anything that walks names instead of configurations picks them up.
//
// Takes the directory rather than asking paths for it, so a test can build a
// registry in a temporary one.
func ListProjectsIn(execDir string) []ProjectEntry {
	entries, err := os.ReadDir(filepath.Join(execDir, "projects"))
	if err != nil {
		return nil
	}

	var out []ProjectEntry
	for _, entry := range entries {
		// Stat rather than entry.IsDir(): os.ReadDir answers about the entry, and a
		// symlink to a directory says false. Registry entries are symlinks wherever
		// a project was set up from a temporary checkout, and on a cluster VM with
		// four such projects this command answered "No projects are registered" —
		// the one wrong answer that reads as good news.
		//
		// **An entry that resolves to nothing is reported, not skipped.** It was
		// dropped here, which left the registry holding names no command would
		// say out loud — see ProjectBrokenLink for what that cost.
		entryPath := filepath.Join(execDir, "projects", entry.Name())
		info, statErr := os.Stat(entryPath)
		if statErr != nil {
			if _, lstatErr := os.Lstat(entryPath); lstatErr != nil {
				continue
			}
			// It is there and it resolves to nothing: a symlink whose target is
			// gone. The target is worth naming — it is usually a temporary
			// directory a reboot cleared, and that tells the reader what
			// happened without a search.
			target, _ := os.Readlink(entryPath)
			out = append(out, ProjectEntry{Name: entry.Name(), Path: target, State: ProjectBrokenLink})
			continue
		}
		if !info.IsDir() {
			continue
		}
		// A directory with no config.xml is not an entry and is not litter
		// either: `projects/` holds support directories beside the projects —
		// `bin`, `docker` and `assets` on the installation this was checked on.
		// Reporting those would put three lines of noise on every machine.
		configPath := filepath.Join(entryPath, "config.xml")
		if !paths.IsFileExist(configPath) {
			continue
		}

		raw, parseErr := ParseXmlFileSafe(configPath)
		if parseErr != nil {
			// A project whose config.xml does not parse is reported, not fatal:
			// this function is read by the shared proxy.conf builder on every
			// start, and a Fatalln here took every other project down with one
			// broken file.
			out = append(out, ProjectEntry{Name: entry.Name(), State: ProjectBrokenConfig})
			continue
		}
		path := strings.TrimSpace(getConfigByScope(raw, "default")["path"])

		state := ProjectOk
		switch {
		case path == "":
			state = ProjectNoPath
		case !paths.IsFileExist(path):
			state = ProjectMissingSource
		}

		out = append(out, ProjectEntry{Name: entry.Name(), Path: path, State: state})
	}

	markNested(out)

	return out
}

// markNested finds the entries whose directory lives inside another project's.
//
// A second pass, because the question is about the registry as a whole and not
// about any one entry: read on its own, such an entry is in perfect health — the
// path is recorded, the directory is there, and every check written for a bad
// entry passes. What is wrong is only visible beside the other entries.
//
// Symlinks are resolved on both sides before comparing. That is not tidiness: on
// a Deployer layout the recorded path is `<app>/current`, a symlink into
// `<app>/releases/N`, and comparing the paths as written finds nothing.
func markNested(entries []ProjectEntry) {
	resolved := make([]string, len(entries))
	for i, entry := range entries {
		if entry.State == ProjectOk {
			resolved[i] = canonicalProjectPath(entry.Path)
		}
	}

	for i := range entries {
		if entries[i].State != ProjectOk || resolved[i] == "" {
			continue
		}

		// The deepest containing project wins: with both `/var/www` and
		// `/var/www/shop` registered, an entry under the latter belongs to the
		// latter, and naming the former would send the reader to the wrong place.
		owner, ownerPath := "", ""
		for j := range entries {
			if i == j || entries[j].State != ProjectOk || resolved[j] == "" {
				continue
			}
			if !strings.HasPrefix(resolved[i], strings.TrimRight(resolved[j], "/")+string(filepath.Separator)) {
				continue
			}
			if len(resolved[j]) > len(ownerPath) {
				owner, ownerPath = entries[j].Name, resolved[j]
			}
		}

		if owner != "" {
			entries[i].State = ProjectNestedPath
			entries[i].Owner = owner
		}
	}
}

// ListProjects reads the registry of the installation in use.
func ListProjects() []ProjectEntry {
	return ListProjectsIn(paths.GetExecDirPath())
}

func GetActiveScope(projectName string, withDefault bool, prefix string) string {
	config := GetProjectConfig(projectName)
	if val, ok := config["activeScope"]; ok && val != "default" {
		return prefix + val
	}

	if withDefault {
		return prefix + "default"
	}

	return ""
}
