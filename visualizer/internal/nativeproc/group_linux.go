package nativeproc

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

func groupAlive(pgid int) (bool, error) {
	processes, err := os.ReadDir("/proc")
	if err != nil {
		return false, err
	}
	group := strconv.Itoa(pgid)
	for _, process := range processes {
		pid, err := strconv.Atoi(process.Name())
		if err != nil {
			continue
		}
		if current, err := unix.Getpgid(pid); err != nil || current != pgid {
			continue
		}
		directory := filepath.Join("/proc", process.Name())
		fields, err := processStat(directory)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return false, err
		}
		if fields[2] != group {
			continue
		}
		if fields[0] != "Z" && fields[0] != "X" {
			return true, nil
		}
		// Linux may report a zombie thread-group leader even while other
		// threads in that process remain alive.
		threads, err := os.ReadDir(filepath.Join(directory, "task"))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return false, err
		}
		for _, thread := range threads {
			fields, err := processStat(filepath.Join(directory, "task", thread.Name()))
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return false, err
			}
			if fields[0] != "Z" && fields[0] != "X" {
				return true, nil
			}
		}
	}
	return false, nil
}

func processStat(directory string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(directory, "stat"))
	if err != nil {
		return nil, err
	}
	// /proc/[pid]/stat encloses the process name, which may contain spaces
	// and parentheses. State, parent PID, and group ID follow the last ')'.
	text := string(data)
	closing := strings.LastIndexByte(text, ')')
	if closing < 0 {
		return nil, ErrUncertain
	}
	fields := strings.Fields(text[closing+1:])
	if len(fields) < 3 {
		return nil, ErrUncertain
	}
	return fields, nil
}
