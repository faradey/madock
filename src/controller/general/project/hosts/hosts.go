package hosts

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/helper/cli/attr"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/configs/aruntime/nginx"
	"github.com/faradey/madock/v4/src/helper/docker"
)

type ArgsStruct struct {
	attr.Arguments
	Name string   `arg:"-n,--name" help:"Registered project whose host names change"`
	Set  []string `arg:"--set" help:"old=new: rename one host name. May be given more than once"`
}

func init() {
	command.Register(&command.Definition{
		Aliases:  []string{"project:hosts"},
		Handler:  Execute,
		Help:     "Rename a registered project's host names (--name <project> --set <old>=<new>), refused when another project routes the new name, and apply them to the shared proxy",
		Category: "project",
		ArgsType: new(ArgsStruct),
		// By --name, like project:remove: the project that needs its names back
		// is often one restored or cloned next to another, and the caller is the
		// tool that put it there, not somebody standing in its directory.
		Global: true,
	})
}

// rename is one --set.
type rename struct {
	from, to string
}

// Execute renames a project's host names in the installation's copy of its
// configuration and applies them to the shared proxy.
//
// config:set could write the same key, from inside the project only, and with
// no question asked about the name: the proxy render is what refuses a domain
// two projects claim, and it runs on every start of every project. A clash
// written by config:set therefore stopped every project on the machine from
// starting until somebody edited a file. This asks the render's own question
// first and writes nothing on a clash.
//
// A restored or cloned copy next to its original carries a suffix on every
// host; once the original is gone the copy takes its names back with this.
func Execute() {
	args := attr.Parse(new(ArgsStruct)).(*ArgsStruct)

	if args.Name == "" || len(args.Set) == 0 {
		refuse("Usage: madock project:hosts --name <project> --set <old>=<new> [--set <old>=<new> ...]")
	}
	done, err := apply(args.Name, args.Set)
	if err != nil {
		refuse(err.Error())
	}
	for _, r := range done.renames {
		fmtc.SuccessLn(r.from + " → " + r.to)
	}
	conf := done.conf

	if configs.NginxEnabled(conf) {
		if err := docker.RerenderProxy(args.Name); err != nil {
			if !docker.IsProxyRunning() {
				fmtc.WarningLn("The shared proxy is not running; its configuration is written and applies on its next start")
			} else {
				fmtc.ErrorLn("The names are saved, but the running proxy did not reload: " + err.Error())
				fmtc.ToDoLn("madock proxy:reload")
				os.Exit(1)
			}
		} else {
			fmtc.SuccessLn("The shared proxy was reloaded with the new names and their certificate")
		}
	}

	// The project's own runtime is not rendered here: it reads templates from
	// the project's directory relative to where madock runs, so a render from
	// anywhere else would be built without the project's overrides.
	fmtc.ToDoLn("Inside the project's containers the new names apply on its next start: madock restart, in " + conf["path"])
}

type applied struct {
	renames []rename
	// conf is the project's configuration with the new names.
	conf map[string]string
}

// apply checks every rename and writes them all, or writes nothing.
func apply(name string, sets []string) (applied, error) {
	renames, err := parseSets(sets)
	if err != nil {
		return applied{}, err
	}

	entry, found := registered(name)
	if !found {
		return applied{}, fmt.Errorf("no project named '%s' in this installation: madock project:list", name)
	}
	if entry.State == configs.ProjectBrokenConfig {
		return applied{}, fmt.Errorf("the configuration of '%s' does not parse; fix it before renaming its hosts", name)
	}

	conf := configs.GetProjectConfig(name)
	own := configs.GetProjectConfigInProject(conf["path"])
	writes, err := plan(conf, own, renames)
	if err != nil {
		return applied{}, err
	}

	candidate := make(map[string]string, len(conf))
	for k, v := range conf {
		candidate[k] = v
	}
	for k, v := range writes {
		candidate[k] = v
	}
	if dup := duplicateWithin(candidate); dup != "" {
		return applied{}, fmt.Errorf("'%s' would have the host %s twice", name, dup)
	}
	if clashes := nginx.DuplicateDomainsIf(name, candidate); len(clashes) > 0 {
		return applied{}, fmt.Errorf("nothing was changed; the shared proxy would refuse these names:\n  %s", strings.Join(clashes, "\n  "))
	}

	scope := conf["activeScope"]
	if scope == "" {
		scope = "default"
	}
	keys := make([]string, 0, len(writes))
	for k := range writes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		configs.SetParam(name, key, writes[key], scope, "")
	}
	return applied{renames: renames, conf: candidate}, nil
}

// parseSets reads every --set as old=new.
func parseSets(sets []string) ([]rename, error) {
	var out []rename
	seen := map[string]bool{}
	for _, s := range sets {
		from, to, ok := strings.Cut(s, "=")
		from, to = strings.TrimSpace(from), strings.TrimSpace(to)
		if !ok || from == "" || to == "" {
			return nil, fmt.Errorf("--set takes old=new, got %q", s)
		}
		if from == to {
			return nil, fmt.Errorf("--set %s: the old and the new name are the same", s)
		}
		if !configs.IsValidHostName(to) {
			return nil, fmt.Errorf("--set %s: %q is not a valid host name", s, to)
		}
		if seen[from] {
			return nil, fmt.Errorf("%s is renamed twice", from)
		}
		seen[from] = true
		out = append(out, rename{from: from, to: to})
	}
	return out, nil
}

// plan maps each configuration key to its new host name.
//
// conf is the project's merged configuration, own its committed
// .madock/config.xml. A name that comes from own cannot be renamed here: that
// file wins over the installation's copy this command writes, and it is the
// project's to change, in its repository.
func plan(conf, own map[string]string, renames []rename) (map[string]string, error) {
	writes := map[string]string{}
	for _, r := range renames {
		var keys []string
		for key, value := range conf {
			if isHostKey(key) && value == r.from {
				keys = append(keys, key)
			}
		}
		if len(keys) == 0 {
			return nil, fmt.Errorf("the project has no host %s; its hosts: %s", r.from, strings.Join(hostNames(conf), ", "))
		}
		sort.Strings(keys)
		for _, key := range keys {
			if own[key] == r.from {
				return nil, fmt.Errorf("%s is set in the project's own .madock/config.xml (%s), which wins over this installation's copy; change it there", r.from, key)
			}
			writes[key] = r.to
		}
	}
	return writes, nil
}

// duplicateWithin names a host the project would declare twice, or nothing.
func duplicateWithin(conf map[string]string) string {
	seen := map[string]bool{}
	for _, name := range hostNames(conf) {
		if seen[name] {
			return name
		}
		seen[name] = true
	}
	return ""
}

func hostNames(conf map[string]string) []string {
	var names []string
	for key, value := range conf {
		if isHostKey(key) && value != "" {
			names = append(names, value)
		}
	}
	sort.Strings(names)
	return names
}

// isHostKey is the leaf configs.GetHosts reads a host from.
func isHostKey(key string) bool {
	return strings.Contains(key, "/hosts/") && strings.HasSuffix(key, "/name")
}

func registered(name string) (configs.ProjectEntry, bool) {
	for _, entry := range configs.ListProjects() {
		if entry.Name == name {
			return entry, true
		}
	}
	return configs.ProjectEntry{}, false
}

func refuse(message string) {
	fmtc.ErrorLn(message)
	os.Exit(1)
}
