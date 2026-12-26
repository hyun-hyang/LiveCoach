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
