//go:build !linux

package main

import (
	"errors"
	"os"
)

// searchErrno returns the errno that denies this process search on dir, or
// nil. Stat needs no permission on dir itself; resolving dir/. needs search, as
// the terminal's chdir does.
func searchErrno(dir string) error {
	//nolint:gocritic // preferFilepathJoin: Join cleans the "." away, and resolving it is the search check.
	_, err := os.Stat(dir + string(os.PathSeparator) + ".")
	return errors.Unwrap(err)
}
