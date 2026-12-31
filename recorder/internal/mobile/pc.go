package mobile

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"sync"
	"time"
)

// A public PC never needs the viewer password or the persistent upload key.
// Only one PC gets an upload lease. Codes and leases vanish on restart.
type pcAccess struct {
	mu               sync.Mutex
	archive          string
	code, token      string
	deadline, expiry time.Time
	attempts         int
}

func (p *pcAccess) manage(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Origin") != "https://"+r.Host {
		w.WriteHeader(403)
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if r.Method == "DELETE" {
		p.code, p.token = "", ""
		w.WriteHeader(204)
		return
	}
	n, err := rand.Int(rand.Reader, big.NewInt(10000000000))
	if err != nil {
		w.WriteHeader(500)
		return
	}
	p.code = fmt.Sprintf("%010d", n)
	p.attempts = 0
	p.deadline = time.Now().Add(10 * time.Minute)
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprint(w, p.code)
}

func (p *pcAccess) valid(auth string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.token != "" && time.Now().Before(p.expiry) && same(auth, "Bearer "+p.token)
}

func (p *pcAccess) redeem(input string, launch bool) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.code == "" || !time.Now().Before(p.deadline) || p.attempts >= 8 {
		return ""
	}
	if !same(input, p.code) {
		p.attempts++
		return ""
	}
	if !launch {
		return "download"
	}
	p.code = ""
	p.token = hex.EncodeToString(randomBytes())
	p.expiry = time.Now().Add(8 * time.Hour)
	return p.token
}

func (p *pcAccess) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method == "GET" || r.Method == "HEAD" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'")
		fmt.Fprint(w, pcPage)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 256)
	if r.ParseForm() != nil {
		w.WriteHeader(400)
		return
	}
	launch := r.URL.Path == "/pc/start"
	result := p.redeem(r.PostForm.Get("code"), launch)
	if result == "" {
		http.Error(w, "코드를 확인하거나 폰에서 새 코드를 발급하세요.", 403)
		return
	}
	if launch {
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, result)
		return
	}
	f, err := os.Open(p.archive)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=LiveCoach-PC.zip")
	http.ServeContent(w, r, "LiveCoach-PC.zip", time.Time{}, f)
}

const pcPage = `<!doctype html><html lang="ko"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>LiveCoach · PC방 연결</title>
<style>body{background:#09101b;color:#edf3fc;font:17px/1.65 system-ui;margin:10vh auto;padding:24px;max-width:570px;word-break:keep-all}strong{color:#65e3c8;letter-spacing:.1em}input,button{font:inherit;border-radius:10px;padding:12px;border:0}input{background:#192a40;color:white;width:205px;letter-spacing:.08em}button{background:#65e3c8;font-weight:bold;cursor:pointer}p,small{color:#b1c2d9}form{display:flex;gap:12px;flex-wrap:wrap;margin:26px 0}</style>
<strong>LIVECOACH</strong><h1>PC방에서 녹화 시작하기</h1>
<p>폰의 복기 페이지에서 ‘PC방 연결 코드’를 누르고 10자리 숫자를 입력하세요. PC에는 열람 암호를 입력하지 마세요.</p>
<form action="/pc" method="post" autocomplete="off"><input name="code" type="password" inputmode="numeric" pattern="[0-9]{10}" required maxlength="10" placeholder="연결 코드 10자리" aria-label="연결 코드 10자리"><button>녹화기 다운로드</button></form>
<p>① ZIP을 풀고 <b>LiveCoach-PC.cmd</b>를 실행하세요.<br>② 같은 코드를 한 번 더 입력하고 롤을 시작하세요.<br>③ ‘Mac 수신 완료’를 확인한 뒤 Ctrl+C로 종료하세요.</p>
<small>Windows x64 · Intel Quick Sync 필요<br>이 코드는 발급 후 10분 안에 한 번 연결할 수 있습니다. 이후 최대 8시간 동안 경기 종료 시마다 영상과 기록을 전송합니다. 공용 PC에 남은 파일을 정리하세요.</small></html>`
