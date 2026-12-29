package docker

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// baseImages lists the images a Dockerfile builds on. complete is false when a
// FROM cannot be pulled by its name as written: it takes the name from an ARG,
// or asks for a platform of its own.
//
// Stages of the same file and `scratch` are not images of a registry.
func baseImages(dockerfile string) (images []string, complete bool) {
	complete = true
	stages := map[string]bool{"scratch": true}
	for _, line := range strings.Split(dockerfile, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.EqualFold(fields[0], "FROM") {
			continue
		}
		image := fields[1]
		if strings.HasPrefix(image, "--") || strings.Contains(image, "$") {
			complete = false
		} else if !stages[strings.ToLower(image)] {
			images = append(images, image)
		}
		if n := len(fields); n >= 4 && strings.EqualFold(fields[n-2], "AS") {
			stages[strings.ToLower(fields[n-1])] = true
		}
	}

	return images, complete
}

// projectBaseImages is baseImages over every service a resolved compose config
// builds, each image once.
func projectBaseImages(configJSON []byte) (images []string, complete bool, err error) {
	var config struct {
		Services map[string]struct {
			Build *struct {
				Context    string `json:"context"`
				Dockerfile string `json:"dockerfile"`
			} `json:"build"`
		} `json:"services"`
	}
	if err := json.Unmarshal(configJSON, &config); err != nil {
		return nil, false, fmt.Errorf("reading the compose config: %w", err)
	}

	complete = true
	seen := map[string]bool{}
	for _, service := range config.Services {
		if service.Build == nil {
			continue
		}
		path := service.Build.Dockerfile
		if path == "" {
			path = "Dockerfile"
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(service.Build.Context, path)
		}
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			// An inline Dockerfile or a remote context: the build reads it, we cannot.
			complete = false
			continue
		}
		found, all := baseImages(string(content))
		complete = complete && all
		for _, image := range found {
			if !seen[image] {
				seen[image] = true
				images = append(images, image)
			}
		}
	}
	sort.Strings(images)

	return images, complete, nil
}
