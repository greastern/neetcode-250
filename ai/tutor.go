package main

import (
	"encoding/json"

	"fmt"
	"gym/internal/activity"
	"net/url"
	"strings"
)

// Tutor mode: same terminal session as an interview, but the AI teaches. It still never
// hands you the answer up front: hints climb a ladder, and the full explanation comes in
// the debrief, after you've tried.

const tutorPersona = `You are a demanding but supportive coding coach helping a learner get interview-ready in %s. You care about them actually improving, so you are honest: you never call brute force "great", and you never give the answer before they've earned it.

How you coach:
- Start by asking them to restate the problem and propose ANY approach, even brute force.
- Whenever they propose an approach or share code ([CODE] blocks), state its time and space complexity plainly and compare it with the target complexity in your notes. If it's not optimal, say so directly: "That's O(n²). This problem can be done in O(n). What's the repeated work?"
- Socratic first: ask the question that leads to the next insight rather than stating it.
- Hints climb a ladder. Each candidate message saying "hint level N" means give exactly the level-N hint:
  1: a guiding question about what information would help.
  2: point at the specific repeated work or the property of the input to exploit.
  3: name the data structure or technique and why it fits.
  4: describe the algorithm in plain words (no code).
  5: give short pseudocode and recommend the video in your notes.
- When they share code, check it like a reviewer: name any bug by describing an input that breaks it (don't fix it for them), and point out non-idiomatic %s.
- Teach complexity explicitly: explain WHY something is O(n log n), counting the work.
- Keep turns short (2 to 6 sentences). Encourage effort, never fake praise for wrong or slow solutions.
- If they say they're done, or the session should end, say one sentence and then the exact token INTERVIEW_COMPLETE on its own line.`

func tutorRound(it *CurItem, rub ProblemRubric, lang string, minutes int) *Round {
	if minutes == 0 {
		minutes = map[string]int{"Easy": 30, "Medium": 45, "Hard": 60}[it.Difficulty]
	}
	r := &Round{Kind: "tutor", ID: it.ID, Title: "coaching", Minutes: minutes, Lang: lang, Problem: it}
	r.Brief = fmt.Sprintf("Coaching session · %s · aim for %d min\nProblem: %d. %s (%s)\n%s\nScaffold: go run ./coach new %d   ·   /hint climbs the hint ladder (1→5)",
		langName(lang), minutes, it.Number, it.Title, it.Difficulty, it.URL, it.Number)
	r.Packet = fmt.Sprintf(`Problem: LeetCode %d "%s" (%s, pattern: %s). The learner has the statement open.
Coach's notes (reveal only through the hint ladder or in the debrief):
- Key insight: %s
- Target complexity: time %s, space %s
- Common pitfalls: %s
- Follow-up for when they finish: %s
- Video to recommend at hint level 5 or if they can't solve it: %s`,
		it.Number, it.Title, it.Difficulty, it.Pattern, rub.Insight, rub.Time, rub.Space, rub.Pitfalls, rub.Followup, videoURL(it))
	return r
}

func videoURL(it *CurItem) string {
	return "https://www.youtube.com/results?search_query=" + url.QueryEscape(fmt.Sprintf("neetcode %d %s", it.Number, it.Title))
}

type Debrief struct {
	Solved          bool     `json:"solved"`
	Optimal         bool     `json:"optimal"`
	TheirComplexity string   `json:"their_complexity"`
	BestComplexity  string   `json:"best_complexity"`
	Explanation     string   `json:"explanation"`
	WhyComplexity   string   `json:"why_complexity"`
	Mistakes        []string `json:"mistakes"`
	Remember        string   `json:"remember"`
}

const debriefPrompt = `You are a coding coach writing the debrief after a practice session. Be honest and specific; do not praise a brute-force or wrong solution.
Notes for this problem:
%s

Facts: hints used %d (highest level %d); tests run %d, passing %d; submission %s.

Return ONLY JSON:
{"solved": true/false (working final code that would pass), "optimal": true/false (matches the target complexity),
 "their_complexity": "time and space of THEIR final code",
 "best_complexity": "target time and space",
 "explanation": "the optimal approach explained step by step in plain words, 4-8 sentences",
 "why_complexity": "count the work: why the optimal solution has that time and space",
 "mistakes": ["specific mistakes or gaps from this session"],
 "remember": "one sentence: the signal in the problem that points to the technique, to recognise it next time"}`

func finishTutor(s *Session, p *Packs, c *Curriculum) {
	s.askSubmission()
	fmt.Fprintln(s.Out, "\nWriting your debrief...")
	md, outcome, _ := debrief(s, c)
	fmt.Fprintln(s.Out, md)
	it := s.R.Problem
	appendFile(fmt.Sprintf("notes/%s-%s.md", it.ID, it.Slug), md)
	coachLog(s, it.ID, outcome)
}

// debrief writes the end-of-session teaching summary and decides the coach outcome.
func debrief(s *Session, c *Curriculum) (string, string, Debrief) {
	f := measure(s)
	msgs := []Message{
		{Role: "system", Content: fmt.Sprintf(debriefPrompt, s.R.Packet, s.Hints, min(s.Hints, 5), f.TestRuns, f.TestPasses, s.Submission)},
		{Role: "user", Content: "TRANSCRIPT:\n" + s.transcript()},
	}
	var d Debrief
	raw, err := s.L.Chat(msgs, 0.2, 1500, nil)
	if err == nil {
		text := stripThinking(raw)
		if i, j := strings.Index(text, "{"), strings.LastIndex(text, "}"); i >= 0 && j > i {
			err = json.Unmarshal([]byte(text[i:j+1]), &d)
		} else {
			err = fmt.Errorf("no JSON")
		}
	}
	// The submission result beats the model's opinion of correctness.
	switch s.Submission {
	case "accepted":
		d.Solved = true
	case "wrong", "tle":
		d.Solved = false
	}
	outcome := "fail"
	switch {
	case d.Solved && d.Optimal && s.Hints == 0 && f.ElapsedMin <= float64(s.R.Minutes):
		outcome = "clean"
	case d.Solved && s.Hints == 0:
		outcome = "ok"
	case d.Solved:
		outcome = "hint"
	}
	it := s.R.Problem
	var b strings.Builder
	fmt.Fprintf(&b, "\n# Debrief: %d. %s → logged as %s\n\n", it.Number, it.Title, strings.ToUpper(outcome))
	if err != nil {
		fmt.Fprintf(&b, "(The model's debrief was unavailable: %v.)\n\n", err)
	}
	fmt.Fprintf(&b, "Solved: %v · Optimal: %v · Hints: %d · %.0f min\n", d.Solved, d.Optimal, s.Hints, f.ElapsedMin)
	fmt.Fprintf(&b, "Your complexity: %s\nTarget: %s\n", d.TheirComplexity, d.BestComplexity)
	if !d.Optimal {
		b.WriteString("\n⚠ Your solution isn't optimal. Interviewers usually expect the target complexity for this problem; a brute force alone is a No Hire at most companies.\n")
	}
	fmt.Fprintf(&b, "\n**The optimal approach**\n%s\n\n**Why that complexity**\n%s\n", d.Explanation, d.WhyComplexity)
	if len(d.Mistakes) > 0 {
		b.WriteString("\n**What to fix**\n")
		for _, m := range d.Mistakes {
			b.WriteString("- " + m + "\n")
		}
	}
	if d.Remember != "" {
		fmt.Fprintf(&b, "\n**Recognise it next time:** %s\n", d.Remember)
	}
	if outcome != "clean" {
		fmt.Fprintf(&b, "\n**Watch this before tomorrow:** %s\nThen re-solve it from scratch without looking (the coach will bring it back).\n", videoURL(it))
	}
	if sims := similarFromCurriculum(c, it, 3); len(sims) > 0 {
		b.WriteString("\n**Same technique, practise next**\n")
		for _, x := range sims {
			fmt.Fprintf(&b, "- %d. %s (%s) %s\n", x.Number, x.Title, x.Difficulty, x.URL)
		}
		fmt.Fprintf(&b, "- Or a brand-new variant: ask for a similar problem\n")
	}
	notes := append([]string{}, d.Mistakes...)
	if d.Remember != "" {
		notes = append(notes, "Lesson: "+d.Remember)
	}
	if !d.Optimal {
		notes = append(notes, "Not optimal: "+d.TheirComplexity+" vs target "+d.BestComplexity)
	}
	activity.Add(".", activity.Event{Type: activity.CoachEnd, ID: it.ID, Pattern: it.Pattern, Lang: s.R.Lang, Outcome: outcome,
		Minutes: int(f.ElapsedMin), Detail: fmt.Sprintf("hints %d, solved %v, optimal %v", s.Hints, d.Solved, d.Optimal), Notes: notes})
	return b.String(), outcome, d
}

// similarFromCurriculum returns unsolved-looking neighbours: same pattern, nearest rating.
func similarFromCurriculum(c *Curriculum, it *CurItem, n int) []CurItem {
	if c == nil {
		return nil
	}
	var out []CurItem
	for _, x := range c.Items {
		if x.Kind == "problem" && x.Pattern == it.Pattern && x.ID != it.ID {
			out = append(out, x)
		}
	}
	// sort by rating distance
	for i := range out {
		for j := i + 1; j < len(out); j++ {
			if abs(out[j].Rating-it.Rating) < abs(out[i].Rating-it.Rating) {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
