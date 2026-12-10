package docker

import (
	"errors"
	"strings"
	"testing"
)

// noContainers is a docker where nothing carries any label.
func noContainers(string) ([]orphanContainer, error) { return nil, nil }

// allOurs is an installation that made every container it is asked about.
func allOurs(string) bool { return true }

// The refusals are what stands between a name typed on a server and
// `docker volume rm` of a live database, so each is tested on its own.
func TestOrphanRemovalRefusesARegisteredProject(t *testing.T) {
	known := map[string]bool{"ShopU": true}

	refusal := orphanRemovalRefusal("shopu", known, noScopes, noContainers, allOurs)
	if !strings.Contains(refusal, "ShopU") {
		t.Errorf("the Compose name of registered ShopU was not refused, or not named: %q", refusal)
	}
}

func TestOrphanRemovalRefusesARegisteredProjectsScope(t *testing.T) {
	known := map[string]bool{"Shop": true}
	scopes := func(name string) ([]string, bool) {
		if name == "Shop" {
			return []string{"Staging"}, true
		}
		return nil, true
	}

	refusal := orphanRemovalRefusal("shop-staging", known, scopes, noContainers, allOurs)
	if !strings.Contains(refusal, "Shop in scope Staging") {
		t.Errorf("shop-staging, Shop's scope Staging, was not refused as that: %q", refusal)
	}
}

// A project whose registry config does not parse has scopes nobody can name;
// its <key>-<anything> may be one of them.
func TestOrphanRemovalRefusesAScopeOfAnUnreadableProject(t *testing.T) {
	known := map[string]bool{"shop": true}
	scopes := func(string) ([]string, bool) { return nil, false }

	if refusal := orphanRemovalRefusal("shop-staging", known, scopes, noContainers, allOurs); refusal == "" {
		t.Error("shop-staging was allowed while shop's scopes cannot be read")
	}
	if refusal := orphanRemovalRefusal("shopx", known, scopes, noContainers, allOurs); refusal != "" {
		t.Errorf("shopx is not shop's and was refused: %q", refusal)
	}
}

// Anything but stopped is somebody's: running, paused, restarting, being
// removed. One such container among stopped ones refuses the whole removal.
func TestOrphanRemovalRefusesWhileAContainerRuns(t *testing.T) {
	for _, state := range []string{"running", "paused", "restarting", "removing", ""} {
		var asked string
		containers := func(label string) ([]orphanContainer, error) {
			asked = label
			return []orphanContainer{
				{Name: "madock_gone-db-1", State: "exited", WorkingDir: "/m/aruntime/projects/gone"},
				{Name: "madock_gone-php-1", State: state, WorkingDir: "/m/aruntime/projects/gone"},
			}, nil
		}

		refusal := orphanRemovalRefusal("gone", map[string]bool{}, noScopes, containers, allOurs)
		if !strings.Contains(refusal, "madock_gone-php-1") {
			t.Errorf("a %q container under madock_gone did not stop the removal: %q", state, refusal)
		}
		if asked != "madock_gone" {
			t.Errorf("asked docker for containers of %q, want madock_gone", asked)
		}
	}
}

// A run killed after its registry entry was removed leaves exactly this:
// stopped containers this installation made, and nothing registered.
func TestOrphanRemovalAllowsStoppedContainersMadeHere(t *testing.T) {
	containers := func(string) ([]orphanContainer, error) {
		return []orphanContainer{
			{Name: "madock_gone-php-1", State: "exited", WorkingDir: "/m/aruntime/projects/gone"},
			{Name: "madock_gone-db-1", State: "created", WorkingDir: "/m/aruntime/projects/gone"},
			{Name: "madock_gone-nginx-1", State: "dead", WorkingDir: "/m/aruntime/projects/gone"},
		}, nil
	}

	if refusal := orphanRemovalRefusal("gone", map[string]bool{}, noScopes, containers, allOurs); refusal != "" {
		t.Errorf("stopped containers of a forgotten project refused the removal: %q", refusal)
	}
}

// Another installation on the same docker has its own registry; a project it
// knows looks forgotten from here, and its stopped containers hold its data.
func TestOrphanRemovalRefusesStoppedContainersOfAnotherInstallation(t *testing.T) {
	ours := func(dir string) bool { return underDir(dir, "/m/aruntime/projects") }
	for _, dir := range []string{"/other/aruntime/projects/gone", "/m/aruntime/projects", "/m/aruntime/projects/../../x", ""} {
		containers := func(string) ([]orphanContainer, error) {
			return []orphanContainer{
				{Name: "madock_gone-php-1", State: "exited", WorkingDir: "/m/aruntime/projects/gone"},
				{Name: "madock_gone-db-1", State: "exited", WorkingDir: dir},
			}, nil
		}

		refusal := orphanRemovalRefusal("gone", map[string]bool{}, noScopes, containers, ours)
		if !strings.Contains(refusal, "madock_gone-db-1") {
			t.Errorf("a stopped container made from %q was not refused, or not named: %q", dir, refusal)
		}
	}
}

func TestUnderDir(t *testing.T) {
	cases := map[string]bool{
		"/m/aruntime/projects/gone":          true,
		"/m/aruntime/projects/gone/sub":      true,
		"/m/aruntime/projects":               false,
		"/m/aruntime/projects-x/gone":        false,
		"/m/aruntime/projects/../other/gone": false,
		"/other/aruntime/projects/gone":      false,
		"":                                   false,
		"relative/gone":                      false,
	}
	for dir, want := range cases {
		if got := underDir(dir, "/m/aruntime/projects"); got != want {
			t.Errorf("underDir(%q) = %v, want %v", dir, got, want)
		}
	}
}

func TestParseOrphanContainers(t *testing.T) {
	got := parseOrphanContainers("madock_gone-php-1\texited\t/m/aruntime/projects/gone\nmadock_gone-db-1\trunning\t\n\n")
	want := []orphanContainer{
		{Name: "madock_gone-php-1", State: "exited", WorkingDir: "/m/aruntime/projects/gone"},
		{Name: "madock_gone-db-1", State: "running"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

// Not knowing is not "none": a volume is not deleted on a guess.
func TestOrphanRemovalRefusesWhenDockerCannotBeAsked(t *testing.T) {
	containers := func(string) ([]orphanContainer, error) { return nil, errors.New("Cannot connect to the Docker daemon") }

	if refusal := orphanRemovalRefusal("gone", map[string]bool{}, noScopes, containers, allOurs); refusal == "" {
		t.Error("the removal was allowed with docker unreachable")
	}
}

// Compose would turn `Shop,V2` into shopv2, a project nobody typed.
func TestOrphanRemovalRefusesANameNotAsPrinted(t *testing.T) {
	for _, name := range []string{"", "Gone", "go,ne", "gone project"} {
		if refusal := orphanRemovalRefusal(name, map[string]bool{}, noScopes, noContainers, allOurs); refusal == "" {
			t.Errorf("%q was allowed", name)
		}
	}
}

func TestOrphanRemovalAllowsAForgottenProject(t *testing.T) {
	known := map[string]bool{"live": true}

	if refusal := orphanRemovalRefusal("gone", known, noScopes, noContainers, allOurs); refusal != "" {
		t.Errorf("a forgotten project with nothing running was refused: %q", refusal)
	}
}

// The plan keeps exactly one project's leftovers, and goes by the rule the
// list goes by: with the refusals out of the way, a registered name still
// yields nothing to remove.
func TestOrphanRemovalPlanTakesOneProjectOnly(t *testing.T) {
	known := map[string]bool{"live": true}
	volumes := []string{
		"madock_gone_dbdata\tmadock_gone",
		"madock_gone-x_dbdata\tmadock_gone-x",
		"madock_live_dbdata\tmadock_live",
		"stranger_data\tstranger",
	}
	networks := []string{"madock_gone_default\tmadock_gone"}
	images := []string{"aaa\tmadock_gone", "bbb\tmadock_live"}
	ids := map[string]PruneImage{"aaa": {ID: "aaa", Name: "madock_gone-php"}, "bbb": {ID: "bbb", Name: "madock_live-php"}}

	plan := orphanRemovalPlan("gone", nil, volumes, networks, images, ids, known, noScopes)
	if len(plan.Volumes) != 1 || plan.Volumes[0] != "madock_gone_dbdata" {
		t.Errorf("volumes = %v, want only madock_gone_dbdata", plan.Volumes)
	}
	if len(plan.Networks) != 1 || plan.Networks[0] != "madock_gone_default" {
		t.Errorf("networks = %v", plan.Networks)
	}
	if len(plan.Images) != 1 || plan.Images[0].ID != "aaa" {
		t.Errorf("images = %+v, want only aaa", plan.Images)
	}

	if live := orphanRemovalPlan("live", nil, volumes, networks, images, ids, known, noScopes); !live.Empty() {
		t.Errorf("a registered project's resources were planned for removal: %+v", live)
	}
}

// Containers are planned stopped ones only, and never for a registered name:
// the plan goes by the registry even if the refusal were taken out.
func TestOrphanRemovalPlanTakesStoppedContainersOfAForgottenProject(t *testing.T) {
	known := map[string]bool{"live": true}
	containers := []orphanContainer{
		{Name: "madock_gone-php-1", State: "exited"},
		{Name: "madock_gone-db-1", State: "running"},
	}

	plan := orphanRemovalPlan("gone", containers, nil, nil, nil, nil, known, noScopes)
	if len(plan.Containers) != 1 || plan.Containers[0] != "madock_gone-php-1" {
		t.Errorf("containers = %v, want only the stopped madock_gone-php-1", plan.Containers)
	}
	if plan.Empty() {
		t.Error("a plan holding a container reported itself empty")
	}

	if live := orphanRemovalPlan("live", containers, nil, nil, nil, nil, known, noScopes); !live.Empty() {
		t.Errorf("a registered project's containers were planned for removal: %+v", live)
	}
}
