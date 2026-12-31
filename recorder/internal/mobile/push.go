package mobile

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

// One private phone. Registration requires the viewer password and a user gesture.
type pushStore struct {
	mu                      sync.Mutex
	path                    string
	Private, Public, Origin string
	Phone                   *webpush.Subscription
}

func newPush(root string) (*pushStore, error) {
	p := &pushStore{path: filepath.Join(root, ".push.json")}
	data, err := os.ReadFile(p.path)
	if err == nil {
		if json.Unmarshal(data, p) != nil || p.Public == "" || p.Private == "" {
			return nil, fmt.Errorf("invalid Web Push config")
		}
		return p, nil
	}
	if !os.IsNotExist(err) {
		return nil, err
	}
	p.Private, p.Public, err = webpush.GenerateVAPIDKeys()
	if err != nil {
		return nil, err
	}
	return p, p.save()
}

func (p *pushStore) save() error {
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	tmp := p.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, p.path)
}

func allowedPhone(s *webpush.Subscription) bool {
	u, err := url.Parse(s.Endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Fragment != "" || len(u.Path) < 2 {
		return false
	}
	host := u.Hostname()
	if host != "web.push.apple.com" && host != "fcm.googleapis.com" && host != "updates.push.services.mozilla.com" && !strings.HasSuffix(host, ".push.apple.com") {
		return false
	}
	dh, err := base64.RawURLEncoding.DecodeString(s.Keys.P256dh)
	if err != nil {
		return false
	}
	if _, err = ecdh.P256().NewPublicKey(dh); err != nil {
		return false
	}
	auth, err := base64.RawURLEncoding.DecodeString(s.Keys.Auth)
	return err == nil && len(auth) == 16
}

func (p *pushStore) register(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte(p.Public))
		return
	}
	origin := r.Header.Get("Origin")
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Host != r.Host || u.User != nil || u.Path != "" || r.Header.Get("Content-Type") != "application/json" {
		w.WriteHeader(403)
		return
	}
	var s webpush.Subscription
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&s) != nil || !allowedPhone(&s) {
		w.WriteHeader(400)
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if r.Method == "DELETE" {
		if p.Phone != nil && p.Phone.Endpoint == s.Endpoint {
			p.Phone = nil
		}
	} else {
		p.Phone = &s
		p.Origin = origin
	}
	if p.save() != nil {
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(204)
}

func (p *pushStore) send(ctx context.Context, id, status string, client webpush.HTTPClient) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Phone == nil || !allowedPhone(p.Phone) {
		return true
	}
	data, _ := json.Marshal(map[string]string{"id": id, "status": status})
	resp, err := webpush.SendNotificationWithContext(ctx, data, p.Phone, &webpush.Options{
		HTTPClient: client, Subscriber: p.Origin, TTL: 3600, VAPIDPublicKey: p.Public, VAPIDPrivateKey: p.Private,
	})
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 || resp.StatusCode == 410 {
		p.Phone = nil
		_ = p.save()
		return true
	}
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

// A pending marker is published with the match. Deliver only terminal states,
// even after a restart. A failed delivery never blocks the analysis worker.
func (p *pushStore) watch(ctx context.Context, root string) {
	client := &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		entries, _ := os.ReadDir(root)
		for _, d := range entries {
			if !d.IsDir() || !matchID.MatchString(d.Name()) {
				continue
			}
			dir := filepath.Join(root, d.Name())
			marker := filepath.Join(dir, "notify.pending")
			info, err := os.Stat(marker)
			if err != nil {
				continue
			}
			job, _ := os.ReadFile(filepath.Join(dir, "job"))
			switch string(job) {
			case "done", "stats", "partial", "failed":
				if time.Since(info.ModTime()) > 24*time.Hour || p.send(ctx, d.Name(), string(job), client) {
					_ = os.Rename(marker, filepath.Join(dir, "notify.finished"))
				}
			}
		}
	}
}
