package main

import (
	"encoding/json"

	"fmt"
	"gym/internal/activity"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Profile is everything the AI knows about how you're doing. It's built from the coach's
// progress file, your interview reports and your notes, and it goes into the tutor's
// prompt and the weekly review so the AI coaches *you*, not a generic learner.

type PatternStat struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Rating   float64 `json:"rating"`
	Solved   int     `json:"solved"`
	Total    int     `json:"total"`
	Attempts int     `json:"attempts"`
	Clean    int     `json:"clean"`
	Hints    int     `json:"hints"`
	Fails    int     `json:"fails"`
	Unlocked bool    `json:"unlocked"`
}

type Miss struct {
	ID      string `json:"id"`
	Number  int    `json:"number"`
	Title   string `json:"title"`
	Outcome string `json:"outcome"`
	When    string `json:"when"`
	Lesson  string `json:"lesson,omitempty"`
}

type Profile struct {
	Day           int               `json:"day"`
	PlanDays      int               `json:"planDays"`
	Streak        int               `json:"streak"`
	ActiveDays14  int               `json:"activeDays14"`
	Minutes7      int               `json:"minutes7"`
	Solved        int               `json:"solved"`
	TotalProblems int               `json:"totalProblems"`
	GoAttempts    int               `json:"goAttempts"`
	SwiftAttempts int               `json:"swiftAttempts"`
	CleanRate     float64           `json:"cleanRate"` // of the last 20 attempts
	Patterns      []PatternStat     `json:"patterns"`
	Weak          []string          `json:"weak"`
	Strong        []string          `json:"strong"`
	RecentMisses  []Miss            `json:"recentMisses"`
	Interviews    int               `json:"interviews"`
	InterviewPass map[string]string `json:"interviewPass"` // kind -> "2/5"
	CommonCaps    []string          `json:"commonCaps"`
	LastVerdicts  []string          `json:"lastVerdicts"`
	Focus         []string          `json:"focus,omitempty"` // from the last weekly review

	// From the activity log.
	Needs          []string           `json:"needs"`          // what to work on, in plain words, most important first
	Strengths      []string           `json:"strengths"`      // what's going well
	DimAverages    map[string]float64 `json:"dimAverages"`    // interview dimension averages
	RecentMistakes []string           `json:"recentMistakes"` // from debriefs and interview flaws
	FirstTryRate   float64            `json:"firstTryRate"`   // share of problems accepted on the first submission
	Submissions    int                `json:"submissions"`
	DaysBehind     int                `json:"daysBehind"` // vs one plan day per calendar day since you started
	HintsAsked     int                `json:"hintsAsked"`

	Roles []RoleReady `json:"roles"` // interview-answer readiness per target role
	Comm  CommStats   `json:"comm"`  // daily communication reps and delivery
}

// capNeeds turns the interview rules that fire most into advice.
var capNeeds = map[string]string{
	"never stated time/space complexity":                                   "State time and space complexity out loud, unprompted, every time",
	"no clarifying question at the start":                                  "Open every problem with 2-3 clarifying questions before any approach",
	"never ran the code":                                                   "Run your code (or trace an example line by line) before saying you're done",
	"you said very little; interviewers can't credit what they don't hear": "Think out loud: narrate why, not just what",
	"no concrete scale numbers (users, QPS, storage, latency)":             "Put numbers on system design requirements: users, QPS, storage, latency",
	"no explicit trade-off discussion":                                     "Name the alternative you rejected and why, in every design",
	"no numbers anywhere: results weren't quantified":                      "Quantify behavioral results (%, time saved, users, money)",
	"no code was shown to the interviewer (use /code)":                     "Share your code as you go",
	"went over time": "Watch the clock: aim to finish coding by 75% of the time",
	"1 hint used":    "Push yourself 5 more minutes before asking for a hint",
	"correctness was never demonstrated (no passing tests, no accepted submission)": "Prove correctness: tests passing or an accepted submission",
}

var dimNeeds = map[string]string{
	"problem_solving": "Problem solving: practise finding the optimal approach before coding (pattern recognition drills)",
	"coding":          "Coding: cleaner, bug-free code on the first pass (re-type solved problems from memory)",
	"verification":    "Testing: walk through an example and edge cases out loud before saying done",
	"communication":   "Communication: clarify, explain the approach and complexity without being asked",
	"requirements":    "Design requirements: scope and numbers first",
	"high_level":      "Design: a complete high-level design with a working request flow",
	"deep_dives":      "Design deep dives: pick the real bottleneck and go deep with mechanisms",
	"tradeoffs":       "Trade-offs: compare alternatives with reasons",
	"ownership":       "Behavioral ownership: say what YOU did, not what the team did",
	"specificity":     "Behavioral stories: STAR structure with measurable results",
	"self_awareness":  "Behavioral reflection: honest mistakes and what you changed",
	"depth":           "Technical depth: go one level below the textbook answer",
	"accuracy":        "Accuracy: admit uncertainty instead of guessing",
	"judgment":        "Judgment: tie answers to real situations and trade-offs",
	"decomposition":   "AI-assisted rounds: plan before prompting",
	"ai_direction":    "AI-assisted rounds: give the assistant precise, constrained prompts",
	"code_reading":    "Code reading: explain unfamiliar code before changing it",
	"debugging":       "Debugging: form and test hypotheses instead of guessing",
	"fix_quality":     "Fixes: root cause plus a regression test",
	"ui_correctness":  "UI: handle loading, empty and error states",
	"state":           "UI state: one owner of state, logic out of views",
}

type fullProgress struct {
	Day     int                `json:"day"`
	Ratings map[string]float64 `json:"ratings"`
	Items   map[string]struct {
		Done        bool   `json:"done"`
		LastOutcome string `json:"lastOutcome"`
	} `json:"items"`
	Log []struct {
		ID      string    `json:"id"`
		Outcome string    `json:"outcome"`
		Lang    string    `json:"lang"`
		Minutes int       `json:"minutes"`
		At      time.Time `json:"at"`
	} `json:"log"`
}

func buildProfile(root string, c *Curriculum, now time.Time) *Profile {
	var pr fullProgress
	if b, err := os.ReadFile(filepath.Join(root, "progress", "progress.json")); err == nil {
		_ = json.Unmarshal(b, &pr)
	}
	p := &Profile{Day: max(pr.Day, 1), InterviewPass: map[string]string{}}
	if b, err := os.ReadFile(filepath.Join(root, "curriculum", "plan.json")); err == nil {
		var days []json.RawMessage
		_ = json.Unmarshal(b, &days)
		p.PlanDays = len(days)
	}
	byID := map[string]*CurItem{}
	for i := range c.Items {
		byID[c.Items[i].ID] = &c.Items[i]
	}
	rating := func(id string) float64 {
		if r, ok := pr.Ratings[id]; ok {
			return r
		}
		return 900
	}
	stats := map[string]*PatternStat{}
	for _, pt := range c.Patterns {
		unlocked := true
		for _, pre := range pt.Prereqs {
			if rating(pre) < 1075 {
				unlocked = false
			}
		}
		stats[pt.ID] = &PatternStat{ID: pt.ID, Name: pt.Name, Rating: rating(pt.ID), Unlocked: unlocked}
	}
	for _, it := range c.Items {
		if it.Kind == "problem" {
			s := stats[it.Pattern]
			s.Total++
			p.TotalProblems++
			if pr.Items[it.ID].Done {
				s.Solved++
				p.Solved++
			}
		}
	}

	days := map[string]bool{}
	recentClean, recentN := 0, 0
	for i, a := range pr.Log {
		days[a.At.Local().Format("2006-01-02")] = true
		if now.Sub(a.At) < 7*24*time.Hour {
			p.Minutes7 += a.Minutes
		}
		switch a.Lang {
		case "go":
			p.GoAttempts++
		case "swift":
			p.SwiftAttempts++
		}
		it := byID[a.ID]
		if it == nil || it.Pattern == "" {
			continue
		}
		s := stats[it.Pattern]
		s.Attempts++
		switch a.Outcome {
		case "clean":
			s.Clean++
		case "hint":
			s.Hints++
		case "fail":
			s.Fails++
		}
		if i >= len(pr.Log)-20 {
			recentN++
			if a.Outcome == "clean" {
				recentClean++
			}
		}
	}
	if recentN > 0 {
		p.CleanRate = float64(recentClean) / float64(recentN)
	}
	for d := now; ; d = d.AddDate(0, 0, -1) {
		if !days[d.Format("2006-01-02")] {
			if d.Format("2006-01-02") == now.Format("2006-01-02") {
				continue // today not logged yet doesn't break the streak
			}
			break
		}
		p.Streak++
	}
	for i := 0; i < 14; i++ {
		if days[now.AddDate(0, 0, -i).Format("2006-01-02")] {
			p.ActiveDays14++
		}
	}

	for _, pt := range c.Patterns {
		p.Patterns = append(p.Patterns, *stats[pt.ID])
	}
	// Weak: unlocked patterns you've worked on, ranked by struggle (hints and fails) then rating.
	var worked []PatternStat
	for _, s := range p.Patterns {
		if s.Unlocked && s.Attempts > 0 {
			worked = append(worked, s)
		}
	}
	struggle := func(s PatternStat) float64 {
		return float64(s.Hints+2*s.Fails)/float64(max(s.Attempts, 1)) - (s.Rating-900)/1000
	}
	sort.Slice(worked, func(i, j int) bool { return struggle(worked[i]) > struggle(worked[j]) })
	for i, s := range worked {
		if i < 3 && struggle(s) > 0.1 {
			p.Weak = append(p.Weak, s.Name)
		}
	}
	for i := len(worked) - 1; i >= 0 && len(p.Strong) < 3; i-- {
		if worked[i].Attempts >= 3 && struggle(worked[i]) <= 0.1 {
			p.Strong = append(p.Strong, worked[i].Name)
		}
	}

	// Recent misses, with the lesson the tutor recorded for each.
	for i := len(pr.Log) - 1; i >= 0 && len(p.RecentMisses) < 6; i-- {
		a := pr.Log[i]
		it := byID[a.ID]
		if it == nil || it.Kind != "problem" || (a.Outcome != "fail" && a.Outcome != "hint") {
			continue
		}
		dup := false
		for _, m := range p.RecentMisses {
			dup = dup || m.ID == a.ID
		}
		if dup {
			continue
		}
		p.RecentMisses = append(p.RecentMisses, Miss{ID: it.ID, Number: it.Number, Title: it.Title, Outcome: a.Outcome,
			When: a.At.Local().Format("Jan 2"), Lesson: lessonFromNotes(root, it)})
	}

	// Interview history.
	files, _ := filepath.Glob(filepath.Join(root, "interviews", "data", "*.json"))
	sort.Strings(files)
	pass, total := map[string]int{}, map[string]int{}
	capCount := map[string]int{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var r Record
		if json.Unmarshal(b, &r) != nil {
			continue
		}
		p.Interviews++
		total[r.Kind]++
		if r.Pass {
			pass[r.Kind]++
		}
		for _, cp := range r.Caps {
			if i := strings.Index(cp, ": "); i >= 0 {
				capCount[cp[i+2:]]++
			}
		}
		p.LastVerdicts = append(p.LastVerdicts, fmt.Sprintf("%s %s: %s", r.When.Local().Format("Jan 2"), r.Title, r.Verdict))
	}
	if len(p.LastVerdicts) > 5 {
		p.LastVerdicts = p.LastVerdicts[len(p.LastVerdicts)-5:]
	}
	for k, n := range total {
		p.InterviewPass[k] = fmt.Sprintf("%d/%d", pass[k], n)
	}
	type kv struct {
		k string
		n int
	}
	var caps []kv
	for k, n := range capCount {
		caps = append(caps, kv{k, n})
	}
	sort.Slice(caps, func(i, j int) bool { return caps[i].n > caps[j].n })
	for i := 0; i < len(caps) && i < 4; i++ {
		p.CommonCaps = append(p.CommonCaps, fmt.Sprintf("%s (×%d)", caps[i].k, caps[i].n))
	}
	p.fromActivity(root, now)
	if b, err := os.ReadFile(filepath.Join(root, "progress", "focus.json")); err == nil {
		var f struct {
			Patterns []string `json:"patterns"`
		}
		if json.Unmarshal(b, &f) == nil {
			p.Focus = f.Patterns
		}
	}
	return p
}

// lessonFromNotes pulls the "Recognise it next time" line the tutor wrote into your notes.
func lessonFromNotes(root string, it *CurItem) string {
	b, err := os.ReadFile(filepath.Join(root, "notes", it.ID+"-"+it.Slug+".md"))
	if err != nil {
		return ""
	}
	text := string(b)
	key := "**Recognise it next time:**"
	i := strings.LastIndex(text, key)
	if i < 0 {
		return ""
	}
	line := strings.TrimSpace(text[i+len(key):])
	if j := strings.Index(line, "\n"); j >= 0 {
		line = line[:j]
	}
	return line
}

// Brief is the short version that goes into the tutor's system prompt.
func (p *Profile) Brief() string {
	var b strings.Builder
	fmt.Fprintf(&b, "About this learner (use it to tailor your coaching; mention a pattern from their history when it's relevant, briefly):\n")
	fmt.Fprintf(&b, "- Day %d of %d of their plan; %d of %d problems solved; streak %d days; clean-solve rate over the last 20 attempts %.0f%%.\n",
		p.Day, p.PlanDays, p.Solved, p.TotalProblems, p.Streak, p.CleanRate*100)
	if len(p.Weak) > 0 {
		fmt.Fprintf(&b, "- Weakest patterns: %s.\n", strings.Join(p.Weak, ", "))
	}
	if len(p.Strong) > 0 {
		fmt.Fprintf(&b, "- Solid patterns: %s.\n", strings.Join(p.Strong, ", "))
	}
	for _, m := range p.RecentMisses {
		fmt.Fprintf(&b, "- Recently needed help on %d. %s (%s)", m.Number, m.Title, m.Outcome)
		if m.Lesson != "" {
			fmt.Fprintf(&b, "; lesson: %s", m.Lesson)
		}
		b.WriteString(".\n")
	}
	if len(p.CommonCaps) > 0 {
		fmt.Fprintf(&b, "- Repeated interview problems: %s.\n", strings.Join(p.CommonCaps, "; "))
	}
	if len(p.Focus) > 0 {
		fmt.Fprintf(&b, "- Current focus from their weekly review: %s.\n", strings.Join(p.Focus, ", "))
	}
	if len(p.Needs) > 0 {
		fmt.Fprintf(&b, "- What they need most (coach these habits during the session): %s.\n", strings.Join(p.Needs, "; "))
	}
	if len(p.Strengths) > 0 {
		fmt.Fprintf(&b, "- Strengths to build on: %s.\n", strings.Join(p.Strengths, "; "))
	}
	if len(p.RecentMistakes) > 0 {
		n := min(4, len(p.RecentMistakes))
		fmt.Fprintf(&b, "- Recent mistakes: %s.\n", strings.Join(p.RecentMistakes[:n], "; "))
	}
	for _, r := range p.Roles {
		if r.Tried > 0 {
			fmt.Fprintf(&b, "- %s interview answers: %d of %d tried, average %.1f/10, %d interview-ready from memory.\n", r.Name, r.Tried, r.Total, r.Average, r.Locked)
		}
	}
	if c := p.Comm; c.Reps14 > 0 {
		fmt.Fprintf(&b, "- Communication reps, last 14 days: %d on %d days, average answer %.1f/10 (the 14 days before: %.1f)", c.Reps14, c.DaysActive, c.AvgScore14, c.AvgScorePrev)
		if c.WPM14 > 0 {
			fmt.Fprintf(&b, ", %d words/min, %.1f fillers per 100 words", c.WPM14, c.Filler14)
		}
		b.WriteString(".\n")
	}
	return b.String()
}

// ---- the weekly review ----

const reviewPrompt = `You are this learner's coding coach doing their weekly review. They are preparing for software engineering interviews (back end in Go, iOS in Swift) on a %d-day plan. Be honest and specific: name what is going well, what isn't, and exactly what to do this week. No generic advice.

Their data:
%s

Return ONLY JSON:
{"summary": "3-5 sentences: where they are, honestly",
 "wins": ["specific wins backed by the data"],
 "problems": ["specific weaknesses backed by the data, most important first"],
 "focus_patterns": ["pattern ids to emphasise this week, from: %s"],
 "redo": ["LeetCode numbers to re-solve from scratch this week"],
 "drills": ["3 to 5 concrete daily drills for this week"],
 "pace": "on track | behind | ahead, with one sentence on what to change"}`

type Review struct {
	Summary  string   `json:"summary"`
	Wins     []string `json:"wins"`
	Problems []string `json:"problems"`
	Focus    []string `json:"focus_patterns"`
	Redo     []any    `json:"redo"`
	Drills   []string `json:"drills"`
	Pace     string   `json:"pace"`
}

func weeklyReview(root string, l *LLM, c *Curriculum) (string, error) {
	now := time.Now()
	p := buildProfile(root, c, now)
	data, _ := json.MarshalIndent(p, "", " ")
	var ids []string
	for _, pt := range c.Patterns {
		ids = append(ids, pt.ID)
	}
	raw, err := l.Chat([]Message{{Role: "user", Content: fmt.Sprintf(reviewPrompt, p.PlanDays, data, strings.Join(ids, ", "))}}, 0.2, 1500, nil)
	if err != nil {
		return "", err
	}
	var r Review
	text := stripThinking(raw)
	if i, j := strings.Index(text, "{"), strings.LastIndex(text, "}"); i >= 0 && j > i {
		err = json.Unmarshal([]byte(text[i:j+1]), &r)
	} else {
		err = fmt.Errorf("no JSON in the model's review")
	}
	if err != nil {
		return "", err
	}
	// Keep only real pattern ids; the coach uses these to steer extra practice.
	valid := map[string]bool{}
	for _, id := range ids {
		valid[id] = true
	}
	var focus []string
	for _, f := range r.Focus {
		if valid[f] {
			focus = append(focus, f)
		}
	}
	fb, _ := json.MarshalIndent(map[string]any{"patterns": focus, "redo": r.Redo, "set": now}, "", " ")
	_ = os.MkdirAll(filepath.Join(root, "progress", "reviews"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "progress", "focus.json"), fb, 0o644)

	var b strings.Builder
	_, week := now.ISOWeek()
	fmt.Fprintf(&b, "# Weekly review: %s (week %d)\n\n", now.Format("Jan 2, 2006"), week)
	fmt.Fprintf(&b, "Day %d of %d · %d/%d solved · streak %d · %d min logged this week · clean rate %.0f%%\n\n",
		p.Day, p.PlanDays, p.Solved, p.TotalProblems, p.Streak, p.Minutes7, p.CleanRate*100)
	b.WriteString(r.Summary + "\n\n")
	list := func(title string, xs []string) {
		if len(xs) == 0 {
			return
		}
		b.WriteString("**" + title + "**\n")
		for _, x := range xs {
			b.WriteString("- " + x + "\n")
		}
		b.WriteString("\n")
	}
	list("Wins", r.Wins)
	list("What's holding you back", r.Problems)
	list("This week's drills", r.Drills)
	if len(focus) > 0 {
		fmt.Fprintf(&b, "**Focus patterns** (the coach now favours these for extra practice): %s\n\n", strings.Join(focus, ", "))
	}
	if len(r.Redo) > 0 {
		fmt.Fprintf(&b, "**Re-solve from scratch this week:** %v\n\n", r.Redo)
	}
	if r.Pace != "" {
		fmt.Fprintf(&b, "**Pace:** %s\n", r.Pace)
	}
	b.WriteString(interviewWeek(root, p, now))
	md := b.String()
	_ = os.WriteFile(filepath.Join(root, "progress", "reviews", now.Format("2006-01-02")+".md"), []byte(md), 0o644)
	activity.Add(root, activity.Event{Type: activity.Review, Detail: r.Summary, Notes: append(append([]string{}, r.Problems...), "Focus: "+strings.Join(focus, ", "))})
	return md, nil
}

// fromActivity derives needs and strengths from the shared activity log.
func (p *Profile) fromActivity(root string, now time.Time) {
	events := activity.Load(root)
	p.DimAverages = map[string]float64{}
	dimSum, dimN := map[string]int{}, map[string]int{}
	capCount := map[string]int{}
	firstTry := map[string]bool{} // problem -> accepted on its first submission
	ivTotal, ivPass := map[string]int{}, map[string]int{}
	ivCount := 0
	submits := map[string]int{}
	var firstDay time.Time
	for _, e := range events {
		switch e.Type {
		case activity.DayStart:
			if firstDay.IsZero() {
				firstDay = e.At
			}
		case activity.Hint:
			p.HintsAsked++
		case activity.Submit:
			p.Submissions++
			submits[e.ID]++
			if e.Outcome == "Accepted" {
				if _, seen := firstTry[e.ID]; !seen {
					firstTry[e.ID] = submits[e.ID] == 1
				}
			}
		case activity.InterviewEnd:
			if e.Kind != "loop" {
				ivCount++
				ivTotal[e.Kind]++
				if e.Outcome == "Hire" || e.Outcome == "Strong Hire" || e.Outcome == "Lean Hire" {
					ivPass[e.Kind]++
				}
			}
			for k, v := range e.Scores {
				dimSum[k] += v
				dimN[k]++
			}
			for _, n := range e.Notes {
				if i := strings.Index(n, ": "); i >= 0 && strings.Contains(n, "capped at") {
					capCount[n[i+2:]]++
				}
			}
		}
	}
	for i := len(events) - 1; i >= 0 && len(p.RecentMistakes) < 10; i-- {
		e := events[i]
		if e.Type != activity.CoachEnd && e.Type != activity.InterviewEnd {
			continue
		}
		for _, n := range e.Notes {
			if len(p.RecentMistakes) < 10 && !strings.Contains(n, "capped at") {
				p.RecentMistakes = append(p.RecentMistakes, fmt.Sprintf("%s (%s, %s)", n, e.ID, e.At.Local().Format("Jan 2")))
			}
		}
	}
	if ivCount > p.Interviews {
		p.Interviews = ivCount
		p.InterviewPass = map[string]string{}
		for k, n := range ivTotal {
			p.InterviewPass[k] = fmt.Sprintf("%d/%d", ivPass[k], n)
		}
	}
	if len(firstTry) > 0 {
		ok := 0
		for _, v := range firstTry {
			if v {
				ok++
			}
		}
		p.FirstTryRate = float64(ok) / float64(len(firstTry))
	}
	if !firstDay.IsZero() {
		elapsed := int(now.Sub(firstDay).Hours()/24) + 1
		p.DaysBehind = max(0, elapsed-p.Day)
	}

	type kv struct {
		k string
		v float64
	}
	var dims []kv
	for k, n := range dimN {
		avg := float64(dimSum[k]) / float64(n)
		p.DimAverages[k] = avg
		dims = append(dims, kv{k, avg})
	}
	sort.Slice(dims, func(i, j int) bool { return dims[i].v < dims[j].v || (dims[i].v == dims[j].v && dims[i].k < dims[j].k) })
	var caps []kv
	for k, n := range capCount {
		caps = append(caps, kv{k, float64(n)})
	}
	sort.Slice(caps, func(i, j int) bool { return caps[i].v > caps[j].v || (caps[i].v == caps[j].v && caps[i].k < caps[j].k) })

	seen := map[string]bool{}
	add := func(s string) {
		if s != "" && !seen[s] && len(p.Needs) < 6 {
			seen[s] = true
			p.Needs = append(p.Needs, s)
		}
	}
	for _, c := range caps {
		if c.v >= 2 { // a habit, not a one-off
			add(capNeeds[c.k])
		}
	}
	for _, d := range dims {
		if d.v < 3 {
			add(dimNeeds[d.k])
		}
	}
	for _, w := range p.Weak {
		add("More practice on " + w)
	}
	if p.Submissions >= 5 && p.FirstTryRate < 0.5 {
		add("Test edge cases before submitting: fewer than half your problems pass on the first submission")
	}
	if p.DaysBehind >= 7 {
		add(fmt.Sprintf("Pace: you're %d days behind the plan; shorten days rather than skip them", p.DaysBehind))
	}
	for _, d := range dims {
		if d.v >= 3.25 && len(p.Strengths) < 3 {
			p.Strengths = append(p.Strengths, strings.ReplaceAll(d.k, "_", " ")+fmt.Sprintf(" (%.1f/4 in interviews)", d.v))
		}
	}
	for _, s := range p.Strong {
		if len(p.Strengths) < 5 {
			p.Strengths = append(p.Strengths, s)
		}
	}
	if p.Submissions >= 5 && p.FirstTryRate >= 0.7 {
		p.Strengths = append(p.Strengths, fmt.Sprintf("%.0f%% accepted on the first submission", p.FirstTryRate*100))
	}
	p.fromAnswers(root, events, now)
}

// InterviewBrief tells the interviewer which known weak spots to probe. It never makes the
// interview easier: the grading rules don't change.
func (p *Profile) InterviewBrief() string {
	if len(p.Needs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Training note (never mention it, and do not go easier): this candidate is practising. Where it fits the round naturally, probe these known weak spots so the evidence is clear:\n")
	for _, n := range p.Needs {
		b.WriteString("- " + n + "\n")
	}
	b.WriteString("Do NOT prompt them on habits they should show unprompted (stating complexity, clarifying questions, testing, numbers in designs); just observe whether they do it.\n")
	return b.String()
}
