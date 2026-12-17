package docker

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/faradey/madock/v4/src/helper/configs/aruntime/project"
	"github.com/faradey/madock/v4/src/helper/paths"
)

// The files madock generates reach the containers through bind mounts, and on a
// Mac running OrbStack a container does not always see a rewrite in time.
// Measured 2026-11-29 with OrbStack 2.2.5 on the shared proxy: right after
// madock rewrote proxy.conf in place the container saw the old version for about
// a second every time, and now and then kept the old size for minutes — once
// over two and a half, through a `touch` and a smaller rewrite. nginx reads its
// configuration up to the size it is told, so a reload in that state parsed a
// file cut short or one with an old tail.
//
// The mounts stay as they are. Before a process re-reads its files, the
// container's view is compared with the host's, size and content both — the
// content alone was seen to be new while the size was still old — and only a
// file that differs is written into the container, through the mount, by a
// process inside it. That process wrote the bytes, so its kernel knows their
// size; the host receives the same bytes madock already wrote there.

// containerRun runs a command in a container, with stdin when given, and
// returns what it printed.
type containerRun func(stdin []byte, args ...string) ([]byte, error)

// viewScript prints "<size> <sha256>" for each file it is given, one line each,
// in order; a file it cannot read prints "- -".
const viewScript = `for f; do s=$(stat -c %s "$f" 2>/dev/null) && h=$(sha256sum "$f" 2>/dev/null) && echo "$s ${h%% *}" || echo "- -"; done`

// fileView is what one side holds: the size and the SHA-256 of the content.
type fileView struct {
	size int64
	hash string
}

// InsideWrite is a file that was written into the container from inside because
// the container saw another version of it, with what tells the usual lag of a
// second or two from a view that is stuck: how long the host had held the file.
type InsideWrite struct {
	Target   string
	seen     fileView
	want     fileView
	age      time.Duration // since the host's last write, when the container was asked
	ageKnown bool
}

func (w InsideWrite) String() string {
	var was string
	switch {
	case w.seen.size < 0:
		was = "unreadable in the container"
	case w.seen.hash == w.want.hash:
		was = "new content with the old size"
	default:
		was = "old content"
	}
	size := strconv.FormatInt(w.seen.size, 10)
	if w.seen.size < 0 {
		size = "?"
	}
	age := "unknown time"
	if w.ageKnown {
		age = w.age.Round(100 * time.Millisecond).String()
	}
	return fmt.Sprintf("%s (%s, size %s -> %d, %s after the host's write)", w.Target, was, size, w.want.size, age)
}

func describeWrites(written []InsideWrite) string {
	parts := make([]string, len(written))
	for i, w := range written {
		parts[i] = w.String()
	}
	return strings.Join(parts, ", ")
}

func hostView(data []byte) fileView {
	sum := sha256.Sum256(data)
	return fileView{size: int64(len(data)), hash: hex.EncodeToString(sum[:])}
}

// errCannotCompare is a container that cannot report its view of the files: a
// minimal image without sh, stat or sha256sum. Callers note it and go on as
// before this check existed; it is not a reason to stop a reload or a restart.
var errCannotCompare = errors.New("the container cannot report its view of the files (it needs sh, stat and sha256sum)")

// containerViews asks the container for every target in one call. ok is false
// when the answer cannot be read — no sh, no stat, no sha256sum in the image.
func containerViews(run containerRun, targets []string) (views []fileView, ok bool) {
	out, err := run(nil, append([]string{"sh", "-c", viewScript, "sh"}, targets...)...)
	if err != nil {
		return nil, false
	}
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) != len(targets) {
		return nil, false
	}
	views = make([]fileView, len(targets))
	for i, line := range lines {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, false
		}
		size, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			views[i] = fileView{size: -1}
			continue
		}
		views[i] = fileView{size: size, hash: fields[1]}
	}
	return views, true
}

// writeInside replaces the content of target with data from a process in the
// container, through the mount, without unlinking it: a file mounted on its
// own cannot be removed, which is what `docker cp` would try.
func writeInside(run containerRun, target string, data []byte) error {
	_, err := run(data, "sh", "-c", `cat > "$1"`, "sh", target)
	return err
}

// syncMounts makes the container see every mount's source as the host holds
// it. It returns the files it wrote. A read-only mount cannot be written from
// inside; one that still differs after readOnlyWait is an error naming it.
func syncMounts(run containerRun, mounts []project.FileMount, readOnlyWait time.Duration) ([]InsideWrite, error) {
	if len(mounts) == 0 {
		return nil, nil
	}
	want := make([]fileView, len(mounts))
	data := make([][]byte, len(mounts))
	targets := make([]string, len(mounts))
	modified := make([]time.Time, len(mounts))
	for i, m := range mounts {
		b, err := os.ReadFile(m.Source)
		if err != nil {
			return nil, err
		}
		data[i], want[i], targets[i] = b, hostView(b), m.Target
		// Taken now: writing from inside moves the host file's time as well.
		if info, err := os.Stat(m.Source); err == nil {
			modified[i] = info.ModTime()
		}
	}

	asked := time.Now()
	seen, ok := containerViews(run, targets)
	if !ok {
		// Without sh, stat and sha256sum there is nothing to compare with and
		// nothing to write with either; the container is left as it always was.
		return nil, errCannotCompare
	}
	var written []InsideWrite
	var writtenIdx, waitIdx []int
	for i, m := range mounts {
		if seen[i] == want[i] {
			continue
		}
		if m.ReadOnly {
			waitIdx = append(waitIdx, i)
			continue
		}
		if err := writeInside(run, m.Target, data[i]); err != nil {
			return written, fmt.Errorf("writing %s into the container: %w", m.Target, err)
		}
		written = append(written, InsideWrite{
			Target: m.Target, seen: seen[i], want: want[i],
			age: asked.Sub(modified[i]), ageKnown: !modified[i].IsZero(),
		})
		writtenIdx = append(writtenIdx, i)
	}

	if len(written) > 0 {
		if bad := stillDifferent(run, targets, want, writtenIdx); len(bad) > 0 {
			return written, fmt.Errorf("the container still sees a different %s after it was written from inside", strings.Join(bad, ", "))
		}
	}

	// A read-only file can only be waited for: the usual lag is a second or two.
	deadline := time.Now().Add(readOnlyWait)
	for len(waitIdx) > 0 {
		bad := stillDifferent(run, targets, want, waitIdx)
		if len(bad) == 0 {
			break
		}
		if time.Now().After(deadline) {
			return written, fmt.Errorf("the container still sees an older %s, mounted read-only so it cannot be written from inside; recreating the container makes it read the file again", strings.Join(bad, ", "))
		}
		time.Sleep(500 * time.Millisecond)
		waitIdx = indexesOf(targets, bad)
	}
	return written, nil
}

// stillDifferent reads the container's view of the files at idx again and
// returns the targets that still differ from the host, all of them when the
// view cannot be read.
func stillDifferent(run containerRun, targets []string, want []fileView, idx []int) []string {
	sub := make([]string, len(idx))
	for j, i := range idx {
		sub[j] = targets[i]
	}
	seen, ok := containerViews(run, sub)
	var bad []string
	for j, i := range idx {
		if !ok || seen[j] != want[i] {
			bad = append(bad, targets[i])
		}
	}
	return bad
}

func indexesOf(targets, names []string) []int {
	var idx []int
	for i, t := range targets {
		for _, n := range names {
			if t == n {
				idx = append(idx, i)
			}
		}
	}
	return idx
}

// execRun runs a command through `docker <prefix...> <args...>`, stdin attached
// when given.
func execRun(prefix ...string) containerRun {
	return func(stdin []byte, args ...string) ([]byte, error) {
		cmd := exec.Command("docker", append(append([]string{}, prefix...), args...)...)
		if stdin != nil {
			cmd.Stdin = bytes.NewReader(stdin)
		}
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil && stderr.Len() > 0 {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
		}
		return out, err
	}
}

// readOnlyWait is how long a read-only file that differs is waited for.
const readOnlyWait = 10 * time.Second

// SyncProxyFiles makes the running proxy see proxy.conf and the certificate
// files it names as madock wrote them, and returns the files it wrote.
func SyncProxyFiles() ([]InsideWrite, error) {
	ctx := paths.CtxDir()
	mounts := []project.FileMount{{Source: ctx + "/proxy.conf", Target: "/etc/nginx/nginx.conf"}}
	for _, name := range []string{"fullchain.crt", "madock.local.key", "options-ssl-nginx.conf"} {
		if paths.IsFileExist(ctx + "/" + name) {
			mounts = append(mounts, project.FileMount{Source: ctx + "/" + name, Target: "/sslcert/" + name})
		}
	}
	// `docker exec -i` by the container's id, the same way as for a project's
	// services: that is the path whose stdin was seen to reach the container.
	out, err := exec.Command("docker", "compose", "-f", paths.ProxyDockerCompose(), "ps", "-q", "nginx").Output()
	id := strings.TrimSpace(string(out))
	if err != nil {
		return nil, fmt.Errorf("the proxy container is not running (%v)", err)
	}
	if id == "" {
		return nil, fmt.Errorf("the proxy container is not running")
	}
	return syncMounts(execRun("exec", "-i", id), mounts, readOnlyWait)
}

// SyncServiceFiles makes a running service of the project see every generated
// file mounted into it as madock wrote it, and returns the files it wrote.
func SyncServiceFiles(projectName, service, container string) ([]InsideWrite, error) {
	mounts, err := project.GeneratedFileMounts(projectName, service)
	if err != nil {
		return nil, err
	}
	return syncMounts(execRun("exec", "-i", container), mounts, readOnlyWait)
}
