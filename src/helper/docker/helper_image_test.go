package docker

import (
	"errors"
	"strings"
	"testing"

	dockerassets "github.com/faradey/madock/v4/docker"
)

// helperDocker records what HelperImage asks of docker.
func helperDocker(t *testing.T, present bool, buildErr error) (asked *[]string, built *[]string) {
	t.Helper()
	asked, built = &[]string{}, &[]string{}
	oldOut, oldBuild := dockerOut, buildHelperImage
	dockerOut = func(args ...string) (string, error) {
		*asked = append(*asked, strings.Join(args, " "))
		if !present {
			return "", errors.New("No such image")
		}
		return "sha256:1", nil
	}
	buildHelperImage = func(name, dockerfile string) error {
		*built = append(*built, name+" | "+dockerfile)
		return buildErr
	}
	t.Cleanup(func() { dockerOut, buildHelperImage = oldOut, oldBuild })
	return asked, built
}

// The base must never be run or pulled by its own name: that is what makes
// every later FROM of it miss the build cache.
func TestTheHelperImageIsBuiltOnceUnderItsOwnName(t *testing.T) {
	asked, built := helperDocker(t, false, nil)
	got, err := HelperImage("ubuntu:26.04")
	if err != nil || got != "madock/helper:ubuntu-26.04" {
		t.Fatalf("got %q, %v", got, err)
	}
	if len(*built) != 1 || (*built)[0] != "madock/helper:ubuntu-26.04 | FROM ubuntu:26.04\n" {
		t.Errorf("built %q", *built)
	}
	for _, line := range *asked {
		if !strings.HasPrefix(line, "image inspect ") {
			t.Errorf("docker %s: only a look at the helper image is needed", line)
		}
	}

	_, built = helperDocker(t, true, nil)
	if got, err := HelperImage("ubuntu:26.04"); err != nil || got != "madock/helper:ubuntu-26.04" {
		t.Fatalf("got %q, %v", got, err)
	}
	if len(*built) != 0 {
		t.Errorf("an image already here was built again: %q", *built)
	}
}

func TestAHelperImageThatCannotBeBuiltSaysWhy(t *testing.T) {
	helperDocker(t, false, errors.New("registry unreachable"))
	if _, err := HelperImage("ubuntu:26.04"); err == nil || !strings.Contains(err.Error(), "registry unreachable") {
		t.Errorf("got %v", err)
	}
}

func TestHelperImageNamesAreValidTags(t *testing.T) {
	for base, want := range map[string]string{
		"ubuntu:26.04":                       "madock/helper:ubuntu-26.04",
		"registry.example.com:5000/os:26.04": "madock/helper:registry.example.com-5000-os-26.04",
		":":                                  "",
		"ubuntu:":                            "",
		":26.04":                             "",
	} {
		if got := helperImageName(base); got != want {
			t.Errorf("%q: %q, want %q", base, got, want)
		}
	}
	if got := helperImageName(strings.Repeat("a", 200) + ":1"); len(got) > len("madock/helper:")+128 {
		t.Errorf("a tag of %d characters", len(got)-len("madock/helper:"))
	}
}

// The helper's compose file takes the image it is given. Without one — a person
// running the file by hand — it names the base, as it always did.
func TestTheSnapshotComposeTakesTheHelperImage(t *testing.T) {
	file, err := dockerassets.FS.ReadFile("general/docker-compose-snapshot.yml")
	if err != nil {
		t.Fatal(err)
	}
	if want := "image: ${" + helperImageEnv + ":-{{{.os.name}}}:{{{.os.version}}}}"; !strings.Contains(string(file), want) {
		t.Errorf("docker-compose-snapshot.yml does not say %q", want)
	}
}
