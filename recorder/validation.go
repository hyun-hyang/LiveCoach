package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type sessionReport struct {
	desktop                   bool
	start                     time.Time
	mode                      string
	events                    strings.Builder
	attempts, files, warnings int
	video                     float64
}

func (s *sessionReport) event(format string, args ...any) {
	fmt.Fprintf(&s.events, "+%.2fs ", time.Since(s.start).Seconds())
	fmt.Fprintf(&s.events, format+"\n", args...)
}

func (s *sessionReport) warn(message string) {
	s.warnings++
	fmt.Println("경고 ·", message)
	s.event("경고 · %s", message)
}

// Each capture restarts the segment counter, including after an Alt+Tab.
func (s *sessionReport) checkClip(dir, prefix string, p progress, elapsed time.Duration) {
	s.event("%s 실제 %.2f초 영상 %.2f초 %d프레임", prefix, elapsed.Seconds(), p.seconds, p.frames)
	s.video += p.seconds
	if p.frames <= 0 || p.seconds <= 0 {
		s.warn("출력 진행 정보 부족")
	} else if elapsed.Seconds()-p.seconds > 3 {
		s.warn("실제 시간보다 영상이 3초 넘게 짧음")
	}
	data, err := os.ReadFile(filepath.Join(dir, prefix+".log"))
	if err != nil || !strings.Contains(string(data), "wall=") {
		s.warn("구간 진단 로그 확인 불가")
	}
	if strings.Contains(string(data), "black_duration:") {
		s.warn("2초 이상 검은 화면 감지")
	}
	// CFR at 20 fps with a forced keyframe every 600 seconds.
	const perFile = 20 * 600
	expected := (p.frames + perFile - 1) / perFile
	for i := 0; i < expected; i++ {
		name := fmt.Sprintf("%s_%03d.mp4", prefix, i)
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			s.warn(name + " 누락 또는 빈 파일")
			continue
		}
		s.files++
		s.event("%s %d bytes", name, info.Size())
	}
}

func (s *sessionReport) save(dir string, interrupted bool, runErr error) error {
	if interrupted {
		s.event("사용자 중단")
	}
	if runErr != nil {
		s.warn("녹화 오류로 종료")
	}
	if s.attempts == 0 {
		s.warn("경기 감지 후 녹화 시작 기록 없음")
	}
	if s.files == 0 {
		s.warn("확인된 영상 없음")
	}
	if s.mode == "t" && s.video < 57 {
		s.warn("60초 연습 녹화 미완료 (영상 57초 미만)")
	}
	header := fmt.Sprintf("LiveCoach 1.3 베타 · %s · QSV 사전 검사 성공\n시도 %d회 · 확인된 MP4 %d개 · 영상 %.2f초 · 경고 %d건\n", strings.ToUpper(s.mode), s.attempts, s.files, s.video, s.warnings)
	fmt.Print(header)
	return os.WriteFile(filepath.Join(dir, "validation.log"), []byte(header+s.events.String()+
		"직접 재생 확인 필요 · 화면 정지, 커서, 분할 경계, 창 전환 전후를 확인하세요.\n"), 0600)
}
