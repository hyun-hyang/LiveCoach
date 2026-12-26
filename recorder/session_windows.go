package main

import (
	"fmt"
	"path/filepath"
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

var queryImage = syscall.NewLazyDLL("kernel32.dll").NewProc("QueryFullProcessImageNameW")

// Verify the foreground process directly when a process snapshot misses it.
func gameImage(pid uint32) bool {
	if pid == 0 {
		return false
	}
	handle, err := syscall.OpenProcess(0x1000, false, pid)
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(handle)
	var buf [1024]uint16
	n := uint32(len(buf))
	ok, _, _ := queryImage.Call(uintptr(handle), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	return ok != 0 && strings.EqualFold(filepath.Base(syscall.UTF16ToString(buf[:n])), "League of Legends.exe")
}

func scanLeague(target uint32) (state leagueState, err error) {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return state, err
	}
	defer syscall.CloseHandle(snap)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for err = syscall.Process32First(snap, &p); err == nil; err = syscall.Process32Next(snap, &p) {
		switch strings.ToLower(syscall.UTF16ToString(p.ExeFile[:])) {
		case "leagueclient.exe", "leagueclientux.exe":
			state.client = true
		case "league of legends.exe":
			state.game = true
			if p.ProcessID == target {
				state.foreground = true
				return state, nil
			}
		}
	}
	if err == syscall.ERROR_NO_MORE_FILES {
		return state, nil
	}
	return state, err
}
