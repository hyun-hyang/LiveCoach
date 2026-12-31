package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const mockGame = `{"gameData":{"gameTime":599.5},"activePlayer":{"riotId":"Example#1","summonerName":"Sample"},"allPlayers":[{"riotId":"Example#2","summonerName":"Sample","scores":{"creepScore":85}},{"riotId":"Example#1","rawChampionName":"game_character_displayname_Annie","position":"MIDDLE","scores":{"creepScore":58,"kills":0,"deaths":2,"assists":1}}]}`

type observation struct {
	Champion, Position string
	GameTime           float64
	Scores             scores
}
type matchSession struct{ practice bool }

func scoreFixture(sec float64, cs int) observation {
	return observation{GameTime: sec, Scores: scores{CS: cs}}
}
func saveReview(dir string, rows []observation, s *matchSession) error {
	m := match{practice: s.practice}
	for _, row := range rows {
		m.champion, m.position = row.Champion, row.Position
		m.Samples = append(m.Samples, sample{GameTime: row.GameTime, scores: row.Scores})
	}
	r := m.save(dir, nil)
	return r.save(dir)
}
func TestTimeline(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, mockGame) }))
	defer srv.Close()
	var m match
	m.poll(srv.Client(), srv.URL)
	dir := t.TempDir()
	r := m.save(dir, nil)
	if err := r.save(dir); err != nil {
		t.Fatal(err)
	}
	if r.Champion != "Annie" || r.Position != "MIDDLE" || r.Last == nil || r.Last.CS != 58 || r.Mission.NextKind != survive {
		t.Fatal(r)
	}
	for _, name := range []string{"timeline.json", "match_data.json", "review.html"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || strings.Contains(string(b), "Example#") || strings.Contains(string(b), `"Sample"`) || name == "review.html" && !strings.Contains(string(b), r.Mission.Goal) {
			t.Fatal(name, err)
		}
	}
}
func TestMissingScores(t *testing.T) {
	for why, body := range map[string]string{
		"invalid_data":      "{}",
		"player_unknown":    strings.Replace(mockGame, "Example#1", "Example#3", 1),
		"incomplete_scores": strings.Replace(mockGame, "creepScore\":58", "other\":58", 1),
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
		var m match
		m.poll(srv.Client(), srv.URL)
		srv.Close()
		if len(m.Samples) != 0 || len(m.Gaps) != 1 || m.Gaps[0].Failures[0].Reason != why {
			t.Error(why)
		}
	}
}
