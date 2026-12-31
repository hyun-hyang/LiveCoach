package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLibrary(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"20260101-120000-001", "20260102-120000-002", "broken"} {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if name == "broken" {
			continue
		}
		row := scoreFixture(600, 64)
		row.Champion = "Annie"
		if err := saveReview(dir, []observation{row}, &matchSession{}); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(name, "20260101") {
			if err := os.WriteFile(filepath.Join(dir, "match_data.json"), []byte(`{"Mission":{"Next":65,"Status":"달성"}}`), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	games := library(root)
	if len(games) != 2 || !strings.Contains(games[0].label, "Annie") || !strings.Contains(games[0].detail, "Q") || !strings.Contains(games[1].detail, "65") {
		t.Fatal(games)
	}
}
