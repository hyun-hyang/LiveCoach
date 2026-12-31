package main

import (
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type anchor struct {
	at   time.Time
	game float64
}
type recording struct {
	start, stop time.Time
	parts       []segment
}
type position struct {
	File    string  `json:"file"`
	Seconds float64 `json:"seconds"`
}
type segment struct {
	File      string   `json:"file"`
	Start     float64  `json:"videoStart"`
	End       float64  `json:"videoEnd"`
	GameStart *float64 `json:"gameStart"`
	GameEnd   *float64 `json:"gameEnd"`
}

// FFmpeg writes segment CSV records alongside key=value progress on stdout.
func (r *recording) read(line string) {
	f := strings.Split(line, ",")
	if len(f) != 3 || !strings.HasSuffix(f[0], ".mp4") {
		return
	}
	a, e1 := strconv.ParseFloat(f[1], 64)
	b, e2 := strconv.ParseFloat(f[2], 64)
	if e1 == nil && e2 == nil && a >= 0 && b > a && !math.IsInf(b, 0) {
		r.parts = append(r.parts, segment{File: f[0], Start: a, End: b})
	}
}

func usableVideo(dir, name string) bool {
	if filepath.Base(name) != name || !strings.HasSuffix(name, ".mp4") {
		return false
	}
	info, err := os.Lstat(filepath.Join(dir, name))
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

func synced(a, b anchor) bool {
	elapsed := b.at.Sub(a.at).Seconds()
	game := b.game - a.game
	return elapsed > 0 && elapsed <= 3 && game > 0 && math.Abs(elapsed-game) <= 0.75
}

// A known game clock with no corresponding segment means a recording gap.
func (m *match) videoGap(sec float64) string {
	for i, p := range m.clocks {
		if p.game == sec || i > 0 && m.clocks[i-1].game < sec && sec < p.game && synced(m.clocks[i-1], p) {
			return "no_video"
		}
	}
	return "clock_unavailable"
}

// Interpolate nearby observations, allowing short extrapolation at shutdown.
func (m *match) gameAt(at time.Time) *float64 {
	c := m.clocks
	if len(c) == 0 {
		return nil
	}
	i := sort.Search(len(c), func(i int) bool { return !c[i].at.Before(at) })
	if i < len(c) && c[i].at.Equal(at) {
		return &c[i].game
	}
	if i == 0 || i == len(c) {
		p := c[max(0, i-1)]
		dt := at.Sub(p.at).Seconds()
		if len(c) >= 2 {
			edge := 0
			if i == len(c) {
				edge = len(c) - 2
			}
			if !synced(c[edge], c[edge+1]) {
				return nil
			}
		}
		if math.Abs(dt) > 2 {
			return nil
		}
		t := p.game + dt
		return &t
	}
	a, b := c[i-1], c[i]
	if !synced(a, b) {
		return nil
	}
	t := a.game + (b.game-a.game)*float64(at.Sub(a.at))/float64(b.at.Sub(a.at))
	return &t
}
func (m *match) link(dir string, r recording) {
	if m.positions == nil {
		m.positions = map[float64]*position{}
	}
	for _, part := range r.parts {
		if !usableVideo(dir, part.File) {
			continue
		}
		start := r.start.Add(time.Duration(part.Start * 1e9))
		end := r.start.Add(time.Duration(part.End * 1e9))
		if end.After(r.stop) {
			end = r.stop
		}
		part.GameStart, part.GameEnd = m.gameAt(start), m.gameAt(end)
		m.Segments = append(m.Segments, part)
		// Keep usable intervals even when an outage obscures one file boundary.
		var points []anchor
		if part.GameStart != nil {
			points = append(points, anchor{start, *part.GameStart})
		}
		for _, p := range m.clocks {
			if p.at.After(start) && p.at.Before(end) {
				points = append(points, p)
			}
		}
		if part.GameEnd != nil {
			points = append(points, anchor{end, *part.GameEnd})
		}
		for i := 1; i < len(points); i++ {
			a, b := points[i-1], points[i]
			if !synced(a, b) {
				continue
			}
			if a.at.Before(end) {
				m.positions[a.game] = &position{part.File, a.at.Sub(start).Seconds()}
			}
			// Half-open ranges assign a boundary event to the next file.
			j := sort.Search(len(m.Events), func(j int) bool { return m.Events[j].GameTime >= a.game })
			for ; j < len(m.Events) && m.Events[j].GameTime < b.game; j++ {
				e := &m.Events[j]
				offset := a.at.Sub(start).Seconds() + b.at.Sub(a.at).Seconds()*(e.GameTime-a.game)/(b.game-a.game)
				e.Video = &position{part.File, offset}
			}
		}
	}
}
