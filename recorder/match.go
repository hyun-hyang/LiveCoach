package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type identity struct{ RiotID, SummonerName string }
type scores struct {
	CS      int `json:"creepScore"`
	Kills   int `json:"kills"`
	Deaths  int `json:"deaths"`
	Assists int `json:"assists"`
}
type sample struct {
	ObservedAt *time.Time `json:"observedAt,omitempty"`
	GameTime   float64    `json:"gameTime"`
	scores
}
type event struct {
	Gap      string    `json:"videoGap,omitempty"`
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	GameTime float64   `json:"gameTime"`
	Role     string    `json:"playerRole,omitempty"`
	Video    *position `json:"video"`
}
type response struct {
	ActivePlayer identity
	AllPlayers   []struct {
		identity
		ChampionName, RawChampionName, Position string
		Scores                                  struct{ CreepScore, Kills, Deaths, Assists *int }
	}
	GameData struct {
		GameTime *float64
		GameMode string
	}
	Events struct {
		Events []struct {
			EventID                        *int
			EventName                      string
			EventTime                      *float64
			KillerName, VictimName, Result string
			Assisters                      []string
		}
	}
}

// Match a full Riot ID first. Never guess from a non-unique display name.
func (r response) player() (identity, *scores, string) {
	a := r.ActivePlayer
	var id identity
	var stats *scores
	for _, p := range r.AllPlayers {
		if a.RiotID != "" && p.RiotID != "" {
			if a.RiotID != p.RiotID {
				continue
			}
		} else if a.SummonerName == "" || a.SummonerName != p.SummonerName {
			continue
		}
		if stats != nil {
			return identity{}, nil, "player_unknown"
		}
		id = p.identity
		s := p.Scores
		if s.CreepScore == nil || s.Kills == nil || s.Deaths == nil || s.Assists == nil {
			return identity{}, nil, "incomplete_scores"
		}
		stats = &scores{*s.CreepScore, *s.Kills, *s.Deaths, *s.Assists}
	}
	for _, p := range r.AllPlayers {
		if p.identity != id && p.SummonerName == id.SummonerName {
			id.SummonerName = ""
		}
	}
	if stats == nil {
		return identity{}, nil, "player_unknown"
	}
	return id, stats, ""
}
func (id identity) matches(name string) bool {
	return name != "" && (name == id.RiotID || name == id.SummonerName)
}

type timeline struct {
	Samples  []sample  `json:"samples"`
	Events   []event   `json:"events"`
	Segments []segment `json:"segments"`
	Gaps     []gap     `json:"collectionGaps"`
}
type failure struct {
	At     time.Time `json:"observedAt"`
	Reason string    `json:"reason"`
}
type gap struct {
	Failures []failure `json:"failures"`
	After    *float64  `json:"afterGameTime"`
	Before   *float64  `json:"beforeGameTime"`
	Misses   int       `json:"missedPolls"`
}
type match struct {
	timeline
	positions                        map[float64]*position
	mode, champion, result, position string
	practice                         bool
	clocks                           []anchor
	seen                             map[int]int
}

func (m *match) poll(c *http.Client, url string) {
	var r response
	start := time.Now()
	reason := "api_unavailable"
	resp, err := c.Get(url)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			reason = "invalid_data"
			data, e := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
			if e == nil && json.Unmarshal(data, &r) == nil && r.GameData.GameTime != nil {
				m.observe(start.Add(time.Since(start)/2), r)
				return
			}
		}
	}
	m.miss(start.Add(time.Since(start)/2), reason)
}
func (m *match) miss(at time.Time, reason string) {
	if len(m.Gaps) == 0 || m.Gaps[len(m.Gaps)-1].Before != nil {
		var g gap
		if n := len(m.clocks); n > 0 {
			g.After = &m.clocks[n-1].game
		}
		m.Gaps = append(m.Gaps, g)
	}
	g := &m.Gaps[len(m.Gaps)-1]
	g.Misses++
	g.Failures = append(g.Failures, failure{at.UTC(), reason})
}
func (m *match) observe(at time.Time, r response) {
	t := *r.GameData.GameTime
	id, s, reason := r.player()
	if r.GameData.GameMode != "" {
		m.mode = r.GameData.GameMode
	}
	for _, p := range r.AllPlayers {
		if id.matches(p.RiotID) || id.matches(p.SummonerName) {
			if p.Position != "" {
				m.position = p.Position
			}
			if key, ok := strings.CutPrefix(p.RawChampionName, "game_character_displayname_"); ok && key != "" {
				m.champion = key
			} else if p.ChampionName != "" {
				m.champion = p.ChampionName
			}
		}
	}
	eventsMissing := r.Events.Events == nil
	if s != nil {
		utc := at.UTC()
		m.Samples = append(m.Samples, sample{ObservedAt: &utc, GameTime: t, scores: *s})
	}
	if m.seen == nil {
		m.seen = make(map[int]int)
	}
	for _, e := range r.Events.Events {
		if e.EventID == nil || e.EventTime == nil || e.EventName == "" {
			eventsMissing = true
			continue
		}
		if e.EventName == "GameEnd" {
			m.result = e.Result
		}
		var role string
		switch {
		case id.matches(e.VictimName):
			role = "victim"
		case id.matches(e.KillerName):
			role = "killer"
		default:
			for _, a := range e.Assisters {
				if id.matches(a) {
					role = "assist"
					break
				}
			}
		}
		if i, ok := m.seen[*e.EventID]; ok {
			if role != "" {
				m.Events[i].Role = role
			}
			continue
		}
		m.seen[*e.EventID] = len(m.Events)
		m.Events = append(m.Events, event{ID: *e.EventID, Name: e.EventName, GameTime: *e.EventTime, Role: role})
	}
	if reason == "" && eventsMissing {
		reason = "incomplete_events"
	}
	if reason != "" {
		m.miss(at, reason)
	} else if n := len(m.Gaps); n > 0 && m.Gaps[n-1].Before == nil {
		m.Gaps[n-1].Before = &t
	}
	m.clocks = append(m.clocks, anchor{at, t})
}

// Only the collector owns match until the recorder joins it at shutdown.
func collect(ctx context.Context, c *http.Client, url string, done chan<- *match) {
	m := &match{timeline: timeline{Samples: []sample{}, Events: []event{}, Segments: []segment{}, Gaps: []gap{}}}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	m.poll(c, url)
	for {
		select {
		case <-ctx.Done():
			done <- m
			return
		case <-tick.C:
			if ctx.Err() == nil {
				m.poll(c, url)
			}
		}
	}
}
func (m *match) save(dir string, runs []recording) review {
	sort.SliceStable(m.Events, func(i, j int) bool { return m.Events[i].GameTime < m.Events[j].GameTime })
	for _, r := range runs {
		m.link(dir, r)
	}
	for i := range m.Events {
		e := &m.Events[i]
		if e.Video == nil {
			e.Gap = m.videoGap(e.GameTime)
		}
	}
	review := m.review()
	plan(dir, &review.summary)
	summary := review.summary
	if summary.Gaps > 0 {
		fmt.Println("경기 데이터 일부 누락 · timeline.json 확인")
	}
	for name, v := range map[string]any{"match_data.json": summary, "timeline.json": m.timeline} {
		data, err := json.MarshalIndent(v, "", "  ")
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, name), data, 0600)
		}
		if err != nil {
			fmt.Println("경기 데이터 저장 실패", name, err)
		}
	}
	return review
}
