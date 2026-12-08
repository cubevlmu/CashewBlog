//go:build unix

package service

import (
	"os"
	"syscall"
)

func readProcessCpuNanos() int64 {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0
	}
	return ru.Utime.Nano() + ru.Stime.Nano()
}

func readDiskInfo(path string) DiskInfoDto {
	if path == "" {
		return DiskInfoDto{Path: ""}
	}
	target := path
	if _, err := os.Stat(target); os.IsNotExist(err) {
		target = "/"
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(target, &st); err != nil {
		return DiskInfoDto{Path: path}
	}
	total := int64(st.Blocks) * int64(st.Bsize)
	free := int64(st.Bavail) * int64(st.Bsize)
	return DiskInfoDto{
		Path:       path,
		TotalBytes: &total,
		FreeBytes:  &free,
	}
}
