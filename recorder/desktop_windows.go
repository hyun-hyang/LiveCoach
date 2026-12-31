package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Window handles and controls belong to the UI thread. The recorder only
// publishes text updates and one final result, including on cancellation.
type update struct {
	text     string
	finished bool
}

func recordJob(ctx context.Context, root string, id uintptr, updates chan<- update) {
	status := func(s string) { updates <- update{s, false} }
	var result string
	defer func() { updates <- update{result, true} }()
	finish := func(s string) { result = s }
	ff, err := engine()
	if err != nil {
		finish(err.Error())
		return
	}
	defer cleanup(ff)
	if err = probe(ff); err != nil {
		finish("QSV 검사 실패 · Intel 그래픽 드라이버를 확인하세요.")
		return
	}
	if ctx.Err() != nil {
		finish("중단했습니다.")
		return
	}
	if id == probeBtn {
		finish("QSV 검사 성공 · 녹화할 수 있습니다.")
		return
	}
	lock, err := lockRecorder()
	if err != nil {
		finish(err.Error())
		return
	}
	defer syscall.CloseHandle(lock)
	report := sessionReport{start: time.Now(), mode: "a", desktop: true}
	if id == testBtn {
		report.mode = "t"
	}
	log, err := os.CreateTemp(root, "detection-*.log")
	if err == nil {
		defer log.Close()
	}
	last := ""
	notify := func(msg string) {
		if last == msg {
			return
		}
		last = msg
		if log != nil {
			fmt.Fprintln(log, time.Now().Format("15:04:05"), msg)
		}
		status(msg)
	}
	notify("QSV 검사 성공 · 경기 감지 시작")
	err = run(ctx, ff, root, &report, nil, notify)
	if err != nil {
		finish(err.Error())
		return
	}
	if report.files == 0 {
		finish("녹화를 종료했습니다. 저장된 영상이 없습니다.")
		return
	}
	finish(fmt.Sprintf("영상 %d개 · 경고 %d건 · 복기 및 validation.log를 확인하세요.", report.files, report.warnings))
}

type windowClass struct {
	style                               uint32
	proc                                uintptr
	classExtra, windowExtra             int32
	instance, icon, cursor, brush, menu uintptr
	name                                *uint16
}
type windowMessage struct {
	window  uintptr
	message uint32
	w, l    uintptr
	time    uint32
	x, y    int32
	private uint32
}

const (
	startBtn = 101 + iota
	testBtn
	probeBtn
	stopBtn
	reviewBtn
	folderBtn
	gamesList
)

func wide(s string) *uint16                   { p, _ := syscall.UTF16PtrFromString(s); return p }
func ptr(p *uint16) uintptr                   { return uintptr(unsafe.Pointer(p)) }
func ui(name string, args ...uintptr) uintptr { v, _, _ := user.NewProc(name).Call(args...); return v }
func send(h, msg, w, l uintptr) uintptr       { return ui("SendMessageW", h, msg, w, l) }
func setLabel(h uintptr, s string) {
	p := wide(s)
	ui("SetWindowTextW", h, ptr(p))
	runtime.KeepAlive(p)
}

func desktop() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	root := filepath.Join(home, "Videos", "LiveCoach")
	if err = os.MkdirAll(root, 0700); err != nil {
		return err
	}
	var list, status, detail uintptr
	var games []libraryEntry
	var cancel context.CancelFunc
	var closing bool
	updates := make(chan update, 16)
	controls := map[uintptr]uintptr{}
	enable := func(id uintptr, on bool) {
		var v uintptr
		if on {
			v = 1
		}
		ui("EnableWindow", controls[id], v)
	}
	selected := func() int { return int(int32(send(list, 0x188, 0, 0))) }
	show := func() {
		i := selected()
		enable(reviewBtn, i >= 0 && i < len(games))
		if i >= 0 && i < len(games) {
			setLabel(detail, games[i].detail)
		} else {
			setLabel(detail, "첫 경기를 녹화하면 이곳에 다음 미션이 표시됩니다.")
		}
	}
	refresh := func() {
		games = library(root)
		send(list, 0x184, 0, 0)
		for _, g := range games {
			p := wide(g.label)
			send(list, 0x180, 0, ptr(p))
			runtime.KeepAlive(p)
		}
		send(list, 0x186, 0, 0)
		show()
	}
	busy := func(on bool) {
		for _, id := range []uintptr{startBtn, testBtn, probeBtn} {
			enable(id, !on)
		}
		enable(stopBtn, on)
	}
	open := func(path string) {
		p := wide(path)
		code, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, 0, ptr(p), 0, 0, 1)
		runtime.KeepAlive(p)
		if code <= 32 {
			setLabel(status, "파일을 열 수 없습니다. 저장 폴더를 확인하세요.")
		}
	}
	callback := func(h, msg, w, l uintptr) uintptr {
		switch msg {
		case 0x111: // WM_COMMAND
			id := w & 0xffff
			switch id {
			case startBtn, testBtn, probeBtn:
				if cancel != nil {
					return 0
				}
				var ctx context.Context
				ctx, cancel = context.WithCancel(context.Background())
				busy(true)
				setLabel(status, "QSV 하드웨어 인코더 검사 중…")
				go recordJob(ctx, root, id, updates)
			case stopBtn:
				if cancel != nil {
					cancel()
					enable(stopBtn, false)
					setLabel(status, "녹화를 마무리하고 있습니다…")
				}
			case gamesList:
				if w>>16 == 1 {
					show()
				}
				if w>>16 != 2 {
					return 0
				}
				fallthrough
			case reviewBtn:
				if i := selected(); i >= 0 && i < len(games) {
					open(filepath.Join(games[i].dir, "review.html"))
				}
			case folderBtn:
				open(root)
			}
			return 0
		case 0x113: // WM_TIMER
			select {
			case u := <-updates:
				setLabel(status, u.text)
				if u.finished {
					cancel()
					cancel = nil
					if closing {
						ui("DestroyWindow", h)
						return 0
					}
					busy(false)
					refresh()
				}
			default:
			}
			return 0
		case 0x10: // WM_CLOSE
			if cancel != nil {
				closing = true
				cancel()
				setLabel(status, "저장 후 종료합니다…")
				return 0
			}
		case 2:
			ui("PostQuitMessage", 0)
			return 0
		}
		return ui("DefWindowProcW", h, msg, w, l)
	}
	instance, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	wc := windowClass{proc: syscall.NewCallback(callback), instance: instance, cursor: ui("LoadCursorW", 0, 32512), brush: 16, name: wide("LiveCoachDesktop")}
	var pins runtime.Pinner
	defer pins.Unpin()
	pins.Pin(&wc)
	if ui("RegisterClassW", uintptr(unsafe.Pointer(&wc))) == 0 {
		return fmt.Errorf("창 등록 실패")
	}
	dpi := uintptr(96)
	if user.NewProc("GetDpiForSystem").Find() == nil {
		dpi = ui("GetDpiForSystem")
	}
	scale := func(n uintptr) uintptr { return n * dpi / 96 }
	create := func(class, text string, style, x, y, width, height, parent, id uintptr) uintptr {
		c, p := wide(class), wide(text)
		h := ui("CreateWindowExW", 0, ptr(c), ptr(p), style, x, y, width, height, parent, id, instance, 0)
		runtime.KeepAlive(c)
		runtime.KeepAlive(p)
		return h
	}
	win := create("LiveCoachDesktop", "LiveCoach   /   경기 녹화와 복기", 0xca0000, 0x80000000, 0x80000000, scale(740), scale(580), 0, 0)
	if win == 0 {
		return fmt.Errorf("창 생성 실패")
	}
	font := func(size, weight uintptr) uintptr {
		name := wide("Malgun Gothic")
		f, _, _ := syscall.NewLazyDLL("gdi32.dll").NewProc("CreateFontW").Call(0-scale(size), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, ptr(name))
		runtime.KeepAlive(name)
		return f
	}
	normal, bold := font(15, 400), font(21, 700)
	add := func(class, text string, id, x, y, width, height, flags, f uintptr) uintptr {
		h := create(class, text, 0x50000000|flags, scale(x), scale(y), scale(width), scale(height), win, id)
		send(h, 0x30, f, 1)
		controls[id] = h
		return h
	}
	add("STATIC", "LiveCoach   /   한 판에 하나씩", 0, 24, 18, 660, 34, 0, bold)
	add("STATIC", "Intel QSV   ·   960 × 540   ·   20 fps   ·   무음     |     알림과 채팅이 녹화될 수 있습니다.", 0, 24, 58, 676, 26, 0, normal)
	for i, text := range []string{"한 경기 녹화", "60초 테스트", "QSV 검사", "중지 및 저장"} {
		add("BUTTON", text, startBtn+uintptr(i), 24+uintptr(i)*171, 94, 160, 42, 0x10000, normal)
	}
	status = add("STATIC", "준비 완료 · 처음 사용하는 경우 QSV 검사 후 60초 테스트를 진행하세요.", 0, 24, 152, 676, 44, 0, normal)
	add("STATIC", "최근 경기", 0, 24, 200, 650, 32, 0, bold)
	list = add("LISTBOX", "", gamesList, 24, 238, 673, 150, 0xa10101, normal)
	detail = add("STATIC", "", 0, 24, 401, 673, 56, 0, normal)
	add("BUTTON", "선택 경기 복기", reviewBtn, 24, 468, 190, 42, 0x10000, normal)
	add("BUTTON", "저장 폴더 열기", folderBtn, 224, 468, 180, 42, 0x10000, normal)
	busy(false)
	refresh()
	if ui("SetTimer", win, 1, 120, 0) == 0 {
		ui("DestroyWindow", win)
		return fmt.Errorf("상태 표시 초기화 실패")
	}
	ui("ShowWindow", win, 1)
	var m windowMessage
	pins.Pin(&m)
	for int32(ui("GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0)) > 0 {
		p := uintptr(unsafe.Pointer(&m))
		if ui("IsDialogMessageW", win, p) == 0 {
			ui("TranslateMessage", p)
			ui("DispatchMessageW", p)
		}
	}
	runtime.KeepAlive(&m)
	return nil
}
