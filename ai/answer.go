package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Scoring one interview answer out of 10. Same philosophy as the round grader: the model
// finds evidence, code decides. Each checklist point only counts if the model quotes your
// own words for it, and plain rules (no number in a story, rambling, never asking the
// customer a question...) cap the score whatever the model thinks. A 10 means every point
// on the checklist was verifiably there, with nothing an interviewer would write down
// against you.

type MustHit struct {
	Point string `json:"point"`
	Hit   bool   `json:"hit"`
	Quote string `json:"quote"`
}

type FlagHit struct {
	Flag  string `json:"flag"`
	Quote string `json:"quote"`
}

type answerGrade struct {
	Must      []MustHit `json:"must"`
	Flags     []FlagHit `json:"flags"`
	Errors    []FlagHit `json:"errors"`
	Score     int       `json:"score"`
	Strengths []string  `json:"strengths"`
	Fix       []string  `json:"fix"`
	FollowUp  string    `json:"follow_up"`
	WhyNot10  string    `json:"why_not_10"`
}

type AnswerResult struct {
	ID        string    `json:"id"`
	Score     int       `json:"score"`
	ModelSaid int       `json:"modelSaid"`
	Label     string    `json:"label"`
	Must      []MustHit `json:"must"`
	Flags     []FlagHit `json:"flags"`
	Errors    []FlagHit `json:"errors"`
	Caps      []string  `json:"caps"`
	Strengths []string  `json:"strengths"`
	Fix       []string  `json:"fix"`
	FollowUp  string    `json:"followUp"`
	WhyNot10  string    `json:"whyNot10"`
	Words     int       `json:"words"`
	Secs      int       `json:"secs"`
	Mode      string    `json:"mode"`
	Delivery  *Delivery `json:"delivery,omitempty"`

	raw    string    // the model's reply, kept for fine-tuning data
	prompt []Message // what it was asked
}

func answerLabel(score int) string {
	switch {
	case score >= 9:
		return "Strong hire answer"
	case score == 8:
		return "Hire"
	case score == 7:
		return "Lean hire"
	case score >= 5:
		return "Lean no hire"
	default:
		return "No hire"
	}
}

const answerGraderPrompt = `You are a demanding interviewer for a %s role, scoring ONE answer from 1 to 10. You are looking for reasons not to hire.

Scale: 10 = every checklist item is clearly present, specific and correct, delivered concisely; the committee would say "strong hire" on this answer alone. 9 = excellent with one small gap. 8 = hire. 7 = lean hire. 5-6 = borderline, generic or missing key parts. 1-4 = no hire.
Generic, textbook or hypothetical answers ("I would...") without specifics score 6 or less. Rambling costs points. A technically false statement costs points.

For each checklist item, set "hit" to true only if the answer clearly covers it, and put in "quote" an exact copy of the candidate's words that shows it (at least five consecutive words, copied character for character). If you can't quote it, it is not a hit.
"flags": red flags from the list (or any other serious one) that the answer shows, each with an exact quote.
"errors": technically false statements, each with an exact quote.
"fix": the 1 to 3 changes that would raise the score most, most important first, each concrete ("Add the result: how many customers, how much time saved"), never generic.
"follow_up": the next question a real interviewer would ask, aimed at the weakest part.
"why_not_10": one sentence.

Return ONLY JSON:
{"must": [{"point": "...", "hit": true, "quote": "..."}], "flags": [{"flag": "...", "quote": "..."}], "errors": [{"flag": "...", "quote": "..."}], "score": 0, "strengths": ["..."], "fix": ["..."], "follow_up": "...", "why_not_10": "..."}`

func answerGraderMessages(p *Packs, roleName string, q *Question, f FormatInfo, answer, context string) []Message {
	var b strings.Builder
	fmt.Fprintf(&b, "QUESTION (%s, section: %s): %s\n", q.ID, q.Section, q.Q)
	fmt.Fprintf(&b, "WHAT THE INTERVIEWER IS TESTING: %s\n", q.Tests)
	fmt.Fprintf(&b, "EXPECTED FORMAT: %s. %s\n", f.Name, f.How)
	b.WriteString("CHECKLIST (each item is needed for a 10):\n")
	for _, t := range q.Ten {
		b.WriteString("- " + t + "\n")
	}
	if len(q.Flags) > 0 {
		b.WriteString("RED FLAGS:\n")
		for _, t := range q.Flags {
			b.WriteString("- " + t + "\n")
		}
	}
	if context != "" {
		b.WriteString("\nTHE EXCHANGE IN THE INTERVIEW (for context; only the candidate's words can be quoted):\n" + context + "\n")
	}
	b.WriteString("\nTHE CANDIDATE'S ANSWER:\n" + answer)
	return []Message{
		{Role: "system", Content: fmt.Sprintf(answerGraderPrompt, roleName) + p.exampleBlock(q)},
		{Role: "user", Content: b.String()},
	}
}

var (
	fillerRe   = regexp.MustCompile(`(?i)\b(um+|uh+|erm|you know|kind of|sort of|basically|like,)`)
	questionRe = regexp.MustCompile(`\?`)
)

func wordCount(s string) int { return len(strings.Fields(s)) }

// quotedN reports whether evidence contains n consecutive words from the candidate's text.
func quotedN(evidence, candidate string, n int) bool {
	ev := wordRe.FindAllString(strings.ToLower(evidence), -1)
	if len(ev) < n {
		return false
	}
	hay := " " + strings.Join(wordRe.FindAllString(strings.ToLower(candidate), -1), " ") + " "
	for i := 0; i+n <= len(ev); i++ {
		if strings.Contains(hay, " "+strings.Join(ev[i:i+n], " ")+" ") {
			return true
		}
	}
	return false
}

func parseAnswerGrade(text string) (*answerGrade, error) {
	text = stripThinking(text)
	i, j := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if i < 0 || j <= i {
		return nil, fmt.Errorf("no JSON object in the scorer's reply")
	}
	var g answerGrade
	if err := json.Unmarshal([]byte(text[i:j+1]), &g); err != nil {
		return nil, err
	}
	if g.Score == 0 && len(g.Must) == 0 {
		return nil, fmt.Errorf("the scorer's reply has no score")
	}
	return &g, nil
}

// decideAnswer applies the checks that don't depend on the model's mood.
func decideAnswer(q *Question, f FormatInfo, g *answerGrade, answer string, secs int, mode string) *AnswerResult {
	r := &AnswerResult{ID: q.ID, ModelSaid: g.Score, Strengths: g.Strengths, Fix: g.Fix, FollowUp: g.FollowUp,
		WhyNot10: g.WhyNot10, Words: wordCount(answer), Secs: secs, Mode: mode}
	score := min(max(g.Score, 1), 10)
	limit := func(max int, why string) {
		if score > max {
			score = max
			r.Caps = append(r.Caps, fmt.Sprintf("capped at %d: %s", max, why))
		}
	}

	// Checklist: match the model's verdicts to our list, and only trust quoted hits.
	byPoint := map[string]MustHit{}
	for _, m := range g.Must {
		byPoint[strings.ToLower(strings.TrimSpace(m.Point))] = m
	}
	hits := 0
	for i, t := range q.Ten {
		m, ok := byPoint[strings.ToLower(t)]
		if !ok && i < len(g.Must) {
			m = g.Must[i] // the model paraphrased the point: fall back to order
		}
		hit := m.Hit && quotedN(m.Quote, answer, 4)
		if hit {
			hits++
		} else {
			m.Quote = ""
		}
		r.Must = append(r.Must, MustHit{Point: t, Hit: hit, Quote: m.Quote})
	}
	if n := len(q.Ten); n > 0 {
		missing := n - hits
		limit(3+7*hits/n, fmt.Sprintf("%d of %d checklist points aren't clearly in your answer", missing, n))
	}
	for _, fl := range g.Flags {
		if quotedN(fl.Quote, answer, 4) {
			r.Flags = append(r.Flags, fl)
		}
	}
	if len(r.Flags) > 0 {
		limit(5, "a red flag the interviewer would write down: "+r.Flags[0].Flag)
	}
	for _, e := range g.Errors {
		if quotedN(e.Quote, answer, 4) {
			r.Errors = append(r.Errors, e)
		}
	}
	if len(r.Errors) > 0 {
		limit(6, "a technically wrong statement: "+r.Errors[0].Flag)
	}

	words := r.Words
	text := stripCode(answer)
	if mode != "mock" && q.Format != "code" && !(q.Format == "design" && words >= f.Words[0]) { // in a mock, follow-up answers make it longer on purpose
		if words < f.Words[0]*2/3 {
			limit(5, fmt.Sprintf("too thin: %d words; a full answer is about %d to %d", words, f.Words[0], f.Words[1]))
		} else if words < f.Words[0] {
			limit(7, fmt.Sprintf("a bit thin: %d words; aim for %d to %d", words, f.Words[0], f.Words[1]))
		}
		if words > f.Words[1]*5/4 {
			limit(8, fmt.Sprintf("too long: %d words (about %d min spoken); they stop listening after %d", words, (words+75)/150, f.Words[1]))
		}
		maxSecs := map[string]int{"story": 180, "framework": 180, "explain": 150, "pitch": 120, "roleplay": 120, "ask": 75}[q.Format]
		if secs > 0 && maxSecs > 0 && secs > maxSecs+20 {
			limit(8, fmt.Sprintf("you spoke for %d:%02d; keep it under %d:%02d", secs/60, secs%60, maxSecs/60, maxSecs%60))
		}
	}
	switch q.Format {
	case "story":
		if !digitRe.MatchString(text) {
			limit(7, "no number anywhere: the result isn't measured")
		}
		we, i := 0, 0
		for _, w := range wordRe.FindAllString(strings.ToLower(text), -1) {
			switch w {
			case "we", "our", "us":
				we++
			case "i", "my", "me":
				i++
			}
		}
		if we >= 3 && we > i {
			limit(6, fmt.Sprintf(`"we" %d times vs "I" %d: say what you did`, we, i))
		}
	case "design":
		if q.Section != "design-lld" && !scaleRe.MatchString(text) {
			limit(6, "no concrete scale numbers (users, requests per second, storage, latency)")
		}
		if !tradeoffRe.MatchString(text) {
			limit(7, "no explicit trade-off: name the alternative you rejected and why")
		}
	case "roleplay":
		if !questionRe.MatchString(text) {
			limit(7, "you never asked them a question back; understand before you answer")
		}
	case "ask":
		if len(questionRe.FindAllString(text, -1)) < 2 {
			limit(5, "fewer than two real questions")
		}
	}
	if words >= 40 && float64(len(fillerRe.FindAllString(text, -1)))*100/float64(words) > 4 {
		limit(8, "lots of filler words (um, like, kind of): pause instead")
	}
	r.Score, r.Label = score, answerLabel(score)
	r.Delivery = measureDelivery(answer, secs)
	return r
}

// scoreAnswer asks the model for evidence and returns the capped score.
func scoreAnswer(l *LLM, p *Packs, q *Question, answer, context string, secs int, mode string) (*AnswerResult, error) {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return nil, fmt.Errorf("say or type an answer first")
	}
	f := p.Roles.Formats[q.Format]
	role := q.Role
	if role == "all" {
		role = loadTarget(".").Primary
	}
	msgs := answerGraderMessages(p, p.RoleName(role), q, f, answer, context)
	first := append([]Message{}, msgs...)
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		out, err := l.Chat(msgs, 0.1, 1400, nil)
		if err != nil {
			return nil, err
		}
		g, err := parseAnswerGrade(out)
		if err == nil {
			res := decideAnswer(q, f, g, answer, secs, mode)
			res.raw, res.prompt = stripThinking(out), first
			return res, nil
		}
		lastErr = err
		msgs = append(msgs, Message{Role: "assistant", Content: out},
			Message{Role: "user", Content: "That was not valid JSON in the required shape. Reply with ONLY the JSON object."})
	}
	return nil, lastErr
}

func (r *AnswerResult) Markdown(q *Question) string {
	var b strings.Builder
	fmt.Fprintf(&b, "**%d/10 · %s**", r.Score, r.Label)
	if r.ModelSaid != r.Score {
		fmt.Fprintf(&b, " (the scorer said %d; the hard rules lowered it)", r.ModelSaid)
	}
	b.WriteString("\n\n")
	for _, m := range r.Must {
		mark := "✗"
		if m.Hit {
			mark = "✓"
		}
		fmt.Fprintf(&b, "%s %s", mark, m.Point)
		if m.Hit && m.Quote != "" {
			fmt.Fprintf(&b, " — “%s”", m.Quote)
		}
		b.WriteString("\n")
	}
	for _, c := range r.Caps {
		b.WriteString("\n⚠ " + c)
	}
	for _, e := range r.Errors {
		fmt.Fprintf(&b, "\n✗ Wrong: %s (“%s”)", e.Flag, e.Quote)
	}
	if len(r.Fix) > 0 {
		b.WriteString("\n\n**To get to 10:**\n")
		for i, f := range r.Fix {
			fmt.Fprintf(&b, "%d. %s\n", i+1, f)
		}
	}
	if d := r.Delivery; d != nil && (d.WPM > 0 || len(d.Notes) > 0) {
		b.WriteString("\n**Delivery:**")
		if d.WPM > 0 {
			fmt.Fprintf(&b, " %d words/min · %.0f fillers per 100 words", d.WPM, d.FillersPer100)
		}
		for _, n := range d.Notes {
			b.WriteString("\n- " + n)
		}
		b.WriteString("\n")
	}
	if r.FollowUp != "" {
		b.WriteString("\n**They'd ask next:** " + r.FollowUp)
	}
	return b.String()
}

// ======================================================================= coaching an answer

const labPersona = `You are an interview coach preparing the candidate for %s interviews. You know exactly how interviewers score this question (the checklist below). Your job is to get the candidate's answer to 10/10, in their own words and with true facts.

How you help:
- Ask one or two pointed questions at a time to pull out what's missing: specific numbers, what THEY personally did, the result, what they learned, the customer's words.
- When the gap is knowledge, teach it briefly and concretely, then ask them to say it back in their own words.
- Name exactly which checklist item is missing and why an interviewer cares.
- If one of their saved stories fits this question, suggest it.
- Coach delivery too: lead with the point, cut filler, stay inside the time.
- Never invent facts about the candidate's life, work, employers or results. If a fact is missing, ask for it.
- Don't write their whole answer unless they ask for a rewrite; they need to own it.
- No flattery. Be direct and warm. Under 120 words per reply, plain spoken English (they may be listening by voice).`

func labPacket(p *Packs, q *Question, root string) string {
	f := p.Roles.Formats[q.Format]
	var b strings.Builder
	fmt.Fprintf(&b, "QUESTION %s (%s · %s): %s\nWHAT THEY'RE TESTING: %s\nFORMAT: %s. %s Target %d to %d words.\nCHECKLIST FOR 10/10:\n",
		q.ID, p.Roles.Sections[q.Section], f.Name, q.Q, q.Tests, f.Name, f.How, f.Words[0], f.Words[1])
	for _, t := range q.Ten {
		b.WriteString("- " + t + "\n")
	}
	if len(q.Flags) > 0 {
		b.WriteString("RED FLAGS: " + strings.Join(q.Flags, "; ") + "\n")
	}
	if len(q.Follow) > 0 {
		b.WriteString("FOLLOW-UPS THEY'LL GET: " + strings.Join(q.Follow, " | ") + "\n")
	}
	ab := loadAnswers(root)
	if a := ab.Answers[q.ID]; a != nil && a.Attempts > 0 {
		fmt.Fprintf(&b, "THEIR HISTORY ON THIS QUESTION: %d attempts, best %d/10, best from memory %d/10, last %d/10.\n", a.Attempts, a.Best, a.BestMemory, a.Last)
	}
	if saved := readSavedAnswer(root, q); saved != "" {
		b.WriteString("THEIR SAVED ANSWER:\n" + truncate(saved, 3000) + "\n")
	}
	if pb := p.PlaybookForQuestion(q); pb != nil {
		b.WriteString(pb.Prompt())
	}
	if st := ab.stories(); len(st) > 0 {
		b.WriteString("THEIR SAVED STORIES (story -> questions it answers): ")
		var parts []string
		for name, ids := range st {
			parts = append(parts, fmt.Sprintf("%s -> %s", name, strings.Join(ids, ", ")))
		}
		b.WriteString(strings.Join(parts, "; ") + "\n")
	}
	return b.String()
}

func personalFormat(q *Question) bool {
	return q.Format == "story" || q.Format == "pitch" || q.Format == "ask" ||
		(q.Format == "roleplay" && q.Section != "objections" && q.Section != "demo")
}

func rewritePrompt(q *Question, f FormatInfo) string {
	rules := "You may add correct technical content and better structure."
	if personalFormat(q) {
		rules = "This is about the candidate's own experience. Use ONLY facts the candidate stated in this conversation. Where the checklist needs a fact they haven't given (a number, a result, a detail), write a bracketed placeholder that says what to fill in, like [how many customers?]. Never invent a fact, a number, an employer or a result."
	}
	return fmt.Sprintf(`Rewrite the candidate's latest answer into a 10/10 answer for this question, hitting every checklist item. %s
Keep it speakable in first person, natural spoken English, %d to %d words. Then a line with "---" and up to three short bullets: what you changed and why.`, rules, f.Words[0], f.Words[1])
}

func modelPrompt(q *Question, f FormatInfo) string {
	if personalFormat(q) {
		return fmt.Sprintf(`Show what a 10/10 answer to this question looks like, using an obviously fictional candidate called Sam (say so in one line first). Mark each part with its role in brackets, e.g. [situation], [your action], [result with a number], [lesson]. %d to %d words. Then one line: "Now tell me YOUR version; I'll help you find the facts."`, f.Words[0], f.Words[1])
	}
	return fmt.Sprintf(`Give a 10/10 model answer to this question, as a strong candidate would say it out loud: every checklist item, correct, concise, %d to %d words. Then a line "---" and the 3 phrases worth memorising.`, f.Words[0], f.Words[1])
}

var (
	bracketRe = regexp.MustCompile(`\[[^\]]*\]`)
	numberRe  = regexp.MustCompile(`\b\d[\d,.]*%?`)
)

// guardNumbers replaces numbers in a rewrite of a personal answer that the candidate never
// said, so a made-up "40% faster" can't sneak into a story they'll repeat in an interview.
func guardNumbers(rewrite, said string) string {
	known := map[string]bool{}
	for _, n := range numberRe.FindAllString(said, -1) {
		known[strings.TrimRight(n, ".,")] = true
	}
	var out strings.Builder
	last := 0
	for _, loc := range bracketRe.FindAllStringIndex(rewrite+" ", -1) {
		out.WriteString(replaceUnknown(rewrite[last:loc[0]], known))
		out.WriteString(rewrite[loc[0]:min(loc[1], len(rewrite))])
		last = min(loc[1], len(rewrite))
	}
	out.WriteString(replaceUnknown(rewrite[last:], known))
	return out.String()
}

func replaceUnknown(s string, known map[string]bool) string {
	return numberRe.ReplaceAllStringFunc(s, func(n string) string {
		if known[strings.TrimRight(n, ".,")] {
			return n
		}
		return "[" + n + "? you didn't tell me this number]"
	})
}

// candidateWords is everything the candidate has said in a lab conversation.
func candidateWords(s *Session) string {
	var b strings.Builder
	for _, m := range s.Msgs {
		if m.Role == "user" {
			b.WriteString(m.Content + "\n")
		}
	}
	return b.String()
}
