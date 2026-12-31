package main

import "sort"

type entry struct {
	Gap        string
	Game       float64
	Kind, Role string
	ID         *int
	Score      *scores
	Video      *position
}
type summary struct {
	Position, Action       string
	Practice               bool
	Mission                result
	History                []historyItem
	TenCS                  *int
	TenTime, AfterTime     float64
	TenScores, AfterScores *scores
	Evidence               *position
	Highlights             []event `json:"highlights,omitempty"`

	Last     *sample   `json:"lastObserved"`
	Samples  int       `json:"sampleCount"`
	Events   int       `json:"eventCount"`
	Gaps     int       `json:"gapCount"`
	CS10     *sample   `json:"csAt10Minutes"`
	Video10  *position `json:"videoAt10Minutes"`
	Mode     string    `json:"gameMode"`
	Champion string    `json:"champion"`
	Result   string    `json:"result"`
}
type review struct {
	Server   string
	Drive    bool
	Failures map[string]int
	summary
	Segments []segment
	Feedback string
	rows     []entry
}

func (m *match) review() review {
	r := review{Segments: m.Segments, Failures: map[string]int{}}
	for _, gap := range m.Gaps {
		for _, f := range gap.Failures {
			r.Failures[f.Reason]++
		}
	}
	r.Practice, r.Position = m.practice, m.position
	r.Highlights = m.Events
	r.Mode, r.Champion, r.Result = m.mode, m.champion, m.result
	r.Samples, r.Events, r.Gaps = len(m.Samples), len(m.Events), len(m.Gaps)
	for i := range m.Samples {
		s := &m.Samples[i]
		r.Last = s
		video := m.positions[s.GameTime]
		if s.GameTime >= 594 && s.GameTime <= 600 {
			r.TenCS, r.TenScores, r.TenTime, r.Evidence = &s.CS, &s.scores, s.GameTime, video
		}
		if s.GameTime > 600 && s.GameTime <= 606 && r.AfterScores == nil {
			r.AfterScores, r.AfterTime = &s.scores, s.GameTime
		}
		if int(s.GameTime) == 600 && r.CS10 == nil {
			r.CS10, r.Video10 = s, video
		}
		r.rows = append(r.rows, entry{Game: s.GameTime, Gap: "no_video", Score: &s.scores, Video: video})
	}
	roles := map[string]string{"victim": "사망", "killer": "처치", "assist": "도움"}
	for _, e := range m.Events {
		r.rows = append(r.rows, entry{Game: e.GameTime, Kind: e.Name, Gap: e.Gap, Role: roles[e.Role], ID: &e.ID, Video: e.Video})
	}
	sort.SliceStable(r.rows, func(i, j int) bool { return r.rows[i].Game < r.rows[j].Game })
	return r
}

func failureName(code string) string {
	switch code {
	case "api_unavailable":
		return "게임 API 연결 실패"
	case "invalid_data":
		return "응답 형식 또는 게임 시각 오류"
	case "player_unknown":
		return "본인 식별 실패"
	case "incomplete_scores":
		return "개인 기록 누락"
	case "incomplete_events":
		return "이벤트 정보 누락"
	}
	return code
}

var eventNames = map[string]string{
	"GameStart": "경기 시작", "GameEnd": "경기 종료", "ChampionKill": "챔피언 처치",
	"FirstBlood": "선취점", "FirstBrick": "첫 포탑 파괴", "TurretKilled": "포탑 파괴",
	"InhibKilled": "억제기 파괴", "InhibRespawningSoon": "억제기 재생성 임박", "InhibRespawned": "억제기 재생성",
	"DragonKill": "드래곤 처치", "BaronKill": "바론 처치", "HeraldKill": "전령 처치",
	"Multikill": "연속 처치", "Ace": "전멸", "MinionsSpawning": "미니언 생성",
	"HordeKill": "공허 유충 처치", "AtakhanKill": "아타칸 처치",
}

func (e entry) Label() string {
	if e.Kind == "ChampionKill" {
		switch e.Role {
		case "사망":
			return "내 사망"
		case "처치":
			return "내 킬"
		case "도움":
			return "내 어시스트"
		}
	}
	name := eventNames[e.Kind]
	if name == "" {
		name = e.Kind
	}
	if e.Role != "" {
		name += " · 본인 " + e.Role
	}
	return name
}
