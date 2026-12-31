package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"livecoach/internal/mobile"
)

var user = syscall.NewLazyDLL("user32.dll")
var fg = user.NewProc("GetForegroundWindow")
var winPID = user.NewProc("GetWindowThreadProcessId")
var minimized = user.NewProc("IsIconic")

func owner(h uintptr) uint32 {
	var pid uint32
	winPID.Call(h, uintptr(unsafe.Pointer(&pid)))
	return pid
}
func front() uintptr {
	h, _, _ := fg.Call()
	m, _, _ := minimized.Call(h)
	if m != 0 {
		return 0
	}
	return h
}
func isGame(pid uint32) bool {
	state, _ := scanLeague(pid)
	return state.foreground || gameImage(pid)
}
func command(ff string, area region, prefix string) *exec.Cmd {
	cmd := exec.Command(ff, arguments(area, prefix)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP, HideWindow: true}
	return cmd
}
func probe(ff string) error {
	cmd := command(ff, region{}, "")
	if _, err := os.Stderr.Stat(); err == nil {
		cmd.Stderr = os.Stderr
	}
	var out strings.Builder
	cmd.Stdout = &out
	if e := cmd.Start(); e != nil {
		return e
	}
	timer := time.AfterFunc(20*time.Second, func() { cmd.Process.Kill() })
	defer timer.Stop()
	if e := cmd.Wait(); e != nil {
		return e
	}
	var p progress
	for _, s := range strings.Split(out.String(), "\n") {
		p.read(s)
	}
	if p.frames < 1 {
		return fmt.Errorf("출력 프레임 없음")
	}
	return nil
}
func clip(ctx context.Context, ff, dir string, h uintptr, pid uint32, index int, limit time.Duration, report *sessionReport, rec *recording, status func(string)) (time.Duration, error) {
	prefix := fmt.Sprintf("game_%03d", index)
	g := bounds(h)
	area, err := source(g)
	if err != nil {
		return 0, err
	}
	cmd := command(ff, area, prefix)
	cmd.Dir = dir
	log, e := os.Create(filepath.Join(dir, prefix+".log"))
	if e != nil {
		return 0, e
	}
	defer log.Close()
	fmt.Fprintf(log, "DXGI output=%d crop=%dx%d offset=%d,%d display=%v client=%v\n", area.index, area.w, area.h, area.x, area.y, g.display, g.client)
	cmd.Stderr = log
	in, e := cmd.StdinPipe()
	if e != nil {
		return 0, e
	}
	defer in.Close()
	out, e := cmd.StdoutPipe()
	if e != nil {
		return 0, e
	}
	if front() != h || owner(h) != pid || bounds(h) != g {
		report.event("시작 전 창 변경 · 녹화 건너뜀")
		return 0, nil
	}
	if e = cmd.Start(); e != nil {
		return 0, e
	}
	proc, _ := syscall.OpenProcess(0x1000, false, uint32(cmd.Process.Pid))
	if proc != 0 {
		defer syscall.CloseHandle(proc)
	}
	beats := make(chan int, 1)
	done := make(chan error, 1)
	start := time.Now()
	var p progress
	go func() {
		scan := bufio.NewScanner(out)
		for scan.Scan() {
			p.read(scan.Text())
			rec.read(scan.Text())
			if strings.HasPrefix(scan.Text(), "progress=") {
				if rec.start.IsZero() && p.frames > 0 {
					// The first encoded frames exclude engine startup time.
					rec.start = time.Now().Add(-time.Duration(p.frames) * time.Second / 20)
					if rec.start.Before(start) {
						rec.start = start
					}
				}
				select {
				case beats <- p.frames:
				default:
				}
				fmt.Printf("\r녹화 중 %.1f초 · %d 프레임   ", p.seconds, p.frames)
			}
		}
		done <- cmd.Wait()
	}()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	var result error
	lastAdvance := start
	lastFrames := 0
	stalled := false
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case <-timer.C:
			break loop
		case frames := <-beats:
			if frames > lastFrames {
				if lastFrames == 0 {
					status("녹화 중 · 첫 인코딩 프레임 확인")
				}
				lastFrames = frames
				lastAdvance = time.Now()
			}
		case <-tick.C:
			if time.Since(lastAdvance) > 15*time.Second {
				stalled = true
				break loop
			}
			if front() != h || owner(h) != pid || bounds(h) != g {
				break loop
			}
		case result = <-done:
			if owner(h) == pid && front() == h && result == nil {
				result = fmt.Errorf("예상보다 일찍 종료")
			}
			goto finished
		}
	}
	rec.stop = time.Now()
	fmt.Fprint(in, "q\n")
	select {
	case result = <-done:
	case <-time.After(8 * time.Second):
		cmd.Process.Kill()
		<-done
		result = fmt.Errorf("녹화 종료 시간 초과")
	}
finished:
	if rec.stop.IsZero() {
		rec.stop = time.Now()
	}
	elapsed := time.Since(start)
	fmt.Printf("\n출력 %.1f초 · %d 프레임\n", p.seconds, p.frames)
	fmt.Fprintf(log, "\nwall=%.2fs video=%.2fs frames=%d\n", elapsed.Seconds(), p.seconds, p.frames)
	var creation, exit, kernel, userCPU syscall.Filetime
	if proc != 0 && syscall.GetProcessTimes(proc, &creation, &exit, &kernel, &userCPU) == nil {
		ticks := func(t syscall.Filetime) float64 { return float64(uint64(t.HighDateTime)<<32 | uint64(t.LowDateTime)) }
		cpu := (ticks(kernel) + ticks(userCPU)) / 1e7 / elapsed.Seconds() / float64(runtime.NumCPU()) * 100
		fmt.Printf("녹화 엔진 평균 CPU 약 %.1f%% (게임 제외)\n", cpu)
		fmt.Fprintf(log, "ffmpeg_cpu_percent=%.2f\n", cpu)
	}
	report.checkClip(dir, prefix, p, elapsed)
	if stalled {
		return 0, fmt.Errorf("15초 동안 출력 진행 없음 · %s.log 확인", prefix)
	}
	if result != nil {
		return elapsed, fmt.Errorf("녹화 오류 · %s.log 확인 (%v)", prefix, result)
	}
	if p.frames == 0 && elapsed > 3*time.Second {
		return 0, fmt.Errorf("녹화 프레임 없음 · %s.log 확인", prefix)
	}
	return elapsed, nil
}
func run(ctx context.Context, ff, root string, report *sessionReport, auto *session, status func(string)) (runErr error) {
	var dir string
	c := localClient()
	const api = "https://127.0.0.1:2999/liveclientdata/"
	var runs []recording
	fmt.Println("실제 경기 대기 중 · 전체 화면 또는 테두리 없음으로 롤 게임 창을 앞에 두세요. Ctrl+C로 종료")
	var pid uint32
	var last uintptr
	var missing time.Time
	var used time.Duration
	waitingAPI := false
	retries := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(700 * time.Millisecond):
		}
		if pid == 0 && auto.driveEnded() {
			return nil
		}
		if last != 0 && owner(last) != pid {
			if !isGame(pid) {
				return nil
			}
			if missing.IsZero() {
				missing = time.Now()
				report.event("게임 창 재생성 대기")
			}
			if time.Since(missing) > 12*time.Second {
				report.warn("게임 창 재생성 대기 시간 초과")
				return nil
			}
		}
		h := front()
		id := owner(h)
		state, scanErr := scanLeague(id)
		if !state.foreground && gameImage(id) {
			state.game = true
			state.foreground = true
		}
		if auto != nil && pid == 0 && scanErr == nil && !auto.keepWaiting && auto.expired(time.Now(), state.game || state.client) {
			status("롤 클라이언트 대기 종료")
			return nil
		}
		if !state.foreground {
			if scanErr != nil {
				status("롤 프로세스 조회 실패 · " + scanErr.Error())
			} else {
				status(state.waitReason())
			}
			continue
		}
		if pid != 0 && pid != id {
			status("이전 경기 창 종료 대기")
			continue
		}
		if pid == 0 {
			if e := live(c, api+"gamestats"); e != nil {
				if !waitingAPI {
					report.event("Live Client API 대기")
					waitingAPI = true
				}
				status("게임 창 확인 · Live Client API 대기 · " + e.Error())
				continue
			}
		}
		if front() != h || owner(h) != id {
			status("경기 확인 중 포커스 변경 · 롤 창으로 돌아가세요")
			continue
		}
		if pid == 0 {
			var err error
			dir, err = os.MkdirTemp(root, time.Now().Format("20060102-150405-"))
			if err != nil {
				return err
			}
			fmt.Println("저장 위치", dir)
			defer func() {
				if err := report.save(dir, ctx.Err() != nil, runErr); err != nil {
					fmt.Println("검증 로그 저장 실패", err)
				} else {
					fmt.Println("검증 결과", filepath.Join(dir, "validation.log"))
				}
				if !report.desktop && auto == nil && report.attempts > 0 {
					exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), dir).Start()
				}
			}()
			if auto != nil {
				auto.expired(time.Now(), true)
			}

			server := auto.serverURL(report.mode)
			if server != "" {
				status("경기 종료 후 Mac으로 원본과 기록 전송 예정")
			} else if report.mode != "t" && (auto == nil || auto.drive == nil) && os.Getenv("LIVECOACH_SERVER") != "" {
				status("서버 설정 오류 · 로컬 저장만 사용")
			}
			dataCtx, stop := context.WithCancel(ctx)
			done := make(chan *match, 1)
			go collect(dataCtx, c, api+"allgamedata", done)
			defer func() {
				stop()
				m := <-done
				m.practice = report.mode == "t"
				r := m.save(dir, runs)
				r.Server = server
				if auto != nil && auto.drive != nil {
					r.Drive = true
					text := m.driveReport()
					auto.pending.Add(1)
					go func() { defer auto.pending.Done(); auto.drive.upload(dir, text) }()
				}

				if err := r.save(dir); err != nil {
					report.warn("복기 저장 오류 · " + err.Error())
				} else {
					fmt.Println("전체 경기 복기 · review.html")
				}
				if server != "" && finishedGame(ctx, runErr, isGame(pid)) {
					status("경기 종료 · Mac으로 분할 전송 중")
					if auto != nil {
						auto.pending.Add(1)
						go func() {
							defer auto.pending.Done()
							if mobile.Upload(ctx, dir) {
								fmt.Println("Mac 수신 완료", dir)
							} else {
								fmt.Println("서버 전송 미완료 · 로컬 파일 확인", dir)
							}
						}()
					} else if mobile.Upload(ctx, dir) {
						status("Mac 수신 완료")
					} else {
						report.warn("서버 전송 미완료 · 로컬 파일 확인")
						status("서버 전송 미완료 · 로컬 파일 확인")
					}
				}
				if report.mode == "d" && ctx.Err() == nil {
					n, err := r.deathClips(ctx, ff, dir)
					fmt.Println("사망 클립", n, "개")
					if err != nil {
						fmt.Println("클립 생성 오류", err)
					}
				}
			}()
		}
		pid, last = id, h
		missing = time.Time{}
		limit := 6 * time.Hour
		if report.mode == "t" {
			limit = time.Minute - used
			if limit <= 0 {
				return nil
			}
		}
		waitingAPI = false
		report.attempts++
		count := report.attempts
		report.event("게임 창 확인 · game_%03d 시작 시도", count)
		status(fmt.Sprintf("게임 창 및 API 확인 · 녹화 시작 시도 %d", count))
		var rec recording
		d, e := clip(ctx, ff, dir, h, id, count, limit, report, &rec, status)
		runs = append(runs, rec)
		used += d
		if e != nil {
			status(fmt.Sprintf("녹화 구간 %d 오류 · %v", count, e))
			report.warn(fmt.Sprintf("game_%03d 녹화 오류 · 구간 로그 및 콘솔 확인", count))
			if ctx.Err() != nil || !isGame(pid) {
				return nil
			}
			if retries >= 2 {
				return e
			}
			retries++
			report.event("재연결 %d/2", retries)
			fmt.Println(e, "· 화면 변경 가능성, 재연결", retries, "/ 2")
			time.Sleep(time.Second)
			continue
		}
		retries = 0
		if ctx.Err() != nil || !isGame(pid) || d >= limit {
			return nil
		}
		report.event("창 전환 또는 화면 크기 변경 · 재개 대기")
		status("창 전환 또는 화면 크기 변경 · 같은 게임으로 돌아가면 새 파일로 녹화")
	}
}

var launchMode = "console"

func main() {
	syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleOutputCP").Call(65001)
	dpi := user.NewProc("SetProcessDpiAwarenessContext")
	if dpi.Find() == nil {
		dpi.Call(^uintptr(3))
	} else {
		user.NewProc("SetProcessDPIAware").Call()
	}
	if len(os.Args) > 1 && os.Args[1] == "--coach" {
		if len(os.Args) != 4 {
			fmt.Println("LiveCoach.exe --coach 경기폴더 로컬모델")
			os.Exit(2)
		}
		if err := coach(os.Args[2], os.Args[3]); err != nil {
			fmt.Println("AI 복기 실패", err)
			os.Exit(1)
		}
		fmt.Println("AI 통계 복기 저장 완료 · feedback.txt")
		return
	}
	if (len(os.Args) == 1 && launchMode == "desktop") || (len(os.Args) == 2 && os.Args[1] == "--desktop") {
		if err := desktop(); err != nil {
			fmt.Println(err)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--license" {
		fmt.Println(licenseText)
		return
	}
	mode := "a"
	var auto *session
	driveMode := len(os.Args) == 2 && os.Args[1] == "--drive"
	if driveMode || (len(os.Args) == 2 && os.Args[1] == "--auto") {
		lock, err := lockRecorder()
		if err != nil {
			fmt.Println(err)
			return
		}
		defer syscall.CloseHandle(lock)
		auto = &session{keepWaiting: !driveMode && mobile.ServerURL() != ""}
		fmt.Println("LiveCoach · 매 경기 자동 녹화")
	} else {
		fmt.Println("LiveCoach 1.3 베타 · DXGI · Intel QSV · 960×540 20fps · 무음\nDXGI는 화면에서 롤 영역을 캡처해요. 알림이나 전환 화면이 포함될 수 있어요.\n[T] 연습 모드 60초   [A] 한 경기 자동 녹화   [D] 전체 복기 + 사망 클립   [P] QSV 검사   [Q] 종료")
		input := bufio.NewScanner(os.Stdin)
		if !input.Scan() {
			return
		}
		mode = strings.ToLower(strings.TrimSpace(input.Text()))
		if mode != "a" && mode != "d" && mode != "t" && mode != "p" {
			return
		}
		defer func() { fmt.Println("Enter로 닫기"); input.Scan() }()
	}
	ff, e := engine()
	if e != nil {
		fmt.Println(e)
		return
	}
	defer cleanup(ff)
	fmt.Println("QSV 하드웨어 인코딩 검사 중")
	if e = probe(ff); e != nil {
		fmt.Println("QSV 검사 실패 · CPU 인코딩 없이 종료", e)
		return
	}
	fmt.Println("QSV 검사 성공")
	if mode == "p" {
		return
	}
	home, e := os.UserHomeDir()
	if e != nil {
		fmt.Println(e)
		return
	}
	root := filepath.Join(home, "Videos", "LiveCoach")
	if e = os.MkdirAll(root, 0700); e != nil {
		fmt.Println(e)
		return
	}
	diagnostic, err := os.CreateTemp(root, "detection-*.log")
	if err == nil {
		defer diagnostic.Close()
		fmt.Println("감지 기록", diagnostic.Name())
	} else {
		fmt.Println("감지 기록 생성 실패", err)
	}
	last := ""
	status := func(msg string) {
		if last == msg {
			return
		}
		last = msg
		fmt.Println(msg)
		if diagnostic != nil {
			fmt.Fprintln(diagnostic, time.Now().Format("15:04:05"), msg)
		}
	}
	status("QSV 검사 성공 · 경기 감지 시작")
	defer status("프로그램 종료")
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if driveMode {
		exe, err := os.Executable()
		if err != nil {
			fmt.Println(err)
			return
		}
		config, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "drive-url.txt"))
		if err != nil {
			fmt.Println("실행 파일 옆에 drive-url.txt가 필요합니다.")
			return
		}
		fmt.Println("QR 승인 시 최대 6시간 동안 통계와 원본 MP4를 운영자 개인 Drive에 전송합니다. Ctrl+C로 종료하세요.")
		paired := pair(ctx, string(config), func(link string) {
			exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), link).Start()
		})
		if paired == nil {
			return
		}
		auto.drive = watchDrive(paired)
		defer auto.drive.close()
		// Isolate local missions and notes across different QR approvals.
		root, err = os.MkdirTemp(root, "Drive-")
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println("Drive 승인 완료 ·", paired.until.Format("15:04:05"), "까지 · 저장 위치", root)
	}
	if auto != nil {
		defer auto.pending.Wait()
	}
	for {
		report := sessionReport{start: time.Now(), mode: mode}
		if err := run(ctx, ff, root, &report, auto, status); err != nil {
			status("녹화 오류 · " + err.Error())
			return
		}
		if report.attempts > 0 {
			status(fmt.Sprintf("녹화 구간 처리 완료 · MP4 %d개 · %.1f초", report.files, report.video))
		}
		if auto == nil || ctx.Err() != nil || auto.driveEnded() || !auto.missing.IsZero() {
			return
		}
	}
}
