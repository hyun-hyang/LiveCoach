package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type result struct {
	Kind, NextKind, Previous, Goal, Observed string
	CSLevel                                  int
	Match                                    string
	Target                                   int
	Status                                   string
	Next                                     int
}
type historyItem struct {
	Result result
	CS     *int
	Time   float64
}

func history(dir, champion, position string) []historyItem {
	var items []historyItem
	root := filepath.Dir(dir)
	entries, _ := os.ReadDir(root)
	for i := len(entries) - 1; i >= 0 && len(items) < 10; i-- {
		entry := entries[i]
		if !entry.IsDir() || entry.Name() >= filepath.Base(dir) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, entry.Name(), "match_data.json"))
		if err != nil {
			continue
		}
		var prev struct {
			Champion, Position string
			Mission            result
			TenCS              *int
			TenTime            float64
			Practice           bool
		}
		if json.Unmarshal(b, &prev) != nil || !strings.EqualFold(prev.Champion, champion) || prev.Position != position || prev.Practice || prev.Mission.Next <= 0 || prev.Mission.Match != entry.Name() {
			continue
		}
		items = append(items, historyItem{prev.Mission, prev.TenCS, prev.TenTime})
	}
	return items
}

const (
	farm     = "cs"
	survive  = "deaths"
	teamwork = "assists"
)

func goal(kind string, n int) string {
	switch kind {
	case survive:
		return fmt.Sprintf("10분 데스 %d회 이하", n)
	case teamwork:
		return fmt.Sprintf("10분 어시스트 %d회 이상", n)
	default:
		return fmt.Sprintf("10분 CS %d개 이상", n)
	}
}

func metric(s *scores, kind string) *int {
	if s == nil {
		return nil
	}
	switch kind {
	case survive:
		return &s.Deaths
	case teamwork:
		return &s.Assists
	default:
		return &s.CS
	}
}

func assess(r *summary, m *result) {
	m.Status = "평가 보류"
	m.Previous = goal(m.Kind, m.Target)
	before, after := metric(r.TenScores, m.Kind), metric(r.AfterScores, m.Kind)
	if before == nil {
		return
	}
	m.Observed = fmt.Sprintf("%s · %d", clock(r.TenTime), *before)
	if after != nil {
		m.Observed += fmt.Sprintf(" → %s · %d", clock(r.AfterTime), *after)
		if *after < *before {
			return
		}
	}
	// Each counter only increases. Evaluate only if both bounds agree.
	pass := func(v int) bool {
		if m.Kind == survive {
			return v <= m.Target
		}
		return v >= m.Target
	}
	needsLaterSample := *before < m.Target
	if m.Kind == survive {
		needsLaterSample = *before <= m.Target
	}
	if r.TenTime != 600 && needsLaterSample && (after == nil || pass(*before) != pass(*after)) {
		return
	}
	m.Status = "미달성"
	if pass(*before) {
		m.Status = "달성"
	}
}

func plan(dir string, r *summary) {
	if r.Practice {
		return
	}
	r.History = history(dir, r.Champion, r.Position)
	m := result{Match: filepath.Base(dir), Status: "첫 경기", CSLevel: 60}
	if len(r.History) > 0 {
		prev := r.History[0].Result
		m.Kind, m.Target, m.CSLevel = prev.NextKind, prev.Next, prev.CSLevel
		if m.Kind == "" {
			m.Kind = farm
			m.CSLevel = m.Target
		}
		assess(r, &m)
		if m.Status == "달성" && m.Kind == farm {
			m.CSLevel = min(m.CSLevel+5, 90)
		}
	}
	m.NextKind, m.Next = farm, m.CSLevel
	switch {
	case m.Status == "평가 보류":
		m.NextKind, m.Next = m.Kind, m.Target
	case r.TenScores != nil && r.TenScores.Deaths > 1:
		m.NextKind, m.Next = survive, 1
	case r.Position == "UTILITY" || r.Position == "SUPPORT" || r.Position == "JUNGLE":
		m.NextKind, m.Next = teamwork, 1
	}
	m.Goal = goal(m.NextKind, m.Next)
	r.Mission = m
	r.Action = advice(r.Champion, m.NextKind)
}

func advice(champion, kind string) string {
	tips := [3]string{"견제 전에 체력이 낮은 미니언의 막타부터 챙기세요.", "강을 건너기 전에 상대 정글 위치를 확인하세요.", "아군이 교전을 시작할 때 합류 가능한 거리를 확인하세요."}
	switch strings.ToLower(champion) {
	case "annie", "애니":
		tips = [3]string{"Q로 막타를 잡아 마나를 돌려받는 연습을 하세요.", "시야가 없는 쪽으로 나가기 전에 기절 중첩을 확인하세요.", "아군이 진입할 때 기절을 연계하세요."}
	case "ahri", "아리":
		tips = [3]string{"Q가 돌아오는 경로에 체력이 낮은 미니언을 맞춰 보세요.", "상대 정글이 보이지 않으면 매혹을 탈출용으로 남겨 두세요.", "아군의 이동 방해 효과가 끝날 때 매혹을 이어 보세요."}
	case "lux", "럭스":
		tips = [3]string{"E를 터뜨리기 전에 원거리 미니언의 체력을 확인하세요.", "강가 시야를 직접 확인하기 전에 E로 수풀을 살피세요.", "교전 중인 아군에게 W 보호막을 맞혀 보세요."}
	}
	switch kind {
	case survive:
		return tips[1]
	case teamwork:
		return tips[2]
	default:
		return tips[0]
	}
}
