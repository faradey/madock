package docker

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// helperImageEnv names the snapshot helper's image to
// docker/general/docker-compose-snapshot.yml.
const helperImageEnv = "MADOCK_HELPER_IMAGE"

// HelperImage is an image with the contents of base ("ubuntu:26.04") under a
// name of madock's own, for a container that only runs tar or cp. It is built
// once and then found on the machine.
//
// Running base itself pulls it, and that rebuilds every PHP image on the
// machine. In docker's classic image store (overlay2, zfs, btrfs — every engine
// upgraded from before 29) a FROM whose image is not there by name is resolved
// at the registry, to a digest, and one that is there is taken from the
// machine, without it. The two are different cache keys. The first snapshot
// pulled the base after the project had been built without it, and the first
// clone then ran every step again. Measured 2026-12-15 on docker 29.10.1 with
// overlay2 and the Magento image: 30 steps and 4m14s, against 25 s for the
// second clone. The containerd store keeps the digest and is not affected.
//
// A build reads base without giving it a name here, so what a FROM resolves to
// stays what it was.
func HelperImage(base string) (string, error) {
	base = strings.TrimSpace(base)
	name := helperImageName(base)
	if name == "" {
		return "", fmt.Errorf("%q names no image for the helper container", base)
	}
	if _, err := dockerOut("image", "inspect", "--format", "{{.Id}}", name); err == nil {
		return name, nil
	}
	if err := buildHelperImage(name, "FROM "+base+"\n"); err != nil {
		return "", fmt.Errorf("the helper image %s from %s: %w", name, base, err)
	}
	if _, err := dockerOut("image", "inspect", "--format", "{{.Id}}", name); err != nil {
		return "", fmt.Errorf("the helper image %s was built from %s and is not on this machine: %w", name, base, err)
	}
	return name, nil
}

var notInATag = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

// helperImageName puts the whole of base into the tag: a registry's host and
// port are not valid in the middle of a repository name.
func helperImageName(base string) string {
	tag := strings.Trim(notInATag.ReplaceAllString(base, "-"), "-.")
	if tag == "" || strings.HasPrefix(base, ":") || strings.HasSuffix(base, ":") {
		return ""
	}
	if len(tag) > 128 {
		tag = strings.TrimLeft(tag[len(tag)-128:], "-.")
	}
	return "madock/helper:" + tag
}

// buildHelperImage builds name from a Dockerfile on stdin, with no context.
//
// --load, because a builder that runs in a container of its own (the
// docker-container driver, which many CI setups and multi-platform builds
// select) keeps its result to itself otherwise: the build succeeds, and there
// is no image. A docker with no buildx does not know the flag and needs none.
func buildHelperImage(name, dockerfile string) error {
	out, err := dockerBuild(dockerfile, "--load", "--quiet", "--tag", name, "-")
	if err != nil && strings.Contains(out, "unknown flag: --load") {
		out, err = dockerBuild(dockerfile, "--quiet", "--tag", name, "-")
	}
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(out))
	}
	return nil
}

// dockerBuild runs `docker build` with the Dockerfile on stdin and returns what
// it printed; replaced in tests.
var dockerBuild = func(dockerfile string, args ...string) (string, error) {
	cmd := exec.Command("docker", append([]string{"build"}, args...)...)
	cmd.Stdin = strings.NewReader(dockerfile)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.String(), err
}
