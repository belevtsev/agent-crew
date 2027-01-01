//go:build !darwin

package office

import "syscall"

// Only macOS builds ship. Tests on other systems compare the inode only.
func bornNS(*syscall.Stat_t) int64 { return 0 }
