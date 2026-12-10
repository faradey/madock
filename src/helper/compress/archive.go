// Package compress puts a project that is not being worked on away as one
// archive, and brings it back.
//
// `compress` archives the project directory into madock_compressed_project.zip
// and then deletes everything else in it; `uncompress` reverses that. The
// delete is the dangerous half, so it happens only once the archive is known
// to be whole.
//
// Until 4.7.6 it was not: every error on the way — the archive that could not
// be created, a file that could not be read, a write that failed on a full
// disk — was printed and stepped over, and the files were deleted all the
// same. What was restored had also lost its permissions (an executable came
// back as a plain file) and its symbolic links (a link to a file came back as
// a copy, a link to a directory not at all).
package compress

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/faradey/madock/v4/src/command"
	"github.com/faradey/madock/v4/src/helper/cli/fmtc"
	"github.com/faradey/madock/v4/src/helper/paths"
)

func init() {
	command.Register(&command.Definition{
		Aliases:  []string{"compress"},
		Handler:  Zip,
		Help:     "Archive the project directory into " + archiveName + " and delete the files it archived. Nothing is deleted unless the archive was written and read back whole",
		Category: "general",
	})
	command.Register(&command.Definition{
		Aliases:  []string{"uncompress"},
		Handler:  Unzip,
		Help:     "Restore the project directory from " + archiveName + " and remove the archive",
		Category: "general",
	})
}

const (
	archiveName = "madock_compressed_project.zip"
	// partName is what the archive is called while it is being written, so a
	// run that stops halfway never leaves something that looks like an archive.
	partName = archiveName + ".part"
)

// Zip is the `compress` command.
func Zip() {
	if err := compressDir(paths.GetRunDirPath()); err != nil {
		fmtc.ErrorLn(err.Error())
		fmtc.ToDoLn("Nothing was deleted.")
		os.Exit(1)
	}
	fmtc.SuccessLn("The project is in " + archiveName + "; madock uncompress brings it back")
}

// Unzip is the `uncompress` command.
func Unzip() {
	if err := uncompressDir(paths.GetRunDirPath()); err != nil {
		fmtc.ErrorLn(err.Error())
		fmtc.ToDoLn("The archive was kept.")
		os.Exit(1)
	}
	fmtc.SuccessLn("The project is restored and " + archiveName + " is removed")
}

// compressDir archives everything in base and then removes it, leaving the
// archive alone. An error means nothing was removed.
func compressDir(base string) error {
	base = filepath.Clean(base)
	archive := filepath.Join(base, archiveName)
	part := filepath.Join(base, partName)

	// An archive already here is a project put away earlier. Writing over it
	// would replace it with an archive of an empty directory.
	if _, err := os.Lstat(archive); err == nil {
		return fmt.Errorf("%s is already here: this project is compressed. madock uncompress restores it", archiveName)
	}

	entries, err := writeArchive(base, part)
	if err != nil {
		_ = os.Remove(part)
		return fmt.Errorf("the archive could not be written: %w", err)
	}

	// Read back before anything is deleted: the central directory is written
	// last, so an archive cut short does not open at all, and one that opens
	// names every entry it holds.
	held, err := countEntries(part)
	if err != nil {
		_ = os.Remove(part)
		return fmt.Errorf("the archive does not read back: %w", err)
	}
	if held != entries {
		_ = os.Remove(part)
		return fmt.Errorf("the archive holds %d entries of %d", held, entries)
	}

	if err := os.Rename(part, archive); err != nil {
		_ = os.Remove(part)
		return err
	}

	return removeAllBut(base, archiveName)
}

// writeArchive walks base into a zip at dest and returns how many entries it
// wrote. Any error stops it.
func writeArchive(base, dest string) (entries int, err error) {
	out, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return 0, err
	}
	w := zip.NewWriter(out)

	walkErr := filepath.WalkDir(base, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(base, path)
		if err != nil {
			return err
		}
		if rel == "." || rel == archiveName || rel == partName {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)
		header.Method = zip.Deflate

		switch {
		case info.Mode()&os.ModeSymlink != 0:
			// The link itself, not what it points at: its target is the
			// entry's content, which is how zip keeps one.
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			entry, err := w.CreateHeader(header)
			if err != nil {
				return err
			}
			if _, err := entry.Write([]byte(target)); err != nil {
				return err
			}
		case info.IsDir():
			header.Name += "/"
			header.Method = zip.Store
			if _, err := w.CreateHeader(header); err != nil {
				return err
			}
		case info.Mode().IsRegular():
			entry, err := w.CreateHeader(header)
			if err != nil {
				return err
			}
			in, err := os.Open(path)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(entry, in)
			closeErr := in.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
		default:
			// A socket, a device, a pipe: zip cannot hold it, and deleting it
			// after archiving nothing of it would lose it.
			return fmt.Errorf("%s is not a file, a directory or a link, and cannot be archived", rel)
		}
		entries++
		return nil
	})

	closeErr := w.Close()
	fileErr := out.Close()
	switch {
	case walkErr != nil:
		return 0, walkErr
	case closeErr != nil:
		return 0, closeErr
	case fileErr != nil:
		return 0, fileErr
	}
	return entries, nil
}

func countEntries(archive string) (int, error) {
	r, err := zip.OpenReader(archive)
	if err != nil {
		return 0, err
	}
	defer r.Close()
	return len(r.File), nil
}

// removeAllBut deletes everything directly in base except the one name.
func removeAllBut(base, keep string) error {
	entries, err := os.ReadDir(base)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() == keep {
			continue
		}
		if err := os.RemoveAll(filepath.Join(base, entry.Name())); err != nil {
			return fmt.Errorf("the archive is complete, but %s could not be removed: %w", entry.Name(), err)
		}
	}
	return nil
}

// uncompressDir restores base from its archive and removes the archive. An
// error means the archive is still there.
func uncompressDir(base string) error {
	base = filepath.Clean(base)
	archive := filepath.Join(base, archiveName)

	r, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer r.Close()

	// Links last, so no file of the archive is ever written through a link
	// the archive itself brought.
	var links []*zip.File
	// And directory modes after everything: a directory that was read-only
	// has to take its files first.
	type dirMode struct {
		path string
		perm os.FileMode
	}
	var dirs []dirMode
	for _, f := range r.File {
		dest, err := insideBase(base, f.Name)
		if err != nil {
			return err
		}
		mode := f.Mode()
		switch {
		case mode&os.ModeSymlink != 0:
			links = append(links, f)
		case mode.IsDir():
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return err
			}
			dirs = append(dirs, dirMode{dest, mode.Perm()})
		default:
			if err := extractFile(f, dest); err != nil {
				return err
			}
		}
	}
	for _, f := range links {
		dest, err := insideBase(base, f.Name)
		if err != nil {
			return err
		}
		if err := extractLink(f, dest); err != nil {
			return err
		}
	}
	// Deepest first, so a parent made read-only does not lock its children out.
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := os.Chmod(dirs[i].path, dirs[i].perm); err != nil {
			return err
		}
	}

	if err := r.Close(); err != nil {
		return err
	}
	return os.Remove(archive)
}

// insideBase is where an entry goes, refused when its name leads out of base.
func insideBase(base, name string) (string, error) {
	dest := filepath.Join(base, name)
	if !strings.HasPrefix(dest, base+string(os.PathSeparator)) {
		return "", fmt.Errorf("illegal file path in the archive: %s", name)
	}
	return dest, nil
}

func extractFile(f *zip.File, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	in, err := f.Open()
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	// OpenFile's mode passes through the umask; the archive's is the one meant.
	return os.Chmod(dest, f.Mode().Perm())
}

func extractLink(f *zip.File, dest string) error {
	in, err := f.Open()
	if err != nil {
		return err
	}
	target, err := io.ReadAll(in)
	in.Close()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	_ = os.Remove(dest)
	return os.Symlink(string(target), dest)
}
