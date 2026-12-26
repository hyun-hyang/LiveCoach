package main

import (
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

func lockRecorder() (syscall.Handle, error) {
	name, _ := syscall.UTF16PtrFromString(`Local\LiveCoach.AutoRecorder`)
	h, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return 0, err
	}
	if err == syscall.ERROR_ALREADY_EXISTS {
		syscall.CloseHandle(syscall.Handle(h))
		return 0, fmt.Errorf("이미 자동 녹화 대기 중입니다")
	}
	return syscall.Handle(h), nil
}

// A failed snapshot cannot establish that the client closed.
func clientPresent() (bool, error) {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false, err
	}
	defer syscall.CloseHandle(snap)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for err = syscall.Process32First(snap, &p); err == nil; err = syscall.Process32Next(snap, &p) {
		switch strings.ToLower(syscall.UTF16ToString(p.ExeFile[:])) {
		case "leagueclient.exe", "leagueclientux.exe", "league of legends.exe":
			return true, nil
		}
	}
	if err == syscall.ERROR_NO_MORE_FILES {
		return false, nil
	}
	return false, err
}
