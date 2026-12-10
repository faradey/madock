package docker

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/paths"
)

// The removal half of project:orphans: what is left of one forgotten project,
// and the refusals that stand between that and `docker volume rm`.
//
// It exists because the listing alone left a server with no way to act on it.
// The leftovers are not in the registry, so `project:remove` cannot reach them,
// and the advice was `docker volume rm` by hand — on a machine where madock was
// asked to be the only thing that touches containers. A demo host that removes
// a stand's directory every day accumulates exactly these.
//
// What it may remove is decided twice, and both must agree. The refusals below
// look at the name before anything is listed, and the plan is built from the
// same rule that decides what project:orphans lists, so a name the registry
// holds yields nothing to remove even if a refusal were taken out.

// OrphanRemoval is what `project:orphans --remove` takes away for one project.
type OrphanRemoval struct {
	Project string `json:"project"`
	// Containers are stopped ones only: a running container is a refusal.
	Containers []string     `json:"containers"`
	Volumes    []string     `json:"volumes"`
	Networks   []string     `json:"networks"`
	Images     []PruneImage `json:"images"`
}

// Empty reports whether nothing labelled with the project is left.
func (r OrphanRemoval) Empty() bool {
	return len(r.Containers) == 0 && len(r.Volumes) == 0 && len(r.Networks) == 0 && len(r.Images) == 0
}

// orphanContainer is one container carrying a project's compose label.
type orphanContainer struct {
	Name  string
	State string
	// WorkingDir is the compose working_dir label: the directory of the
	// docker-compose.yml the container was made from.
	WorkingDir string
}

// stopped reports whether docker rm takes the container without --force.
// Anything else — running, paused, restarting, being removed — is somebody's.
func (c orphanContainer) stopped() bool {
	switch c.State {
	case "exited", "created", "dead":
		return true
	}
	return false
}

// composeWorkingDirLabel is where compose records the directory it ran from.
const composeWorkingDirLabel = "com.docker.compose.project.working_dir"

// OrphanRemovalRefusal says why the resources labelled madock_<project> may not
// be removed, or "" when they may. known is the set of names the registry holds,
// as for FindOrphans.
//
// Refused: a name not written as project:orphans prints it, a label a
// registered project runs under in any of its scopes, a label a container
// still runs under, and a stopped container this installation did not make.
// A docker that cannot be asked is a refusal too: "no containers" is not
// something to assume before a volume is deleted.
//
// Stopped containers used to be a refusal as well, and that left a project
// whose run was killed with no way out: its registry entry and directory were
// gone, so project:remove did not know it, and project:orphans would not
// touch it while its containers stood. A stopped container made from this
// installation's runtime directory for a name the registry no longer holds is
// the leftover itself, and goes first in the removal.
//
// The working directory is what keeps that from reaching further. Another
// madock installation on the same docker — a second checkout, a build run
// with MADOCK_EXEC_DIR, a test installation — has its own registry, and a
// project it knows looks forgotten from here. Its stopped containers carry its
// runtime directory, not ours, and are refused.
func OrphanRemovalRefusal(project string, known map[string]bool) string {
	return orphanRemovalRefusal(project, known, configs.RegisteredScopesRead, containersLabelled, madeHere)
}

// madeHere reports whether dir is under this installation's runtime projects
// directory, comparing real paths: the binary is often reached through a link.
func madeHere(dir string) bool {
	return underDir(dir, paths.RuntimeProjects())
}

func underDir(dir, root string) bool {
	if dir == "" || root == "" {
		return false
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(dir))
	if err != nil || rel == "." {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func orphanRemovalRefusal(project string, known map[string]bool, scopes func(string) ([]string, bool), containers func(label string) ([]orphanContainer, error), ours func(dir string) bool) string {
	// As printed, because that is the only spelling that is certain. Compose
	// drops what it does not keep, so `Shop,V2` would quietly become shopv2 — a
	// different project than the one typed — and a removal is the last place to
	// guess which one was meant.
	if project == "" || configs.ComposeKey(project) != project {
		return "'" + project + "' is not a name project:orphans prints. Give it exactly as listed there: lower case, a-z, 0-9, '_' and '-'"
	}

	if owner := readRegistryKeys(known, scopes).takenBy(project); owner != "" {
		return "madock_" + project + " is the Docker Compose name of the registered project " + owner +
			". Its volumes are that project's data, not leftovers; project:remove is the command for a registered project"
	}

	label := "madock_" + project
	found, err := containers(label)
	if err != nil {
		return "Could not ask docker which containers carry " + label + ", so nothing is removed: " + err.Error()
	}
	var running, foreign []string
	for _, c := range found {
		switch {
		case !c.stopped():
			running = append(running, c.Name+" ("+c.State+")")
		case !ours(c.WorkingDir):
			dir := c.WorkingDir
			if dir == "" {
				dir = "no working directory label"
			}
			foreign = append(foreign, c.Name+" ("+dir+")")
		}
	}
	if len(running) > 0 {
		return "Containers still run under " + label + ": " + strings.Join(running, ", ") +
			". Something uses this name; nothing is removed. Stop it first if it is really nobody's"
	}
	if len(foreign) > 0 {
		return "Stopped containers under " + label + " were not made by this installation: " + strings.Join(foreign, ", ") +
			". Another madock installation may still know this project; nothing is removed. " +
			"Run project:orphans --remove from the installation that made them"
	}

	return ""
}

// containersLabelled lists every container, running or stopped, whose compose
// project label is label.
func containersLabelled(label string) ([]orphanContainer, error) {
	out, err := exec.Command("docker", "ps", "-a",
		"--filter", "label="+composeLabel+"="+label,
		"--format", "{{.Names}}\t{{.State}}\t{{.Label \""+composeWorkingDirLabel+"\"}}").Output()
	if err != nil {
		return nil, fmt.Errorf("docker ps: %w", err)
	}
	return parseOrphanContainers(string(out)), nil
}

func parseOrphanContainers(out string) []orphanContainer {
	var list []orphanContainer
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.SplitN(line, "\t", 3)
		for len(f) < 3 {
			f = append(f, "")
		}
		list = append(list, orphanContainer{Name: strings.TrimSpace(f[0]), State: strings.TrimSpace(f[1]), WorkingDir: strings.TrimSpace(f[2])})
	}
	return list
}

// PlanOrphanRemoval lists what is left of project on this machine. It removes
// nothing. Call it after OrphanRemovalRefusal has answered "". A docker that
// cannot be asked about containers here yields a plan without them, and the
// volume removal that follows is refused by docker for any volume in use.
func PlanOrphanRemoval(project string, known map[string]bool) OrphanRemoval {
	var images []string
	ids := map[string]PruneImage{}
	for _, img := range labelledImages() {
		images = append(images, img.id+"\t"+img.project)
		ids[img.id] = PruneImage{ID: img.id, Name: img.name}
	}
	found, _ := containersLabelled("madock_" + project)
	return orphanRemovalPlan(project, found,
		dockerLines("volume", "ls"),
		dockerLines("network", "ls"),
		images, ids, known, configs.RegisteredScopesRead)
}

// orphanRemovalPlan keeps, of what docker listed, the orphans of project — by
// orphansOf, the rule project:orphans lists by, and nothing looser. Images
// arrive as "<id>\t<label>" and are looked up in ids. Containers arrive
// already filtered by label; only stopped ones are planned, and only for a
// project orphansOf would list at all.
func orphanRemovalPlan(project string, containers []orphanContainer, volumes, networks, images []string, ids map[string]PruneImage, known map[string]bool, scopes func(string) ([]string, bool)) OrphanRemoval {
	plan := OrphanRemoval{Project: project}
	if readRegistryKeys(known, scopes).takenBy(project) == "" {
		for _, c := range containers {
			if c.stopped() {
				plan.Containers = append(plan.Containers, c.Name)
			}
		}
	}
	for _, o := range orphansOf("volume", volumes, known, scopes) {
		if o.Project == project {
			plan.Volumes = append(plan.Volumes, o.Name)
		}
	}
	for _, o := range orphansOf("network", networks, known, scopes) {
		if o.Project == project {
			plan.Networks = append(plan.Networks, o.Name)
		}
	}
	for _, o := range orphansOf("image", images, known, scopes) {
		if o.Project == project {
			plan.Images = append(plan.Images, ids[o.Name])
		}
	}
	return plan
}

// RemoveOrphans removes a plan: stopped containers, then volumes, networks and
// images, each on its own, and says what docker refused. A refusal is reported,
// never forced — a container started since the plan was read is running, a
// volume a container took is in use, and that is the answer. When a container
// is refused nothing else is touched: its volumes are still its own.
func RemoveOrphans(plan OrphanRemoval) (removed int, refused []string) {
	for _, name := range plan.Containers {
		// No -f: docker refuses a container that runs, which is the second
		// check after the refusal, against one started in between.
		if out, err := exec.Command("docker", "rm", name).CombinedOutput(); err != nil {
			refused = append(refused, "container "+name+": "+lastLines(string(out), 1))
			continue
		}
		removed++
	}
	if len(refused) > 0 {
		return removed, refused
	}
	for _, name := range plan.Volumes {
		if out, err := exec.Command("docker", "volume", "rm", name).CombinedOutput(); err != nil {
			refused = append(refused, "volume "+name+": "+lastLines(string(out), 1))
			continue
		}
		removed++
	}
	for _, name := range plan.Networks {
		if out, err := exec.Command("docker", "network", "rm", name).CombinedOutput(); err != nil {
			refused = append(refused, "network "+name+": "+lastLines(string(out), 1))
			continue
		}
		removed++
	}
	gone, failed := RemoveImages(plan.Images)
	removed += gone
	for _, line := range failed {
		refused = append(refused, "image "+line)
	}
	return removed, refused
}
