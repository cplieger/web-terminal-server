package main

import "golang.org/x/sys/unix"

// searchErrno returns the errno that denies this process search on dir, or
// nil. Stat needs no permission on dir itself, so a mode-000 WORK_DIR passes
// it; resolving "." under an O_PATH descriptor needs search, as the terminal's
// chdir does, and never lengthens dir past PATH_MAX as dir+"/." would.
func searchErrno(dir string) error {
	fd, err := unix.Open(dir, unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer func() { _ = unix.Close(fd) }()
	var st unix.Stat_t
	return unix.Fstatat(fd, ".", &st, 0)
}
