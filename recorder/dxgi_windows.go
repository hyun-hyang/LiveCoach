package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

type outputDesc struct {
	Name               [32]uint16
	Bounds             rect
	Attached, Rotation uint32
	Monitor            uintptr
}
type dxObject struct{ methods *[13]uintptr }

func (o *dxObject) release() { syscall.SyscallN(o.methods[2], uintptr(unsafe.Pointer(o))) }
func (o *dxObject) child(slot, index int) *dxObject {
	var child *dxObject
	hr, _, _ := syscall.SyscallN(o.methods[slot], uintptr(unsafe.Pointer(o)), uintptr(index), uintptr(unsafe.Pointer(&child)))
	if int32(hr) < 0 {
		return nil
	}
	return child
}

var getRect = user.NewProc("GetClientRect")
var toScreen = user.NewProc("ClientToScreen")
var nearest = user.NewProc("MonitorFromWindow")
var monitorInfo = user.NewProc("GetMonitorInfoW")

type geometry struct {
	client, display rect
	monitor         uintptr
}

func bounds(h uintptr) (g geometry) {
	var r rect
	var p [2]int32
	ok, _, _ := getRect.Call(h, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return
	}
	ok, _, _ = toScreen.Call(h, uintptr(unsafe.Pointer(&p)))
	if ok == 0 {
		return
	}
	g.monitor, _, _ = nearest.Call(h, 0)
	var mi struct {
		Size         uint32
		Screen, Work rect
		Flags        uint32
	}
	mi.Size = uint32(unsafe.Sizeof(mi))
	ok, _, _ = monitorInfo.Call(g.monitor, uintptr(unsafe.Pointer(&mi)))
	if ok == 0 {
		return geometry{}
	}
	g.display = mi.Screen
	g.client = rect{p[0], p[1], p[0] + r.R, p[1] + r.B}
	return
}

// Match DXGI output indices to the actual game monitor, not the Windows display number.
func source(g geometry) (region, error) {
	var factory *dxObject
	iid := syscall.GUID{Data1: 0x770aae78, Data2: 0xf26f, Data3: 0x4dba, Data4: [8]byte{0xa8, 0x29, 0x25, 0x3c, 0x83, 0xd1, 0xb3, 0x87}}
	hr, _, _ := syscall.NewLazyDLL("dxgi.dll").NewProc("CreateDXGIFactory1").Call(uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&factory)))
	if int32(hr) < 0 || factory == nil {
		return region{}, fmt.Errorf("DXGI 초기화 실패 %x", hr)
	}
	defer factory.release()
	// ddagrab in the lavfi input opens the default D3D11 adapter.
	adapter := factory.child(12, 0)
	if adapter == nil {
		return region{}, fmt.Errorf("기본 그래픽 어댑터 없음")
	}
	defer adapter.release()
	for i := 0; i < 32; i++ {
		o := adapter.child(7, i)
		if o == nil {
			break
		}
		var d outputDesc
		hr, _, _ = syscall.SyscallN(o.methods[7], uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(&d)))
		o.release()
		if int32(hr) >= 0 && d.Attached != 0 && d.Monitor == g.monitor && d.Bounds == g.display && d.Rotation == 1 {
			return crop(i, d.Bounds, g.client)
		}
	}
	return region{}, fmt.Errorf("롤 화면을 기본 GPU의 가로 모니터에서 찾지 못했어. 다른 화면은 녹화하지 않아")
}
