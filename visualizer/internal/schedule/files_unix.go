//go:build darwin || linux

package schedule

import (
	"fmt"
	"os"
	"syscall"
)

func openNoFollow(path string) (*os.File, error) {
	return openPath(path, syscall.O_NONBLOCK)
}

func openPath(path string, flags int) (*os.File, error) {
	fd, err := syscall.Open(path, flags|syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(fd), path), nil
}

func lockDirectory(dir string) (func(), error) {
	file, err := openPath(dir, syscall.O_DIRECTORY)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, fmt.Errorf("lock scheduler directory %q: %w", dir, err)
	}
	return func() { _ = file.Close() }, nil
}

func trustedDirectory(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && (stat.Uid == 0 || stat.Uid == uint32(os.Geteuid())) &&
		(info.Mode().Perm()&0o022 == 0 || info.Mode()&os.ModeSticky != 0)
}

func trustedFile(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == uint32(os.Geteuid()) && info.Mode().Perm()&0o022 == 0
}
