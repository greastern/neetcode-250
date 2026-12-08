package main

import (
	"fmt"
	"strings"
	"time"

	"gym/internal/activity"
)

// gradeBankSession scores each question of a bank round out of 10. If the interviewer
// never tagged its questions (some small models forget), it reports !ok and the round is
// graded on dimensions instead.
func gradeBankSession(s *Session) (*Record, string, Verdict, bool) {
	answers, exchanges, order := segmentAnswers(s.Msgs)
	if len(order) == 0 {
		return nil, "", Verdict{}, false
	}
	packs, err := loadPacks()
	if err != nil {
		return nil, "", Verdict{}, false
	}
	f := measure(s)
	byID := map[string]*Question{}
	for i := range s.R.Bank {
		byID[s.R.Bank[i].ID] = &s.R.Bank[i]
	}
	ab := loadAnswers(".")
	v := Verdict{Final: map[string]int{}}
	var scores []int
	var b, flaws strings.Builder
	var allFlaws []string
	type row struct {
		q   *Question
		res *AnswerResult
		err error
	}
	var rows []row
	for _, id := range order {
		q := byID[id]
		if q == nil || strings.TrimSpace(answers[id]) == "" {
			continue
		}
		res, err := scoreAnswer(s.L, packs, q, answers[id], exchanges[id], 0, "mock")
		if err != nil {
			rows = append(rows, row{q, nil, err})
			continue
		}
		rows = append(rows, row{q, res, nil})
		scores = append(scores, res.Score)
		v.Final[q.ID] = res.Score
		ab.record(q.ID, res.Score, "mock", res.Words, time.Now())
		logAnswerRecord(".", s.L.Model, q, res)
		var missing []string
		for _, m := range res.Must {
			if !m.Hit {
				missing = append(missing, "missing: "+m.Point)
			}
		}
		activity.Add(".", activity.Event{Type: activity.Answer, ID: q.ID, Kind: q.Role, Pattern: q.Section, Outcome: res.Label,
			Scores: map[string]int{"score": res.Score}, Notes: append(missing, res.Caps...), Detail: "mock"})
		if len(res.Fix) > 0 {
			allFlaws = append(allFlaws, fmt.Sprintf("%s: %s", q.ID, res.Fix[0]))
		}
	}
	ab.save(".")
	if len(scores) == 0 {
		return nil, "", Verdict{}, false
	}
	unasked := len(s.R.Bank) - len(scores)
	v.Label, v.Pass, v.Mean = bankVerdict(scores)
	if unasked > 0 && v.Pass {
		v.Caps = append(v.Caps, fmt.Sprintf("%d question(s) never got answered; in a real loop that's missing evidence", unasked))
	}

	pass := "FAIL"
	if v.Pass {
		pass = "PASS"
	}
	fmt.Fprintf(&b, "# %s — %s (%s)\n\n", pass, v.Label, s.R.Title)
	fmt.Fprintf(&b, "%s · %.0f of %d min · average **%.1f/10**\n\n", s.start.Format("Jan 2 2006 15:04"), f.ElapsedMin, s.R.Minutes, v.Mean)
	b.WriteString("| Question | Score | Biggest fix |\n|---|---|---|\n")
	for _, r := range rows {
		if r.err != nil {
			fmt.Fprintf(&b, "| %s %s | — | scoring failed: %s |\n", r.q.ID, oneLine(r.q.Q), oneLine(r.err.Error()))
			continue
		}
		fix := ""
		if len(r.res.Fix) > 0 {
			fix = r.res.Fix[0]
		}
		fmt.Fprintf(&b, "| %s %s | **%d**/10 | %s |\n", r.q.ID, oneLine(r.q.Q), r.res.Score, oneLine(fix))
	}
	b.WriteString("\nPass needs an average of 7 or more with no answer under 5. Hire needs 8 and nothing under 6.\n")
	for _, r := range rows {
		if r.res == nil {
			continue
		}
		fmt.Fprintf(&b, "\n### %s · %d/10\n%s\n", r.q.ID, r.res.Score, r.res.Markdown(r.q))
	}
	b.WriteString("\nWork on any of these in **Questions**: open the id, then Coach me or Rewrite.\n")
	for _, fl := range allFlaws {
		flaws.WriteString(fl + "\n")
	}

	activity.Add(".", activity.Event{Type: activity.InterviewEnd, ID: s.R.ID, Kind: s.R.Kind, Lang: s.R.Lang, Outcome: v.Label,
		Minutes: int(f.ElapsedMin), Notes: allFlaws, Detail: fmt.Sprintf("%s: average %.1f/10", s.R.Title, v.Mean)})
	rec := &Record{When: s.start, Kind: s.R.Kind, ID: s.R.ID, Title: s.R.Title, Model: s.L.Model, Messages: s.Msgs, Facts: f,
		Grade: &Grade{Scores: map[string]DimScore{}, Flaws: allFlaws}, Verdict: v.Label, Pass: v.Pass, Final: v.Final, Caps: v.Caps}
	return rec, b.String(), v, true
}
