package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCollectionRecovery(t *testing.T) {
	const body = `{"gameData":{"gameTime":%d},"activePlayer":{"riotId":"fixture#1"},
 "allPlayers":[{"riotId":"fixture#2"},{"riotId":"fixture#1","summonerName":"fixture","scores":{"creepScore":63,"kills":2,"deaths":0,"assists":3}}],
 "events":{"Events":[{"EventID":1,"EventName":"ChampionKill","EventTime":599,"VictimName":"fixture"},
 {"EventID":0,"EventName":"GameStart","EventTime":0},
 {"EventID":2,"EventName":"DragonKill","EventTime":600,"KillerName":"fixture#1"}]}}`
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/fail":
			w.WriteHeader(503)
		case "/bad":
			fmt.Fprint(w, "{")
		case "/missing":
			fmt.Fprint(w, `{"gameData":{"gameTime":603}}`)
		case "/first":
			fmt.Fprintf(w, body, 600)
		default:
			fmt.Fprintf(w, body, 604)
		}
	}))
	defer server.Close()
	var m match
	for _, path := range []string{"/first", "/fail", "/bad", "/missing", "/last"} {
		m.poll(server.Client(), server.URL+path)
	}
	dir := t.TempDir()
	m.save(dir, nil)
	if len(m.Gaps) != 1 || m.Gaps[0].Misses != 3 || *m.Gaps[0].After != 600 || *m.Gaps[0].Before != 604 {
		t.Fatal(m.Gaps)
	}
	for i, reason := range []string{"api_unavailable", "invalid_data", "player_unknown"} {
		f := m.Gaps[0].Failures[i]
		if f.Reason != reason || f.At.IsZero() || f.At.Location() != time.UTC {
			t.Fatal(f)
		}
	}
	if len(m.Events) != 3 || m.Events[0].ID != 0 || m.Events[1].Role != "victim" || m.Events[2].Role != "killer" {
		t.Fatal(m.Events)
	}
	for _, name := range []string{"match_data.json", "timeline.json"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !json.Valid(b) || strings.Contains(string(b), "fixture") || !strings.Contains(string(b), `"creepScore": 63`) {
			t.Fatal(err, string(b))
		}
	}
	if len(m.Samples) != 2 || m.Samples[1].GameTime != 604 || m.Samples[1].scores != (scores{63, 2, 0, 3}) || m.Samples[1].ObservedAt == nil {
		t.Fatal(m.Samples)
	}
}

func TestVideoPositions(t *testing.T) {
	base := time.Now()
	var m match
	for i := 0; i <= 15; i++ {
		m.clocks = append(m.clocks, anchor{base.Add(time.Duration(i) * time.Second), float64(i + 100)})
	}
	for _, v := range []float64{100, 101, 103.25, 103.5, 105.5, 109, 110, 111.5, 113} {
		m.Events = append(m.Events, event{GameTime: v})
	}
	r := recording{start: base.Add(time.Second), stop: base.Add(5500 * time.Millisecond)}
	r.read("a.mp4,0,2.5")
	r.read("b.mp4,2.5,4.6")
	next := recording{start: base.Add(10 * time.Second), stop: base.Add(13 * time.Second)}
	next.read("c.mp4,0,3")
	dir := testVideos(t, "a.mp4", "b.mp4", "c.mp4")
	m.save(dir, []recording{r, next})
	for i, want := range []*position{nil, {"a.mp4", 0}, {"a.mp4", 2.25}, {"b.mp4", 0}, nil, nil, {"c.mp4", 0}, {"c.mp4", 1.5}, nil} {
		got := m.Events[i].Video
		if (got == nil) != (want == nil) || got != nil && *got != *want {
			t.Errorf("event %d got %v want %v", i, got, want)
		}
	}
}
func TestMissingClock(t *testing.T) {
	base := time.Now()
	m := match{clocks: []anchor{{base, 1}, {base.Add(time.Second), 2}, {base.Add(8 * time.Second), 9}}}
	m.Events = []event{{GameTime: 1.5}, {GameTime: 3}}
	r := recording{start: base, stop: base.Add(5 * time.Second)}
	r.read("a.mp4,0,5")
	m.link(testVideos(t, "a.mp4"), r)
	if m.Segments[0].GameEnd != nil || m.Events[0].Video == nil || m.Events[1].Video != nil {
		t.Fatal(m.timeline)
	}
}
func TestCollectorShutdown(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan *match, 1)
	go collect(ctx, server.Client(), server.URL, done)
	cancel()
	select {
	case m := <-done:
		if len(m.Gaps) != 1 || len(m.Samples) != 0 {
			t.Fatal(m.timeline)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("collector did not stop")
	}
}
