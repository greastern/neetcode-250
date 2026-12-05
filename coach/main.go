// Command coach is your adaptive practice planner.
//
//	go run ./coach today            what to work on today
//	go run ./coach log lc242 clean  record an attempt (clean | ok | hint | fail | done)
//	go run ./coach new lc242        scaffold Go + Swift files and a notes file
//	go run ./coach stats            ratings and progress per pattern
//	go run ./coach list trees       the ladder for one pattern, with your status
//	go run ./coach mock             a 45-minute mock interview at your stretch level
//
// How it adapts: each pattern has a rating (starts at 900). Every problem has a
// difficulty rating. When you log an attempt, your pattern rating moves like a
// chess rating: beating a problem above your level moves it a lot, struggling on
// one below your level drops it. "today" always picks the next problem a little
// above your current rating, so difficulty rises as fast as you do and no faster.
// Solved problems come back for review on a spaced schedule (3 days, then
// about 2.5x longer each time you get it clean).
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"gym/internal/activity"
	"gym/internal/ws"
)

const (
	startRating  = 900.0
	unlockRating = 1075.0 // a pattern opens when every prerequisite reaches this
	focusRating  = 1250.0 // keep a pattern "in focus" until you're solid on its mediums
	stretch      = 75.0   // aim this far above your rating
	goShare      = 0.6    // target share of attempts in Go (back end focus); the rest in Swift
	curriculumF  = "curriculum/curriculum.json"
	progressF    = "progress/progress.json"
)

// ---------- data ----------

type Unlock struct {
	MinSolved int    `json:"minSolved"`
	Pattern   string `json:"pattern,omitempty"`
	MinRating int    `json:"minRating,omitempty"`
}

type Item struct {
	ID         string  `json:"id"`
	Kind       string  `json:"kind"` // kata | problem | ticket | design
	Pattern    string  `json:"pattern,omitempty"`
	Number     int     `json:"number,omitempty"`
	Title      string  `json:"title"`
	Slug       string  `json:"slug,omitempty"`
	Difficulty string  `json:"difficulty,omitempty"`
	Level      int     `json:"level"`
	Rating     float64 `json:"rating,omitempty"`
	Core       bool    `json:"core,omitempty"`
	Premium    bool    `json:"premium,omitempty"`
	URL        string  `json:"url,omitempty"`
	Lang       string  `json:"lang,omitempty"`
	Unlock     *Unlock `json:"unlock,omitempty"`
}

type Pattern struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Prereqs   []string `json:"prereqs"`
	KataTopic string   `json:"katTopic"`
}

type Curriculum struct {
	Patterns []Pattern `json:"patterns"`
	Items    []Item    `json:"items"`
}

type ItemState struct {
	Attempts     int             `json:"attempts"`
	LastOutcome  string          `json:"lastOutcome"`
	Last         time.Time       `json:"last"`
	Due          time.Time       `json:"due"`
	IntervalDays float64         `json:"intervalDays"`
	Done         bool            `json:"done"`
	DoneIn       map[string]bool `json:"doneIn,omitempty"` // language -> solved in it
	StartedAt    time.Time       `json:"startedAt,omitempty"`
	Submits      int             `json:"submits,omitempty"`
}

type Attempt struct {
	ID      string     `json:"id"`
	Outcome string     `json:"outcome"`
	Lang    string     `json:"lang,omitempty"`
	Minutes int        `json:"minutes,omitempty"`
	At      time.Time  `json:"at"`
	Pattern string     `json:"pattern,omitempty"`
	Rating  float64    `json:"ratingAfter,omitempty"`
	Before  float64    `json:"ratingBefore,omitempty"`
	Prev    *ItemState `json:"prevState,omitempty"` // state before this attempt, for corrections
}

type Progress struct {
	Day     int                   `json:"day"` // current day of the 250-day plan
	Ratings map[string]float64    `json:"ratings"`
	Items   map[string]*ItemState `json:"items"`
	Log     []Attempt             `json:"log"`
}

type Gym struct {
	cur  Curriculum
	prog Progress
	byID map[string]*Item
	pats map[string]*Pattern
	now  time.Time
}

var score = map[string]float64{"clean": 1, "ok": 0.75, "hint": 0.35, "fail": 0}

// ---------- loading ----------

func load() *Gym {
	g := &Gym{now: time.Now()}
	if d := os.Getenv("GYM_TODAY"); d != "" { // for testing the planner on a fake date
		if t, err := time.ParseInLocation("2006-01-02", d, time.Local); err == nil {
			g.now = t.Add(12 * time.Hour)
		}
	}
	b, err := os.ReadFile(curriculumF)
	if err != nil {
		die("can't read %s — run the coach from the repo root (go run ./coach ...)", curriculumF)
	}
	must(json.Unmarshal(b, &g.cur))
	g.byID, g.pats = map[string]*Item{}, map[string]*Pattern{}
	for i := range g.cur.Items {
		g.byID[g.cur.Items[i].ID] = &g.cur.Items[i]
	}
	for i := range g.cur.Patterns {
		g.pats[g.cur.Patterns[i].ID] = &g.cur.Patterns[i]
	}
	g.prog = Progress{Ratings: map[string]float64{}, Items: map[string]*ItemState{}}
	if b, err := os.ReadFile(progressF); err == nil {
		must(json.Unmarshal(b, &g.prog))
	}
	if g.prog.Ratings == nil {
		g.prog.Ratings = map[string]float64{}
	}
	if g.prog.Items == nil {
		g.prog.Items = map[string]*ItemState{}
	}
	return g
}

func (g *Gym) save() {
	must(os.MkdirAll(filepath.Dir(progressF), 0o755))
	b, err := json.MarshalIndent(g.prog, "", " ")
	must(err)
	must(os.WriteFile(progressF, b, 0o644))
}

func (g *Gym) rating(p string) float64 {
	if r, ok := g.prog.Ratings[p]; ok {
		return r
	}
	return startRating
}

func (g *Gym) state(id string) *ItemState {
	if s := g.prog.Items[id]; s != nil {
		return s
	}
	return &ItemState{}
}

func (g *Gym) solvedCount() int {
	n := 0
	for id, s := range g.prog.Items {
		if it := g.byID[id]; it != nil && s.Done && (it.Kind == "problem" || it.Kind == "kata") {
			n++
		}
	}
	return n
}

func (g *Gym) unlocked(p *Pattern) bool {
	for _, pre := range p.Prereqs {
		if g.rating(pre) < unlockRating {
			return false
		}
	}
	return true
}

func (g *Gym) itemUnlocked(it *Item) bool {
	if it.Pattern != "" {
		return g.unlocked(g.pats[it.Pattern])
	}
	if it.Unlock == nil {
		return true
	}
	if g.solvedCount() < it.Unlock.MinSolved {
		return false
	}
	if it.Unlock.Pattern != "" && g.rating(it.Unlock.Pattern) < float64(it.Unlock.MinRating) {
		return false
	}
	return true
}

// ---------- language choice ----------

func (g *Gym) pickLang(it *Item) string {
	if it.Lang != "" {
		return it.Lang
	}
	st := g.state(it.ID)
	if it.Kind == "kata" && st.DoneIn["go"] && !st.DoneIn["swift"] {
		return "swift"
	}
	if it.Kind == "kata" && !st.DoneIn["go"] {
		return "go"
	}
	goN, all := 0.0, 0.0
	for _, a := range g.prog.Log {
		if a.Lang == "go" {
			goN++
		}
		if a.Lang == "go" || a.Lang == "swift" {
			all++
		}
	}
	if all == 0 || goN/all < goShare {
		return "go"
	}
	return "swift"
}

// ---------- planning ----------

type pick struct {
	it   *Item
	why  string
	lang string
}

func (g *Gym) dueReviews() []*Item {
	var out []*Item
	for id, s := range g.prog.Items {
		it := g.byID[id]
		if it == nil || (it.Kind != "problem" && it.Kind != "kata") || s.Attempts == 0 {
			continue
		}
		if !s.Due.After(g.now) {
			out = append(out, it)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return g.state(out[i].ID).Due.Before(g.state(out[j].ID).Due)
	})
	return out
}

// focusPatterns: unlocked patterns that still have untried problems, in NeetCode order,
// preferring ones you are not yet solid on.
func (g *Gym) focusPatterns() []*Pattern {
	var weak, strong []*Pattern
	for i := range g.cur.Patterns {
		p := &g.cur.Patterns[i]
		if !g.unlocked(p) || g.nextIn(p, nil) == nil {
			continue
		}
		if g.rating(p.ID) < focusRating {
			weak = append(weak, p)
		} else {
			strong = append(strong, p)
		}
	}
	sort.SliceStable(strong, func(i, j int) bool { return g.rating(strong[i].ID) < g.rating(strong[j].ID) })
	all := append(weak, strong...)
	// Patterns from the AI's weekly review (progress/focus.json) go first.
	focus := g.focus()
	sort.SliceStable(all, func(i, j int) bool { return focus[all[i].ID] && !focus[all[j].ID] })
	return all
}

// nextIn returns the next untried item in a pattern: the kata first, then the problem
// whose difficulty is closest to (your rating + stretch), preferring NeetCode 150 problems.
func (g *Gym) nextIn(p *Pattern, skip map[string]bool) *Item {
	if k := g.byID["kata-"+p.ID]; k != nil && !g.state(k.ID).Done && !skip[k.ID] {
		return k
	}
	target := g.rating(p.ID) + stretch
	var best *Item
	bestCost := math.MaxFloat64
	for i := range g.cur.Items {
		it := &g.cur.Items[i]
		if it.Kind != "problem" || it.Pattern != p.ID || g.state(it.ID).Attempts > 0 || skip[it.ID] {
			continue
		}
		cost := math.Abs(it.Rating - target)
		if it.Core {
			cost -= 40
		}
		if cost < bestCost {
			best, bestCost = it, cost
		}
	}
	return best
}

func (g *Gym) focus() map[string]bool {
	out := map[string]bool{}
	b, err := os.ReadFile("progress/focus.json")
	if err != nil {
		return out
	}
	var f struct {
		Patterns []string `json:"patterns"`
	}
	if json.Unmarshal(b, &f) == nil {
		for _, p := range f.Patterns {
			out[p] = true
		}
	}
	return out
}

func (g *Gym) nextBuild() *pick {
	// a kata finished in one language but not the other
	for i := range g.cur.Items {
		it := &g.cur.Items[i]
		st := g.state(it.ID)
		if it.Kind == "kata" && st.Done && !(st.DoneIn["go"] && st.DoneIn["swift"]) {
			return &pick{it, "finish this kata in the other language", g.pickLang(it)}
		}
	}
	var cands []*Item
	for i := range g.cur.Items {
		it := &g.cur.Items[i]
		if (it.Kind == "ticket" || it.Kind == "design") && !g.state(it.ID).Done && g.itemUnlocked(it) {
			cands = append(cands, it)
		}
	}
	if len(cands) == 0 {
		return nil
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].Level < cands[j].Level })
	// alternate tickets and designs day by day
	wantKind := "ticket"
	if g.now.YearDay()%2 == 0 {
		wantKind = "design"
	}
	for _, it := range cands {
		if it.Kind == wantKind {
			return &pick{it, "work item", g.pickLang(it)}
		}
	}
	return &pick{cands[0], "work item", g.pickLang(cands[0])}
}

func (g *Gym) cmdToday(args []string) {
	minutes := 90
	for i := 0; i < len(args)-1; i++ {
		if args[i] == "-t" || args[i] == "--minutes" {
			minutes, _ = strconv.Atoi(args[i+1])
		}
	}
	nReview, nNew, build := 1, 2, true
	switch {
	case minutes < 60:
		nReview, nNew, build = 1, 1, false
	case minutes < 90:
		nReview, nNew, build = 1, 1, true
	case minutes >= 150:
		nReview, nNew = 2, 3
	}

	// When following the 250-day plan, the plan supplies today's new problem; the coach adds
	// reviews and work items, plus one adaptive pick only if today's plan problem is already done.
	if days := loadPlan(); len(days) > 0 && g.currentDay() <= len(days) {
		if d := days[g.currentDay()-1]; len(d.Main) > 0 {
			if g.planProblemsDone(d) {
				nNew = 1
			} else {
				nNew = 0
			}
		}
	}
	var plan []pick
	seen := map[string]bool{}
	for _, it := range g.dueReviews() {
		if len(plan) >= nReview {
			break
		}
		st := g.state(it.ID)
		why := fmt.Sprintf("review — last: %s, %s ago", st.LastOutcome, ago(g.now, st.Last))
		plan = append(plan, pick{it, why, g.pickLang(it)})
		seen[it.ID] = true
	}
	pats := g.focusPatterns()
	for round := 0; len(plan) < nReview+nNew && round < 3; round++ {
		added := false
		for _, p := range pats {
			if len(plan) >= nReview+nNew {
				break
			}
			// pick the next untried item in this pattern not already in the plan
			it := g.nextIn(p, seen)
			if it == nil {
				continue
			}
			why := fmt.Sprintf("new — your %s rating %.0f, this one %.0f", p.Name, g.rating(p.ID), it.Rating)
			if it.Kind == "kata" {
				why = "new pattern unlocked — learn the mechanics first"
			}
			plan = append(plan, pick{it, why, g.pickLang(it)})
			seen[it.ID] = true
			added = true
			if round == 0 && len(pats) > 1 {
				continue // spread across patterns first (interleaving)
			}
		}
		if !added {
			break
		}
	}

	g.printDay(g.currentDay(), true)
	fmt.Printf("\n  Adaptive extras · %s · about %d min (reviews first; skip new items if the plan day is enough)\n", g.now.Format("Mon Jan 2"), minutes)
	if f := g.focus(); len(f) > 0 {
		var names []string
		for id := range f {
			if p := g.pats[id]; p != nil {
				names = append(names, p.Name)
			}
		}
		sort.Strings(names)
		fmt.Printf("  This week's focus (from your weekly review): %s\n", strings.Join(names, ", "))
	}
	fmt.Println()
	for i, p := range plan {
		printPick(i+1, p)
	}
	if build {
		if b := g.nextBuild(); b != nil {
			printPick(len(plan)+1, *b)
		}
	}
	fmt.Println("\n  Loop for each problem: coach new <id> → plan in the notes file out loud → code → test → coach log <id> <outcome>")
	fmt.Println("  Stuck or only have brute force? go run ./ai tutor -p <number>   ·   Want another like it? go run ./ai similar -p <number>")
	fmt.Println("  Outcomes: clean (alone, explained, on time) · ok (solved, slow or a small bug) · hint (needed a hint/approach) · fail")
	fmt.Println()
}

func printPick(n int, p pick) {
	it := p.it
	label := it.ID
	switch it.Kind {
	case "problem":
		star := ""
		if it.Core {
			star = " ⭐"
		}
		fmt.Printf("  %d. %s %d. %s (%s, L%d)%s — in %s\n     %s\n     %s\n", n, "▸", it.Number, it.Title,
			it.Difficulty, it.Level, star, langName(p.lang), p.why, it.URL)
	case "kata":
		dir := "go/katas/" + strings.ReplaceAll(it.Pattern, "-", "_")
		if p.lang == "swift" {
			dir = "swift/Sources/Katas/" + kataSwiftFile(it.Pattern)
		}
		fmt.Printf("  %d. ▸ %s — in %s\n     %s\n     open %s (id: %s)\n", n, it.Title, langName(p.lang), p.why, dir, label)
	case "ticket":
		where := ticketFile(it.ID)
		fmt.Printf("  %d. ▸ [%s] %s — in %s\n     work item: branch ticket/%s, see %s\n", n, it.ID, it.Title,
			langName(p.lang), strings.ToLower(it.ID), where)
	case "design":
		fmt.Printf("  %d. ▸ [%s] System design: %s\n     write it in system-design/designs/%s.md, then get grilled: go run ./ai design -s %s\n", n, it.ID, it.Title, it.ID, it.ID)
	}
}

func ticketFile(id string) string {
	switch {
	case strings.HasPrefix(id, "INV"):
		return "company/InventoryKit/TICKETS.md"
	case strings.HasPrefix(id, "FE"):
		return "company/DispatchApp/TICKETS.md"
	case strings.HasPrefix(id, "BE"):
		return "company/shipments/TICKETS_NEXT.md"
	}
	return "company/shipments/TICKETS.md"
}

func kataSwiftFile(pattern string) string {
	special := map[string]string{"dp-1d": "DP1DKata.swift", "dp-2d": "DP2DKata.swift",
		"bit-manipulation": "BitsKata.swift", "math-geometry": "MathKata.swift"}
	if f, ok := special[pattern]; ok {
		return f
	}
	parts := strings.Split(pattern, "-")
	for i, p := range parts {
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(parts, "") + "Kata.swift"
}

func langName(l string) string {
	if l == "swift" {
		return "Swift"
	}
	return "Go"
}

// ---------- logging ----------

func (g *Gym) cmdLog(args []string) {
	var pos []string
	lang, minutes := "", 0
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-l", "--lang":
			i++
			lang = strings.ToLower(args[i])
		case "-m", "--min", "--minutes":
			i++
			minutes, _ = strconv.Atoi(args[i])
		default:
			pos = append(pos, args[i])
		}
	}
	if len(pos) != 2 {
		die("usage: coach log <id> <clean|ok|hint|fail|done> [-l go|swift] [-m minutes]")
	}
	id, outcome := normID(pos[0]), strings.ToLower(pos[1])
	it := g.byID[id]
	if it == nil {
		die("unknown id %q (examples: lc242, kata-stack, SHIP-101, SD-03)", pos[0])
	}
	if _, ok := score[outcome]; !ok && outcome != "done" {
		die("outcome must be clean, ok, hint, fail (or done for tickets/designs)")
	}
	if lang == "" {
		lang = g.pickLang(it)
	}
	st := g.prog.Items[id]
	if st == nil {
		st = &ItemState{}
		g.prog.Items[id] = st
	}
	// Logging the same item again within 2 hours corrects the earlier log (for example the
	// tutor's debrief overriding an automatic "clean" from a submission) instead of
	// counting twice.
	if n := len(g.prog.Log); n > 0 {
		last := g.prog.Log[n-1]
		if last.ID == id && g.now.Sub(last.At) < 2*time.Hour && last.Prev != nil {
			if it.Pattern != "" && last.Before != 0 {
				g.prog.Ratings[it.Pattern] = last.Before
			}
			*st = *last.Prev
			g.prog.Log = g.prog.Log[:n-1]
			fmt.Printf("(replacing your earlier %s log for %s)\n", last.Outcome, id)
		}
	}
	prevCopy := *st
	prevCopy.DoneIn = map[string]bool{}
	for k, v := range st.DoneIn {
		prevCopy.DoneIn[k] = v
	}
	firstTry := st.Attempts == 0
	st.Attempts++
	st.LastOutcome, st.Last = outcome, g.now
	a := Attempt{ID: id, Outcome: outcome, Lang: lang, Minutes: minutes, At: g.now, Prev: &prevCopy}

	switch it.Kind {
	case "ticket", "design":
		if outcome == "done" || outcome == "clean" || outcome == "ok" {
			st.Done = true
		}
		a.Lang = it.Lang
		g.prog.Log = append(g.prog.Log, a)
		activity.Add(".", activity.Event{Type: activity.Logged, ID: id, Outcome: outcome, Detail: it.Title})
		g.save()
		fmt.Printf("logged %s: %s\n", id, outcome)
		return
	}
	if outcome == "done" {
		outcome, a.Outcome, st.LastOutcome = "clean", "clean", "clean"
	}

	// rating update (Elo-style). Reviews move the rating half as much.
	before := g.rating(it.Pattern)
	exp := 1 / (1 + math.Pow(10, (it.Rating-before)/400))
	k := 40.0
	if !firstTry {
		k = 20
	}
	after := before + k*(score[outcome]-exp)
	g.prog.Ratings[it.Pattern] = after
	a.Pattern, a.Rating, a.Before = it.Pattern, after, before

	// spaced repetition
	switch outcome {
	case "clean":
		if st.IntervalDays < 1 {
			st.IntervalDays = 3
		} else {
			st.IntervalDays *= 2.5
		}
	case "ok":
		st.IntervalDays = math.Max(2, st.IntervalDays*1.5)
	default:
		st.IntervalDays = 1
	}
	st.IntervalDays = math.Min(st.IntervalDays, 60)
	st.Due = g.now.Add(time.Duration(st.IntervalDays*24) * time.Hour)
	if outcome == "clean" || outcome == "ok" {
		st.Done = true
		if st.DoneIn == nil {
			st.DoneIn = map[string]bool{}
		}
		st.DoneIn[lang] = true
	}
	g.prog.Log = append(g.prog.Log, a)

	wasLocked := map[string]bool{}
	for i := range g.cur.Patterns {
		p := &g.cur.Patterns[i]
		// recompute with the old rating to detect fresh unlocks
		g.prog.Ratings[it.Pattern] = before
		wasLocked[p.ID] = !g.unlocked(p)
	}
	g.prog.Ratings[it.Pattern] = after
	g.save()

	next := fmt.Sprintf("in %.0f days", st.IntervalDays)
	if st.IntervalDays <= 1 {
		next = "tomorrow"
	}
	activity.Add(".", activity.Event{Type: activity.Logged, ID: id, Pattern: it.Pattern, Lang: lang, Outcome: outcome,
		Minutes: minutes, Detail: fmt.Sprintf("%s rating %.0f → %.0f", g.pats[it.Pattern].Name, before, after)})
	fmt.Printf("logged %s (%s, %s): %s rating %.0f → %.0f; next review %s\n",
		id, outcome, langName(lang), g.pats[it.Pattern].Name, before, after, next)
	for i := range g.cur.Patterns {
		p := &g.cur.Patterns[i]
		if wasLocked[p.ID] && g.unlocked(p) {
			fmt.Printf("🔓 unlocked: %s\n", p.Name)
		}
	}
	if outcome == "fail" || outcome == "hint" {
		fmt.Println("   It's back tomorrow. Before you close it: write in its notes file the one insight you were missing.")
	}
}

func normID(s string) string {
	s = strings.TrimSpace(s)
	up := strings.ToUpper(s)
	for _, pre := range []string{"SHIP-", "INV-", "SD-", "FE-", "BE-", "LLD-", "FSD-"} {
		if strings.HasPrefix(up, pre) {
			return up
		}
	}
	if false {
		return up
	}
	if _, err := strconv.Atoi(s); err == nil {
		return "lc" + s
	}
	return strings.ToLower(s)
}

// ---------- stats / list ----------

func levelName(r float64) string {
	switch {
	case r < 950:
		return "L0 learning mechanics"
	case r < 1100:
		return "L1 easies"
	case r < 1300:
		return "L2 mediums"
	case r < 1500:
		return "L3 harder mediums"
	case r < 1700:
		return "L4 hards"
	}
	return "interview-ready"
}

func (g *Gym) cmdStats() {
	fmt.Printf("\n  %-26s %7s  %-22s %9s  %s\n", "Pattern", "Rating", "Level", "Solved", "")
	total, solved := 0, 0
	for i := range g.cur.Patterns {
		p := &g.cur.Patterns[i]
		n, s := 0, 0
		for _, it := range g.cur.Items {
			if it.Kind == "problem" && it.Pattern == p.ID {
				n++
				if g.state(it.ID).Done {
					s++
				}
			}
		}
		total, solved = total+n, solved+s
		lock := ""
		if !g.unlocked(p) {
			lock = "🔒"
		}
		fmt.Printf("  %-26s %7.0f  %-22s %4d/%-4d %s\n", p.Name, g.rating(p.ID), levelName(g.rating(p.ID)), s, n, lock)
	}
	goN, swN, mins := 0, 0, 0
	for _, a := range g.prog.Log {
		if a.Lang == "go" {
			goN++
		} else if a.Lang == "swift" {
			swN++
		}
		mins += a.Minutes
	}
	fmt.Printf("\n  NeetCode 250: %d/%d solved · attempts: %d Go, %d Swift · %d logged minutes · %d reviews due\n\n",
		solved, total, goN, swN, mins, len(g.dueReviews()))
}

func (g *Gym) cmdList(args []string) {
	if len(args) == 0 {
		for _, p := range g.cur.Patterns {
			fmt.Printf("  %-18s %s\n", p.ID, p.Name)
		}
		return
	}
	p := g.pats[args[0]]
	if p == nil {
		die("unknown pattern %q — run `coach list` to see ids", args[0])
	}
	fmt.Printf("\n  %s · rating %.0f · %s\n\n", p.Name, g.rating(p.ID), levelName(g.rating(p.ID)))
	for _, it := range g.cur.Items {
		if it.Pattern != p.ID {
			continue
		}
		st := g.state(it.ID)
		mark := "  "
		switch {
		case st.Done:
			mark = "✓ "
		case st.Attempts > 0:
			mark = "~ "
		}
		star := ""
		if it.Core {
			star = "⭐"
		}
		name := it.Title
		if it.Kind == "problem" {
			name = fmt.Sprintf("%d. %s", it.Number, it.Title)
		}
		fmt.Printf("  %s L%d %-8s %-6s %s %s\n", mark, it.Level, it.Difficulty, it.ID, name, star)
	}
	fmt.Println()
}

// ---------- mock ----------

func (g *Gym) cmdMock() {
	var cands []*Item
	for i := range g.cur.Items {
		it := &g.cur.Items[i]
		if it.Kind != "problem" || !g.unlocked(g.pats[it.Pattern]) || g.state(it.ID).Done {
			continue
		}
		if math.Abs(it.Rating-(g.rating(it.Pattern)+125)) < 175 {
			cands = append(cands, it)
		}
	}
	if len(cands) == 0 {
		die("nothing at your stretch level yet — solve a few more problems first")
	}
	r := rand.New(rand.NewSource(g.now.UnixNano()))
	it := cands[r.Intn(len(cands))]
	fmt.Printf(`
  MOCK INTERVIEW · 45 minutes · start a timer and a voice recording now
  (the pattern is hidden on purpose — in a real interview nobody tells you)

  Problem: %d. %s (%s)
  %s

  0–5   min  Clarify out loud: restate it, inputs/outputs, constraints, edge cases.
  5–12  min  Brute force + its complexity. Then the better idea, and why it works.
  12–32 min  Code in %s, narrating as you go. No running code until you say "done".
  32–40 min  Walk through an example by hand, then edge cases. Fix bugs out loud.
  40–45 min  Time and space complexity; what you'd change with more time.

  Want a live interviewer that grades you? go run ./ai coding -p %d
  Afterwards: listen back for silences over 20 seconds and for "um, so, yeah" endings.
  Then log it:  go run ./coach log %s <outcome> -m <minutes>

`, it.Number, it.Title, it.Difficulty, it.URL, langName(g.pickLang(it)), it.Number, it.ID)
}

// ---------- scaffolding ----------

func (g *Gym) cmdNew(args []string) {
	if len(args) < 1 {
		die("usage: coach new <lc number or id>")
	}
	it := g.byID[normID(args[0])]
	if it == nil || it.Kind != "problem" {
		die("`new` scaffolds NeetCode problems, e.g. coach new 242. Katas, tickets and designs already have files.")
	}
	g.markStarted(it.ID)
	langs := []string{"go", "swift"}
	for i, a := range args {
		if (a == "-l" || a == "--lang") && i+1 < len(args) {
			langs = []string{args[i+1]}
		}
	}
	if pickWithLeetgo(it.Number, langs) {
		notes := fmt.Sprintf("notes/%s-%s.md", it.ID, it.Slug)
		if _, err := os.Stat(notes); err != nil {
			must(os.MkdirAll("notes", 0o755))
			must(os.WriteFile(notes, []byte(fmt.Sprintf(notesTmpl, it.Number, it.Title, it.Difficulty, g.pats[it.Pattern].Name, it.URL)), 0o644))
		}
		fmt.Printf("\n  Opened in leetcode/go and leetcode/swift (statement in question.md, examples in testcases.txt).\n")
		fmt.Printf("  Plan first in %s. Then: coach run (local tests) · coach run -remote (LeetCode) · coach submit\n", notes)
		fmt.Println("  Coach panel alongside your editor: go run ./ai panel")
		return
	}
	fmt.Println("  (leetgo not installed: using the built-in scaffold; install it for statements, LeetCode's tests and submit)")
	under := strings.ReplaceAll(it.Slug, "-", "_")
	pkg := fmt.Sprintf("lc%d", it.Number)
	pat := g.pats[it.Pattern]
	header := fmt.Sprintf("%d. %s (%s) — %s\n%s", it.Number, it.Title, it.Difficulty, pat.Name, it.URL)
	notes := fmt.Sprintf("notes/%s-%s.md", it.ID, it.Slug)

	write := func(path, body string) {
		if _, err := os.Stat(path); err == nil {
			fmt.Println("  exists  ", path)
			return
		}
		must(os.MkdirAll(filepath.Dir(path), 0o755))
		must(os.WriteFile(path, []byte(body), 0o644))
		fmt.Println("  created ", path)
	}

	goDir := fmt.Sprintf("go/problems/%s/%s_%s", strings.ReplaceAll(it.Pattern, "-", "_"), pkg, under)
	write(goDir+"/solution.go", fmt.Sprintf(goSolutionTmpl, commentLines(header), notes, pkg))
	write(goDir+"/solution_test.go", fmt.Sprintf(goTestTmpl, pkg))

	typ := fmt.Sprintf("LC%d", it.Number)
	swDir := "swift/Sources/Problems/" + strings.TrimSuffix(kataSwiftFile(it.Pattern), "Kata.swift")
	write(fmt.Sprintf("%s/%s.swift", swDir, typ), fmt.Sprintf(swiftSolutionTmpl, commentLines(header), notes, typ))
	write(fmt.Sprintf("swift/Tests/ProblemsTests/%sTests.swift", typ), fmt.Sprintf(swiftTestTmpl, typ, typ))

	write(notes, fmt.Sprintf(notesTmpl, it.Number, it.Title, it.Difficulty, pat.Name, it.URL))
	fmt.Printf("\n  Next: fill in the notes plan first, out loud. Then: go test ./%s/   or   cd swift && swift test --filter %sTests\n\n", goDir, typ)
}

func commentLines(s string) string {
	return "// " + strings.ReplaceAll(s, "\n", "\n// ")
}

const goSolutionTmpl = `%s
// Plan first: %s
package %s

// Paste the Go signature from LeetCode (Code tab → Go) below and implement it.
`

const goTestTmpl = `package %s

import "testing"

// Copy LeetCode's examples into the table, then add your own edge cases:
// empty input, one element, duplicates, negatives, all the same, largest size.
func TestSolution(t *testing.T) {
	t.Skip("write your test cases, then delete this line")
	tests := []struct {
		name string
		// add input fields and a want field
	}{
		// {name: "example 1", ...},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// got := yourFunc(tc.in)
			// if got != tc.want { t.Fatalf("got %%v, want %%v", got, tc.want) }
		})
	}
}
`

const swiftSolutionTmpl = `%s
// Plan first: %s

// LeetCode wraps Swift answers in "class Solution". Here each problem gets its own
// type so they can all live in one module. Paste the Swift signature inside it.
public final class %s {
    public init() {}
}
`

const swiftTestTmpl = `import Testing
@testable import Problems

@Suite(.disabled("write your test cases, then delete this trait"))
struct %sTests {
    @Test func examples() {
        let sut = %s()
        _ = sut
        // #expect(sut.yourFunc(...) == expected)
    }
}
`

const notesTmpl = `# %d. %s (%s · %s)

%s

Fill this in **before** you write code, saying each line out loud as if an interviewer is listening.

## 1. Clarify
- Restate the problem in one sentence:
- Inputs / outputs / types:
- Constraints (n up to? negatives? duplicates? sorted? empty allowed?):
- Questions I'd ask:

## 2. Examples (include one edge case of your own)
-

## 3. Brute force and its complexity
-

## 4. Better idea: which pattern, and why it fits
- Signal in the problem that points to the pattern:
- Idea:
- Time / space:

## 5. Plan (3–6 lines of pseudocode)
1.

## 6. After coding: test out loud
- Walked through example:
- Edge cases checked:

## 7. Review (after you log it)
- Outcome: clean / ok / hint / fail · minutes:
- The one insight I was missing (if any):
- Go vs Swift gotcha I hit:
`

// ---------- main ----------

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}
	g := load()
	cmd, args := os.Args[1], os.Args[2:]
	switch cmd {
	case "today":
		g.cmdToday(args)
	case "log":
		g.cmdLog(args)
	case "stats":
		g.cmdStats()
	case "list":
		g.cmdList(args)
	case "new":
		g.cmdNew(args)
	case "mock":
		g.cmdMock()
	case "day":
		g.cmdDay(args)
	case "run":
		g.cmdRun(args)
	case "submit":
		g.cmdRun(append([]string{"-submit"}, args...))
	case "current":
		g.cmdCurrent(args)
	case "setup":
		cmdSetup()
	default:
		usage()
	}
}

func usage() {
	fmt.Print(`coach — adaptive practice planner

  go run ./coach today [-t minutes]     today's plan (default 90 min)
  go run ./coach new <lc number>        scaffold Go + Swift files and a notes file
  go run ./coach log <id> <outcome> [-l go|swift] [-m minutes]
                                        outcome: clean | ok | hint | fail   (tickets/designs: done)
  go run ./coach stats                  ratings and progress
  go run ./coach list [pattern]         patterns, or one pattern's ladder
  go run ./coach mock                   45-minute mock interview at your stretch level
  go run ./coach day [n|start|finish]   the plan: today, any day, start (git branch + problems) or finish (commit, push, PR)
  go run ./coach run [-remote]          run your current problem: local tests, or on LeetCode with -remote
  go run ./coach submit                 submit to LeetCode; Accepted is logged for you
  go run ./coach current                which problem the coach thinks you're on
  go run ./coach setup                  check leetgo, Go, Swift, gh
`)
}

func ago(now, t time.Time) string {
	d := int(now.Sub(t).Hours() / 24)
	if d <= 0 {
		return "today"
	}
	if d == 1 {
		return "1 day"
	}
	return fmt.Sprintf("%d days", d)
}

func must(err error) {
	if err != nil {
		die("%v", err)
	}
}

func die(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(1)
}

// ---------- the daily plan ----------

type PlanProblem struct {
	ID         string `json:"id"`
	Number     int    `json:"number"`
	Title      string `json:"title"`
	Difficulty string `json:"difficulty"`
	Pattern    string `json:"pattern"`
	URL        string `json:"url"`
	Core       bool   `json:"core"`
}

type PlanDay struct {
	Day     int           `json:"day"`
	Week    int           `json:"week"`
	Kind    string        `json:"kind"`
	Minutes int           `json:"minutes"`
	Main    []PlanProblem `json:"main"`
	Warmup  *PlanProblem  `json:"warmup"`
	Review  *PlanProblem  `json:"review"`
	Kata    string        `json:"kata"`
	Final   string        `json:"final"`
	Go      *struct {
		N     int    `json:"n"`
		Topic string `json:"topic"`
		Read  string `json:"read"`
		Drill string `json:"drill"`
	} `json:"go"`
	Swift *struct {
		N     int    `json:"n"`
		Title string `json:"title"`
		URL   string `json:"url"`
		Tie   string `json:"tie"`
	} `json:"swift"`
	Git *struct {
		N     int    `json:"n"`
		Topic string `json:"topic"`
		Lab   string `json:"lab"`
	} `json:"git"`
	API *struct {
		N     int    `json:"n"`
		Topic string `json:"topic"`
	} `json:"api"`
	Engineering string `json:"engineering"`
	Ticket      string `json:"ticket"`
	Design      string `json:"design"`
	Mock        string `json:"mock"`
}

func loadPlan() []PlanDay {
	b, err := os.ReadFile("curriculum/plan.json")
	if err != nil {
		return nil
	}
	var p []PlanDay
	_ = json.Unmarshal(b, &p)
	return p
}

func (g *Gym) currentDay() int {
	if g.prog.Day < 1 {
		return 1
	}
	return g.prog.Day
}

func (g *Gym) planProblemsDone(d PlanDay) bool {
	for _, p := range d.Main {
		if !g.state(p.ID).Done {
			return false
		}
	}
	return len(d.Main) > 0
}

func (g *Gym) printDay(n int, compact bool) {
	plan := loadPlan()
	if n < 1 || n > len(plan) {
		if len(plan) > 0 && n > len(plan) {
			fmt.Println("\n  🎉 You've finished the plan. Keep the reviews and mocks going: go run ./coach today")
		}
		return
	}
	d := plan[n-1]
	label := map[string]string{"easy-set": "easy set", "medium": "medium day", "hard": "hard day", "final": "final week"}[d.Kind]
	fmt.Printf("\n  ── Day %d of %d · week %d · %s · about %d min ──\n", d.Day, len(plan), d.Week, label, d.Minutes)
	line := func(tag string, p *PlanProblem, extra string) {
		mark := ""
		if g.state(p.ID).Done {
			mark = " ✓"
		}
		star := ""
		if p.Core {
			star = " ⭐"
		}
		fmt.Printf("  %-11s %d. %s (%s · %s)%s%s%s\n", tag, p.Number, p.Title, p.Difficulty, p.Pattern, star, mark, extra)
		if !compact {
			fmt.Printf("              %s\n", p.URL)
		}
	}
	if d.Kata != "" && !g.state(d.Kata).Done {
		fmt.Printf("  %-11s %s (new pattern: start here)\n", "Kata", d.Kata)
	}
	for i := range d.Main {
		line("Problem", &d.Main[i], "")
	}
	if d.Warmup != nil {
		line("🔥 Warm-up", d.Warmup, "  · re-solve in 10-15 min, other language")
	}
	// The coach's due reviews beat the planned one.
	if due := g.dueReviews(); len(due) > 0 {
		it := due[0]
		fmt.Printf("  %-11s %d. %s (due: last %s)  · from scratch\n", "🔁 Review", it.Number, it.Title, g.state(it.ID).LastOutcome)
	} else if d.Review != nil {
		line("🔁 Review", d.Review, "  · from scratch, no peeking")
	}
	if d.Final != "" {
		fmt.Printf("  %-11s %s\n", "Final", d.Final)
	}
	if d.Go != nil {
		fmt.Printf("  %-11s %s\n", fmt.Sprintf("Go %d", d.Go.N), d.Go.Topic)
		if !compact {
			fmt.Printf("              read: %s\n", d.Go.Read)
		}
		fmt.Printf("              drill: %s\n", d.Go.Drill)
	}
	if d.Swift != nil {
		fmt.Printf("  %-11s %s  %s\n", fmt.Sprintf("Swift %d", d.Swift.N), d.Swift.Title, d.Swift.URL)
		if d.Swift.Tie != "" {
			fmt.Printf("              then: %s\n", d.Swift.Tie)
		}
	}
	if d.Git != nil {
		lab := ""
		if d.Git.Lab != "" {
			lab = "   lab: tools/git-labs/" + d.Git.Lab + ".sh"
		}
		fmt.Printf("  %-11s %s (docs/GIT.md #%d)%s\n", fmt.Sprintf("Git %d", d.Git.N), d.Git.Topic, d.Git.N, lab)
	}
	if d.API != nil {
		fmt.Printf("  %-11s %s (docs/API_TRACK.md #%d)\n", fmt.Sprintf("API %d", d.API.N), d.API.Topic, d.API.N)
	}
	if d.Engineering != "" {
		fmt.Printf("  %-11s %s\n", "Engineering", d.Engineering)
	}
	if d.Ticket != "" {
		title := d.Ticket
		if it := g.byID[d.Ticket]; it != nil {
			title += " · " + it.Title
			if !g.itemUnlocked(it) {
				title += "  (locked until you've solved more; skip it today)"
			}
		}
		fmt.Printf("  %-11s %s  (%s)\n", "🎫 Ticket", title, ticketFile(d.Ticket))
	}
	if d.Design != "" {
		title := d.Design
		if it := g.byID[d.Design]; it != nil {
			title += " · " + it.Title
		}
		fmt.Printf("  %-11s %s\n              write system-design/designs/%s.md, then: go run ./ai design -s %s\n", "🏗 Design", title, d.Design, d.Design)
	}
	if d.Mock != "" {
		fmt.Printf("  %-11s go run ./ai %s   (strict, pass/fail)\n", "🎤 Mock", d.Mock)
	}
	if !compact {
		fmt.Println("\n  Start: go run ./coach day start    ·    Done: go run ./coach day finish")
	}
}

// ---------- git workflow for each day ----------

// step prints a git command with what it does. In auto mode it also runs it.
func step(auto bool, why string, args ...string) bool {
	fmt.Printf("\n  # %s\n  $ %s\n", why, strings.Join(args, " "))
	if !auto {
		return true
	}
	c := exec.Command(args[0], args[1:]...)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	return c.Run() == nil
}

func gitOut(args ...string) string {
	out, _ := exec.Command("git", args...).Output()
	return strings.TrimSpace(string(out))
}

func (g *Gym) cmdDay(args []string) {
	auto := false
	for _, a := range args {
		if a == "--auto" {
			auto = true
		}
	}
	sub := ""
	if len(args) > 0 {
		sub = args[0]
	}
	n := g.currentDay()
	branch := fmt.Sprintf("day-%03d", n)
	switch sub {
	case "start":
		plan := loadPlan()
		if n > len(plan) {
			g.printDay(n, false)
			return
		}
		if gitOut("status", "--porcelain") != "" {
			fmt.Println("  You have uncommitted changes. Commit them (git add -A && git commit -m \"...\") or stash them (git stash) first; see docs/GIT.md.")
			return
		}
		if !auto {
			fmt.Println("  Type these yourself; that's how git sticks. (Add --auto to have the coach run them.)")
		}
		step(auto, "go to main and get the latest from GitHub", "git", "switch", "main")
		if gitOut("remote") != "" {
			step(auto, "download and merge new commits from GitHub (CI fixes, your other machine)", "git", "pull", "--ff-only")
		}
		step(auto, "create today's branch and switch to it; all of today's work lives here", "git", "switch", "-c", branch)
		activity.Add(".", activity.Event{Type: activity.DayStart, ID: fmt.Sprintf("day%d", n), Detail: branch})
		d := plan[n-1]
		fmt.Println("\n  Pulling today's problems into your editors (leetgo):")
		for _, p := range d.Main {
			g.markStarted(p.ID)
			if !pickWithLeetgo(p.Number, []string{"go", "swift"}) {
				fmt.Printf("  (leetgo not installed) run: go run ./coach new %d\n", p.Number)
			}
		}
		for _, p := range []*PlanProblem{d.Warmup, d.Review} {
			if p != nil {
				fmt.Printf("  Warm-up/review %d: re-solve it from scratch on leetcode.com (or `go run ./coach new %d -l swift` if you haven't done it in Swift yet).\n", p.Number, p.Number)
			}
		}
		fmt.Println("\n  Open the coach panel next to your editor: go run ./ai panel")
		g.printDay(n, true)
	case "finish":
		cur := gitOut("branch", "--show-current")
		if cur != branch {
			fmt.Printf("  You're on %q, not %q. Switch with: git switch %s\n", cur, branch, branch)
		}
		plan := loadPlan()
		msg := fmt.Sprintf("day %d", n)
		if n <= len(plan) {
			var names []string
			for _, p := range plan[n-1].Main {
				names = append(names, strconv.Itoa(p.Number))
			}
			msg = fmt.Sprintf("day %d: solve %s", n, strings.Join(names, ", "))
		}
		if !auto {
			fmt.Println("  Type these yourself (or add --auto):")
		}
		step(auto, "see what changed before you commit; never commit blind", "git", "status")
		step(auto, "stage everything you changed today", "git", "add", "-A")
		step(auto, "save a snapshot with a message that says what and why", "git", "commit", "-m", msg)
		if gitOut("remote") != "" {
			step(auto, "upload the branch to GitHub (-u remembers where it goes next time)", "git", "push", "-u", "origin", branch)
			if _, err := exec.LookPath("gh"); err == nil {
				step(auto, "open a pull request; CI runs your tests on it", "gh", "pr", "create", "--fill", "--base", "main")
				fmt.Println("\n  Read your own PR's diff on GitHub like a reviewer would, then merge:")
				step(false, "squash-merge into main and delete the branch", "gh", "pr", "merge", "--squash", "--delete-branch")
			}
		}
		step(false, "back to main for tomorrow", "git", "switch", "main")
		activity.Add(".", activity.Event{Type: activity.DayFinish, ID: fmt.Sprintf("day%d", n)})
		g.prog.Day = n + 1
		g.save()
		fmt.Printf("\n  Day %d marked done. Tomorrow:\n", n)
		g.printDay(n+1, true)
	case "done":
		activity.Add(".", activity.Event{Type: activity.DayFinish, ID: fmt.Sprintf("day%d", n)})
		g.prog.Day = n + 1
		g.save()
		fmt.Printf("Day %d done.\n", n)
		g.printDay(n+1, false)
	case "":
		g.printDay(n, false)
	default:
		d, err := strconv.Atoi(sub)
		if err != nil {
			die("usage: coach day [n | start | finish | done] [--auto]")
		}
		g.printDay(d, false)
	}
}

// ---------- leetgo: scaffold, run, submit ----------

func haveLeetgo() bool { _, err := exec.LookPath("leetgo"); return err == nil }

// pickWithLeetgo pulls the problem statement, LeetCode's code template and its example tests.
func pickWithLeetgo(n int, langs []string) bool {
	if !haveLeetgo() {
		return false
	}
	ok := false
	for _, l := range langs {
		fmt.Printf("  $ leetgo pick %d -l %s\n", n, l)
		c := exec.Command("leetgo", "pick", strconv.Itoa(n), "-l", l)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		if c.Run() == nil {
			ok = true
		}
	}
	return ok
}

func (g *Gym) markStarted(id string) {
	pat := ""
	if it := g.byID[id]; it != nil {
		pat = it.Pattern
	}
	activity.Add(".", activity.Event{Type: activity.Pick, ID: id, Pattern: pat})
	st := g.prog.Items[id]
	if st == nil {
		st = &ItemState{}
		g.prog.Items[id] = st
	}
	if st.StartedAt.IsZero() || g.now.Sub(st.StartedAt) > 12*time.Hour {
		st.StartedAt = g.now
	}
	g.save()
}

func (g *Gym) cmdCurrent(args []string) {
	root, err := ws.Root()
	must(err)
	c, err := ws.Detect(root)
	if err != nil {
		die("%v", err)
	}
	if len(args) > 0 && args[0] == "--json" {
		b, _ := json.Marshal(c)
		fmt.Println(string(b))
		return
	}
	it := g.byID[fmt.Sprintf("lc%d", c.Number)]
	title := ""
	if it != nil {
		title = it.Title
	}
	fmt.Printf("You're on %d. %s in %s (%s)\n  %s\n", c.Number, title, langName(c.Lang), c.Source, c.File)
}

func (g *Gym) cmdRun(args []string) {
	mode := "local"
	num := 0
	for _, a := range args {
		switch a {
		case "-remote", "--remote":
			mode = "remote"
		case "-submit", "--submit":
			mode = "submit"
		default:
			if n, err := strconv.Atoi(a); err == nil {
				num = n
			}
		}
	}
	root, err := ws.Root()
	must(err)
	c, err := ws.Detect(root)
	if err != nil {
		die("%v", err)
	}
	if num != 0 && num != c.Number {
		die("your most recently saved solution is %d, not %d; save the file you mean to run first", c.Number, num)
	}
	id := fmt.Sprintf("lc%d", c.Number)
	fmt.Printf("Running %d (%s, %s)...\n", c.Number, langName(c.Lang), mode)
	v := ws.Run(root, c, mode)
	fmt.Println(strings.TrimRight(v.Output, "\n"))
	fmt.Printf("\n%s\n", v.Banner())
	saveLastRun(root, v, c)
	typ := activity.Run
	if mode == "submit" {
		typ = activity.Submit
	}
	pat := ""
	if it := g.byID[fmt.Sprintf("lc%d", c.Number)]; it != nil {
		pat = it.Pattern
	}
	activity.Add(root, activity.Event{Type: typ, ID: fmt.Sprintf("lc%d", c.Number), Pattern: pat, Lang: c.Lang,
		Outcome: v.Status, Detail: mode})

	it := g.byID[id]
	if mode != "submit" || it == nil {
		return
	}
	st := g.prog.Items[id]
	if st == nil {
		st = &ItemState{}
		g.prog.Items[id] = st
	}
	st.Submits++
	g.save()
	if !v.Passed {
		fmt.Println("Not logged yet. Fix it and submit again; if you give up, `go run ./coach log", c.Number, "fail` (or ask the tutor).")
		return
	}
	target := map[string]float64{"Easy": 25, "Medium": 40, "Hard": 60}[it.Difficulty]
	mins := 0.0
	if !st.StartedAt.IsZero() {
		mins = g.now.Sub(st.StartedAt).Minutes()
	}
	outcome := "ok"
	if st.Submits == 1 && mins > 0 && mins <= target {
		outcome = "clean"
	}
	why := fmt.Sprintf("%d submission(s), %.0f min (target %.0f)", st.Submits, mins, target)
	fmt.Printf("Logging %s as %s: %s. If you used hints, log it as hint instead; a new log within 2 h replaces this one.\n", id, outcome, why)
	g.cmdLog([]string{id, outcome, "-l", c.Lang, "-m", strconv.Itoa(int(mins))})
}

// saveLastRun leaves the latest verdict where the panel can see it.
func saveLastRun(root string, v ws.Verdict, c *ws.Current) {
	b, _ := json.MarshalIndent(map[string]any{"verdict": v, "problem": c}, "", " ")
	_ = os.MkdirAll(root+"/progress", 0o755)
	_ = os.WriteFile(root+"/progress/last_run.json", b, 0o644)
}

func cmdSetup() {
	check := func(name, how string) bool {
		if _, err := exec.LookPath(name); err != nil {
			fmt.Printf("  ✗ %-7s %s\n", name, how)
			return false
		}
		fmt.Printf("  ✓ %s\n", name)
		return true
	}
	fmt.Println("Checking your tools:")
	check("go", "install from go.dev/dl")
	check("git", "xcode-select --install")
	check("swift", "install Xcode 16 or newer")
	if check("leetgo", "go install github.com/j178/leetgo@latest") {
		fmt.Println("  Preparing leetcode/go (leetgo's Go test helpers)...")
		c := exec.Command("go", "get", "github.com/j178/leetgo/testutils/go@latest")
		c.Dir = "leetcode/go"
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		if c.Run() == nil {
			fmt.Println("  ✓ leetcode/go ready")
		}
		fmt.Println("  leetgo signs in with your browser's LeetCode cookies: log in to leetcode.com in Chrome or Safari first.")
	}
	check("gh", "brew install gh  (optional: opens pull requests for you)")
	fmt.Println("\nLocal AI: start your model server, then: go run ./ai check   (docs/LOCAL_AI.md)")
}
