//go:build !unix

package service

func readProcessCpuNanos() int64 {
	return 0
}

func readDiskInfo(path string) DiskInfoDto {
	return DiskInfoDto{Path: path}
}
