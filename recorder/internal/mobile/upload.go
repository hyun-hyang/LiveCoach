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

// Upload runs only after the recorder has closed all MP4s and written the report.
// A timeout covers the entire game transfer, not just a single chunk.
func Upload(parent context.Context, dir string) bool {
	host := ServerURL()
	if host == "" {
		return false
	}
	client := &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return upload(parent, dir, host, os.Getenv("LIVECOACH_UPLOAD"), client)
}

func upload(parent context.Context, dir, host, key string, client *http.Client) bool {
	ctx, cancel := context.WithTimeout(parent, 30*time.Minute)
	defer cancel()
	base := host + "/upload/" + filepath.Base(dir) + "/"
	put := func(name string, data []byte) bool {
		for attempt := 0; attempt < 5; attempt++ {
			if attempt > 0 {
				select {
				case <-ctx.Done():
					return false
				case <-time.After(time.Second << (attempt - 1)):
				}
			}
			req, err := http.NewRequestWithContext(ctx, "PUT", base+name, bytes.NewReader(data))
			if err != nil {
				return false
			}
			req.Header.Set("Authorization", "Bearer "+key)
			resp, err := client.Do(req)
			if err != nil {
				continue
			}
			resp.Body.Close()
			if resp.StatusCode == 204 {
				return true
			}
			if resp.StatusCode < 500 && resp.StatusCode != 408 && resp.StatusCode != 429 {
				return false
			}
		}
		return false
	}
	summary, err := os.ReadFile(filepath.Join(dir, "match_data.json"))
	if err != nil || !json.Valid(summary) {
		return false
	}
	timeline, err := os.ReadFile(filepath.Join(dir, "timeline.json"))
	if err != nil || !json.Valid(timeline) {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	sizes := map[string]int64{}
	buf := make([]byte, chunk)
	for _, e := range entries {
		name := e.Name()
		if !video.MatchString(name) || !e.Type().IsRegular() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return false
		}
		if info.Size() == 0 {
			continue
		}
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return false
		}
		for offset := int64(0); offset < info.Size(); {
			n, err := io.ReadFull(f, buf[:min(int64(chunk), info.Size()-offset)])
			if err != nil || !put(name+"?offset="+strconv.FormatInt(offset, 10), buf[:n]) {
				f.Close()
				return false
			}
			offset += int64(n)
		}
		f.Close()
		sizes[name] = info.Size()
	}
	body, err := json.Marshal(manifest{summary, timeline, sizes})
	return err == nil && put("finish", body)
}
