// Command ai is your local AI coach and interviewer: it tutors you through problems,
// generates new practice problems, and runs strict mock interviews. See docs/MOCK_INTERVIEWS.md.
//
//	go run ./ai check                     is the local model reachable?
//	go run ./ai coding [-p 853] [-lang swift] [-min 45]
//	go run ./ai ai-assisted [-t AI-01]
//	go run ./ai debug [-t DBG-01]
//	go run ./ai design [-s SD-12] [-track backend|frontend|lld]
//	go run ./ai behavioral
//	go run ./ai domain -track backend|ios
//	go run ./ai ios-build [-t IOS-01]
//	go run ./ai loop [-l bigtech|startup|ios|backend|phone-screen]
//	go run ./ai list
//	go run ./ai export
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	"gym/internal/ws"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}
	cmd, args := os.Args[1], os.Args[2:]
	packs, err := loadPacks()
	must(err)
	llm := newLLMFromEnv()
	in := bufio.NewReader(os.Stdin)
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	switch cmd {
	case "check":
		fmt.Printf("Asking %s (model %q)...\n", llm.BaseURL, llm.Model)
		out, err := llm.Chat([]Message{{Role: "user", Content: "Reply with exactly: ready"}}, 0, 10, nil)
		must(err)
		fmt.Println("model says:", out)
	case "list":
		list(packs)
	case "export":
		must(export(os.Stdout))
	case "review":
		root, err := ws.Root()
		must(err)
		must(os.Chdir(root))
		c, _, err := loadCurriculum()
		must(err)
		fmt.Println("Reading your progress, debriefs and interview reports...")
		md, err := weeklyReview(root, llm, c)
		must(err)
		fmt.Println(md)
		fmt.Println("Saved to progress/reviews/. The coach now favours your focus patterns.")
	case "progress":
		root, err := ws.Root()
		must(err)
		must(os.Chdir(root))
		c, _, err := loadCurriculum()
		must(err)
		fmt.Println(buildProfile(root, c, time.Now()).Brief())
	case "panel":
		fs := flag.NewFlagSet("panel", flag.ExitOnError)
		addr := fs.String("addr", "127.0.0.1:4747", "address to listen on (keep it on 127.0.0.1)")
		must(fs.Parse(args))
		root, err := ws.Root()
		must(err)
		must(os.Chdir(root))
		c, _, err := loadCurriculum()
		must(err)
		must(servePanel(newPanel(root, llm, packs, c), *addr))
	case "tutor":
		fs := flag.NewFlagSet("tutor", flag.ExitOnError)
		prob := fs.Int("p", 0, "LeetCode number (default: your most recent miss, else a stretch problem)")
		lang := fs.String("lang", "go", "go or swift")
		minutes := fs.Int("min", 0, "target minutes")
		must(fs.Parse(args))
		c, pr, err := loadCurriculum()
		must(err)
		it := findProblem(c, *prob)
		if it == nil { // the problem you saved most recently in your editor
			if root, err := ws.Root(); err == nil {
				if cur, err := ws.Detect(root); err == nil {
					it = findProblem(c, cur.Number)
					*lang = cur.Lang
				}
			}
		}
		if it == nil {
			it = recentMiss(c, pr)
		}
		if it == nil {
			it = stretchProblem(c, pr, rng.Int63())
		}
		if it == nil {
			fmt.Println("Pass -p <number>.")
			return
		}
		r := tutorRound(it, packs.Problems[it.ID], *lang, *minutes)
		if root, err := ws.Root(); err == nil {
			r.Packet += "\n\n" + buildProfile(root, c, time.Now()).Brief()
		}
		s := &Session{R: r, L: llm, In: in, Out: os.Stdout}
		ok, err := s.Run()
		must(err)
		if ok {
			finishTutor(s, packs, c)
		}
	case "similar":
		fs := flag.NewFlagSet("similar", flag.ExitOnError)
		prob := fs.Int("p", 0, "LeetCode number to make a variant of")
		must(fs.Parse(args))
		c, _, err := loadCurriculum()
		must(err)
		it := findProblem(c, *prob)
		if it == nil {
			fmt.Println("usage: go run ./ai similar -p <leetcode number>")
			return
		}
		fmt.Println("Same technique, already in the NeetCode 250:")
		for _, x := range similarFromCurriculum(c, it, 3) {
			fmt.Printf("  %d. %s (%s) %s\n", x.Number, x.Title, x.Difficulty, x.URL)
		}
		fmt.Println()
		must(generateVariant(llm, it, packs.Problems[it.ID], os.Stdout))
	case "calibrate":
		must(calibrate(llm, packs, os.Stdout))
	case "loop":
		fs := flag.NewFlagSet("loop", flag.ExitOnError)
		id := fs.String("l", "bigtech", "loop template id (see `list`)")
		lang := fs.String("lang", "go", "go or swift for coding rounds")
		must(fs.Parse(args))
		runLoop(packs, llm, in, rng, *id, *lang)
	default:
		r := buildRound(packs, cmd, args, rng)
		if r == nil {
			usage()
			os.Exit(1)
		}
		runOne(r, llm, in)
	}
}

func runOne(r *Round, llm *LLM, in *bufio.Reader) *Record {
	s := &Session{R: r, L: llm, In: in, Out: os.Stdout}
	ok, err := s.Run()
	must(err)
	if !ok {
		fmt.Println("Interview abandoned. Nothing saved.")
		return nil
	}
	rec, err := finish(s)
	must(err)
	return rec
}

// buildRound turns a subcommand and its flags into a round.
func buildRound(p *Packs, kind string, args []string, rng *rand.Rand) *Round {
	fs := flag.NewFlagSet(kind, flag.ExitOnError)
	prob := fs.Int("p", 0, "LeetCode number (default: a stretch problem from your progress)")
	lang := fs.String("lang", "go", "go or swift")
	minutes := fs.Int("min", 0, "length in minutes")
	sd := fs.String("s", "", "system design id, e.g. SD-12")
	track := fs.String("track", "", "backend | frontend | lld (design); backend | ios (domain)")
	task := fs.String("t", "", "task id for ai-assisted, debug, ios-build")
	must(fs.Parse(args))

	switch kind {
	case "coding", "coding-hard":
		c, pr, err := loadCurriculum()
		must(err)
		it := findProblem(c, *prob)
		if it == nil {
			if kind == "coding-hard" {
				for pat, r := range pr.Ratings {
					pr.Ratings[pat] = r + 200
				}
			}
			it = stretchProblem(c, pr, rng.Int63())
		}
		if it == nil {
			fmt.Println("No problem found. Pass -p <number>, or solve a few problems with the coach first.")
			return nil
		}
		return codingRound(it, p.Problems[it.ID], *lang, *minutes)
	case "design", "design-frontend", "lld", "design-api":
		switch kind {
		case "design-frontend":
			*track = "frontend"
		case "lld":
			*track = "lld"
		case "design-api":
			*track = "api"
		}
		var pick *Design
		var cands []Design
		for _, d := range p.Designs {
			if *sd != "" && strings.EqualFold(d.ID, *sd) {
				pick = &d
				break
			}
			if (*track == "" && d.Track == "backend" || d.Track == *track) && d.Level <= maxDesignLevel() {
				cands = append(cands, d)
			}
		}
		if pick == nil && len(cands) > 0 {
			pick = &cands[rng.Intn(len(cands))]
		}
		if pick == nil {
			fmt.Println("No matching design found. See `go run ./ai list`.")
			return nil
		}
		return designRound(*pick, *minutes)
	case "behavioral":
		seen := map[string]bool{}
		var qs []Behavioral
		for _, i := range rng.Perm(len(p.Behavioral)) {
			q := p.Behavioral[i]
			if !seen[q.Competency] {
				seen[q.Competency] = true
				qs = append(qs, q)
			}
			if len(qs) == 3 {
				break
			}
		}
		return behavioralRound(qs, *minutes)
	case "domain", "domain-backend", "domain-ios", "domain-api":
		if kind != "domain" {
			*track = strings.TrimPrefix(kind, "domain-")
		}
		if *track == "" {
			*track = "backend"
		}
		var qs []DomainQ
		for _, i := range rng.Perm(len(p.Domain)) {
			if p.Domain[i].Track == *track && len(qs) < 5 {
				qs = append(qs, p.Domain[i])
			}
		}
		if len(qs) == 0 {
			return nil
		}
		return domainRound(*track, qs, *minutes)
	case "ai-assisted", "debug", "ios-build":
		want := map[string]string{"ai-assisted": "ai-assisted", "debug": "debug", "ios-build": "frontend-build"}[kind]
		var cands []Practical
		for _, x := range p.Practical {
			if x.Kind == want && (*task == "" || strings.EqualFold(x.ID, *task)) {
				cands = append(cands, x)
			}
		}
		if len(cands) == 0 {
			return nil
		}
		return practicalRound(cands[rng.Intn(len(cands))], *minutes)
	default: // role rounds, SE role-plays, UI coding, web design: same picker as the app
		pp := &Panel{root: ".", packs: p, rng: rng}
		if r, _, err := pp.chooseRound(kind, *task+*sd, *lang, *minutes, &Profile{}); err == nil {
			return r
		}
	}
	return nil
}

func findProblem(c *Curriculum, n int) *CurItem {
	for i := range c.Items {
		if n != 0 && c.Items[i].Number == n && c.Items[i].Kind == "problem" {
			return &c.Items[i]
		}
	}
	return nil
}

// recentMiss is the problem you most recently logged as hint or fail.
func recentMiss(c *Curriculum, pr *progressFile) *CurItem {
	var best *CurItem
	bestWhen := ""
	for i := range c.Items {
		st, ok := pr.Items[c.Items[i].ID]
		if ok && c.Items[i].Kind == "problem" && (st.LastOutcome == "fail" || st.LastOutcome == "hint") && st.Last > bestWhen {
			best, bestWhen = &c.Items[i], st.Last
		}
	}
	return best
}

// maxDesignLevel unlocks harder designs as you solve more problems.
func maxDesignLevel() int {
	c, pr, err := loadCurriculum()
	if err != nil {
		return 6
	}
	n := 0
	for _, it := range c.Items {
		if (it.Kind == "problem" || it.Kind == "kata") && pr.Items[it.ID].Done {
			n++
		}
	}
	switch {
	case n < 30:
		return 2
	case n < 80:
		return 3
	case n < 150:
		return 4
	}
	return 6
}

func runLoop(p *Packs, llm *LLM, in *bufio.Reader, rng *rand.Rand, id, lang string) {
	var loop *Loop
	for i := range p.Loops {
		if p.Loops[i].ID == id {
			loop = &p.Loops[i]
		}
	}
	if loop == nil {
		fmt.Println("Unknown loop. See `go run ./ai list`.")
		return
	}
	fmt.Printf("\n%s\n%s\nRounds: %s\n", loop.Name, loop.Note, strings.Join(loop.Rounds, " → "))
	var recs []*Record
	for i, kind := range loop.Rounds {
		fmt.Printf("\n── Round %d of %d: %s. Press Enter when ready (take a 5-minute break between rounds, like on site).", i+1, len(loop.Rounds), kind)
		_, _ = in.ReadString('\n')
		args := []string{"-lang", lang}
		r := buildRound(p, kind, args, rng)
		if r == nil {
			fmt.Println("  (skipped: nothing available for", kind, ")")
			continue
		}
		if rec := runOne(r, llm, in); rec != nil {
			recs = append(recs, rec)
		}
	}
	passes, noHires := 0, 0
	fmt.Println("\n════════ Hiring committee ════════")
	for _, r := range recs {
		fmt.Printf("  %-34s %s\n", r.Title+" ("+r.ID+")", r.Verdict)
		if r.Pass {
			passes++
		}
		if r.Verdict == "No Hire" {
			noHires++
		}
	}
	switch {
	case len(recs) == 0:
		fmt.Println("  No rounds completed.")
	case noHires == 0 && passes >= len(recs)-1 && passes >= 2:
		fmt.Println("\n  Decision: OFFER. Every committee would still ask about the weakest round; fix it anyway.")
	default:
		fmt.Printf("\n  Decision: NO OFFER. %d of %d rounds passed; a single No Hire or two misses usually ends a loop.\n", passes, len(recs))
	}
}

func list(p *Packs) {
	fmt.Println("Loops:")
	for _, l := range p.Loops {
		fmt.Printf("  %-14s %s: %s\n", l.ID, l.Name, strings.Join(l.Rounds, ", "))
	}
	fmt.Println("\nSystem design (id · level · track):")
	for _, d := range p.Designs {
		fmt.Printf("  %-7s L%d %-8s %s\n", d.ID, d.Level, d.Track, d.Title)
	}
	fmt.Println("\nPractical tasks:")
	for _, x := range p.Practical {
		fmt.Printf("  %-7s %-14s %s\n", x.ID, x.Kind, x.Title)
	}
	fmt.Printf("\nCoding rubrics: %d problems · behavioral questions: %d · domain questions: %d\n",
		len(p.Problems), len(p.Behavioral), len(p.Domain))
}

func usage() {
	fmt.Print(`ai — your local coach and interviewer (see docs/LOCAL_AI.md)

  Practice
  go run ./ai panel                                   the coach panel next to your editor: voice, code-aware, run/submit
  go run ./ai tutor [-p 853] [-lang swift]            coached session: hint ladder, complexity, debrief
  go run ./ai similar -p 853                          a new verified practice problem with the same technique

  Progress
  go run ./ai review                                  weekly review: the AI reads your history and sets this week's focus
  go run ./ai progress                                what the AI knows about how you're doing

  Interviews (strict, graded pass/fail)

  go run ./ai check                          test the connection to your local model
  go run ./ai coding [-p 853] [-lang swift]  classic coding round, no AI
  go run ./ai coding-hard                    a problem well above your level
  go run ./ai ai-assisted [-t AI-01]         2026-style round where you may use an AI assistant
  go run ./ai debug [-t DBG-01]              code comprehension and debugging in this repo
  go run ./ai design [-s SD-12] [-track api]  system design (also: design-frontend, design-api, lld)
  go run ./ai behavioral                     3 STAR questions, probed hard
  go run ./ai domain -track backend|ios|api  technical deep-dive questions
  go run ./ai ios-build [-t IOS-01]          build a SwiftUI screen live
  go run ./ai screen-se|screen-backend|screen-ios|screen-frontend   recruiter screen, each answer /10
  go run ./ai hm-se|hm-backend|hm-ios|hm-frontend                   hiring manager / project deep-dive
  go run ./ai knowledge-backend|knowledge-ios|knowledge-frontend    role deep-dive, each answer /10
  go run ./ai se-technical | se-objections                          sales engineering rounds
  go run ./ai se-discovery [-t DISC-01] | se-demo [-t DEMO-01]      SE role-plays (hidden facts, planned disruptions)
  go run ./ai fe-ui [-t FE-UI-03] | design-web [-s WEB-02]          front end UI coding and system design
  go run ./ai loop -l bigtech                a full onsite, then a hiring-committee decision
  go run ./ai list                           everything available
  go run ./ai export                         build fine-tuning data (reference answers + your own sessions)
  go run ./ai calibrate                      test how strict and accurate your model's scoring is

Model: GYM_LLM_URL (default http://localhost:8080/v1) and GYM_LLM_MODEL.
`)
}
