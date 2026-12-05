package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"gym/internal/activity"
)

func TestPanelAppTodayPickLogAndLoop(t *testing.T) {
	inTempRepo(t)
	root, _ := os.Getwd()
	grade := `{"scores": {"requirements": {"score": 2, "evidence": "", "reason": "no numbers"}}, "flaws": ["no scale"], "drills": ["numbers"]}`
	srv := fakeModel(t, grade)
	defer srv.Close()
	c, _, _ := loadCurriculum()
	packs, _ := loadPacks()
	p := newPanel(root, &LLM{BaseURL: srv.URL, HTTP: srv.Client()}, packs, c)
	var calls [][]string
	p.runCmd = func(args ...string) (string, error) {
		calls = append(calls, args)
		return "ran " + strings.Join(args, " "), nil
	}
	var opened []string
	p.opener = func(path, app string) error { opened = append(opened, app+":"+path); return nil }
	h := p.routes()
	get := func(path string) string {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec.Body.String()
	}
	postReq := func(path, body string) string {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("POST", path, strings.NewReader(body)))
		return rec.Body.String()
	}

	// Today: day 1 of the plan with three problems.
	var today struct {
		Day  int `json:"day"`
		Plan struct {
			Main []map[string]any `json:"main"`
		} `json:"plan"`
	}
	_ = json.Unmarshal([]byte(get("/api/today")), &today)
	if today.Day != 1 || len(today.Plan.Main) != 3 {
		t.Fatalf("today: %+v", today)
	}

	// Buttons replace commands: start the day, pick a problem (opens the editor).
	postReq("/api/day", `{"action":"start"}`)
	_ = os.MkdirAll("leetcode/go/0217.contains-duplicate", 0o755)
	_ = os.WriteFile("leetcode/go/0217.contains-duplicate/solution.go", []byte("package main\n"), 0o644)
	postReq("/api/pick", `{"number":217,"lang":"go"}`)
	if len(calls) < 2 || calls[0][0] != "day" || calls[1][0] != "new" || len(opened) != 1 || !strings.HasPrefix(opened[0], "GoLand:") {
		t.Fatalf("calls %v opened %v", calls, opened)
	}

	// A full loop: rounds advance after each grade, and the committee decides at the end.
	if out := postReq("/api/interview/start", `{"loop":"api"}`); !strings.Contains(out, "title") {
		t.Fatalf("loop start: %s", out)
	}
	for round := 0; round < 4; round++ {
		if p.iv == nil {
			t.Fatalf("no interview at round %d", round)
		}
		kind := p.iv.sess.R.Kind
		postReq("/api/say", `{"kind":"start","mode":"interview"}`)
		postReq("/api/say", `{"text":"Let me clarify the requirements first?","kind":"say","mode":"interview"}`)
		out := readSSE(t, postReq("/api/say", `{"kind":"end","mode":"interview"}`))
		if !strings.Contains(out, "No Hire") {
			t.Fatalf("round %d (%s) not graded strictly: %s", round, kind, out)
		}
		if round == 3 && !strings.Contains(out, "Hiring committee") {
			t.Fatalf("no committee decision: %s", out)
		}
	}

	// Everything landed in the shared log, and the profile turned it into needs.
	types := map[string]int{}
	for _, e := range activity.Load(root) {
		types[e.Type]++
	}
	if types[activity.InterviewEnd] < 5 {
		t.Fatalf("log missing interview results: %v", types)
	}
	var log []map[string]any
	_ = json.Unmarshal([]byte(get("/api/log")), &log)
	if len(log) == 0 || log[0]["type"] != activity.InterviewEnd {
		t.Fatalf("log endpoint: %v", log)
	}
	prof := buildProfile(root, c, time.Now())
	if len(prof.Needs) == 0 || len(prof.DimAverages) == 0 {
		t.Fatalf("profile didn't learn from the log: %+v", prof)
	}
	if !strings.Contains(prof.InterviewBrief(), "probe these known weak spots") {
		t.Fatal("interviewer isn't told what to probe")
	}
}
