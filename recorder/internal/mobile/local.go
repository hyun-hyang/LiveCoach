package mobile

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync/atomic"
)

// LocalHandler is only mounted by the iMac launcher, on the loopback listener.
// A single-use browser link creates an HttpOnly session. Recorder credentials
// never reach the browser. Reject cross-origin writes and DNS rebinding.
func LocalHandler(root, host, ticket, upload, password string) http.Handler {
	app := handler(root, upload, password, true, nil)
	cookie := hex.EncodeToString(randomBytes())
	var used atomic.Bool
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Host != host {
			http.Error(w, "local only", 403)
			return
		}
		if r.Method == "GET" && ticket != "" && same(r.URL.Path, "/open/"+ticket) && used.CompareAndSwap(false, true) {
			http.SetCookie(w, &http.Cookie{Name: "livecoach", Value: cookie, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		c, err := r.Cookie("livecoach")
		if err != nil || !same(c.Value, cookie) {
			http.Error(w, "LiveCoach 창에서 다시 열어 주세요.", 403)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("Origin") != "http://"+host {
			http.Error(w, "invalid origin", 403)
			return
		}
		if r.Method == "PUT" && strings.HasPrefix(r.URL.Path, "/upload/") {
			r.Header.Set("Authorization", "Bearer "+upload)
		} else {
			r.SetBasicAuth("coach", password)
		}
		app.ServeHTTP(w, r)
	})
}

func randomBytes() []byte {
	b := make([]byte, 32)
	rand.Read(b)
	return b
}
