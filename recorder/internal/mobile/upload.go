package mobile

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const chunk = 4 << 20

var video = regexp.MustCompile(`^game_[0-9]{3,}_[0-9]{3,}\.mp4$`)

type manifest struct {
	Summary  json.RawMessage
	Timeline json.RawMessage
	Files    map[string]int64
}

func ServerURL() string {
	host, key := os.Getenv("LIVECOACH_SERVER"), os.Getenv("LIVECOACH_UPLOAD")
	u, err := url.Parse(host)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || len(key) < 24 || u.Path != "" && u.Path != "/" {
		return ""
	}
	return strings.TrimRight(host, "/")
}

// Start tails fragmented MP4s without blocking capture. Call the returned
// function once after the encoder and the local report have finished.
func Start(parent context.Context, dir string) func() bool {
	host := ServerURL()
	if host == "" {
		return nil
	}
	key := os.Getenv("LIVECOACH_UPLOAD")
	client := &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return start(parent, dir, strings.TrimRight(host, "/"), key, client)
}

func start(parent context.Context, dir, host, key string, client *http.Client) func() bool {
	ctx, cancel := context.WithCancel(parent)
	finish := make(chan struct{})
	done := make(chan bool, 1)
	base := host + "/upload/" + filepath.Base(dir) + "/"
	put := func(name string, data []byte) bool {
		req, err := http.NewRequestWithContext(ctx, "PUT", base+name, bytes.NewReader(data))
		if err != nil {
			return false
		}
		req.Header.Set("Authorization", "Bearer "+key)
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode == 204
	}
	go func() {
		offsets := map[string]int64{}
		buf := make([]byte, chunk)
		syncFiles := func(final bool) bool {
			entries, err := os.ReadDir(dir)
			if err != nil {
				return false
			}
			for _, e := range entries {
				name := e.Name()
				if !video.MatchString(name) || !e.Type().IsRegular() {
					continue
				}
				f, err := os.Open(filepath.Join(dir, name))
				if err != nil {
					return false
				}
				at := offsets[name]
				for {
					n, err := f.ReadAt(buf, at)
					if err != nil && err != io.EOF {
						f.Close()
						return false
					}
					if n == 0 || (!final && n < chunk) {
						break
					}
					if !put(name+"?offset="+strconv.FormatInt(at, 10), buf[:n]) {
						f.Close()
						return false
					}
					at += int64(n)
					offsets[name] = at
				}
				f.Close()
			}
			if !final {
				return true
			}
			summary, err := os.ReadFile(filepath.Join(dir, "match_data.json"))
			if err != nil {
				return false
			}
			timeline, _ := os.ReadFile(filepath.Join(dir, "timeline.json"))
			body, err := json.Marshal(manifest{summary, timeline, offsets})
			return err == nil && put("finish", body)
		}
		for {
			select {
			case <-ctx.Done():
				done <- false
				return
			case <-finish:
				for i := 0; i < 3; i++ {
					if syncFiles(true) {
						done <- true
						return
					}
					select {
					case <-ctx.Done():
						done <- false
						return
					case <-time.After(time.Second):
					}
				}
				done <- false
				return
			case <-time.After(3 * time.Second):
				syncFiles(false)
			}
		}
	}()
	return func() bool {
		defer cancel()
		close(finish)
		select {
		case ok := <-done:
			return ok
		case <-time.After(90 * time.Second):
			return false
		}
	}
}
