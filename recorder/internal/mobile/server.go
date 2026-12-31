package mobile

import (
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"sync"
)

//go:embed phone.html
var page []byte
var matchID = regexp.MustCompile(`^[0-9]{8}-[0-9]{6}-[0-9]+$`)

func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }
func Handler(root, upload, password string) http.Handler {
	return handler(root, upload, password, false)
}
func handler(root, upload, password string, local bool) http.Handler {
	if len(upload) < 24 || len(password) < 12 || upload == password {
		panic("Set separate LIVECOACH_UPLOAD (24+) and LIVECOACH_VIEW (12+) secrets")
	}
	var mu sync.Mutex
	list := func() []string {
		ids := []string{}
		dirs, _ := os.ReadDir(root)
		for _, d := range dirs {
			if !d.IsDir() || !matchID.MatchString(d.Name()) {
				continue
			}
			if _, err := os.Stat(filepath.Join(root, d.Name(), "match_data.json")); err == nil {
				ids = append(ids, d.Name())
			}
		}
		sort.Sort(sort.Reverse(sort.StringSlice(ids)))
		return ids
	}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /upload/{id}/{file}", func(w http.ResponseWriter, r *http.Request) {
		if !same(r.Header.Get("Authorization"), "Bearer "+upload) {
			w.WriteHeader(403)
			return
		}
		id, name := r.PathValue("id"), r.PathValue("file")
		if !matchID.MatchString(id) || (!video.MatchString(name) && name != "finish") {
			w.WriteHeader(400)
			return
		}
		limit := int64(chunk)
		if name == "finish" {
			limit = 16 << 20
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
		if err != nil || len(data) == 0 {
			w.WriteHeader(400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		dir := filepath.Join(root, id)
		if _, err := os.Stat(dir); err == nil {
			if name == "finish" && !local {
				w.WriteHeader(204)
			} else {
				w.WriteHeader(409)
			}
			return
		}
		if local {
			ids := list()
			if len(ids) >= 10 && id <= ids[9] {
				w.WriteHeader(409)
				return
			}
			if len(ids) >= 10 {
				job, _ := os.ReadFile(filepath.Join(root, ids[9], "job"))
				switch string(job) {
				case "queued", "sampling", "analyzing", "rendering":
					w.WriteHeader(423)
					return
				}
			}
		}
		stage := dir + ".partial"
		if os.MkdirAll(stage, 0700) != nil {
			w.WriteHeader(500)
			return
		}
		if name != "finish" {
			if local {
				if free := available(root); free != 0 && free < 1<<30 {
					w.WriteHeader(507)
					return
				}
			}
			at, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
			if err != nil || at < 0 {
				w.WriteHeader(400)
				return
			}
			f, err := os.OpenFile(filepath.Join(stage, name), os.O_CREATE|os.O_WRONLY, 0600)
			if err != nil {
				w.WriteHeader(500)
				return
			}
			info, err := f.Stat()
			if err != nil || at > info.Size() {
				f.Close()
				w.WriteHeader(409)
				return
			}
			_, err = f.WriteAt(data, at)
			if f.Close() != nil || err != nil {
				w.WriteHeader(500)
				return
			}
		} else {
			var m manifest
			if json.Unmarshal(data, &m) != nil || len(m.Summary) == 0 || m.Summary[0] != '{' {
				w.WriteHeader(400)
				return
			}
			entries, err := os.ReadDir(stage)
			if err != nil {
				w.WriteHeader(500)
				return
			}
			for _, e := range entries {
				if video.MatchString(e.Name()) && m.Files[e.Name()] == 0 {
					w.WriteHeader(409)
					return
				}
			}
			for file, size := range m.Files {
				if !video.MatchString(file) || size <= 0 {
					w.WriteHeader(400)
					return
				}
				info, err := os.Stat(filepath.Join(stage, file))
				if err != nil || info.Size() != size {
					w.WriteHeader(409)
					return
				}
			}
			if local && r.URL.Query().Get("coach") == "1" {
				if os.WriteFile(filepath.Join(stage, "job"), []byte("queued"), 0600) != nil {
					w.WriteHeader(500)
					return
				}
			}
			if os.WriteFile(filepath.Join(stage, "match_data.json"), m.Summary, 0600) != nil ||
				os.WriteFile(filepath.Join(stage, "timeline.json"), m.Timeline, 0600) != nil || os.Rename(stage, dir) != nil {
				w.WriteHeader(500)
				return
			}
			ids := list()
			for i, id := range ids {
				if i < 10 {
					continue
				}
				old := filepath.Join(root, id)
				files, _ := os.ReadDir(old)
				for _, f := range files {
					if video.MatchString(f.Name()) {
						os.Remove(filepath.Join(old, f.Name()))
					}
				}
			}
		}
		w.WriteHeader(204)
	})
	view := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		user, pw, ok := r.BasicAuth()
		if !ok || user != "coach" || !same(password, pw) {
			w.Header().Set("WWW-Authenticate", `Basic realm="LiveCoach"`)
			w.WriteHeader(401)
			return
		}
		if r.Method == "POST" {
			id := r.PathValue("id")
			if !matchID.MatchString(id) || r.Header.Get("Content-Type") != "application/json" {
				w.WriteHeader(400)
				return
			}
			if local && r.Pattern == "POST /{id}/coach" {
				mu.Lock()
				defer mu.Unlock()
				dir := filepath.Join(root, id)
				if _, err := os.Stat(filepath.Join(dir, "match_data.json")); err != nil {
					w.WriteHeader(404)
					return
				}
				job, _ := os.ReadFile(filepath.Join(dir, "job"))
				if len(job) > 0 && string(job) != "failed" && string(job) != "partial" {
					w.WriteHeader(409)
					return
				}
				if len(job) == 0 {
					for _, n := range []string{"feedback.txt", "coach.mp4"} {
						if _, err := os.Stat(filepath.Join(dir, n)); err == nil {
							w.WriteHeader(409)
							return
						}
					}
				}
				tmp := filepath.Join(dir, "job.tmp")
				if os.WriteFile(tmp, []byte("queued"), 0600) != nil || os.Rename(tmp, filepath.Join(dir, "job")) != nil {
					w.WriteHeader(500)
					return
				}
				w.WriteHeader(202)
				return
			}
			var pos struct {
				File    string  `json:"file"`
				Seconds float64 `json:"seconds"`
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&pos) != nil || pos.Seconds < 0 || (!video.MatchString(pos.File) && pos.File != "coach.mp4") {
				w.WriteHeader(400)
				return
			}
			dir := filepath.Join(root, id)
			if _, err := os.Stat(filepath.Join(dir, pos.File)); err != nil {
				w.WriteHeader(404)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			data, _ := json.Marshal(pos)
			tmp := filepath.Join(dir, "resume.tmp")
			if os.WriteFile(tmp, data, 0600) != nil || os.Rename(tmp, filepath.Join(dir, "resume.json")) != nil {
				w.WriteHeader(500)
				return
			}
			w.WriteHeader(204)
			return
		}
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		case "/games":
			ids := list()
			if local {
				w.Header().Set("X-LiveCoach-Local", "1")
				w.Header().Set("X-LiveCoach-Free", strconv.FormatUint(available(root), 10))
			}
			games := []map[string]any{}
			for _, id := range ids[:min(10, len(ids))] {
				dir := filepath.Join(root, id)
				summary, err := os.ReadFile(filepath.Join(dir, "match_data.json"))
				if err != nil {
					continue
				}
				resume, _ := os.ReadFile(filepath.Join(dir, "resume.json"))
				feedback, _ := os.ReadFile(filepath.Join(dir, "feedback.txt"))
				files, _ := os.ReadDir(dir)
				originals := []string{}
				coach := false
				for _, f := range files {
					if !f.Type().IsRegular() {
						continue
					}
					if video.MatchString(f.Name()) {
						originals = append(originals, f.Name())
					}
					if f.Name() == "coach.mp4" {
						coach = true
					}
				}
				job, _ := os.ReadFile(filepath.Join(dir, "job"))
				var analysis struct {
					Goal   string `json:"goal"`
					Scenes []struct {
						Frame   int     `json:"frame"`
						File    string  `json:"file"`
						Seconds float64 `json:"seconds"`
						Caption string  `json:"caption"`
					} `json:"scenes"`
				}
				if data, err := os.ReadFile(filepath.Join(dir, "analysis.json")); err == nil {
					_ = json.Unmarshal(data, &analysis)
				}
				games = append(games, map[string]any{"job": string(job), "analysis": analysis, "resume": json.RawMessage(resume), "id": id, "summary": json.RawMessage(summary), "files": originals, "coach": coach, "feedback": string(feedback)})
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(games)
			return
		}
		id, file := filepath.Base(filepath.Dir(r.URL.Path)), filepath.Base(r.URL.Path)
		if matchID.MatchString(id) && r.URL.Path == "/"+id+"/"+file && (video.MatchString(file) || file == "coach.mp4") {
			http.ServeFile(w, r, filepath.Join(root, id, file))
			return
		}
		http.NotFound(w, r)
	}
	mux.HandleFunc("GET /", view)
	mux.HandleFunc("POST /{id}/resume", view)
	if local {
		mux.HandleFunc("POST /{id}/coach", view)
	}
	return mux
}
