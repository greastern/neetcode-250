package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"gym/internal/activity"
)

// ======================================================================= role rounds

func (p *Panel) roleRound(kind string, minutes int) (*Round, []string, error) {
	t := loadTarget(p.root)
	role := t.Primary
	if i := strings.LastIndex(kind, "-"); i > 0 && kind != "se-technical" && kind != "se-objections" {
		role = kind[i+1:]
	}
	if strings.HasPrefix(kind, "se-") {
		role = "se"
	}
	if role == "" {
		role = "backend"
	}
	name := p.packs.RoleName(role)
	var secs []string
	n, def, title, persona := 4, 30, "", ""
	switch {
	case kind == "behavioral":
		secs, n, def, title = []string{"behavioral"}, 3, 30, "behavioral"
		persona = fmt.Sprintf(managerPersona, name, max(minutes, def))
	case strings.HasPrefix(kind, "screen-"):
		secs = []string{"screen", "pivot"}
		if role == "se" {
			secs = []string{"screen", "why-se", "pivot"}
		}
		n, def, title = 5, 20, "recruiter screen"
		persona = fmt.Sprintf(recruiterPersona, max(minutes, def), name)
	case strings.HasPrefix(kind, "hm-"):
		secs = []string{"project", "hm", "behavioral"}
		if role == "se" {
			secs = []string{"why-se", "deal", "hm", "behavioral"}
		}
		n, def, title = 4, 30, "hiring manager"
		persona = fmt.Sprintf(managerPersona, name, max(minutes, def))
	case strings.HasPrefix(kind, "knowledge-"):
		for _, st := range p.packs.Role(role).Stages {
			for _, s := range st.Sections {
				if !contains([]string{"screen", "pivot", "project", "behavioral", "hm", "reverse", "ui-coding"}, s) && !contains(secs, s) {
					secs = append(secs, s)
				}
			}
		}
		n, def, title = 6, 40, map[string]string{"backend": "back end", "ios": "Swift and iOS", "frontend": "front end"}[role]+" technical deep-dive"
	case kind == "se-technical":
		secs, n, def, title = []string{"technical", "ai", "hardware"}, 4, 35, "SE technical evaluation"
		persona = fmt.Sprintf(sePanelPersona, max(minutes, def), "technical evaluation")
	case kind == "se-objections":
		secs, n, def, title = []string{"objections", "objections", "poc"}, 5, 20, "objection handling"
		persona = fmt.Sprintf(objectionPersona, max(minutes, def))
	}
	if minutes == 0 {
		minutes = def
	}
	qs := pickForRound(p.packs, p.root, role, secs, n, p.rng)
	if len(qs) == 0 {
		return nil, nil, fmt.Errorf("no questions for %s", kind)
	}
	r := bankRound(kind, role, title, persona, qs, minutes, loadVariants(p.root))
	var tuned []string
	ab := loadAnswers(p.root)
	fresh := 0
	for _, q := range qs {
		if a := ab.Answers[q.ID]; a == nil || a.Attempts == 0 {
			fresh++
		}
	}
	if fresh < len(qs) {
		tuned = append(tuned, fmt.Sprintf("%d of %d questions are ones you've scored lowest on", len(qs)-fresh, len(qs)))
	}
	return r, tuned, nil
}

func uiRound(q Question, minutes int) *Round {
	if minutes == 0 {
		minutes = 45
	}
	r := &Round{Kind: "fe-ui", ID: "UI-" + q.ID, Title: "UI coding", Minutes: minutes, Role: "frontend",
		Dims: dims("ui_correctness", "coding", "accessibility", "communication")}
	r.Brief = fmt.Sprintf("UI coding · %d min · JavaScript or TypeScript, no libraries unless allowed\nTask: %s\nWrite it in any editor and paste your code into the chat in ``` blocks as you go. Say what you're doing and why.", minutes, q.Q)
	r.Packet = fmt.Sprintf(`Round: %d-minute front end UI coding interview.
Task to give the candidate (in your own words): %s
Ask clarifying-question style checks only if they ask. As they share code, probe: edge cases, state, race conditions, accessibility (keyboard, ARIA, focus), and how they'd test it.
Hidden expectations: %s`, minutes, q.Q, strings.Join(q.Ten, "; "))
	return r
}

// ======================================================================= drills

type drillItem struct {
	Asked   string              `json:"asked"` // the reworded question
	ID      string              `json:"id"`
	Options []map[string]string `json:"options"`
	Formats map[string]string   `json:"formats"`
}

// drill gives n reworded questions to recognise: which question is this really, and what
// kind of answer does it want?
func (p *Panel) drill(w http.ResponseWriter, r *http.Request) {
	t := loadTarget(p.root)
	vs := loadVariants(p.root)
	var pool []Question
	for _, q := range p.packs.Questions {
		if q.Format != "code" && q.Format != "design" && (t.Primary == "" || q.Role == t.Primary || q.Role == "all") {
			pool = append(pool, q)
		}
	}
	p.rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	sort.SliceStable(pool, func(i, j int) bool { return len(vs[pool[i].ID]) > len(vs[pool[j].ID]) }) // real rewordings first
	formats := map[string]string{}
	for k, f := range p.packs.Roles.Formats {
		formats[k] = f.Name
	}
	var items []drillItem
	for _, q := range pool {
		if len(items) >= 3 {
			break
		}
		q := q
		asked := p.variantFor(&q, len(vs[q.ID]) == 0)
		if normQ(asked) == normQ(q.Q) {
			continue
		}
		opts := []map[string]string{{"id": q.ID, "q": q.Q}}
		for _, o := range pool {
			if len(opts) >= 4 {
				break
			}
			if o.ID != q.ID && o.Section != q.Section {
				opts = append(opts, map[string]string{"id": o.ID, "q": o.Q})
			}
		}
		p.rng.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
		items = append(items, drillItem{Asked: asked, ID: q.ID, Options: opts, Formats: formats})
	}
	if len(items) == 0 {
		http.Error(w, "couldn't make rewordings: check the model in Setup", 502)
		return
	}
	// The correct id travels with the item; it's your own practice tool.
	writeJSONResp(w, map[string]any{"items": items, "cues": formatCues})
}

func (p *Panel) drillAnswer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     string `json:"id"`
		Chosen string `json:"chosen"`
		Format string `json:"format"`
		Asked  string `json:"asked"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	q := p.findQuestion(req.ID)
	if q == nil {
		http.Error(w, "no such question", 404)
		return
	}
	right, formatRight := req.Chosen == q.ID, req.Format == q.Format
	outcome := "right"
	if !right || !formatRight {
		outcome = "wrong"
	}
	activity.Add(p.root, activity.Event{Type: activity.Drill, ID: q.ID, Kind: q.Role, Pattern: q.Section, Outcome: outcome,
		Detail: req.Asked})
	writeJSONResp(w, map[string]any{"right": right, "formatRight": formatRight, "question": q.Q, "tests": q.Tests,
		"format": p.packs.Roles.Formats[q.Format].Name, "cue": formatCues[q.Format]})
}

// ======================================================================= the bank inbox

func (p *Panel) bank(w http.ResponseWriter, r *http.Request) {
	c := loadCommunity(p.root)
	var inbox, accepted []CommunityQ
	for _, it := range c.Items {
		switch it.Status {
		case "inbox":
			inbox = append(inbox, it)
		case "accepted":
			accepted = append(accepted, it)
		}
	}
	sort.Slice(inbox, func(i, j int) bool {
		return inbox[i].Seen > inbox[j].Seen || (inbox[i].Seen == inbox[j].Seen && inbox[i].LastSeen.After(inbox[j].LastSeen))
	})
	type trend struct {
		ID   string `json:"id"`
		Q    string `json:"q"`
		Seen int    `json:"seen"`
	}
	var trending []trend
	for id, n := range c.Seen {
		if q := p.findQuestion(id); q != nil {
			trending = append(trending, trend{id, q.Q, n})
		}
	}
	for _, it := range accepted {
		if it.Seen > 1 {
			trending = append(trending, trend{it.ID, it.Q, it.Seen})
		}
	}
	sort.Slice(trending, func(i, j int) bool { return trending[i].Seen > trending[j].Seen })
	if len(trending) > 15 {
		trending = trending[:15]
	}
	p.mu.Lock()
	running, log := p.refreshing, p.refreshLog
	p.mu.Unlock()
	writeJSONResp(w, map[string]any{"inbox": inbox, "accepted": len(accepted), "trending": trending, "waiting": len(c.Pending),
		"sources": loadSources(p.root), "lastRun": c.LastRun, "running": running, "log": log, "sections": p.packs.Roles.Sections})
}

func (p *Panel) bankItem(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     string `json:"id"`
		Action string `json:"action"` // accept | hide | merge
		Into   string `json:"into"`   // merge: the existing question it's a rewording of
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	c := loadCommunity(p.root)
	it := c.byID(req.ID)
	if it == nil {
		http.Error(w, "not in the inbox", 404)
		return
	}
	switch req.Action {
	case "accept":
		it.Status = "accepted"
	case "hide":
		it.Status = "hidden"
	case "merge":
		target := p.findQuestion(req.Into)
		if target == nil {
			http.Error(w, "merge into which question?", 400)
			return
		}
		vs := loadVariants(p.root)
		addVariant(vs, target.ID, Rewording{Text: it.Q, Source: "merged", At: time.Now()})
		saveVariants(p.root, vs)
		c.Seen[target.ID] += it.Seen
		it.Status = "hidden"
	default:
		http.Error(w, "accept, hide or merge", 400)
		return
	}
	c.save(p.root)
	writeJSONResp(w, map[string]string{"ok": "1"})
}

// bankRefresh runs a refresh now and streams progress.
func (p *Panel) bankRefresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Force bool `json:"force"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	p.mu.Lock()
	if p.refreshing {
		p.mu.Unlock()
		http.Error(w, "a refresh is already running", 409)
		return
	}
	p.refreshing = true
	p.mu.Unlock()
	defer func() { p.mu.Lock(); p.refreshing = false; p.mu.Unlock() }()
	send := sseSender(w)
	rep := refreshBank(p.root, p.llm, p.packs, req.Force, 80, &sseWriter{send: send})
	send("text", "\n"+rep.Summary())
	send("done", "")
}

func (rep *RefreshReport) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "**Done in %s.** %d new questions found · %d matched to ones you have (as new wordings) · %d new in your inbox", rep.Duration, rep.Fetched, rep.Matched, rep.New)
	if rep.Waiting > 0 {
		fmt.Fprintf(&b, " · %d waiting for the next run", rep.Waiting)
	}
	b.WriteString(".")
	for _, e := range rep.Errors {
		b.WriteString("\n⚠ " + e)
	}
	return b.String()
}

func (p *Panel) bankPaste(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text  string `json:"text"`
		Label string `json:"label"` // e.g. "Glassdoor: Pallet SE" or "My interview at Acme"
		Role  string `json:"role"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if wordCount(req.Text) < 5 {
		http.Error(w, "paste the report text first", 400)
		return
	}
	send := sseSender(w)
	send("text", "Reading the report…\n")
	rep, err := ingestPaste(p.root, p.llm, p.packs, req.Text, req.Label, req.Role, &sseWriter{send: send})
	if err != nil {
		send("error", err.Error())
	} else {
		send("text", rep.Summary())
	}
	send("done", "")
}

// autoRefresh keeps the bank fresh while the app is open: daily sources once a day,
// weekly sources once a week. It waits until the model answers.
func (p *Panel) autoRefresh() {
	time.Sleep(20 * time.Second)
	for {
		c := loadCommunity(p.root)
		dueNow := false
		for _, s := range loadSources(p.root) {
			if s.Enabled && due(s, c.LastRun[s.ID], time.Now()) {
				dueNow = true
			}
		}
		if dueNow && p.modelUp() {
			p.mu.Lock()
			busy := p.refreshing
			p.refreshing = true
			p.mu.Unlock()
			if !busy {
				var log strings.Builder
				rep := refreshBank(p.root, p.llm, p.packs, false, 40, &log)
				p.mu.Lock()
				p.refreshing, p.refreshLog = false, time.Now().Format("Jan 2 15:04")+": "+rep.Summary()
				p.mu.Unlock()
			}
		}
		time.Sleep(time.Hour)
	}
}

func (p *Panel) modelUp() bool {
	_, err := p.llm.Chat([]Message{{Role: "user", Content: "Reply with OK."}}, 0, 5, io.Discard)
	return err == nil
}

// ======================================================================= training

func (p *Panel) calibrateHandler(w http.ResponseWriter, r *http.Request) {
	send := sseSender(w)
	if err := calibrate(p.llm, p.packs, &sseWriter{send: send}); err != nil {
		send("error", err.Error())
	}
	send("done", "")
}

func (p *Panel) exportHandler(w http.ResponseWriter, r *http.Request) {
	send := sseSender(w)
	p.mu.Lock()
	cur, _ := os.Getwd()
	_ = os.Chdir(p.root)
	err := export(&sseWriter{send: send})
	_ = os.Chdir(cur)
	p.mu.Unlock()
	if err != nil {
		send("error", err.Error())
	}
	send("done", "")
}
