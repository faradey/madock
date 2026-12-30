package sqldump

import (
	"compress/gzip"
	"errors"
	"fmt"
	"os"
)

// Finish ends a dump written to path through f, and through gz when the dump is
// compressed here. It closes both and checks both, and removes the file when
// the dump or either close failed.
//
// The last block of a gzip stream is written by Close, and so is whatever the
// file still buffers. Both used to be deferred with their errors dropped: on a
// full disk that left a cut file behind and the command reported success.
func Finish(path string, f *os.File, gz *gzip.Writer, runErr error) error {
	var errs []error
	if runErr != nil {
		errs = append(errs, runErr)
	}
	if gz != nil {
		if err := gz.Close(); err != nil {
			errs = append(errs, fmt.Errorf("finish the gzip stream: %w", err))
		}
	}
	if err := f.Close(); err != nil {
		errs = append(errs, fmt.Errorf("close %s: %w", path, err))
	}
	if len(errs) == 0 {
		return nil
	}
	_ = os.Remove(path)
	return errors.Join(errs...)
}
