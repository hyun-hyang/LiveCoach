package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecordingDestinations(t *testing.T) {
	const host = "https://coach.example.org"
	t.Setenv("LIVECOACH_SERVER", host)
	t.Setenv("LIVECOACH_UPLOAD", strings.Repeat("a", 24))
	var manual *session
	auto := &session{}
	drive := &session{drive: &driveSync{ctx: t.Context()}}
	if manual.serverURL("t") != "" || drive.serverURL("a") != "" || auto.serverURL("a") != host || manual.serverURL("d") != host {
		t.Fatal("unexpected upload destination")
	}
	dir := t.TempDir()
	r := review{Drive: true, Server: drive.serverURL("a")}
	if err := r.save(dir); err != nil {
		t.Fatal(err)
	}
	html, err := os.ReadFile(filepath.Join(dir, "review.html"))
	if err != nil || strings.Contains(string(html), host) || !strings.Contains(string(html), "운영자 Drive") {
		t.Fatal("incorrect Drive review", err)
	}
	t.Setenv("LIVECOACH_UPLOAD", "")
	if auto.serverURL("a") != "" {
		t.Fatal("missing credentials should leave the recording local")
	}
}

func TestDriveUsesLocalMatch(t *testing.T) {
	var m match
	if m.driveReport() != "" {
		t.Fatal("empty report")
	}
	m.champion = "Annie"
	m.Samples = []sample{{GameTime: 0}, {GameTime: 1, scores: scores{CS: 1}}, {GameTime: 15, scores: scores{CS: 5}}, {GameTime: 16, scores: scores{CS: 6}}}
	m.Gaps = []gap{{Misses: 2}}
	dir := t.TempDir()
	for _, file := range []string{"game_001_000.mp4", "death_000.mp4", "previous_feedback.md", "coach.mp4"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte("private"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	calls := make(chan request, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p request
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Error(err)
		}
		calls <- p
		if p.Action == "report" {
			w.Write([]byte("saved"))
		} else {
			w.Write([]byte("denied"))
		}
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := &session{drive: &driveSync{client: &driveSession{endpoint: srv.URL, client: srv.Client()}, ctx: ctx}}
	s.drive.upload(dir, m.driveReport())
	cancel()
	if !s.driveEnded() {
		t.Fatal("revoked drive still active")
	}
	s.drive.upload(dir, m.driveReport())
	if len(calls) != 2 {
		t.Fatal("expected only one report and one original", len(calls))
	}
	report, video := <-calls, <-calls
	if report.Match != filepath.Base(dir) || video.Match != report.Match || video.Action != "video" || video.File != "game_001_000.mp4" || report.Action != "report" {
		t.Fatal("incorrect match routing")
	}
	for _, want := range []string{"LiveCoach | Annie | 수집 실패 2회", "00:15  5", "00:16  6"} {
		if !strings.Contains(report.Report, want) {
			t.Fatal(report.Report)
		}
	}
	if strings.Contains(report.Report, "00:01") || strings.Contains(report.Report, "private") {
		t.Fatal(report.Report)
	}
}
