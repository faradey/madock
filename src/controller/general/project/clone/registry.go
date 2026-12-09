package clone

import (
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
		if err := paths.CopyWithMode(file, dest, mode); err != nil {
			return err
		}
	}
	return nil
}
