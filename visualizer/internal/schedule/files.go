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
)

type artifact struct {
	path, contents, target string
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
	unlock, err := lockDirectory(s.dir)
	if err != nil {
		return err
	}
	defer unlock()
	return fn()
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
			return err
		}
		info, err = os.Lstat(path)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() || !trustedDirectory(info) {
		return fmt.Errorf("unsafe scheduler directory at %q", path)
	}
	return nil
}

func (s *Scheduler) checkFiles() (map[string]bool, error) {
	present := make(map[string]bool, len(s.files))
	for _, file := range s.files {
		exists, err := file.check()
		if err != nil {
			return nil, err
		}
		if exists {
			if file.target != "" && !present[filepath.Join(filepath.Dir(file.path), file.target)] {
				return nil, fmt.Errorf("cleanup enrollment at %q has no matching timer", file.path)
			}
			present[file.path] = true
		}
	}
	return present, nil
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
		return false, err
	}
	collision := fmt.Errorf("unowned scheduler entry at %q", a.path)
	if a.target != "" {
		if info.Mode()&os.ModeSymlink == 0 {
			return false, collision
		}
		target, err := os.Readlink(a.path)
		if err != nil {
			return false, err
		}
		if target != a.target {
			return false, collision
		}
		return true, nil
	}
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
	if a.target != "" {
		return os.Symlink(a.target, a.path)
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

func removeArtifacts(files []artifact) error {
	for i := len(files) - 1; i >= 0; i-- {
		file := files[i]
		present, err := file.check()
		if err != nil {
			return err
		}
		if present {
			if err := os.Remove(file.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
	}
	return nil
}
