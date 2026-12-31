package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Explicit post-game action. No proxy, redirects, video files or raw API responses.
func coach(dir, model string) error {
	c := &http.Client{Transport: &http.Transport{}, Timeout: 3 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if strings.Contains(strings.ToLower(model), "cloud") {
		return fmt.Errorf("로컬 모델을 선택하세요")
	}
	return analyze(context.Background(), c, "http://127.0.0.1:11434/api/generate", dir, model)
}

func analyze(ctx context.Context, c *http.Client, url, dir, model string) error {
	data, err := os.ReadFile(filepath.Join(dir, "match_data.json"))
	if err != nil {
		return err
	}
	var r summary
	if err = json.Unmarshal(data, &r); err != nil {
		return err
	}
	if r.Last == nil {
		var legacy struct {
			Last     *scores
			LastTime float64
		}
		if json.Unmarshal(data, &legacy) == nil && legacy.Last != nil {
			r.Last = &sample{GameTime: legacy.LastTime, scores: *legacy.Last}
		}
	}
	if r.Last == nil {
		return fmt.Errorf("개인 기록이 없습니다")
	}

	r.Last.ObservedAt = nil
	if r.CS10 != nil {
		r.CS10.ObservedAt = nil
	}
	r.Mission.Match = ""
	for i := range r.History {
		r.History[i].Result.Match = ""
	}
	stats, err := json.Marshal(r)
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"model": model, "stream": false, "prompt": prompt + "영상은 제공되지 않았다. 관측된 통계와 이벤트만 사용하고 영상 확인이 필요한 내용은 질문으로 남겨 줘. Mission.Status 평가와 Mission.Goal 목표를 유지해 줘. 한국어로 간단히 답해 줘.\n" + string(stats)})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("Ollama HTTP %d", resp.StatusCode)
	}
	var out struct {
		Response string
		Done     bool
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&out); err != nil {
		return err
	}
	if !out.Done || strings.TrimSpace(out.Response) == "" {
		return fmt.Errorf("AI 응답이 불완전합니다")
	}
	return os.WriteFile(filepath.Join(dir, "feedback.txt"), []byte("AI 통계 복기 · 영상 미분석 · 원본 기록과 대조하세요.\n\n"+out.Response), 0600)
}
