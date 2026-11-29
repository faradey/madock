package project

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/faradey/madock/v4/src/helper/paths"
)

// FileMount is one generated file as a container sees it.
type FileMount struct {
	// Source is the file on the host, under the project's ctx/.
	Source string
	// Target is where the container reads it.
	Target string
	// ReadOnly is a mount the container cannot write to.
	ReadOnly bool
}

// GeneratedFileMounts lists the files MakeConf generated that the resolved
// compose config bind-mounts into service, a mounted directory expanded to the
// files in it. A service the config does not declare has none.
func GeneratedFileMounts(projectName, service string) ([]FileMount, error) {
	data, err := composeConfigJSON(projectName)
	if err != nil {
		return nil, err
	}
	pp := paths.NewProjectPaths(projectName)
	return generatedFileMounts(data, pp.RuntimeDir(), service)
}

func generatedFileMounts(configJSON []byte, runtimeDir, service string) ([]FileMount, error) {
	var config struct {
		Services map[string]struct {
			Volumes []struct {
				Type     string `json:"type"`
				Source   string `json:"source"`
				Target   string `json:"target"`
				ReadOnly bool   `json:"read_only"`
			} `json:"volumes"`
		} `json:"services"`
	}
	if err := json.Unmarshal(configJSON, &config); err != nil {
		return nil, err
	}

	var out []FileMount
	for _, v := range config.Services[service].Volumes {
		if v.Type != "bind" {
			continue
		}
		source, ok := generatedSource(v.Source, runtimeDir)
		if !ok {
			continue
		}
		info, err := os.Stat(source)
		if err != nil {
			// Nothing on the host to compare with; compose would have
			// refused to start the container over a missing file anyway.
			continue
		}
		if !info.IsDir() {
			out = append(out, FileMount{Source: source, Target: v.Target, ReadOnly: v.ReadOnly})
			continue
		}
		err = filepath.WalkDir(source, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(source, p)
			if err != nil {
				return err
			}
			out = append(out, FileMount{Source: p, Target: path.Join(v.Target, filepath.ToSlash(rel)), ReadOnly: v.ReadOnly})
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Target < out[j].Target })
	return out, nil
}

// generatedSource resolves a bind source and reports whether it is something
// MakeConf generated: the runtime's ctx/ or a path under it.
//
// `docker compose config` writes bind sources absolute; a relative one is
// relative to the compose file, which lives in the runtime directory. Left
// relative it would match nothing and a mounted file would silently drop out.
func generatedSource(source, runtimeDir string) (string, bool) {
	if !filepath.IsAbs(source) {
		source = filepath.Join(runtimeDir, source)
	}
	source = filepath.Clean(source)
	ctxDir := filepath.Clean(filepath.Join(runtimeDir, "ctx"))
	if source != ctxDir && !strings.HasPrefix(source, ctxDir+string(filepath.Separator)) {
		return source, false
	}
	return source, true
}
