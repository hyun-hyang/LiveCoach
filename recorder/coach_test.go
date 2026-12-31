package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCoach(t *testing.T) {
	dir := t.TempDir()
	if err := saveReview(dir, []observation{scoreFixture(600, 52)}, &matchSession{}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if strings.Contains(string(b), dir) || !strings.Contains(string(b), "52") {
			t.Error("unexpected input")
		}
		fmt.Fprint(w, `{"done":true,"response":"복기 결과"}`)
	}))
	defer srv.Close()
	if err := analyze(context.Background(), srv.Client(), srv.URL, dir, "mock"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "feedback.txt"))
	if err != nil || !strings.Contains(string(b), "복기 결과") {
		t.Fatal(err)
	}
}
