package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type libraryEntry struct {
	dir, label, detail string
}

func library(root string) []libraryEntry {
	entries, _ := os.ReadDir(root)
	var games []libraryEntry
	for i := len(entries) - 1; i >= 0; i-- {
		entry := entries[i]
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		if _, err := os.Stat(filepath.Join(dir, "review.html")); err != nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, "match_data.json"))
		var r summary
		if err != nil || json.Unmarshal(data, &r) != nil {
			continue
		}
		name := r.Champion
		if name == "" {
			name = "챔피언 미확인"
		}
		date := entry.Name()
		if len(date) >= 15 && date[8] == '-' {
			date = date[:4] + "." + date[4:6] + "." + date[6:8] + "   " + date[9:11] + ":" + date[11:13]
		}
		status := r.Mission.Status
		if r.Practice {
			status = "연습 녹화"
		}
		if r.Mission.Goal == "" && !r.Practice && r.Mission.Next > 0 {
			r.Mission.Goal = goal(farm, r.Mission.Next)
		}
		detail := strings.TrimSpace(r.Mission.Goal + "   " + r.Action)
		if detail == "" && !r.Practice {
			detail = "이전 경기 · 복기 화면에서 경기 기록을 확인하세요."
		}
		if detail == "" {
			detail = "연습 녹화는 미션에 반영되지 않습니다."
		}
		games = append(games, libraryEntry{dir, date + "      " + name + "   " + r.Position + "      " + status, detail})
	}
	return games
}
