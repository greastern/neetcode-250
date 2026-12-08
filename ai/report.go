package main

import (
	"encoding/json"

	"fmt"
	"gym/internal/activity"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Record is everything saved about one interview. interviews/data/*.json is the dataset
// you can later fine-tune on (see `go run ./ai export`).
type Record struct {
	When       time.Time      `json:"when"`
	Kind       string         `json:"kind"`
	ID         string         `json:"id"`
	Title      string         `json:"title"`
	Lang       string         `json:"lang,omitempty"`
	Model      string         `json:"model"`
	Messages   []Message      `json:"messages"`
	Facts      Facts          `json:"facts"`
	GraderIn   []Message      `json:"graderInput"`
	GraderRaw  string         `json:"graderRaw"`
	Grade      *Grade         `json:"grade"`
	Verdict    string         `json:"verdict"`
	Pass       bool           `json:"pass"`
	Final      map[string]int `json:"finalScores"`
	Caps       []string       `json:"caps"`
	Realism    int            `json:"realism,omitempty"`    // your 1-5 rating of the interviewer
	GradeCheck string         `json:"gradeCheck,omitempty"` // right | generous | harsh
	MyScores   map[string]int `json:"myScores,omitempty"`   // your corrected scores
	MyReason   string         `json:"myReason,omitempty"`
}

func finish(s *Session) (*Record, error) {
	s.askSubmission()
	fmt.Fprintln(s.Out, "\nGrading (the bar raiser is reading the transcript)...")
	rec, md, v := gradeSession(s)
	fmt.Fprintln(s.Out, "\n"+md)
	rateInterviewer(s, rec)
	path := saveRecord(s, rec, md)
	fmt.Fprintf(s.Out, "Saved %s\n", path)
	logToCoach(s, v)
	return rec, nil
}

// gradeSession grades a finished session without asking anything (used by the panel too).
func gradeSession(s *Session) (*Record, string, Verdict) {
	if len(s.R.Bank) > 0 {
		if rec, md, v, ok := gradeBankSession(s); ok {
			return rec, md, v
		}
	}
	f := measure(s)
	g, raw, err := grade(s, f)
	if err != nil {
		g = &Grade{Scores: map[string]DimScore{}, Flaws: []string{"Automatic grading failed (" + err.Error() + "); every dimension scored 2 so a failure isn't flattered. Review the transcript or rerun with a larger model."}}
		for _, d := range s.R.Dims {
			g.Scores[d.Key] = DimScore{Score: 2, Reason: "grader unavailable"}
		}
	}
	v := decide(s.R, g, f, s.candidateText(), func(limit func(string, int, string)) { roleplayCaps(s.R, s, f, limit) })
	pat := ""
	if s.R.Problem != nil {
		pat = s.R.Problem.Pattern
	}
	activity.Add(".", activity.Event{Type: activity.InterviewEnd, ID: s.R.ID, Kind: s.R.Kind, Pattern: pat, Lang: s.R.Lang,
		Outcome: v.Label, Minutes: int(f.ElapsedMin), Scores: v.Final, Notes: append(append([]string{}, v.Caps...), g.Flaws...),
		Detail: s.R.Title})
	rec := &Record{When: s.start, Kind: s.R.Kind, ID: s.R.ID, Title: s.R.Title, Lang: s.R.Lang, Model: s.L.Model,
		Messages: s.Msgs, Facts: f, GraderIn: graderMessages(s, f.String()), GraderRaw: raw, Grade: g,
		Verdict: v.Label, Pass: v.Pass, Final: v.Final, Caps: v.Caps}
	return rec, renderReport(s, rec, v), v
}

func saveRecord(s *Session, rec *Record, md string) string {
	base := fmt.Sprintf("%s-%s-%s", s.start.Format("2006-01-02-1504"), s.R.Kind, strings.ToLower(s.R.ID))
	must(os.MkdirAll("interviews/data", 0o755))
	must(os.WriteFile(filepath.Join("interviews", base+".md"), []byte(md+"\n\n## Transcript\n\n"+s.transcript()), 0o644))
	b, _ := json.MarshalIndent(rec, "", " ")
	must(os.WriteFile(filepath.Join("interviews/data", base+".json"), b, 0o644))
	return filepath.Join("interviews", base+".md")
}

func renderReport(s *Session, rec *Record, v Verdict) string {
	var b strings.Builder
	pass := "FAIL"
	if v.Pass {
		pass = "PASS"
	}
	fmt.Fprintf(&b, "# %s — %s (%s)\n\n", pass, v.Label, strings.ToUpper(s.R.Title[:1])+s.R.Title[1:])
	fmt.Fprintf(&b, "%s · %s · %.0f of %d min · model %s\n\n", s.R.ID, s.start.Format("Jan 2 2006 15:04"), rec.Facts.ElapsedMin, s.R.Minutes, s.L.Model)
	b.WriteString("| Dimension | Score | Evidence (your words) | Why |\n|---|---|---|---|\n")
	for _, d := range s.R.Dims {
		sc := rec.Grade.Scores[d.Key]
		fmt.Fprintf(&b, "| %s | **%d**/4 | %s | %s |\n", d.Name, v.Final[d.Key], oneLine(sc.Evidence), oneLine(sc.Reason))
	}
	if s.R.Scenario != nil {
		fmt.Fprintf(&b, "\n**Overall: %.0f/10.**", v.Mean*2.5)
		if f := rec.Facts; f.FactsTotal > 0 {
			fmt.Fprintf(&b, " Hidden facts uncovered: %d of %d.", f.FactsFound, f.FactsTotal)
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "\nAverage %.2f. Pass needs every dimension at 3 or more (one 2 is tolerated only with 4s elsewhere).\n", v.Mean)
	if len(v.Caps) > 0 {
		b.WriteString("\n**Hard rules applied** (these override the grader):\n")
		for _, c := range v.Caps {
			b.WriteString("- " + c + "\n")
		}
	}
	b.WriteString("\n**What hurt you**\n")
	for _, fl := range rec.Grade.Flaws {
		b.WriteString("- " + fl + "\n")
	}
	if rec.Grade.Stronger != "" {
		b.WriteString("\n**What a strong candidate would have done**\n" + rec.Grade.Stronger + "\n")
	}
	if len(rec.Grade.Drills) > 0 {
		b.WriteString("\n**Drills before your next mock**\n")
		for _, d := range rec.Grade.Drills {
			b.WriteString("- " + d + "\n")
		}
	}
	return b.String()
}

func oneLine(s string) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\n", " "), "|", "/")
	if len(s) > 160 {
		s = s[:157] + "..."
	}
	return s
}

// rateInterviewer collects your judgement of the interviewer and the grade. Those labels
// are what turn saved interviews into fine-tuning data.
func rateInterviewer(s *Session, rec *Record) {
	ask := func(q string) string {
		fmt.Fprint(s.Out, q)
		line, _ := s.In.ReadString('\n')
		return strings.TrimSpace(line)
	}
	fmt.Fprintln(s.Out, "Help train your interviewer (Enter skips):")
	if n, err := strconv.Atoi(ask("  How realistic was the interviewer, 1-5? ")); err == nil && n >= 1 && n <= 5 {
		rec.Realism = n
	}
	switch strings.ToLower(ask("  Was the grade [r]ight, too [g]enerous, or too [h]arsh? ")) {
	case "r":
		rec.GradeCheck = "right"
	case "g":
		rec.GradeCheck = "generous"
	case "h":
		rec.GradeCheck = "harsh"
	}
	if rec.GradeCheck == "generous" || rec.GradeCheck == "harsh" {
		var keys []string
		for _, d := range s.R.Dims {
			keys = append(keys, d.Key)
		}
		parts := strings.Fields(ask(fmt.Sprintf("  Your scores for %s (e.g. 2 3 2 2): ", strings.Join(keys, ", "))))
		if len(parts) == len(keys) {
			rec.MyScores = map[string]int{}
			for i, p := range parts {
				n, _ := strconv.Atoi(p)
				rec.MyScores[keys[i]] = n
			}
		}
		rec.MyReason = ask("  In one sentence, what did the grader miss? ")
	}
}

func logToCoach(s *Session, v Verdict) {
	switch s.R.Kind {
	case "coding":
		coachLog(s, s.R.ID, map[string]string{"Strong Hire": "clean", "Hire": "clean", "Lean Hire": "ok",
			"Lean No Hire": "hint", "No Hire": "fail"}[v.Label])
	case "design":
		if v.Pass {
			coachLog(s, s.R.ID, "done")
		}
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
