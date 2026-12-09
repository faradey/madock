package configs

import (
	"bytes"
	"encoding/xml"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	"github.com/faradey/madock/v4/src/helper/logger"
	"github.com/faradey/madock/v4/src/helper/paths"
	"github.com/go-xmlfmt/xmlfmt"
)

// ConfigFilePermissions controls the file mode used when writing config XML files.
// Default is 0644 (owner read/write, others read). Enterprise can override via SetConfigFilePermissions.
var ConfigFilePermissions os.FileMode = 0644

// SetConfigFilePermissions overrides the file mode for config XML files.
//
// Extension point for madock-pro, where a config holding enciphered secrets is
// written tighter than 0644. Unreachable from this module by design.
func SetConfigFilePermissions(perm os.FileMode) {
	ConfigFilePermissions = perm
}

type ConfigLines struct {
	Lines       map[string]string
	EnvFile     string
	ActiveScope string
}

type ConfigLinesInterface interface {
	Set(name, value string)
	Save()
}

func (t *ConfigLines) Save() {
	// A project's own .madock/config.xml is edited rather than re-rendered.
	//
	// It is the one file here written by a person and committed to their
	// repository, and its comments are usually the record of why a setting is
	// what it is. Rendering a parsed map loses all of them and reorders the
	// keys, which turns a one-line migration into a diff nobody reads — and
	// which is how a project once came back from a migration describing itself
	// as a language it is not.
	//
	// One decision point on purpose: every migration writes through here.
	if isProjectOwnedConfig(t.EnvFile) {
		if err := SaveKeepingComments(t.EnvFile, t.Lines, t.ActiveScope); err == nil {
			return
		}
		// A file the editor cannot read is not one the renderer can improve on,
		// but leaving it half-migrated is worse than the formatting loss.
	}

	SaveInFile(t.EnvFile, t.Lines, t.ActiveScope)
}

// isProjectOwnedConfig reports whether a path is a project's own config — the
// copy that lives with the source and belongs to whoever wrote it, as opposed
// to the machine-owned copies under the installation directory.
func isProjectOwnedConfig(file string) bool {
	return strings.HasSuffix(filepath.ToSlash(file), "/.madock/config.xml")
}

func SaveInFile(file string, data map[string]string, activeScope string) {
	resultData := make(map[string]interface{})
	if paths.IsFileExist(file) {
		config := ParseXmlFile(file)
		for key, value := range config {
			resultData[key] = value
		}
	}

	// If the incoming data redefines hosts, treat nginx/hosts/* as a replace-group:
	// drop existing host entries for this scope first, so a removed/recoded domain
	// doesn't linger (additive merge would keep a stale code like base2 next to the
	// new set -> "Duplicate domains").
	hasHosts := false
	for key := range data {
		if strings.HasPrefix(key, "nginx/hosts/") {
			hasHosts = true
			break
		}
	}
	if hasHosts {
		prefix := "scopes/" + activeScope + "/nginx/hosts/"
		for key := range resultData {
			if strings.HasPrefix(key, prefix) {
				delete(resultData, key)
			}
		}
	}

	for key, value := range data {
		resultData["scopes/"+activeScope+"/"+key] = value
	}

	// Encrypt secret values before writing to XML
	for key, value := range resultData {
		if strVal, ok := value.(string); ok {
			resultData[key] = encryptIfSecret(key, strVal)
		}
	}

	err := os.WriteFile(file, []byte(RenderXml(resultData)), ConfigFilePermissions)
	if err != nil {
		log.Fatalf("Unable to write file: %v", err)
	}
}

// RenderParsedConfig turns a config read with ParseXmlFile back into the file
// format, with every secret encrypted again.
//
// The migrations write a config file without going through SaveInFile's scope
// merging: a rename moves a key rather than setting one, and merging would leave
// both spellings in the file. They read it with ParseXmlFile, which decrypts, so
// rendering that map as it is writes every secret in plain text. It did: the
// 4.7.0 os/version pin and the 3.9.8 key renames both wrote the decrypted
// passwords of every project they touched into its registry config, found on a
// live server on 2026-12-08. With no provider installed nothing is encrypted
// and the map is written as read.
func RenderParsedConfig(parsed map[string]string) string {
	data := make(map[string]interface{}, len(parsed))
	for key, value := range parsed {
		data[key] = encryptIfSecret(key, value)
	}
	return RenderXml(data)
}

// RenderXml turns a flat key map back into the config file format. It writes
// values as given; a map that came from ParseXmlFile goes through
// RenderParsedConfig instead.
func RenderXml(data map[string]interface{}) string {
	w := &bytes.Buffer{}
	w.WriteString(xml.Header)
	if err := MarshalXML(SetXmlMap(data), xml.NewEncoder(w), "config"); err != nil {
		logger.Fatalln(err)
	}
	// Trimmed at the front and terminated at the end.
	//
	// The formatter emits a leading blank line and no trailing newline, and
	// these files live in somebody's repository: every write then shows up as
	// two spurious line changes on top of the real one. Cheap to fix, and it is
	// the difference between a diff that can be read and a diff that gets
	// waved through.
	return strings.TrimLeft(xmlfmt.FormatXML(w.String(), "", "    ", true), "\r\n") + "\n"
}

func (t *ConfigLines) Set(name, value string) {
	if t.Lines == nil {
		t.Lines = make(map[string]string)
	}
	if name == "hosts" {
		hosts := strings.Split(value, " ")
		for key, host := range hosts {
			splitHost := strings.Split(host, ":")
			runCode := "base"
			if key > 0 {
				runCode += strconv.Itoa(key + 1)
			}
			if len(splitHost) > 1 {
				runCode = splitHost[1]
			}
			t.Lines["nginx/hosts/"+runCode+"/name"] = splitHost[0]
		}
	} else {
		t.Lines[name] = value
	}
}

// isProjectName reports whether a name can be a directory under projects/. The
// base name of a filesystem root is not: "/" on Unix, "\" on Windows, and "."
// for an empty path.
func isProjectName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, `/\`)
}

func IsHasConfig(projectName string) bool {
	if projectName == "" {
		projectName = GetProjectName()
	}

	// The filesystem root is never a project. Its base name is "/" itself, so
	// the runtime config path below came out as projects///config.xml — that is,
	// projects/config.xml, the installation's own settings, which exists on
	// every installation. Every command run from `/` then took the root for a
	// registered project: proxy:reload set up a CA and answered "the proxy is
	// not running" instead of "no project is running" (measured on a server,
	// 2026-12-07, madock 4.6.13).
	if !isProjectName(projectName) {
		return false
	}

	runtimeConfigPath := paths.GetExecDirPath() + "/projects/" + projectName + "/config.xml"
	inProjectConfigExists := paths.IsFileExist(paths.GetRunDirPath() + "/.madock/config.xml")

	// Only where a *new* entry would be created, and before any directory is made
	// for it. A project that is already registered keeps working from wherever it
	// was set up — this refuses to add to the problem, it does not go back and
	// break installations that already carry one.
	if !paths.IsFileExist(runtimeConfigPath) && inProjectConfigExists {
		if refusal := RegistrationRefusal(paths.GetRunDirPath()); len(refusal) > 0 {
			for _, line := range refusal {
				fmtc.ErrorLn(line)
			}
			os.Exit(1)
		}
	}

	// A question asked outside any project — a directory with no runtime config
	// and no .madock/config.xml — is answered no, and leaves nothing behind. It
	// used to create projects/<dir>/docker/{nginx,php} in the installation for
	// every such directory, so a `config:set --global` run from a home directory
	// registered an empty project shell named after it.
	if !paths.IsFileExist(runtimeConfigPath) && !inProjectConfigExists {
		return false
	}

	PrepareDirsForProject(projectName)
	if !paths.IsFileExist(runtimeConfigPath) && inProjectConfigExists {
		// With the mode madock writes configs with: a plain copy takes the
		// umask's, and every later write keeps whatever mode the file has.
		err := paths.CopyWithMode(paths.GetRunDirPath()+"/.madock/config.xml", runtimeConfigPath, ConfigFilePermissions)
		if err != nil {
			logger.Println(err)
			return false
		}
		SetParam(projectName, "path", paths.GetRunDirPath(), "default", MadockLevelConfigCode)
	} else if inProjectConfigExists && paths.IsFileExist(runtimeConfigPath) {
		// Self-heal: legacy projects (bootstrapped before `path` was recorded) and
		// runtime configs placed by a deploy keep a runtime config without a
		// `path` key, which breaks cross-project regenerators (the shared
		// proxy.conf builder reads a foreign project and can't find its source).
		// We are in the project's own source dir here (CWD has its .madock), so
		// GetRunDirPath() is authoritative — backfill the missing key once.
		// Non-fatal: a project whose runtime config does not parse still has to be
		// reachable by `stop` and `project:remove`. The backfill is skipped — a
		// file that does not parse has no `path` key to read — and the broken
		// config is reported where it is read for real.
		if raw, err := ParseXmlFileSafe(runtimeConfigPath); err == nil {
			if getConfigByScope(raw, "default")["path"] == "" {
				SetParam(projectName, "path", paths.GetRunDirPath(), "default", MadockLevelConfigCode)
			}
		}
	}
	if paths.IsFileExist(runtimeConfigPath) || inProjectConfigExists {
		return true
	}

	return false
}

func GeneralConfigMapping(mainConf map[string]string, targetConf map[string]string) {
	if len(mainConf) > 0 {
		for index, val := range mainConf {
			if v, ok := targetConf[index]; !ok || v == "" {
				targetConf[index] = val
			}
		}
	}
}

func ConfigMapping(mainConf map[string]string, targetConf map[string]string) {
	if len(mainConf) > 0 {
		for index, val := range mainConf {
			if _, ok := targetConf[index]; !ok {
				targetConf[index] = val
			}
		}
	}
}

// CompareVersions compares two version strings (e.g., "8.4" vs "8.3.1")
// Returns: 1 if v1 > v2, -1 if v1 < v2, 0 if equal
func CompareVersions(v1, v2 string) int {
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	maxLength := len(parts1)
	if len(parts2) > maxLength {
		maxLength = len(parts2)
	}

	for i := 0; i < maxLength; i++ {
		var p1, p2 int

		if i < len(parts1) {
			p1, _ = strconv.Atoi(parts1[i])
		}
		if i < len(parts2) {
			p2, _ = strconv.Atoi(parts2[i])
		}

		if p1 > p2 {
			return 1
		} else if p1 < p2 {
			return -1
		}
	}

	return 0
}

func IsOption(name string) bool {
	if strings.Contains(name, "/hosts/") {
		return true
	}

	// A derived key is recomputed on every read, so accepting a value for it
	// would store something nothing ever looks at.
	if source, derived := IsDerived(name); derived {
		logger.Fatalln("The option \"" + name + "\" is derived from \"" + source + "\" and cannot be set on its own. Set \"" + source + "\" instead.")
	}
	// Still in the machine's copy of every project set up before it was
	// retired, so the loop below would accept it and store a value nothing reads.
	if instead, retired := RetiredInstead(name); retired {
		logger.Fatalln("The option \"" + name + "\" is no longer read. Set " + instead + " instead.")
	}
	if newName, renamed := RenamedTo(name); renamed {
		logger.Fatalln("The option \"" + name + "\" was renamed to \"" + newName + "\". Set \"" + newName + "\" instead.")
	}
	for key := range GetCurrentProjectConfig() {
		if key == name {
			return true
		}
	}

	logger.Fatalln("The option \"" + name + "\" doesn't exist.")

	return false
}

// GetHosts lists the project's hosts, each with the website code it is served
// as.
//
// **The key is the code, and that is not a naming convention — it reaches
// Magento.** `nginx/hosts/<key>/name` becomes an entry in the vhost's
// `map $http_host $MAGE_RUN_CODE`, so the key is handed to the application as
// the website code. A host added as `www` therefore asks Magento for a website
// called "www"; on a live store that was NoSuchEntityException and HTTP 500 on
// every request to the www host, first seen 2026-09-06.
//
// Removing such a host is worse than leaving it: `server_name` is built from
// this same list, so the name would fall out of the project's block and land on
// the shared proxy's default — answered with somebody else's certificate.
//
// So a host may now name its code explicitly: `nginx/hosts/<key>/code`. Two
// hosts can then share one website — `www` served as `base` — which is the case
// this exists for. Absent, the code is the key, exactly as before; nothing
// written by any earlier version changes meaning.
func GetHosts(data map[string]string) []map[string]string {
	var hosts []map[string]string
	sortedKeys := SortMap(data)
	for _, key := range sortedKeys {
		// Only the `name` leaf declares a host. This used to accept any key
		// under `hosts/`, which was harmless while `name` was the only leaf
		// there and became wrong the moment `code` joined it: the code key
		// would have been read as a host of its own, named after the code and
		// coded after the host.
		if !strings.Contains(key, "/hosts/") || !strings.HasSuffix(key, "/name") || data[key] == "" {
			continue
		}

		if !IsValidHostName(data[key]) {
			warnInvalidHost(data[key])
			continue
		}

		items := strings.Split(key, "/")
		hostKey := items[len(items)-2]

		code := hostKey
		if declared := data[strings.TrimSuffix(key, "/name")+"/code"]; declared != "" {
			code = declared
		}

		hosts = append(hosts, map[string]string{"name": data[key], "code": code})
	}

	return hosts
}

// validHostName matches a host madock may put in an nginx server_name. The point
// is not RFC-completeness but that nothing it accepts can break `nginx -t`: no
// whitespace, no `;{}#`, no quotes, no control bytes — only the characters a
// domain, a leading-dot domain, or a `*.` wildcard is written with. A host from
// a project's config.xml reached `server_name` raw, so one bad value in one
// project produced a proxy.conf the shared proxy refused, and every project lost
// routing.
var validHostName = regexp.MustCompile(`^\*?\.?[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?$`)

// IsValidHostName reports whether name is safe to write into an nginx
// server_name directive.
func IsValidHostName(name string) bool {
	if name == "" || len(name) > 253 {
		return false
	}
	return validHostName.MatchString(name)
}

// warnedInvalidHost dedupes the warning so the proxy.conf builder, which reads
// every project's hosts on every start, names a bad host once rather than on
// each pass.
var warnedInvalidHost sync.Map

func warnInvalidHost(name string) {
	if _, loaded := warnedInvalidHost.LoadOrStore(name, true); loaded {
		return
	}
	fmtc.WarningIconLn("Ignoring host \"" + name + "\" in a project's config.xml: it is not a valid hostname and would break the shared proxy's configuration.")
}

func GetCommands(data map[string]string) map[string]map[string]string {
	var commands map[string]map[string]string
	commands = make(map[string]map[string]string)
	sortedKeys := SortMap(data)
	for _, key := range sortedKeys {
		if strings.Contains(key, "custom_commands/") && data[key] != "" {
			items := strings.Split(key, "/")
			commandName := items[1]
			code := ""
			if strings.Contains(key, "/alias") {
				code = "alias"
			} else if strings.Contains(key, "/origin") {
				code = "origin"
			}

			if _, ok := commands[commandName]; !ok {
				commands[commandName] = make(map[string]string)
			}
			commands[commandName][code] = data[key]
		}
	}

	return commands
}

func SortMap(data map[string]string) []string {
	keys := make([]string, 0, len(data))

	for k := range data {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	return keys
}
