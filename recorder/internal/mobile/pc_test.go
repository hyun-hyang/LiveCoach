package mobile

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPCSession(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "test.zip")
	if err := os.WriteFile(path, []byte("synthetic zip"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LIVECOACH_PC_ZIP", path)
	h, err := Automatic(t.Context(), root, key, password)
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path, body, auth string, status int) string {
		t.Helper()
		r := httptest.NewRequest(method, "https://example.org"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if auth == "viewer" || auth == "bad-origin" {
			r.SetBasicAuth("coach", password)
			r.Header.Set("Content-Type", "application/json")
			if auth == "viewer" {
				r.Header.Set("Origin", "https://example.org")
			}
		} else if auth != "" {
			r.Header.Set("Authorization", "Bearer "+auth)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: %d", method, path, w.Code)
		}
		return w.Body.String()
	}
	call("GET", "/pc", "", "", 200)
	call("POST", "/pc/code", "", "", 401)
	call("POST", "/pc/code", "", "bad-origin", 403)
	call("POST", "/pc", "code=bad", "", 403)
	code := call("POST", "/pc/code", "{}", "viewer", 200)
	if len(code) != 10 {
		t.Fatal("code")
	}
	if call("POST", "/pc", "code="+code, "", 200) != "synthetic zip" {
		t.Fatal("download")
	}
	token := call("POST", "/pc/start", "code="+code, "", 200)
	if len(token) != 64 {
		t.Fatal("token")
	}
	call("POST", "/pc/start", "code="+code, "", 403)
	call("GET", "/games", "", token, http.StatusUnauthorized)
	upload := "/upload/20261231-114422-123/" + file + "?offset=0"
	call("PUT", upload, "data", token, 204)
	call("DELETE", "/pc/code", "{}", "viewer", 204)
	call("PUT", upload, "data", token, 403)
}
func TestPCExpiry(t *testing.T) {
	pc := &pcAccess{code: "1234567890", token: "expired", expiry: time.Now().Add(-time.Hour)}
	if pc.redeem(pc.code, true) != "" || pc.valid("Bearer expired") {
		t.Fatal("not expired")
	}
	pc.deadline = time.Now().Add(time.Minute)
	for range 8 {
		pc.redeem("0000000000", true)
	}
	if pc.redeem(pc.code, true) != "" {
		t.Fatal("too many attempts")
	}
}
