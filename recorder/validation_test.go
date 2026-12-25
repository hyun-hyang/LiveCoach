package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestSplitAndResume(t *testing.T) {
	dir := t.TempDir()
	s := sessionReport{mode: "a", start: time.Now(), attempts: 2}
	for _, prefix := range []string{"game_001", "game_002"} {
		fixture(t, dir, prefix+".log", "wall=600.00s")
		fixture(t, dir, prefix+"_000.mp4", "synthetic")
	}
	fixture(t, dir, "game_002_001.mp4", "synthetic")
	s.checkClip(dir, "game_001", progress{12000, 599.95}, 600*time.Second)
	s.checkClip(dir, "game_002", progress{12001, 600}, 601*time.Second)
	if err := s.save(dir, false, nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "validation.log"))
	if err != nil || !strings.Contains(string(data), "확인된 MP4 3개 · 영상 1199.95초 · 경고 0건") {
		t.Fatal(err, string(data))
	}
}

func TestCaptureWarnings(t *testing.T) {
	dir := t.TempDir()
	s := sessionReport{mode: "t", start: time.Now(), attempts: 2}
	fixture(t, dir, "game_001.log", "wall=60s black_duration:3 private-data")
	fixture(t, dir, "game_001_000.mp4", "")
	s.checkClip(dir, "game_001", progress{1000, 50}, 60*time.Second)
	s.checkClip(dir, "game_002", progress{20, 1}, time.Second)
	if err := s.save(dir, true, nil); err != nil {
		t.Fatal(err)
	}
	got := s.events.String()
	for _, want := range []string{"검은 화면", "3초 넘게", "game_001_000.mp4 누락", "game_002_000.mp4 누락", "진단 로그 확인 불가", "사용자 중단", "연습 녹화 미완료"} {
		if !strings.Contains(got, want) {
			t.Error(want, got)
		}
	}
	if strings.Contains(got, "private-data") {
		t.Fatal(got)
	}
}

func TestWaitingCancelled(t *testing.T) {
	s := sessionReport{mode: "a", start: time.Now()}
	if err := s.save(t.TempDir(), true, nil); err != nil {
		t.Fatal(err)
	}
	if s.warnings == 0 || !strings.Contains(s.events.String(), "시작 기록 없음") {
		t.Fatal(s.events.String())
	}
}
