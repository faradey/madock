package docker

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBaseImagesAreReadFromTheDockerfile(t *testing.T) {
	cases := []struct {
		name       string
		dockerfile string
		images     string
		complete   bool
	}{
		{"one image", "# FROM nothing:1\nFROM ubuntu:22.04\nRUN echo FROM x\n", "ubuntu:22.04", true},
		{"a stage is not an image", "from golang:1.25 as Build\nFROM build AS test\nFROM alpine:3\nCOPY --from=build /a /a\n", "golang:1.25,alpine:3", true},
		{"scratch is not an image", "FROM scratch\n", "", true},
		{"a name from an ARG", "ARG BASE=php:8.5\nFROM ${BASE}\nFROM alpine:3\n", "alpine:3", false},
		{"a platform of its own", "FROM --platform=linux/amd64 alpine:3\n", "", false},
	}

	for _, c := range cases {
		images, complete := baseImages(c.dockerfile)
		if got := strings.Join(images, ","); got != c.images || complete != c.complete {
			t.Errorf("%s: got %q complete=%v, want %q complete=%v", c.name, got, complete, c.images, c.complete)
		}
	}
}

// composeConfig is a resolved config with two services on php.Dockerfile, one
// on db.Dockerfile and one that is only pulled.
func composeConfig(t *testing.T, php string) []byte {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{"php.Dockerfile": php, "db.Dockerfile": "FROM mariadb:12\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	build := func(file string) map[string]any {
		return map[string]any{"build": map[string]string{"context": dir, "dockerfile": file}}
	}
	config, err := json.Marshal(map[string]any{"services": map[string]any{
		"php": build("php.Dockerfile"), "worker": build("php.Dockerfile"), "db": build("db.Dockerfile"),
		"valkeydb": map[string]string{"image": "valkey/valkey:8"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return config
}

// With --pull the build takes the base from the registry, the `up --build`
// after it takes the machine's older copy, and every old layer is still cached
// under that one: the containers kept PHP 8.5.13 on 2026-12-28.
func TestTheBaseImagesArePulledBeforeABuildWithoutCache(t *testing.T) {
	var steps []string
	run := func(args []string) error { steps = append(steps, strings.Join(args, " ")); return nil }

	err := buildWithoutCache([]string{"compose"}, composeConfig(t, "FROM ubuntu:22.04\n"), false, run,
		func(msg string) { t.Errorf("unexpected warning: %s", msg) })
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(steps, "; "), "pull mariadb:12; pull ubuntu:22.04; compose build --no-cache"; got != want {
		t.Errorf("ran %q, want %q", got, want)
	}
}

func TestABaseImageThatCannotBeReadIsSaid(t *testing.T) {
	var steps []string
	warned := false

	err := buildWithoutCache([]string{"compose"}, composeConfig(t, "ARG B=php:8\nFROM $B\n"), true,
		func(args []string) error { steps = append(steps, strings.Join(args, " ")); return nil },
		func(string) { warned = true })
	if err != nil {
		t.Fatal(err)
	}
	if !warned {
		t.Error("the containers may get old layers, and nothing said so")
	}
	if got, want := strings.Join(steps, "; "), "pull --quiet mariadb:12; compose build --no-cache --pull --quiet"; got != want {
		t.Errorf("ran %q, want %q", got, want)
	}
}

func TestABaseImageThatCannotBePulledStopsTheBuild(t *testing.T) {
	calls := 0
	err := buildWithoutCache([]string{"compose"}, composeConfig(t, "FROM ubuntu:22.04\n"), false,
		func([]string) error { calls++; return errors.New("503") }, func(string) {})
	if err == nil || !strings.Contains(err.Error(), "mariadb:12") || calls != 1 {
		t.Errorf("err=%v after %d calls, want the image named after the first", err, calls)
	}
}
