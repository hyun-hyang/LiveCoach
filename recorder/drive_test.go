package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestResume(t *testing.T) {
	data := bytes.Repeat([]byte("video"), 1700000)
	var received bytes.Buffer
	step := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		step++
		if r.Method != "PUT" {
			t.Error("wrong method")
		}
		switch step {
		case 1:
			io.CopyN(&received, r.Body, 262144)
			w.WriteHeader(503)
		case 2:
			if r.Header.Get("Content-Range") != "bytes */8500000" {
				t.Error("missing status probe")
			}
			w.Header().Set("Range", "bytes=0-262143")
			w.WriteHeader(308)
		case 3:
			if r.Header.Get("Content-Range") != fmt.Sprintf("bytes 262144-8499999/%d", len(data)) {
				t.Error("bad resume")
			}
			io.Copy(&received, r.Body)
			w.WriteHeader(201)
		default:
			t.Error("unexpected retry")
			w.WriteHeader(400)
		}
	}))
	defer srv.Close()
	if !transfer(context.Background(), srv.Client(), srv.URL, bytes.NewReader(data), int64(len(data))) || !bytes.Equal(data, received.Bytes()) {
		t.Fatal("video changed")
	}
}
func TestUploadValidation(t *testing.T) {
	for _, url := range []string{"http://www.googleapis.com/upload/drive/v3/files?upload_id=a", "https://example.com/upload/drive/v3/files?upload_id=a", "https://www.googleapis.com/upload/drive/v3/files"} {
		if validUploadURL(url) {
			t.Fatal(url)
		}
	}
	if !validUploadURL("https://www.googleapis.com/upload/drive/v3/files?uploadType=resumable&upload_id=test") {
		t.Fatal("invalid upload")
	}
}

func TestMonitorRevocation(t *testing.T) {
	var n int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		switch n {
		case 1:
			w.WriteHeader(503)
		case 2:
			io.WriteString(w, "40000")
		default:
			io.WriteString(w, "denied")
		}
	}))
	defer srv.Close()
	s := driveSession{endpoint: srv.URL, client: srv.Client()}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if !s.revoked(ctx, time.Millisecond) {
		t.Fatal("revocation missed")
	}
}
