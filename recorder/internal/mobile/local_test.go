package mobile

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalImport(t *testing.T) {
	const host = "127.0.0.1:8080"
	const origin = "http://" + host
	const id = "20261231-123456-987"
	const finish = "/upload/" + id + "/finish"
	root := t.TempDir()
	h := LocalHandler(root, host, "ticket", key, password)
	var cookie *http.Cookie
	request := func(method, path, from, body string, want int) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, origin+path, strings.NewReader(body))
		if cookie != nil {
			req.AddCookie(cookie)
		}
		req.Header.Set("Origin", from)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s got %v want %v", method, path, w.Code, want)
		}
		return w
	}
	request("GET", "/games", "", "", 403)
	cookie = request("GET", "/open/ticket", "", "", 303).Result().Cookies()[0]
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("cookie")
	}
	saved := cookie
	cookie = nil
	request("GET", "/open/ticket", "", "", 403)
	cookie = saved
	body := fmt.Sprintf("{\"Summary\":{\"champion\":\"Annie\"},\"Files\":{\"%s\":3}}", file)
	request("PUT", finish, "http://elsewhere", body, 403)
	request("PUT", "/upload/"+id+"/"+file+"?offset=0", origin, "abc", 204)
	request("PUT", finish, origin, body, 204)
	job := filepath.Join(root, id, "job")
	if _, err := os.Stat(job); !os.IsNotExist(err) {
		t.Fatal("unrequested coaching")
	}
	request("POST", "/"+id+"/coach", origin, "{}", 202)
	request("POST", "/"+id+"/coach", origin, "{}", 409)
	request("PUT", finish+"?coach=1", origin, body, 409)
	if data := request("GET", "/games", "", "", 200).Body.String(); !strings.Contains(data, "\"job\":\"queued\"") {
		t.Fatal(data)
	}
	if err := os.WriteFile(job, []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	request("POST", "/"+id+"/coach", origin, "{}", 202)
	request("PUT", "/upload/20261231-124500-123/finish?coach=1", origin, "{\"Summary\":{}}", 204)
	if data := request("GET", "/games", "", "", 200).Body.String(); strings.Count(data, "\"job\":\"queued\"") != 2 {
		t.Fatal(data)
	}
}
