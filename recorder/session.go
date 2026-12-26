package main

import "time"

// Allow time for Riot sign-in. Once a client has appeared, tolerate brief restarts.
type session struct {
	seen    bool
	missing time.Time
}

func (s *session) expired(now time.Time, present bool) bool {
	if present {
		s.seen = true
		s.missing = time.Time{}
		return false
	}
	if s.missing.IsZero() {
		s.missing = now
	}
	grace := 10 * time.Minute
	if s.seen {
		grace = 12 * time.Second
	}
	return now.Sub(s.missing) >= grace
}

type leagueState struct{ client, game, foreground bool }

func (s leagueState) waitReason() string {
	switch {
	case s.game:
		return "경기 프로세스 확인 · 롤 게임 창을 맨 앞으로 가져오세요"
	case s.client:
		return "클라이언트 확인 · 경기 프로세스 대기"
	default:
		return "롤 클라이언트 및 경기 프로세스가 보이지 않습니다"
	}
}
