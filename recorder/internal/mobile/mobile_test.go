package mobile

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const key = "mock-upload-only-secret-123"
const password = "mock-reader-secret"
const file = "game_001_000.mp4"

func TestReview(t *testing.T) {
	root := t.TempDir()
	h := Handler(root, key, password)
	srv := httptest.NewTLSServer(h)
	defer srv.Close()
	request := func(method, path, body string, auth bool, status int) string {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if auth {
			req.SetBasicAuth("coach", password)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Range", "bytes=1-3")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: %d", method, path, w.Code)
		}
		return w.Body.String()
	}
	id := "20260301-123456-100"
	request("GET", "/games", "", false, 401)
	request("PUT", "/upload/"+id+"/"+file, "x", true, 403)
	request("GET", "/"+id+"/"+file, "", true, 404)
	local := t.TempDir()
	write := func(dir, name string, data []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 11; i++ {
		current := fmt.Sprintf("20260301-123456-%d", 100+i)
		dir := filepath.Join(local, current)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		data := []byte("abcd")
		if i == 0 {
			data = append(data, make([]byte, chunk)...)
		}
		write(dir, file, data)
		write(dir, "match_data.json", []byte(`{"champion":"Annie"}`))
		write(dir, "timeline.json", []byte(`{}`))
		write(dir, "private.log", data[:4])
		finish := start(context.Background(), dir, srv.URL, key, srv.Client())
		if !finish() {
			t.Fatal("publish failed")
		}
		target := filepath.Join(root, current)
		got, err := os.ReadFile(filepath.Join(target, file))
		if err != nil || !bytes.Equal(got, data) {
			t.Fatal("incomplete video")
		}
		if i == 0 {
			request("GET", "/"+id+"/"+file, "", false, 401)
			if request("GET", "/"+id+"/"+file, "", true, 206) != "bcd" {
				t.Fatal("range")
			}
			request("POST", "/"+id+"/resume", `{"file":"../secret","seconds":2}`, true, 400)
			request("POST", "/"+id+"/resume", `{"file":"game_001_000.mp4","seconds":42}`, true, 204)
			write(target, "feedback.txt", []byte("feedback"))
			write(target, "coach.mp4", data[:4])
			games := request("GET", "/games", "", true, 200)
			for _, want := range []string{`"seconds":42`, `"coach":true`, `"feedback":"feedback"`} {
				if !strings.Contains(games, want) {
					t.Fatal(games)
				}
			}
			if _, err := os.Stat(filepath.Join(target, "private.log")); !os.IsNotExist(err) {
				t.Fatal("private file transferred")
			}
		}
	}
	request("GET", "/"+id+"/"+file, "", true, 404)
	request("GET", "/"+id+"/coach.mp4", "", true, 206)
	if strings.Contains(request("GET", "/games", "", true, 200), id) {
		t.Fatal("retention")
	}
}

func TestUnfinished(t *testing.T) {
	h := Handler(t.TempDir(), key, password)
	path := "20260301-123456-111"
	put := func(name, body string, status int) {
		r := httptest.NewRequest("PUT", "/upload/"+path+"/"+name, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatal(w.Code)
		}
	}
	put(file+"?offset=1", "abc", 409)
	put(file+"?offset=0", "abc", 204)
	put("finish", `{"Summary":{},"Files":{"game_001_000.mp4":4}}`, 409)
	for _, name := range []string{path, path + ".partial"} {
		r := httptest.NewRequest("GET", "/"+name+"/"+file, nil)
		r.SetBasicAuth("coach", password)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 404 {
			t.Fatal("unfinished accessible")
		}
	}
}

func TestServerOptIn(t *testing.T) {
	t.Setenv("LIVECOACH_UPLOAD", key)
	for _, host := range []string{"", "http://host", "https://user:pw@host", "https://host/path"} {
		t.Setenv("LIVECOACH_SERVER", host)
		if ServerURL() != "" {
			t.Fatal("unsafe host accepted")
		}
	}
	t.Setenv("LIVECOACH_SERVER", "https://example.org/")
	if ServerURL() != "https://example.org" {
		t.Fatal("valid host rejected")
	}
	t.Setenv("LIVECOACH_UPLOAD", "")
	if ServerURL() != "" {
		t.Fatal("missing secret")
	}
}
