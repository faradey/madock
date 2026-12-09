package clone

import (
	"io"
	"os"
	"path/filepath"

	"github.com/faradey/madock/v4/src/helper/configs"
	"github.com/faradey/madock/v4/src/helper/paths"
)

// copyRegistry copies a project's registry directory to the clone's, each file
// with the permissions the source has. The directory holds secrets besides the
// configuration, so a file only its owner may read must stay that way: creating
// the copy with the process umask would open it to others.
//
// The configuration itself is also held to ConfigFilePermissions, so a source
// that is looser than madock would write it does not hand that on to the clone.
func copyRegistry(from, to string) error {
	for _, file := range paths.GetFilesRecursively(from) {
		rel, err := filepath.Rel(from, file)
		if err != nil {
			return err
		}
		info, err := os.Stat(file)
		if err != nil {
			return err
		}
		mode := info.Mode().Perm()
		if rel == "config.xml" {
			mode &= configs.ConfigFilePermissions
		}
		dest := filepath.Join(to, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := copyWithMode(file, dest, mode); err != nil {
			return err
		}
	}
	return nil
}

// copyWithMode sets the mode before the content goes in, so the copy is never
// readable by more than it will end up being.
func copyWithMode(from, to string, mode os.FileMode) (err error) {
	source, err := os.Open(from)
	if err != nil {
		return err
	}
	defer source.Close()

	target, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := target.Close(); err == nil {
			err = closeErr
		}
	}()
	// OpenFile applies the umask to a new file and leaves an existing one alone.
	if err = target.Chmod(mode); err != nil {
		return err
	}

	_, err = io.Copy(target, source)
	return err
}
