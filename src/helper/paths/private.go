package paths

import (
	"fmt"
	"os"
	"runtime"
)

// A dump or a snapshot holds a whole database: customers, password hashes,
// sessions. Created with os.Create it gets the umask's mode, which on a usual
// server is 0644 in a directory anybody may enter.
const (
	privateFileMode = 0o600
	privateDirMode  = 0o700
)

// CreatePrivate is os.Create for a file only its owner may read. A file that
// exists is emptied and closed as well.
func CreatePrivate(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, privateFileMode)
	if err != nil {
		return nil, err
	}
	// The mode given to open applies to a new file alone.
	if info, err := f.Stat(); err == nil && isOpen(info) {
		warnOpen(path, f.Chmod(privateFileMode))
	}
	return f, nil
}

// MakePrivateDir is MakeDirsByPath for a directory only its owner may enter.
// One that exists is closed too, and with it whatever earlier versions left
// there with looser modes.
func MakePrivateDir(dir string) string {
	MakeDirsByPath(dir)
	if info, err := os.Stat(dir); err == nil && isOpen(info) {
		warnOpen(dir, os.Chmod(dir, privateDirMode))
	}
	return dir
}

// isOpen reports whether the group or anybody else has a permission. Windows
// has no such modes and reports every file as open.
func isOpen(info os.FileInfo) bool {
	return runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0
}

// warnOpen says that a path could not be closed, and goes on. The directory may
// belong to another account, or the file system may keep no modes, and a dump
// others can read is worth more than none. On stderr: --json owns stdout.
func warnOpen(path string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: other accounts of this machine may be able to read %s: %v\n", path, err)
	}
}
