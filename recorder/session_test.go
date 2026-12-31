package main

import (
	"context"
	"testing"
	"time"
)

func TestSession(t *testing.T) {
	var s session
	start := time.Unix(100, 0)
	for _, step := range []struct {
		sec              int
		present, expired bool
	}{
		{0, false, false}, {599, false, false}, {600, false, true},
		{601, true, false}, {602, false, false}, {613, false, false}, {614, true, false},
		{620, false, false}, {632, false, true},
	} {
		if s.expired(start.Add(time.Duration(step.sec)*time.Second), step.present) != step.expired {
			t.Fatal(step)
		}
	}
}

func TestWaitReason(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range []leagueState{{}, {client: true}, {game: true}} {
		reason := s.waitReason()
		if reason == "" || seen[reason] {
			t.Fatal(reason)
		}
		seen[reason] = true
	}
	if (leagueState{client: true, game: true}).waitReason() != (leagueState{game: true}).waitReason() {
		t.Fatal("game should take precedence")
	}
}

func TestUploadOnlyAfterExit(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	if finishedGame(ctx, nil, true) || finishedGame(ctx, context.Canceled, false) || !finishedGame(ctx, nil, false) {
		t.Fatal("game-end gate")
	}
	cancel()
	if finishedGame(ctx, nil, false) {
		t.Fatal("manual stop must stay local")
	}
}
