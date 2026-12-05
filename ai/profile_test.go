package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProfileAndWeeklyReview(t *testing.T) {
	inTempRepo(t)
	root, _ := os.Getwd()
	c, _, _ := loadCurriculum()
	now := time.Date(2026, 12, 10, 20, 0, 0, 0, time.Local)
	day := func(d int) time.Time { return now.AddDate(0, 0, -d) }
	prog := map[string]any{
		"day":     12,
		"ratings": map[string]float64{"arrays-hashing": 1150, "two-pointers": 1100, "sliding-window": 940},
		"items":   map[string]any{"lc3": map[string]any{"lastOutcome": "fail"}, "lc1": map[string]any{"done": true}},
		"log": []map[string]any{
			{"id": "lc1", "outcome": "clean", "lang": "go", "minutes": 20, "at": day(3)},
			{"id": "lc121", "outcome": "hint", "lang": "swift", "minutes": 30, "at": day(2)},
			{"id": "lc3", "outcome": "fail", "lang": "go", "minutes": 45, "at": day(1)},
			{"id": "lc424", "outcome": "hint", "lang": "go", "minutes": 40, "at": day(0)},
		},
	}
	b, _ := json.Marshal(prog)
	_ = os.MkdirAll("progress", 0o755)
	_ = os.WriteFile("progress/progress.json", b, 0o644)
	_ = os.MkdirAll("notes", 0o755)
	_ = os.WriteFile("notes/lc3-longest-substring-without-repeating-characters.md",
		[]byte("# Debrief\n**Recognise it next time:** 'longest substring with a rule' means a sliding window.\n"), 0o644)

	p := buildProfile(root, c, now)
	if p.Streak != 4 || p.Solved != 1 || p.Day != 12 {
		t.Fatalf("streak/solved/day wrong: %+v", p)
	}
	if len(p.Weak) == 0 || p.Weak[0] != "Sliding Window" {
		t.Fatalf("sliding window should be weakest: %v", p.Weak)
	}
	if len(p.RecentMisses) != 3 || p.RecentMisses[0].Number != 424 || !strings.Contains(p.RecentMisses[1].Lesson, "sliding window") {
		t.Fatalf("misses/lessons wrong: %+v", p.RecentMisses)
	}
	if !strings.Contains(p.Brief(), "Weakest patterns: Sliding Window") {
		t.Fatalf("brief: %s", p.Brief())
	}

	srv := fakeModel(t, "{}")
	defer srv.Close()
	md, err := weeklyReview(root, &LLM{BaseURL: srv.URL, HTTP: srv.Client()}, c)
	if err != nil || !strings.Contains(md, "Sliding window boundaries") {
		t.Fatalf("review: %v\n%s", err, md)
	}
	fb, _ := os.ReadFile(filepath.Join("progress", "focus.json"))
	if !strings.Contains(string(fb), "sliding-window") || strings.Contains(string(fb), "made-up") {
		t.Fatalf("focus.json should keep only real patterns: %s", fb)
	}
	if p := buildProfile(root, c, now); len(p.Focus) != 1 {
		t.Fatalf("focus not picked up: %v", p.Focus)
	}
}
