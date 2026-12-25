package main

import "sort"

type entry struct {
	Game       float64
	Kind, Role string
	ID         *int
	Score      *scores
	Video      *position
}
type summary struct {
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
	summary
	Segments []segment
	Mission  string
	rows     []entry
}

func (m *match) review() review {
	r := review{Segments: m.Segments}
	r.Mode, r.Champion, r.Result = m.mode, m.champion, m.result
	r.Samples, r.Events, r.Gaps = len(m.Samples), len(m.Events), len(m.Gaps)
	for i := range m.Samples {
		s := &m.Samples[i]
		r.Last = s
		video := m.positions[s.GameTime]
		if int(s.GameTime) == 600 && r.CS10 == nil {
			r.CS10, r.Video10 = s, video
		}
		r.rows = append(r.rows, entry{Game: s.GameTime, Score: &s.scores, Video: video})
	}
	roles := map[string]string{"victim": "사망", "killer": "처치", "assist": "도움"}
	for _, e := range m.Events {
		r.rows = append(r.rows, entry{Game: e.GameTime, Kind: e.Name, Role: roles[e.Role], ID: &e.ID, Video: e.Video})
	}
	sort.SliceStable(r.rows, func(i, j int) bool { return r.rows[i].Game < r.rows[j].Game })
	return r
}
