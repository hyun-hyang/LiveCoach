package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVideoClock(t *testing.T) {
	start := time.Unix(100, 0)
	at := func(n int) time.Time { return start.Add(time.Duration(n) * time.Second) }
	var m match
	for n := 595; n <= 610; n++ {
		m.clocks = append(m.clocks, anchor{at(n), float64(n + 30)})
	}
	for _, sec := range []float64{0, 629, 630, 633, 635, 638, 639, 650} {
		m.Events = append(m.Events, event{GameTime: sec})
	}
	first := recording{start: start, stop: at(603)}
	first.read("a.mp4,0,600")
	first.read("b.mp4,600,603")
	next := recording{start: at(607), stop: at(609)}
	next.read("c.mp4,0,2")
	dir := testVideos(t, "a.mp4", "b.mp4", "c.mp4")
	m.link(dir, first)
	m.link(dir, next)
	for i, w := range []*position{nil, {"a.mp4", 599}, {"b.mp4", 0}, nil, nil, {"c.mp4", 1}, nil, nil} {
		p := m.Events[i].Video
		if (p == nil) != (w == nil) || p != nil && *p != *w {
			t.Fatal(i, p)
		}
	}
}

func testVideos(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		fixture(t, dir, name, "synthetic")
	}
	return dir
}

func TestClockAndFileGuards(t *testing.T) {
	base := time.Now()
	dir := testVideos(t, "game_valid.mp4")
	fixture(t, dir, "game_empty.mp4", "")
	for _, tc := range []struct {
		name  string
		delta float64
		gap   string
	}{
		{"game_valid.mp4", 1.75, ""},
		{"game_valid.mp4", 1.76, "clock_unavailable"},
		{"game_valid.mp4", 4.25, "clock_unavailable"},
		{"game_missing.mp4", 1, "no_video"},
		{"game_empty.mp4", 1, "no_video"},
	} {
		m := match{clocks: []anchor{{base, 0}, {base.Add(time.Second), tc.delta}}}
		m.Events = []event{{GameTime: 0.5, Name: "ChampionKill", Role: "victim"}}
		r := recording{start: base, stop: base.Add(time.Second)}
		r.read(tc.name + ",0,1")
		view := m.save(dir, []recording{r})
		e := m.Events[0]
		if e.Gap != tc.gap || (e.Video == nil) != (tc.gap != "") {
			t.Fatal(tc, e)
		}
		if tc.gap == "clock_unavailable" && m.gameAt(base.Add(500*time.Millisecond)) != nil {
			t.Fatal("interpolated through jump")
		}
		if err := view.save(dir); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "review.html"))
		if err != nil || strings.Contains(string(data), "game_empty.mp4") || !strings.Contains(string(data), "내 사망") {
			t.Fatal(tc, err)
		}
		if tc.gap == "clock_unavailable" && !strings.Contains(string(data), "시각 관측 누락") {
			t.Fatal(tc)
		}
	}
}
