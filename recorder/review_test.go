package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReviewPackage(t *testing.T) {
	const sample = `{"activePlayer":{"riotId":"private#1"},"allPlayers":[
 {"riotId":"private#2","championName":"Other"},
 {"riotId":"private#1","summonerName":"private","championName":"Annie","scores":{"creepScore":61,"kills":0,"deaths":1,"assists":3}}],
 "gameData":{"gameMode":"CLASSIC","gameTime":600.1},
 "events":{"Events":[{"EventID":0,"EventName":"ChampionKill","VictimName":"private","EventTime":599},
 {"EventID":1,"EventName":"GameEnd","EventTime":600.1,"Result":"Win"}]}}`
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) { fmt.Fprint(w, sample) }))
	defer server.Close()
	var m match
	for range 2 {
		m.poll(server.Client(), server.URL)
	}
	root := t.TempDir()
	dir := filepath.Join(root, "match")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "previous_feedback.md"), []byte("10분 CS 60 <script>alert(1)</script>"), 0600); err != nil {
		t.Fatal(err)
	}
	m.save(dir, nil)
	r := m.review()
	if err := r.save(dir); err != nil {
		t.Fatal(err)
	}
	if len(r.rows) != 4 || r.rows[0].Role != "사망" || r.Result != "Win" || r.Champion != "Annie" || r.CS10 == nil || r.CS10.CS != 61 || r.Gaps != 0 {
		t.Fatal(r)
	}
	for _, name := range []string{"match_data.json", "timeline.json", "review.html", "analysis_request.txt", "previous_feedback.md"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || len(b) == 0 || strings.Contains(string(b), "private") {
			t.Fatal(name, err)
		}
		if name == "review.html" && (!strings.Contains(string(b), "10분 CS 61") || strings.Contains(string(b), "<script>alert")) {
			t.Fatal(string(b))
		}
	}
}
func TestTenMinuteReview(t *testing.T) {
	start := time.Now()
	m := match{clocks: []anchor{{start, 599}, {start.Add(time.Second), 600}, {start.Add(2 * time.Second), 601}}}
	m.Samples = []sample{{GameTime: 599, scores: scores{CS: 59}}}
	if m.review().CS10 != nil {
		t.Fatal("early game")
	}
	m.Samples = append(m.Samples, sample{GameTime: 600, scores: scores{CS: 60}})
	if r := m.review(); r.CS10 == nil || r.Video10 != nil {
		t.Fatal(r)
	}
	rec := recording{start: start, stop: start.Add(2 * time.Second)}
	rec.read("game_001_000.mp4,0,1")
	rec.read("game_001_001.mp4,1,2")
	m.link(testVideos(t, "game_001_000.mp4", "game_001_001.mp4"), rec)
	r := m.review()
	if r.Video10 == nil || *r.Video10 != (position{"game_001_001.mp4", 0}) {
		t.Fatal(r)
	}
	if err := r.save(t.TempDir()); err != nil {
		t.Fatal(err)
	}
}

func TestPracticeReviewDiagnostics(t *testing.T) {
	dir := t.TempDir()
	m := match{practice: true}
	m.miss(time.Now(), "api_unavailable")
	m.miss(time.Now(), "incomplete_events")
	m.Events = []event{{ID: 0, Name: "ChampionKill", Role: "assist", GameTime: 5}, {ID: 1, Name: "DragonKill", GameTime: 10}}
	r := m.save(dir, nil)
	if err := r.save(dir); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "review.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"60초 테스트 복기", "게임 API 연결 실패 1회", "이벤트 정보 누락 1회", "내 어시스트", "드래곤 처치", "시각 관측 누락"} {
		if !strings.Contains(string(b), want) {
			t.Error(want)
		}
	}
	if strings.Contains(string(b), `id="mission"`) || r.Mission.Next != 0 {
		t.Error("practice proposed mission")
	}
}
