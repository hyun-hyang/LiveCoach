package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLive(t *testing.T) {
	for _, body := range []string{`{"gameTime":0,"gameMode":"PRACTICETOOL"}`, `{"length":123}`, "bad"} {
		s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
		e := live(s.Client(), s.URL)
		s.Close()
		if (e == nil) != strings.Contains(body, "gameTime") {
			t.Fatal(body, e)
		}
	}
}
func TestHardwareOnly(t *testing.T) {
	for _, h := range []region{{}, {1, 24, 32, 1440, 900}} {
		s := strings.Join(arguments(h, "part"), " ")
		if !strings.Contains(s, "-c:v h264_qsv") || strings.Contains(s, "desktop") || strings.Contains(s, "libx264") || !strings.Contains(s, "-an") || !strings.Contains(s, "qsv=qs:hw") {
			t.Fatal(s)
		}
		if strings.Contains(s, "hwupload") || (h.w != 0) != strings.Contains(s, "ddagrab=output_idx=1:offset_x=24:offset_y=32:video_size=1440x900:framerate=20:draw_mouse=1:dup_frames=1,hwdownload,format=bgra") || (h.w == 0) != strings.Contains(s, "testsrc2") {
			t.Fatal(s)
		}
	}
}
func TestProgress(t *testing.T) {
	var p progress
	p.read("frame=  1200")
	p.read("out_time_us=59950000")
	if p.frames != 1200 || p.seconds != 59.95 {
		t.Fatal(p)
	}
}
func TestContainer(t *testing.T) {
	if _, e := exec.LookPath("ffmpeg"); e != nil {
		t.Skip()
	}
	dir := t.TempDir()
	a := arguments(region{w: 1440, h: 900}, "demo")
	var filter string
	var tail []string
	for i, v := range a {
		if v == "-vf" {
			filter = a[i+1]
		}
		if v == "-force_key_frames" {
			tail = a[i:]
		}
	}
	for i, v := range tail {
		tail[i] = strings.ReplaceAll(v, "600", "2")
	}
	// Synthetic fixture only. The shipped executable never includes this test encoder.
	args := []string{"-progress", "pipe:1", "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=1440x900:rate=20:duration=5,format=bgra", "-filter_threads", "1", "-vf", filter, "-c:v", "libx264", "-threads", "2", "-preset", "ultrafast", "-bf", "0", "-g", "40"}
	cmd := exec.Command("ffmpeg", append(args, tail...)...)
	cmd.Dir = dir
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err, string(b))
	}
	var rec recording
	for _, line := range strings.Split(string(b), "\n") {
		rec.read(line)
	}
	if len(rec.parts) != 3 || rec.parts[1].File != "demo_001.mp4" || rec.parts[1].Start != 2 || rec.parts[2].End != 5 {
		t.Fatal(rec.parts)
	}
	fs, _ := filepath.Glob(filepath.Join(dir, "*.mp4"))
	if len(fs) != 3 {
		t.Fatal(fs)
	}
	r := review{rows: []entry{{Kind: "ChampionKill", Role: "사망", ID: new(int), Video: &position{rec.parts[1].File, 0.5}}}}
	if n, err := r.deathClips(t.Context(), "ffmpeg", dir); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if err := exec.Command("ffprobe", "-v", "error", filepath.Join(dir, "death_000.mp4")).Run(); err != nil {
		t.Fatal(err)
	}
	for i, f := range fs {
		b, e := exec.Command("ffprobe", "-v", "error", "-count_frames", "-show_entries", "stream=width,height,nb_read_frames", "-of", "csv=p=0", f).Output()
		t.Log(string(b))
		if e != nil || strings.TrimSpace(string(b)) != []string{"960,540,40", "960,540,40", "960,540,20"}[i] {
			t.Fatal(e, string(b))
		}
	}
}
func TestGeometry(t *testing.T) {
	m := rect{-1920, 0, 0, 1080}
	for _, c := range []struct {
		r    rect
		want region
	}{
		{m, region{1, 0, 0, 1920, 1080}},
		{rect{-1800, 100, -360, 1000}, region{1, 120, 100, 1440, 900}},
		{rect{-1500, 0, 1, 900}, region{}},
		{rect{}, region{}},
	} {
		got, e := crop(1, m, c.r)
		if got != c.want || (e != nil) != (c.want.w == 0) {
			t.Fatal(got, e)
		}
	}
}
func TestBlackVideo(t *testing.T) {
	if _, e := exec.LookPath("ffmpeg"); e != nil {
		t.Skip()
	}
	a := arguments(region{}, "")
	for i, v := range a {
		if v == "-vf" {
			cmd := exec.Command("ffmpeg", "-hide_banner", "-filter_threads", "1", "-f", "lavfi", "-i", "color=black:size=1440x900:rate=20:duration=3,format=bgra", "-vf", a[i+1], "-f", "null", "-")
			b, e := cmd.CombinedOutput()
			if e != nil || !strings.Contains(string(b), "black_duration:") {
				t.Fatal(e, string(b))
			}
			return
		}
	}
	t.Fatal("no video filter")
}
