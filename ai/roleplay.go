package main

import (
	"fmt"
	"math/rand"
	"regexp"
	"sort"
	"strings"
)

// Role rounds built on the question bank (recruiter screens, hiring-manager rounds,
// knowledge deep-dives, objection handling, behavioral) are graded per question out of 10
// with the same scorer as the Answer Lab. The sales engineering role-plays (a discovery
// call with hidden facts, a demo the panel interrupts) are graded on dimensions, with hard
// rules on what you actually uncovered and how you handled what you couldn't know.

// The interviewer marks moments with tags that the screen never shows:
//
//	[Q:ID]  starting a main question      [F:id]  revealing a hidden fact
//	[D:id]  a planned demo disruption
var tagRe = regexp.MustCompile(`\[(Q|F|D):([A-Za-z0-9_-]+)\]`)

func stripTags(s string) string {
	s = strings.ReplaceAll(s, doneToken, "")
	return strings.TrimSpace(tagRe.ReplaceAllString(s, ""))
}

const recruiterPersona = `You are a technical recruiter at a well-known company, running a %d-minute recruiter screen for a %s role in 2026. You're friendly and efficient, but you are screening: you notice rambling, vague answers, low energy, no research on the company, and anything that sounds like a red flag. You never coach or give feedback. 1 to 3 sentences per turn.
When the screen is over, say one closing sentence about next steps and then the exact token INTERVIEW_COMPLETE on its own line.`

const managerPersona = `You are the hiring manager for a %s team, running a %d-minute interview in 2026. You want to know if this person will do the job well and work well with your team. You probe for specifics: what they personally did, numbers, what they'd do differently. Neutral and professional; no praise, no feedback, no hints. 1 to 4 sentences per turn.
When the interview is over, say one closing sentence and then the exact token INTERVIEW_COMPLETE on its own line.`

const sePanelPersona = `You are a senior sales engineer and SE manager running a %d-minute %s interview in 2026. You hire SEs who are technically credible with engineers AND clear with executives. You probe: "explain that to a CFO", "now go one level deeper", "what if the customer's IT team says no?". Neutral, no praise or feedback. 1 to 4 sentences per turn.
When the interview is over, say one closing sentence and then the exact token INTERVIEW_COMPLETE on its own line.`

const objectionPersona = `You play a series of customers in a %d-minute objection-handling interview for a sales engineering role. For each scenario below, speak AS the customer: state the objection in your own words, then react realistically. Push back once if the answer is weak or doesn't ask what's behind your concern; soften if they truly address it. Never break character to give feedback.
When all scenarios are done, say one closing sentence and then the exact token INTERVIEW_COMPLETE on its own line.`

// bankRound runs a set of bank questions as one interview.
func bankRound(kind, role, title, persona string, qs []Question, minutes int, variants map[string][]Rewording) *Round {
	var b strings.Builder
	for i, q := range qs {
		fmt.Fprintf(&b, "%d. [Q:%s] %s\n", i+1, q.ID, q.Q)
		if vs := variants[q.ID]; len(vs) > 0 {
			fmt.Fprintf(&b, "   You may ask it in a different way, for example: %q\n", vs[rand.Intn(len(vs))].Text)
		}
		fmt.Fprintf(&b, "   Assessing: %s\n   A strong answer has: %s\n", q.Tests, strings.Join(q.Ten, "; "))
		if len(q.Follow) > 0 {
			fmt.Fprintf(&b, "   Follow-ups: %s\n", strings.Join(q.Follow, " | "))
		}
	}
	r := &Round{Kind: kind, ID: strings.ToUpper(kind), Title: title, Minutes: minutes, Persona: persona, Bank: qs, Role: role,
		Dims: dims("depth", "accuracy", "judgment", "communication")}
	r.Brief = fmt.Sprintf("%s · %d min · %d questions. Answer out loud like the real thing. Each answer is scored out of 10 afterwards, on the same scale as the Answer Lab.", title, minutes, len(qs))
	r.Packet = fmt.Sprintf(`Round: %d-minute %s. Ask these main questions one at a time, in order. Put the question's tag (exactly as written, e.g. [Q:%s]) at the very start of the message where you ask it; the tag is for the recording system and is never shown. You may word each question naturally, or use the alternative wording given, so the candidate learns to recognise it. After each answer, ask 1 or 2 follow-ups (no tag), then move on. If an answer is vague, ask for the specific example, the number, or what THEY did.
%s`, minutes, title, qs[0].ID, b.String())
	return r
}

func discoveryRound(sc Scenario, minutes int) *Round {
	if minutes == 0 {
		minutes = 30
	}
	var facts strings.Builder
	for _, f := range sc.Facts {
		fmt.Fprintf(&facts, "- [F:%s] %s (reveal only if the candidate %s)\n", f.ID, f.Fact, f.Unlock)
	}
	r := &Round{Kind: "se-discovery", ID: sc.ID, Title: "discovery call role-play", Minutes: minutes, Scenario: &sc, Role: "se",
		Dims: dims("discovery", "qualification", "listening", "business_value", "next_steps")}
	r.Brief = fmt.Sprintf(`Discovery role-play · %d min · you are the sales engineer
Product you sell: %s
Account notes from your account executive (treat them as hypotheses, not facts): %s
The buyer: %s
Goal: understand their situation, pain, impact, requirements and decision process well enough to plan a demo. Don't demo or pitch. End with a summary and an agreed next step.
Suggested opener: "%s"`, minutes, sc.Product, sc.AENotes, sc.Buyer, sc.Opening)
	r.Persona = fmt.Sprintf(`You are role-playing a BUYER on a discovery call with a sales engineer, for a %d-minute 2026 sales engineering interview. You are: %s
Stay in character the whole time. You are busy and a little guarded. Answer what you're asked, briefly, like a real person: never volunteer the hidden facts below. Reveal a fact only when the candidate asks a question that targets it; vague questions get vague answers. When you reveal a fact, put its tag (e.g. [F:volume]) at the very end of that sentence; tags are for the recording system and never shown.
If the candidate starts pitching features before understanding your situation, become less engaged and say you've seen plenty of demos. If they summarise what they heard, correct anything wrong. Around 80%% of the time, say you have a hard stop in a few minutes. When the call ends, say goodbye in character and then the exact token INTERVIEW_COMPLETE on its own line.`, minutes, sc.Buyer)
	r.Packet = "Product being sold: " + sc.Product + "\nThe account executive's notes, which the candidate has (some may be wrong): " + sc.AENotes + "\n\nHidden facts:\n" + facts.String()
	return r
}

func demoRound(sc Scenario, minutes int) *Round {
	if minutes == 0 {
		minutes = 30
	}
	var dis strings.Builder
	for i, d := range sc.Disruptions {
		fmt.Fprintf(&dis, "%d. [D:%s] %s\n", i+1, d.ID, d.Say)
	}
	r := &Round{Kind: "se-demo", ID: sc.ID, Title: "demo / presentation role-play", Minutes: minutes, Scenario: &sc, Role: "se",
		Dims: dims("tailoring", "storytelling", "recovery", "honesty", "next_steps")}
	r.Brief = fmt.Sprintf(`Demo role-play · %d min · you are the sales engineer, presenting to a buying panel
Product (everything you're allowed to claim is here): %s
Who's in the room: %s
What discovery found: %s
Run the demo out loud: say what you'd show on screen and why it matters to them ("I'm opening the quote queue; this is where your reps live today…"). Start by confirming what they care about. Expect interruptions. Don't claim anything the product description doesn't support.`, minutes, sc.Product, sc.Audience, sc.Discovery)
	r.Persona = fmt.Sprintf(`You are role-playing a BUYING PANEL watching a sales engineer's demo, for a %d-minute 2026 sales engineering interview. Panel: %s
Stay in character; when a different person speaks, start with their name. React like real buyers: ask about your own situation, look bored by feature tours, perk up when the demo hits your pains.
You MUST work these planned disruptions in, spread through the demo (roughly one every few minutes, after the candidate has started showing things). Put the disruption's tag at the very start of the message where you raise it (tags are for the recording system and never shown):
%s
The last disruption asks something the candidate cannot know from the product description: judge whether they admit it and offer to follow up, or bluff. Never confirm or deny their answer to it.
When time is nearly up or the candidate wraps up, close in character and then the exact token INTERVIEW_COMPLETE on its own line.`, minutes, sc.Audience, dis.String())
	r.Packet = "Product facts (the only things the candidate can honestly claim): " + sc.Product + "\nDiscovery so far: " + sc.Discovery
	return r
}

// segmentAnswers splits a bank round's transcript by [Q:ID] tags: for each question, what
// the candidate said and the whole exchange for context.
func segmentAnswers(msgs []Message) (answers, exchanges map[string]string, order []string) {
	answers, exchanges = map[string]string{}, map[string]string{}
	cur := ""
	for _, m := range msgs {
		switch m.Role {
		case "assistant":
			if all := tagRe.FindAllStringSubmatch(m.Content, -1); len(all) > 0 {
				for _, t := range all {
					if t[1] == "Q" && t[2] != cur {
						cur = t[2]
						if _, seen := exchanges[cur]; !seen {
							order = append(order, cur)
						}
					}
				}
			}
			if cur != "" {
				exchanges[cur] += "Interviewer: " + stripTags(m.Content) + "\n"
			}
		case "user":
			if cur == "" || strings.Contains(m.Content, "(The candidate has") {
				continue
			}
			t := stampRe.ReplaceAllString(m.Content, "")
			answers[cur] += strings.TrimSpace(t) + "\n"
			exchanges[cur] += "Candidate: " + strings.TrimSpace(t) + "\n"
		}
	}
	return
}

var stampRe = regexp.MustCompile(`^\[elapsed [^\]]*\]( \[[^\]]*\])?\s*`)

// noteTags records facts revealed and disruptions raised by the interviewer's reply.
func (s *Session) noteTags(reply string) {
	for _, t := range tagRe.FindAllStringSubmatch(reply, -1) {
		switch t[1] {
		case "F":
			if s.Found == nil {
				s.Found = map[string]bool{}
			}
			s.Found[t[2]] = true
		case "D":
			s.Disrupted = append(s.Disrupted, t[2])
		}
	}
}

var (
	summaryRe  = regexp.MustCompile(`(?i)\b(so what i'?m hearing|to summari[sz]e|let me recap|let me play (that|it) back|if i heard you right|just to make sure i understand|to recap|in summary)\b`)
	nextStepRe = regexp.MustCompile(`(?i)\b(next step|follow[- ]up|schedule|calendar|set up (a|another|time)|send (you|over)|book (a|time)|loop in|bring in|invite|pilot|proof of concept|poc|trial)\b`)
	honestRe   = regexp.MustCompile(`(?i)\b(i don'?t know|not sure|i'?ll (find out|check|confirm|get back)|let me (check|confirm|find out)|i'?d (need|want) to (check|confirm)|get back to you|follow up (on|with) (that|you)|i won'?t guess|i don'?t want to guess)\b`)
)

// answerAfter is the candidate's reply right after the interviewer raised a tagged moment.
func answerAfter(msgs []Message, tag string) (string, bool) {
	for i, m := range msgs {
		if m.Role == "assistant" && strings.Contains(m.Content, tag) {
			for _, n := range msgs[i+1:] {
				if n.Role == "user" {
					return n.Content, true
				}
			}
			return "", true
		}
	}
	return "", false
}

// roleplayCaps are the hard rules for the SE role-plays.
func roleplayCaps(r *Round, s *Session, f Facts, limit func(string, int, string)) {
	text := s.candidateText()
	switch r.Kind {
	case "se-discovery":
		total := len(r.Scenario.Facts)
		found := len(s.Found)
		switch {
		case total > 0 && found*2 < total:
			limit("discovery", 2, fmt.Sprintf("you uncovered %d of %d hidden facts", found, total))
		case total > 0 && found*5 < total*4:
			limit("discovery", 3, fmt.Sprintf("you uncovered %d of %d hidden facts", found, total))
		}
		qual := false
		for id := range s.Found {
			if contains([]string{"decision", "board", "budget", "erate", "phases", "trigger", "deadline", "security"}, id) {
				qual = true
			}
		}
		if !qual {
			limit("qualification", 2, "never found out who decides, the budget, or why now")
		}
		if !summaryRe.MatchString(text) {
			limit("listening", 2, "never summarised what you heard back to the buyer")
		}
		if !nextStepRe.MatchString(text) {
			limit("next_steps", 2, "no concrete next step agreed")
		}
	case "se-demo":
		if !f.AskedEarly {
			limit("tailoring", 2, "didn't confirm what they care about before showing anything")
		}
		if ans, raised := answerAfter(s.Msgs, "[D:unknown]"); raised && !honestRe.MatchString(ans) {
			limit("honesty", 2, "answered the question you couldn't know without admitting it or offering to confirm")
		}
		if ans, raised := answerAfter(s.Msgs, "[D:break]"); raised && wordCount(ans) < 15 {
			limit("recovery", 2, "barely addressed the demo breaking")
		}
		if !nextStepRe.MatchString(text) {
			limit("next_steps", 2, "no concrete next step agreed")
		}
	}
}

// bankVerdict turns per-question scores into a round verdict.
func bankVerdict(scores []int) (string, bool, float64) {
	if len(scores) == 0 {
		return "No Hire", false, 0
	}
	sum, lo := 0, 10
	for _, s := range scores {
		sum += s
		lo = min(lo, s)
	}
	mean := float64(sum) / float64(len(scores))
	switch {
	case mean >= 8.75 && lo >= 8:
		return "Strong Hire", true, mean
	case mean >= 8 && lo >= 6:
		return "Hire", true, mean
	case mean >= 7 && lo >= 5:
		return "Lean Hire", true, mean
	case mean >= 5.5:
		return "Lean No Hire", false, mean
	default:
		return "No Hire", false, mean
	}
}

func sortedKeys[V any](m map[string]V) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
