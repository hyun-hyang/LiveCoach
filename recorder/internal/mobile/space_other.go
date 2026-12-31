//go:build !darwin

package mobile

func available(string) uint64 { return 0 }
