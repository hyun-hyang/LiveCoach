package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMissionHistory(t *testing.T) {
	root := t.TempDir()
	run := func(name string, practice bool, rows ...observation) summary {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := saveReview(dir, rows, &matchSession{practice: practice}); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(dir, "match_data.json"))
		var r summary
		if err != nil || json.Unmarshal(b, &r) != nil {
			t.Fatal(err)
		}
		return r
	}
	if run("01", false, scoreFixture(599, 61)).Mission.Status != "첫 경기" {
		t.Fatal()
	}
	run("02", true, scoreFixture(600, 72))
	if r := run("03", false, scoreFixture(598, 59), scoreFixture(603, 60)); r.Mission.Status != "평가 보류" || len(r.History) != 1 {
		t.Fatal(r)
	}
	if r := run("04", false, scoreFixture(600, 60)); r.Mission.Status != "달성" || r.Mission.Next != 65 {
		t.Fatal(r)
	}
	if r := run("05", false, scoreFixture(599, 61), scoreFixture(604, 63)); r.Mission.Status != "미달성" {
		t.Fatal(r)
	}
	if r := run("06", false, scoreFixture(620, 72)); r.Mission.Status != "평가 보류" {
		t.Fatal(r)
	}
}

func TestChampionPlan(t *testing.T) {
	root := t.TempDir()
	play := func(id, champ, pos string, d, a int) summary {
		dir := filepath.Join(root, id)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		row := scoreFixture(600, 50)
		row.Champion, row.Position = champ, pos
		row.Scores.Deaths = d
		row.Scores.Assists = a
		if err := saveReview(dir, []observation{row}, &matchSession{}); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(dir, "match_data.json"))
		var r summary
		if err != nil || json.Unmarshal(b, &r) != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := play("01", "Annie", "MIDDLE", 2, 0); r.Mission.NextKind != survive {
		t.Fatal(r)
	}
	if r := play("02", "Lux", "UTILITY", 0, 0); r.Mission.NextKind != teamwork || len(r.History) != 0 {
		t.Fatal(r)
	}
	if r := play("03", "Lux", "MIDDLE", 0, 1); len(r.History) != 0 || r.Mission.NextKind != farm {
		t.Fatal(r)
	}
	if r := play("04", "Lux", "UTILITY", 0, 1); r.Mission.Status != "달성" || len(r.History) != 1 {
		t.Fatal(r)
	}
	if r := play("05", "Annie", "MIDDLE", 1, 0); r.Mission.Status != "달성" || r.Mission.NextKind != farm || len(r.History) != 1 {
		t.Fatal(r)
	}
}

func TestDeathBoundary(t *testing.T) {
	for _, tc := range []struct {
		before, after int
		want          string
	}{{1, 2, "평가 보류"}, {1, 1, "달성"}, {2, 2, "미달성"}} {
		m := result{Kind: survive, Target: 1}
		assess(&summary{TenTime: 599, AfterTime: 604, TenScores: &scores{Deaths: tc.before}, AfterScores: &scores{Deaths: tc.after}}, &m)
		if m.Status != tc.want {
			t.Fatal(m)
		}
	}
}
