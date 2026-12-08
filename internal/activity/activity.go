// Package activity is the shared log of everything you do: days started and finished,
// problems opened, runs and submissions, hints, coaching debriefs, interview results,
// weekly reviews. The coach and the AI both append to it and both read it, so coaching
// and interviews adapt to what has actually happened.
//
// It lives at progress/activity.jsonl: one JSON object per line, append-only, easy to
// read in any editor and safe to commit.
package activity

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Event types.
const (
	DayStart     = "day_start"
	DayFinish    = "day_finish"
	Pick         = "pick"      // a problem was opened
	Run          = "run"       // local or LeetCode test run
	Submit       = "submit"    // LeetCode submission
	Logged       = "logged"    // an outcome was recorded (clean/ok/hint/fail/done)
	Hint         = "hint"      // asked the coach for a hint
	CoachEnd     = "coach_end" // tutor debrief
	InterviewEnd = "interview_end"
	Review       = "review" // weekly review
	Variant      = "variant"
	Answer       = "answer"       // an interview answer scored out of 10 (Kind: role, Pattern: section)
	Drill        = "drill"        // a recognise-the-question drill
	BankRefresh  = "bank_refresh" // new questions pulled from sources or pasted reports
)

type Event struct {
	At      time.Time      `json:"at"`
	Type    string         `json:"type"`
	ID      string         `json:"id,omitempty"`      // lc853, SD-12, SHIP-101, ...
	Pattern string         `json:"pattern,omitempty"` // for problems
	Lang    string         `json:"lang,omitempty"`
	Outcome string         `json:"outcome,omitempty"` // clean/ok/hint/fail, Accepted, Hire...
	Minutes int            `json:"minutes,omitempty"`
	Detail  string         `json:"detail,omitempty"` // one human-readable line
	Scores  map[string]int `json:"scores,omitempty"` // interview dimension scores
	Notes   []string       `json:"notes,omitempty"`  // mistakes, flaws, caps, lessons
	Kind    string         `json:"kind,omitempty"`   // interview round kind
}

func path(root string) string { return filepath.Join(root, "progress", "activity.jsonl") }

// Add appends an event. Errors are ignored on purpose: logging must never break practice.
func Add(root string, e Event) {
	if e.At.IsZero() {
		e.At = time.Now()
	}
	_ = os.MkdirAll(filepath.Join(root, "progress"), 0o755)
	f, err := os.OpenFile(path(root), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	b, _ := json.Marshal(e)
	_, _ = f.Write(append(b, '\n'))
}

// Load returns all events, oldest first.
func Load(root string) []Event {
	f, err := os.Open(path(root))
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []Event
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 4*1024*1024)
	for sc.Scan() {
		var e Event
		if json.Unmarshal(sc.Bytes(), &e) == nil {
			out = append(out, e)
		}
	}
	return out
}
