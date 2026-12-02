package paths

import (
	"os"
	"path/filepath"
)

// ProjectPaths provides path building for project-specific paths
type ProjectPaths struct {
	projectName string
}

// NewProjectPaths creates a new ProjectPaths instance
func NewProjectPaths(projectName string) *ProjectPaths {
	return &ProjectPaths{projectName: projectName}
}

// RuntimeDir returns the project runtime directory
// Example: /path/to/madock/aruntime/projects/myproject
func (p *ProjectPaths) RuntimeDir() string {
	return filepath.Join(GetExecDirPath(), "aruntime", "projects", p.projectName)
}

// DockerCompose returns the docker-compose.yml path
func (p *ProjectPaths) DockerCompose() string {
	return filepath.Join(p.RuntimeDir(), "docker-compose.yml")
}

// DockerComposeOverride returns the docker-compose.override.yml path
func (p *ProjectPaths) DockerComposeOverride() string {
	return filepath.Join(p.RuntimeDir(), "docker-compose.override.yml")
}

// DockerComposeSnapshot returns the docker-compose-snapshot.yml path
func (p *ProjectPaths) DockerComposeSnapshot() string {
	return filepath.Join(p.RuntimeDir(), "docker-compose-snapshot.yml")
}

// ComposerDir returns the project composer directory
func (p *ProjectPaths) ComposerDir() string {
	return filepath.Join(p.RuntimeDir(), "composer")
}

// SSHDir returns the project ssh directory
func (p *ProjectPaths) SSHDir() string {
	return filepath.Join(p.RuntimeDir(), "ssh")
}

// Global paths (not project-specific)

// RuntimeBase returns the aruntime base directory
func RuntimeBase() string {
	return filepath.Join(GetExecDirPath(), "aruntime")
}

// RuntimeProjects returns the aruntime/projects directory
func RuntimeProjects() string {
	return filepath.Join(RuntimeBase(), "projects")
}

// ProxyDockerCompose returns the proxy docker-compose.yml path
func ProxyDockerCompose() string {
	return filepath.Join(RuntimeBase(), "docker-compose.yml")
}

// CtxDir returns the aruntime/ctx directory
func CtxDir() string {
	return filepath.Join(RuntimeBase(), "ctx")
}

// ComposerDir returns the aruntime/.composer directory
func ComposerDir() string {
	return filepath.Join(RuntimeBase(), ".composer")
}

// CacheDir returns the cache directory
func CacheDir() string {
	return filepath.Join(GetExecDirPath(), "cache")
}

// CtxPath returns the project ctx directory
func (p *ProjectPaths) CtxDir() string {
	return filepath.Join(p.RuntimeDir(), "ctx")
}

// StoppedFile returns the stopped marker file path
func (p *ProjectPaths) StoppedFile() string {
	return filepath.Join(p.RuntimeDir(), "stopped")
}

// DownFile is the marker of a project its owner left down: `madock stop`
// writes it, so does `project:clone` (a clone ends with nothing running), and
// `madock start` and `rebuild` remove it.
//
// It is not StoppedFile. That one takes a project out of the shared proxy, and
// a project stopped with `madock stop` keeps its routing on purpose (see the
// proxy's render). What this one answers is the question a reboot asks —
// should this project come back up? — and nothing wrote an answer to it: the
// boot script brought every project up, a stopped template and a clone that
// was never started included (reported against madock Pro's service:install).
func (p *ProjectPaths) DownFile() string {
	return filepath.Join(p.RuntimeDir(), "down")
}

// MarkDown records that the project was left down on purpose.
func MarkDown(projectName string) error {
	pp := NewProjectPaths(projectName)
	if err := os.MkdirAll(pp.RuntimeDir(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(pp.DownFile(), nil, 0o644)
}

// ClearDown records that the project is meant to run. A marker that was not
// there is not an error.
func ClearDown(projectName string) error {
	if err := os.Remove(NewProjectPaths(projectName).DownFile()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
