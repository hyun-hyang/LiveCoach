package main

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed review.html.tmpl
var page string

const prompt = `이 경기 전체를 시간순으로 복기해 주세요. match_data.json, timeline.json, previous_feedback.md와 첨부된 원본 MP4를 대조하세요.
1. 이전 미션을 먼저 평가하세요. 관측 시각과 실제 수치로 달성 여부를 설명하고 미션이나 해당 시점 자료가 없으면 평가를 보류하세요.
2. 초반 라인 관리와 CS, 귀환, 중후반 합류와 교전을 두루 검토하세요. 사망 장면에만 집중하지 마세요.
3. 중요한 판단마다 게임 시각, 영상 파일명과 파일 내 위치, 관찰한 행동과 결과를 제시하세요. 영상 위치는 추정치입니다. 누락된 자료와 확인한 사실, 추정을 구분하고 수치만으로 원인을 단정하지 마세요.
4. 가장 영향이 큰 개선점 하나만 골라 다음 판에 언제 어떤 행동을 할지와 성공 기준을 한 문장으로 제시하세요.
`

func clock(sec float64) string { return fmt.Sprintf("%02d:%02d", int(sec)/60, int(sec)%60) }
func (s scores) Stats() string {
	return fmt.Sprintf("CS %d · %d/%d/%d", s.CS, s.Kills, s.Deaths, s.Assists)
}
func (r *review) save(dir string) error {
	var errs []error
	record := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	write := func(name string, data []byte) { record(os.WriteFile(filepath.Join(dir, name), data, 0600)) }
	mission, err := os.ReadFile(filepath.Join(filepath.Dir(dir), "previous_feedback.md"))
	r.Feedback = strings.TrimSpace(string(mission))
	if err != nil && !os.IsNotExist(err) {
		record(err)
		r.Feedback = "이전 미션 읽기 실패 · 평가 보류"
	}
	if r.Feedback == "" {
		r.Feedback = "이전 미션 없음 · 평가 보류"
	}
	write("previous_feedback.md", []byte(r.Feedback))
	write("coach.txt", []byte(prompt))
	write("analysis_request.txt", []byte(prompt))
	files, err := filepath.Glob(filepath.Join(dir, "game_*.mp4"))
	record(err)
	valid := files[:0]
	for _, f := range files {
		name := filepath.Base(f)
		if usableVideo(dir, name) {
			valid = append(valid, name)
		}
	}
	files = valid
	var rows []entry
	next := 0.0
	for _, e := range r.rows {
		if e.ID == nil {
			if e.Game < next {
				continue
			}
			next = e.Game + 30
		}
		rows = append(rows, e)
	}
	t, err := template.New("review").Funcs(template.FuncMap{"clock": clock, "failureName": failureName}).Parse(page)
	if err == nil {
		var out bytes.Buffer
		err = t.Execute(&out, struct {
			*review
			Files  []string
			Rows   []entry
			Prompt string
		}{r, files, rows, prompt})
		if err == nil {
			write("review.html", out.Bytes())
		}
	}
	record(err)
	return errors.Join(errs...)
}

// Copy from the preceding keyframe, staying inside the original segment.
func (r *review) deathClips(ctx context.Context, ff, dir string) (int, error) {
	n := 0
	var errs []error
	for _, e := range r.rows {
		if e.Kind != "ChampionKill" || e.Role != "사망" || e.Video == nil || e.ID == nil {
			continue
		}
		if ctx.Err() != nil {
			return n, ctx.Err()
		}
		name := fmt.Sprintf("death_%03d.mp4", *e.ID)
		start := max(0, e.Video.Seconds-20)
		cmd := exec.CommandContext(ctx, ff, "-nostdin", "-n", "-ss", fmt.Sprintf("%.3f", start), "-i", e.Video.File, "-t", fmt.Sprintf("%.3f", e.Video.Seconds-start+5), "-c", "copy", name)
		cmd.Dir = dir
		if err := cmd.Run(); err != nil {
			errs = append(errs, fmt.Errorf("%s %w", name, err))
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}
