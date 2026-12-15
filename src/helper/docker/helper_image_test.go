package docker

import (
	"errors"
	"strings"
	"testing"

	dockerassets "github.com/faradey/madock/v4/docker"
)

// helperDocker is a docker that holds the helper image or not, and builds it the
// way a given installation does.
type helperDocker struct {
	present bool
	buildx  bool // knows --load
	apart   bool // builds in a container of its own: no --load, no image
	fail    string

	asked, built []string
}

func (f *helperDocker) install(t *testing.T) {
	t.Helper()
	oldOut, oldBuild := dockerOut, dockerBuild
	t.Cleanup(func() { dockerOut, dockerBuild = oldOut, oldBuild })
	dockerOut = func(args ...string) (string, error) {
		f.asked = append(f.asked, strings.Join(args, " "))
		if !f.present {
			return "", errors.New("No such image")
		}
		return "sha256:1", nil
	}
	dockerBuild = func(dockerfile string, args ...string) (string, error) {
		f.built = append(f.built, strings.Join(args, " ")+" | "+dockerfile)
		load := strings.Contains(strings.Join(args, " "), "--load")
		switch {
		case load && !f.buildx:
			return "unknown flag: --load\n\nUsage:  docker build [OPTIONS] PATH", errors.New("exit status 125")
		case f.fail != "":
			return f.fail, errors.New("exit status 1")
		}
		f.present = load || !f.apart
		return "sha256:1", nil
	}
}

// The base must never be run or pulled by its own name: that is what makes
// every later FROM of it miss the build cache.
func TestTheHelperImageIsBuiltOnceUnderItsOwnName(t *testing.T) {
	f := &helperDocker{buildx: true}
	f.install(t)
	for range 2 {
		if got, err := HelperImage("ubuntu:26.04"); err != nil || got != "madock/helper:ubuntu-26.04" {
			t.Fatalf("got %q, %v", got, err)
		}
	}
	if len(f.built) != 1 || !strings.HasSuffix(f.built[0], "--tag madock/helper:ubuntu-26.04 - | FROM ubuntu:26.04\n") {
		t.Errorf("built %q", f.built)
	}
	for _, line := range f.asked {
		if !strings.HasPrefix(line, "image inspect ") {
			t.Errorf("docker %s: only a look at the helper image is needed", line)
		}
	}
}

// A builder in a container of its own reports success and leaves no image: the
// first version of this built one that nothing could run, and every snapshot
// failed on "pull access denied for madock/helper".
func TestTheHelperImageIsOnTheMachineWhateverBuildsIt(t *testing.T) {
	for name, f := range map[string]*helperDocker{
		"docker's own builder":   {buildx: true},
		"a builder in container": {buildx: true, apart: true},
		"no buildx":              {},
	} {
		f.install(t)
		if _, err := HelperImage("ubuntu:26.04"); err != nil || !f.present {
			t.Errorf("%s: image here %v, %v", name, f.present, err)
		}
	}
}

func TestAHelperImageThatCannotBeBuiltSaysWhy(t *testing.T) {
	f := &helperDocker{buildx: true, fail: "registry unreachable"}
	f.install(t)
	if _, err := HelperImage("ubuntu:26.04"); err == nil || !strings.Contains(err.Error(), "registry unreachable") {
		t.Errorf("got %v", err)
	}
	if len(f.built) != 1 {
		t.Errorf("a failed build was tried again: %q", f.built)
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
