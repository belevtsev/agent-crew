package office

import "syscall"

func bornNS(info *syscall.Stat_t) int64 { return info.Birthtimespec.Nano() }
