package mobile

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	webpush "github.com/SherClockHolmes/webpush-go"
)

func TestPostGamePipeline(t *testing.T) {
	root := t.TempDir()
	h, err := Automatic(t.Context(), root, key, password)
	if err != nil {
		t.Fatal(err)
	}
	id := "20261231-190000-321"
	dir := filepath.Join(t.TempDir(), id)
	os.Mkdir(dir, 0700)
	output := filepath.Join(root, id)
	for name, b := range map[string][]byte{"match_data.json": []byte("{}"), "timeline.json": []byte("{}"), file: bytes.Repeat([]byte{1}, chunk+7)} {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	requests := 0
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if _, err := os.Stat(filepath.Join(output, "job")); !os.IsNotExist(err) {
			t.Error("job exposed before commit")
		}
		if requests == 1 {
			w.WriteHeader(503)
			return
		}
		if requests == 2 && r.ContentLength != chunk || requests == 3 && (r.ContentLength != 7 || r.URL.Query().Get("offset") != "4194304") {
			t.Error("wrong chunk", requests)
		}
		h.ServeHTTP(w, r)
	}))
	defer srv.Close()
	if !upload(t.Context(), dir, srv.URL, key, srv.Client()) || requests != 4 {
		t.Fatal("upload", requests)
	}
	job := filepath.Join(output, "job")
	b, err := os.ReadFile(job)
	if err != nil || string(b) != "queued" {
		t.Fatal("job not queued")
	}
	if err := os.WriteFile(job, []byte("done"), 0600); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("PUT", "/upload/"+id+"/finish", strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer "+key)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	b, _ = os.ReadFile(job)
	if w.Code != 204 || string(b) != "done" {
		t.Fatal("duplicate job")
	}
	if _, err := os.Stat(filepath.Join(output, "notify.pending")); err != nil {
		t.Fatal(err)
	}
}

type mockPush struct{ sent bool }

func (c *mockPush) Do(r *http.Request) (*http.Response, error) {
	c.sent = r.Method == "POST" && r.Header.Get("Content-Encoding") == "aes128gcm" && r.Header.Get("Authorization") != ""
	return &http.Response{StatusCode: 201, Body: io.NopCloser(strings.NewReader(""))}, nil
}
func TestPushRegistrationAndTransport(t *testing.T) {
	p, err := newPush(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sub := webpush.Subscription{Endpoint: "https://fcm.googleapis.com/fcm/send/example",
		Keys: webpush.Keys{Auth: base64.RawURLEncoding.EncodeToString(make([]byte, 16)), P256dh: p.Public}}
	register := func(s webpush.Subscription, method string) int {
		body, _ := json.Marshal(s)
		req := httptest.NewRequest(method, "https://example.org/push", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://example.org")
		w := httptest.NewRecorder()
		p.register(w, req)
		return w.Code
	}
	bad := sub
	bad.Endpoint = "https://localhost/private"
	if register(bad, "POST") != 400 || register(sub, "POST") != 204 {
		t.Fatal("validation")
	}
	c := &mockPush{}
	if !p.send(context.Background(), "20261231-190000-321", "done", c) || !c.sent {
		t.Fatal("mock push failed")
	}
	if register(sub, "DELETE") != 204 || p.Phone != nil {
		t.Fatal("unsubscribe")
	}
}
