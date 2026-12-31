//go:build darwin || linux

package schedule

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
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

// lockDirectory waits up to five seconds for another change to finish. Both
// clients' hourly jobs start in the same minute and share this folder.
func lockDirectory(ctx context.Context, dir string) (func(), error) {
	file, err := openPath(dir, syscall.O_DIRECTORY)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		err := ctx.Err()
		if err == nil {
			err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		}
		if err == nil {
			return func() { _ = file.Close() }, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			file.Close()
			return nil, fmt.Errorf("lock scheduler directory %q: %w", dir, err)
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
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
