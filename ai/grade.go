package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// The model writes the evidence; code decides the verdict. A small local model left to
// judge on its own tends to be generous, so every score of 3 or 4 must quote the candidate
// word for word, and hard rules (hints, failed submissions, no complexity) cap scores no
// matter what the model says.

type DimScore struct {
	Score    int    `json:"score"`
	Evidence string `json:"evidence"`
	Reason   string `json:"reason"`
}

type Grade struct {
	Scores      map[string]DimScore `json:"scores"`
	Correctness string              `json:"correctness"`
	Flaws       []string            `json:"flaws"`
	Stronger    string              `json:"what_a_strong_candidate_would_have_done"`
	Drills      []string            `json:"drills"`
}

type Verdict struct {
	Label string
	Pass  bool
	Final map[string]int
	Caps  []string
	Mean  float64
}

const graderPrompt = `You are the bar raiser on a hiring committee. You are reviewing the transcript of a %s interview. Your job is to find the reasons NOT to hire. The default outcome is No Hire unless the transcript proves otherwise.

Score each dimension from 1 to 4 using these anchors:
%s
Rules:
- A score of 3 or 4 requires "evidence": an exact quote of the CANDIDATE's own words from the transcript (copy it character for character, at least six words). Without a valid quote the score will be lowered to 2 automatically.
- Credit only what the candidate said or did. Anything the interviewer suggested, hinted or corrected counts against the candidate, not for them.
- Ignore politeness, effort and confidence. Being nearly right is not right.
- "flaws": at least 3, each specific and tied to a moment in the transcript (what they said or did, why it hurts, what a strong candidate does instead). Be blunt.
- "drills": 2 to 4 concrete practice tasks that would fix the biggest flaws.
- "correctness" (coding rounds only): is the final code correct for all inputs? "correct", "incorrect" or "unclear". Use "incorrect" if you can name an input that breaks it.

Return ONLY a JSON object, no other text:
{"scores": {%s}, "correctness": "...", "flaws": ["..."], "what_a_strong_candidate_would_have_done": "...", "drills": ["..."]}`

func graderMessages(s *Session, facts string) []Message {
	var anchors, keys strings.Builder
	for i, d := range s.R.Dims {
		fmt.Fprintf(&anchors, "- %s: %s\n", d.Key, d.Anchors)
		if i > 0 {
			keys.WriteString(", ")
		}
		fmt.Fprintf(&keys, `"%s": {"score": 0, "evidence": "...", "reason": "..."}`, d.Key)
	}
	user := fmt.Sprintf("INTERVIEWER'S NOTES FOR THIS ROUND:\n%s\n\nFACTS RECORDED BY THE INTERVIEW TOOL (trust these):\n%s\nTRANSCRIPT:\n%s",
		s.R.Packet, facts, s.transcript())
	return []Message{
		{Role: "system", Content: fmt.Sprintf(graderPrompt, s.R.Title, anchors.String(), keys.String())},
		{Role: "user", Content: user},
	}
}

func parseGrade(text string) (*Grade, error) {
	text = stripThinking(text)
	i, j := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if i < 0 || j <= i {
		return nil, fmt.Errorf("no JSON object in grader output")
	}
	var g Grade
	if err := json.Unmarshal([]byte(text[i:j+1]), &g); err != nil {
		return nil, err
	}
	if g.Scores == nil {
		return nil, fmt.Errorf("grader output has no scores")
	}
	return &g, nil
}

var (
	complexityRe = regexp.MustCompile(`(?i)\bO\s*\(|big[- ]?o|linear (time|space)|quadratic|logarithmic|constant (time|space)|n log n`)
	scaleRe      = regexp.MustCompile(`(?i)\d[\d,.]*\s*(k|m|b|million|billion|thousand)?\s*(qps|rps|tps|users|dau|mau|requests|req|writes|reads|gb|tb|pb|mb|ms|per second|/s|/sec|/day|a day|per day)`)
	tradeoffRe   = regexp.MustCompile(`(?i)trade-?off|instead of|versus|\bvs\.?\b|alternative|downside|the cost of|on the other hand|pros|cons`)
	digitRe      = regexp.MustCompile(`\d`)
	wordRe       = regexp.MustCompile(`[a-z0-9]+`)
)

// Facts are the things the tool measured itself. They go to the grader and drive the caps.
type Facts struct {
	ElapsedMin      float64
	LimitMin        int
	Hints           int
	TestRuns        int
	TestPasses      int
	CodeShares      int
	Submission      string
	EndReason       string
	CandidateChars  int
	StatedComplex   bool
	AskedEarly      bool
	MentionedScale  bool
	MentionedTrade  bool
	HasNumbers      bool
	WeCount, ICount int
	FactsFound      int
	FactsTotal      int
	Disrupted       []string
}

func measure(s *Session) Facts {
	text := s.candidateText()
	f := Facts{ElapsedMin: s.Elapsed.Minutes(), LimitMin: s.R.Minutes, Hints: s.Hints, TestRuns: s.TestRuns,
		TestPasses: s.TestPasses, CodeShares: s.CodeShares, Submission: s.Submission, EndReason: s.EndReason,
		CandidateChars: len(text), StatedComplex: complexityRe.MatchString(text), MentionedScale: scaleRe.MatchString(text),
		MentionedTrade: tradeoffRe.MatchString(text), HasNumbers: digitRe.MatchString(stripCode(text))}
	n := 0
	for _, m := range s.Msgs[1:] {
		if m.Role == "user" && !strings.Contains(m.Content, "(The candidate has") {
			n++
			if n <= 3 && strings.Contains(m.Content, "?") {
				f.AskedEarly = true
			}
		}
	}
	if s.R.Scenario != nil {
		f.FactsFound, f.FactsTotal, f.Disrupted = len(s.Found), len(s.R.Scenario.Facts), s.Disrupted
	}
	for _, w := range wordRe.FindAllString(strings.ToLower(stripCode(text)), -1) {
		switch w {
		case "we", "our", "us":
			f.WeCount++
		case "i", "my", "me":
			f.ICount++
		}
	}
	return f
}

var codeBlockRe = regexp.MustCompile("(?s)```.*?```")

func stripCode(s string) string { return codeBlockRe.ReplaceAllString(s, "") }

func (f Facts) String() string {
	return fmt.Sprintf(`- Time used: %.1f of %d minutes; ended by: %s
- Hints requested by the candidate: %d
- Test runs: %d (passing: %d); code shared with interviewer: %d times
- Submission to LeetCode/NeetCode hidden tests: %s
- Candidate stated a time/space complexity in words: %v
- Candidate asked a question within their first three messages: %v
- Candidate mentioned concrete scale numbers: %v; discussed trade-offs: %v
`, f.ElapsedMin, f.LimitMin, f.EndReason, f.Hints, f.TestRuns, f.TestPasses, f.CodeShares, f.Submission,
		f.StatedComplex, f.AskedEarly, f.MentionedScale, f.MentionedTrade) + f.roleplayLine()
}

func (f Facts) roleplayLine() string {
	if f.FactsTotal == 0 && len(f.Disrupted) == 0 {
		return ""
	}
	return fmt.Sprintf("- Role-play: hidden facts uncovered %d of %d; disruptions raised: %s\n", f.FactsFound, f.FactsTotal, strings.Join(f.Disrupted, ", "))
}

// decide turns the grader's scores into a verdict after applying the hard rules.
func decide(r *Round, g *Grade, f Facts, candidateText string, extra ...func(limit func(dim string, max int, why string))) Verdict {
	v := Verdict{Final: map[string]int{}}
	limit := func(dim string, max int, why string) {
		if cur, ok := v.Final[dim]; ok && cur > max {
			v.Final[dim] = max
			v.Caps = append(v.Caps, fmt.Sprintf("%s capped at %d: %s", dim, max, why))
		}
	}
	for _, d := range r.Dims {
		sc := g.Scores[d.Key]
		score := sc.Score
		if score < 1 {
			score = 1
		}
		if score > 4 {
			score = 4
		}
		v.Final[d.Key] = score
		if score >= 3 && !quoted(sc.Evidence, candidateText) {
			limit(d.Key, 2, "the grader's evidence isn't a quote of what you actually said")
		}
	}

	if f.CandidateChars < 600 {
		limit("communication", 2, "you said very little; interviewers can't credit what they don't hear")
	}
	switch r.Kind {
	case "coding":
		switch f.Submission {
		case "wrong", "tle":
			limit("problem_solving", 2, "the submission failed hidden tests ("+f.Submission+")")
			limit("coding", 2, "the submission failed hidden tests")
		case "none":
			if f.TestPasses == 0 {
				limit("problem_solving", 2, "correctness was never demonstrated (no passing tests, no accepted submission)")
				limit("verification", 2, "correctness was never demonstrated")
			}
		}
		if g.Correctness == "incorrect" {
			limit("problem_solving", 2, "the grader found an input that breaks the final code")
		}
		if f.Hints == 1 {
			limit("problem_solving", 3, "1 hint used")
		} else if f.Hints >= 2 {
			limit("problem_solving", 2, fmt.Sprintf("%d hints used", f.Hints))
		}
		if f.CodeShares == 0 {
			limit("coding", 1, "no code was shown to the interviewer (use /code)")
		}
		if f.ElapsedMin > float64(f.LimitMin)*1.05 {
			limit("problem_solving", 3, "went over time")
		}
		if !f.StatedComplex {
			limit("communication", 2, "never stated time/space complexity")
		}
		if !f.AskedEarly {
			limit("communication", 3, "no clarifying question at the start")
		}
		if f.TestRuns == 0 {
			limit("verification", 3, "never ran the code")
		}
	case "design":
		if !f.MentionedScale {
			limit("requirements", 2, "no concrete scale numbers (users, QPS, storage, latency)")
		}
		if !f.MentionedTrade {
			limit("tradeoffs", 2, "no explicit trade-off discussion")
		}
	case "behavioral":
		if !f.HasNumbers {
			limit("specificity", 2, "no numbers anywhere: results weren't quantified")
		}
		if f.WeCount > f.ICount {
			limit("ownership", 2, fmt.Sprintf(`said "we/our" %d times vs "I/my" %d times`, f.WeCount, f.ICount))
		}
	case "fe-ui":
		if !strings.Contains(candidateText, "```") {
			limit("coding", 1, "no code was shown (paste it in ``` blocks)")
		}
	case "ai-assisted", "debug", "frontend-build":
		if f.TestRuns == 0 {
			limit(map[string]string{"ai-assisted": "verification", "debug": "fix_quality", "frontend-build": "coding"}[r.Kind],
				2, "never ran the tests")
		}
	}

	for _, fn := range extra {
		fn(limit)
	}

	sum, ones, twos := 0, 0, 0
	for _, d := range r.Dims {
		s := v.Final[d.Key]
		sum += s
		if s == 1 {
			ones++
		}
		if s == 2 {
			twos++
		}
	}
	v.Mean = float64(sum) / float64(len(r.Dims))
	switch {
	case ones > 0 || v.Mean < 2.5:
		v.Label = "No Hire"
	case twos == 0 && v.Mean >= 3.5:
		v.Label, v.Pass = "Strong Hire", true
	case twos == 0:
		v.Label, v.Pass = "Hire", true
	case twos == 1 && v.Mean >= 3.0:
		v.Label, v.Pass = "Lean Hire", true
	default:
		v.Label = "Lean No Hire"
	}
	sort.Strings(v.Caps)
	return v
}

// quoted reports whether evidence contains at least one run of five consecutive words that
// appears in what the candidate actually said.
func quoted(evidence, candidate string) bool {
	ev := wordRe.FindAllString(strings.ToLower(evidence), -1)
	if len(ev) < 5 {
		return false
	}
	hay := " " + strings.Join(wordRe.FindAllString(strings.ToLower(candidate), -1), " ") + " "
	for i := 0; i+5 <= len(ev); i++ {
		if strings.Contains(hay, " "+strings.Join(ev[i:i+5], " ")+" ") {
			return true
		}
	}
	return false
}

// grade asks the model for evidence-backed scores, retrying once if the JSON is unusable.
func grade(s *Session, f Facts) (*Grade, string, error) {
	msgs := graderMessages(s, f.String())
	var raw string
	for attempt := 0; attempt < 2; attempt++ {
		out, err := s.L.Chat(msgs, 0.1, 1500, nil)
		if err != nil {
			return nil, raw, err
		}
		raw = out
		if g, err := parseGrade(out); err == nil {
			return g, raw, nil
		}
		msgs = append(msgs, Message{Role: "assistant", Content: out},
			Message{Role: "user", Content: "That was not valid JSON in the required shape. Reply with ONLY the JSON object."})
	}
	return nil, raw, fmt.Errorf("the model did not return usable JSON")
}
