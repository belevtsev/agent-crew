package schedule

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

type artifact struct {
	path, contents string
}

func (s *Scheduler) withDirectory(ctx context.Context, create bool, missing, fn func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	err := secureDirectory(s.dir, create)
	if errors.Is(err, fs.ErrNotExist) && !create {
		if missing != nil {
			return missing()
		}
		return nil
	}
	if err != nil {
		return err
	}
	// Lock the existing directory itself. There is no per-job lock file to
	// replace or delete while another invocation has it open.
	unlock, err := lockDirectory(ctx, s.dir)
	if err != nil {
		return folderError(err)
	}
	defer unlock()
	return fn()
}

// folderError names the folder as the cause when this user has no access to it.
func folderError(err error) error {
	if errors.Is(err, fs.ErrPermission) && !errors.Is(err, ErrUnsafeFolder) {
		return fmt.Errorf("%w: %w", ErrUnsafeFolder, err)
	}
	return err
}

func secureDirectory(path string, create bool) error {
	if path == filepath.Dir(path) {
		return nil
	}
	if err := secureDirectory(filepath.Dir(path), create); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) && create {
		if err := os.Mkdir(path, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
			return folderError(err)
		}
		info, err = os.Lstat(path)
	}
	if err != nil {
		return folderError(err)
	}
	if !info.IsDir() || !trustedDirectory(info) {
		return fmt.Errorf("%w at %q", ErrUnsafeFolder, path)
	}
	return nil
}

func (a artifact) check() (bool, error) {
	if err := secureDirectory(filepath.Dir(a.path), false); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	info, err := os.Lstat(a.path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, folderError(err)
	}
	collision := fmt.Errorf("unowned scheduler entry at %q", a.path)
	if !info.Mode().IsRegular() || !trustedFile(info) {
		return false, collision
	}
	file, err := openNoFollow(a.path)
	if err != nil {
		return false, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return false, err
	}
	if !os.SameFile(info, opened) {
		return false, collision
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(len(a.contents))+1))
	if err != nil {
		return false, err
	}
	if !bytes.Equal(data, []byte(a.contents)) {
		return false, collision
	}
	return true, nil
}

func (a artifact) create() error {
	dir := filepath.Dir(a.path)
	if err := secureDirectory(dir, true); err != nil {
		return err
	}
	// Publish only complete files. Link fails if any entry already occupies
	// the final name. Both paths remain on the same filesystem.
	tmp, err := os.CreateTemp(dir, ".agent-crew-job-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.WriteString(a.contents)
	if writeErr == nil {
		writeErr = tmp.Sync()
	}
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	return os.Link(tmp.Name(), a.path)
}

func (a artifact) remove() error {
	present, err := a.check()
	if err != nil || !present {
		return err
	}
	err = os.Remove(a.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if errors.Is(err, syscall.EPERM) {
		// The file itself can be locked, so this is no evidence about the folder.
		return err
	}
	return folderError(err)
}
