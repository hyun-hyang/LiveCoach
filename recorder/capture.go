package main

import (
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

//go:embed riotgames.pem
var cert []byte

func localClient() *http.Client {
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(cert) {
		panic("Riot certificate")
	}
	return &http.Client{Timeout: 1500 * time.Millisecond, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
func live(c *http.Client, url string) error {
	resp, e := c.Get(url)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var s struct {
		GameTime *float64
		GameMode string
	}
	if e = json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&s); e != nil {
		return e
	}
	if s.GameTime == nil || s.GameMode == "" {
		return fmt.Errorf("게임 정보 대기 중")
	}
	return nil
}

type rect struct{ L, T, R, B int32 }
type region struct {
	index      int
	x, y, w, h int32
}

func crop(i int, m, r rect) (region, error) {
	if r.L < m.L || r.T < m.T || r.R > m.R || r.B > m.B || r.R-r.L < 320 || r.B-r.T < 200 {
		return region{}, fmt.Errorf("롤 창 전체를 한 모니터 안에 놓아 줘")
	}
	return region{i, r.L - m.L, r.T - m.T, r.R - r.L, r.B - r.T}, nil
}
func arguments(area region, prefix string) []string {
	a := strings.Fields("-hide_banner -loglevel info -nostats -progress pipe:1 -init_hw_device qsv=qs:hw,child_device_type=d3d11va")
	if area.w == 0 {
		a = append(a, "-f", "lavfi", "-i", "testsrc2=size=960x540:rate=20:duration=1,format=bgra")
	} else {
		src := fmt.Sprintf("ddagrab=output_idx=%d:offset_x=%d:offset_y=%d:video_size=%dx%d:framerate=20:draw_mouse=1:dup_frames=1,hwdownload,format=bgra", area.index, area.x, area.y, area.w, area.h)
		a = append(a, "-f", "lavfi", "-i", src)
	}
	a = append(a, "-an", "-filter_threads", "1", "-vf", "scale=960:540:force_original_aspect_ratio=decrease:force_divisible_by=2:flags=fast_bilinear,pad=960:540:(ow-iw)/2:(oh-ih)/2,setsar=1,format=yuv420p,blackdetect=d=2:pic_th=0.995:pix_th=0.07,format=nv12")
	a = append(a, strings.Fields("-c:v h264_qsv -preset veryfast -async_depth 2 -b:v 1200k -maxrate 1500k -bufsize 2400k -g 40 -bf 0 -r 20 -fps_mode cfr")...)
	if area.w == 0 {
		return append(a, "-f", "null", "-")
	}
	return append(a, "-force_key_frames", "expr:gte(t,n_forced*600)", "-f", "segment", "-segment_time", "600", "-segment_list_type", "csv", "-segment_list", "pipe:1", "-reset_timestamps", "1", "-segment_format", "mp4", "-segment_format_options", "movflags=+frag_keyframe+empty_moov+default_base_moof", prefix+"_%03d.mp4")
}

type progress struct {
	frames  int
	seconds float64
}

func (p *progress) read(line string) {
	k, v, _ := strings.Cut(line, "=")
	n, e := strconv.Atoi(strings.TrimSpace(v))
	if e != nil {
		return
	}
	if k == "frame" {
		p.frames = n
	}
	if k == "out_time_us" {
		p.seconds = float64(n) / 1e6
	}
}
