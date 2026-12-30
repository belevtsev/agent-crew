package nativeproc

import "golang.org/x/sys/unix"

func groupAlive(pgid int) (bool, error) {
	processes, err := unix.SysctlKinfoProcSlice("kern.proc.pgrp", pgid)
	if err != nil {
		return false, err
	}
	// XNU sys/proc.h defines SZOMB as 5. An exited, unreaped supervisor
	// reserves the process-group ID without being able to execute writes.
	const zombie = 5
	for _, process := range processes {
		if process.Proc.P_stat != zombie {
			return true, nil
		}
	}
	return false, nil
}
