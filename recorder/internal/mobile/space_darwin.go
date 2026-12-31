package mobile

import "syscall"

func available(root string) uint64 {
	var info syscall.Statfs_t
	if syscall.Statfs(root, &info) != nil {
		return 0
	}
	return info.Bavail * uint64(info.Bsize)
}
