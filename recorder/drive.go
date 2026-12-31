package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
)

type driveSession struct {
	endpoint, key string
	client        *http.Client
	until         time.Time
}
type request struct {
	Action string `json:"action"`
	Key    string `json:"key"`
	Match  string `json:"match,omitempty"`
	File   string `json:"file,omitempty"`
	Size   int64  `json:"size,omitempty"`
	Report string `json:"report,omitempty"`
}

func (s *driveSession) call(ctx context.Context, p request) string {
	p.Key = s.key
	body, _ := json.Marshal(p)
	req, err := http.NewRequestWithContext(ctx, "POST", s.endpoint, bytes.NewReader(body))
	if err != nil {
		return ""
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 8192))
	if err != nil || res.StatusCode != 200 || len(b) >= 8192 {
		return ""
	}
	return string(b)
}

func pair(ctx context.Context, config string, open func(string)) *driveSession {
	urls := strings.Fields(config)
	if len(urls) != 2 || !driveURL.MatchString(urls[0]) || !driveURL.MatchString(urls[1]) || urls[0] == urls[1] {
		fmt.Println("drive-url.txt에 전송용, 승인용 주소를 한 줄씩 설정하세요.")
		return nil
	}
	key := make([]byte, 32)
	rand.Read(key)
	s := &driveSession{endpoint: urls[0], key: fmt.Sprintf("%x", key), client: &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) != 1 || r.Method != "GET" || r.URL.Scheme != "https" || r.URL.Host != "script.googleusercontent.com" {
			return http.ErrUseLastResponse
		}
		return nil
	}}}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	id := s.call(ctx, request{Action: "pair"})
	if !regexp.MustCompile("^[a-f0-9]{32}$").MatchString(id) {
		fmt.Println("연결 실패 · 웹 앱 배포 설정을 확인하세요.")
		return nil
	}
	png, err := qrcode.Encode(urls[1]+"?pair="+id, qrcode.Medium, 480)
	if err != nil {
		return nil
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		fmt.Println("QR 표시 실패")
		return nil
	}
	defer ln.Close()
	addr := ln.Addr().String()
	server := http.Server{ReadHeaderTimeout: 3 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; frame-ancestors 'none'")
		if r.Host != addr {
			http.NotFound(w, r)
			return
		}
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintf(w, "<title>LiveCoach</title><center><h1>LiveCoach · %s</h1><img src='/qr.png'><p>3분 안에 휴대폰으로 스캔하고 번호를 확인한 뒤 승인하세요.</p><p>승인하면 운영자 개인 Drive에 통계와 원본 영상이 저장됩니다. 본인 휴대폰에서 승인을 확인하세요.</p></center>", id[:6])
		case "/qr.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(png)
		default:
			http.NotFound(w, r)
		}
	})}
	go server.Serve(ln)
	defer server.Close()
	local := "http://" + addr + "/"
	fmt.Println("휴대폰 승인 · 확인 번호", id[:6], "· 브라우저가 열리지 않으면 이 PC에서", local)
	open(local)
	for {
		select {
		case <-ctx.Done():
			fmt.Println("QR 연결 종료")
			return nil
		case <-time.After(3 * time.Second):
		}
		before := time.Now()
		ms, err := strconv.ParseInt(s.call(ctx, request{Action: "status"}), 10, 64)
		if err == nil && ms > 0 && ms <= 21600000 {
			s.until = before.Add(time.Duration(ms) * time.Millisecond)
			return s
		}
	}
}

func (s *driveSession) close() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if s.call(ctx, request{Action: "close"}) != "closed" && time.Now().Before(s.until) {
		fmt.Println("서버 해제 미확인 · 만료 전 해제하려면 휴대폰에서 내 PC 연결 해제")
	}
	s.key = ""
}

func validUploadURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host == "www.googleapis.com" && u.User == nil && u.Path == "/upload/drive/v3/files" && u.Query().Get("upload_id") != ""
}

const chunkSize int64 = 8 << 20

// After a transient failure ask Drive which bytes it has committed before resuming.
func transfer(ctx context.Context, c *http.Client, raw string, f io.ReaderAt, size int64) bool {
	var offset int64
	probe := false
	failures := 0
	for offset < size && ctx.Err() == nil {
		end := min(offset+chunkSize, size)
		var body io.Reader
		cr := fmt.Sprintf("bytes */%d", size)
		if !probe {
			body = io.NewSectionReader(f, offset, end-offset)
			cr = fmt.Sprintf("bytes %d-%d/%d", offset, end-1, size)
		}
		req, err := http.NewRequestWithContext(ctx, "PUT", raw, body)
		if err != nil {
			return false
		}
		if !probe {
			req.ContentLength = end - offset
		}
		req.Header.Set("Content-Range", cr)
		req.Header.Set("Content-Type", "video/mp4")
		res, err := c.Do(req)
		if err == nil {
			res.Body.Close()
			switch res.StatusCode {
			case 200, 201:
				return probe || end == size
			case 308:
				var next int64
				if r := res.Header.Get("Range"); r != "" {
					last, e := strconv.ParseInt(strings.TrimPrefix(r, "bytes=0-"), 10, 64)
					if e != nil || last < 0 || last >= size {
						return false
					}
					next = last + 1
				}
				if next < offset || next > end {
					return false
				}
				if next > offset || probe {
					if next > offset {
						failures = 0
					}
					offset = next
					probe = false
					continue
				}
			default:
				if res.StatusCode < 500 && res.StatusCode != 429 {
					return false
				}
			}
		}
		failures++
		if failures > 3 {
			return false
		}
		probe = true
		select {
		case <-ctx.Done():
			return false
		case <-time.After(time.Duration(failures) * time.Second):
		}
	}
	return false
}

var recordingName = regexp.MustCompile(`^game_[0-9]+_[0-9]+\.mp4$`)

func (s *driveSession) video(ctx context.Context, path string) bool {
	name := filepath.Base(path)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || !recordingName.MatchString(name) || info.Size() == 0 {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !os.SameFile(info, st) {
		return false
	}
	raw := s.call(ctx, request{Action: "video", Match: filepath.Base(filepath.Dir(path)), File: name, Size: info.Size()})
	if !validUploadURL(raw) {
		return false
	}
	c := &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return transfer(ctx, c, raw, f, info.Size())
}

var driveURL = regexp.MustCompile(`^https://script\.google\.com/macros/s/[a-zA-Z0-9_-]+/exec$`)

func (s *driveSession) revoked(ctx context.Context, interval time.Duration) bool {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
			if s.call(ctx, request{Action: "status"}) == "denied" {
				return true
			}
		}
	}
}

// Use the same observations as the local review. Never send free-form notes,
// identities, or the history of other matches to the shared Drive.
func (m *match) driveReport() string {
	if len(m.Samples) == 0 {
		return ""
	}
	var b strings.Builder
	misses := 0
	for _, g := range m.Gaps {
		misses += g.Misses
	}
	fmt.Fprintf(&b, "LiveCoach | %s | 수집 실패 %d회\n약 15초 간격 관측값 · 마지막 수치는 최종 결과가 아닐 수 있습니다.\n게임 시각  CS  K/D/A\n", m.champion, misses)
	next := 0.0
	for i, s := range m.Samples {
		if s.GameTime < next && i != len(m.Samples)-1 {
			continue
		}
		fmt.Fprintf(&b, "%s  %d  %d/%d/%d\n", clock(s.GameTime), s.CS, s.Kills, s.Deaths, s.Assists)
		next = s.GameTime + 15
	}
	return b.String()
}

type driveSync struct {
	client  *driveSession
	ctx     context.Context
	cancel  context.CancelFunc
	stopped chan struct{}
}

func watchDrive(s *driveSession) *driveSync {
	ctx, cancel := context.WithDeadline(context.Background(), s.until)
	d := &driveSync{s, ctx, cancel, make(chan struct{})}
	go func() {
		defer close(d.stopped)
		if s.revoked(ctx, time.Minute) {
			fmt.Println("PC 승인 해제 · 현재 경기는 로컬에만 저장합니다.")
			cancel()
		}
	}()
	return d
}

// Stop only after all queued videos and reports have finished using the key.
func (d *driveSync) close() {
	d.cancel()
	<-d.stopped
	d.client.close()
}

func (d *driveSync) upload(dir, report string) {
	if d.ctx.Err() != nil {
		fmt.Println("Drive 연결 종료 · 로컬 저장만 사용", dir)
		return
	}
	if report != "" {
		ok := d.client.call(d.ctx, request{Action: "report", Match: filepath.Base(dir), Report: report}) == "saved"
		if ok {
			fmt.Println("Drive 통계 저장 완료", dir)
		} else {
			fmt.Println("Drive 통계 전송 실패 · 로컬 파일 확인", dir)
		}
	} else {
		fmt.Println("경기 통계 없음 · 영상만 전송", dir)
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		fmt.Println("영상 목록 확인 실패", dir)
		return
	}
	for _, file := range files {
		if !recordingName.MatchString(file.Name()) {
			continue
		}
		path := filepath.Join(dir, file.Name())
		if d.client.video(d.ctx, path) {
			fmt.Println("Drive 영상 저장 완료", path)
		} else {
			fmt.Println("Drive 전송 실패 · 로컬 파일 확인", path)
		}
	}
}
