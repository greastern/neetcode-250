package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"gym/internal/activity"
)

// The Answer Lab: every question the four roles ask, a coach that gets each answer to
// 10/10 in your own words, and rehearsal from memory until you can deliver it cold.

type questionRow struct {
	Question
	SectionName string       `json:"sectionName"`
	State       *AnswerState `json:"state,omitempty"`
	Due         bool         `json:"due"`
	Locked      bool         `json:"locked"`
	Saved       bool         `json:"saved"`
	Community   bool         `json:"community,omitempty"`
	Seen        int          `json:"seen,omitempty"`
}

func (p *Panel) questions(w http.ResponseWriter, r *http.Request) {
	role := r.URL.Query().Get("role")
	ab := loadAnswers(p.root)
	now := time.Now()
	comm := loadCommunity(p.root)
	var rows []questionRow
	for _, q := range p.allQuestions() {
		if role != "" && role != "all" && q.Role != role && !(q.Role == "all" && contains(p.packs.RoleSections(role), q.Section)) {
			continue
		}
		row := questionRow{Question: q, SectionName: p.packs.Roles.Sections[q.Section]}
		if a, ok := ab.Answers[q.ID]; ok && a.Attempts > 0 {
			row.State, row.Due, row.Locked, row.Saved = a, !a.Due.After(now), a.Locked(), a.Saved
		}
		if c := comm.byID(q.ID); c != nil {
			row.Community, row.Seen = true, c.Seen
		}
		rows = append(rows, row)
	}
	var due []string
	for _, q := range dueQuestions(p.packs, p.root, now, 5) {
		due = append(due, q.ID)
	}
	writeJSONResp(w, map[string]any{"questions": rows, "roles": p.packs.Roles.Roles, "sections": p.packs.Roles.Sections,
		"formats": p.packs.Roles.Formats, "target": loadTarget(p.root), "due": due, "stories": ab.stories()})
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func (p *Panel) question(w http.ResponseWriter, r *http.Request) {
	q := p.findQuestion(r.URL.Query().Get("id"))
	if q == nil {
		http.Error(w, "no such question", 404)
		return
	}
	ab := loadAnswers(p.root)
	out := map[string]any{"question": q, "sectionName": p.packs.Roles.Sections[q.Section], "format": p.packs.Roles.Formats[q.Format],
		"saved": readSavedAnswer(p.root, q), "variants": loadVariants(p.root)[q.ID], "playbook": p.packs.PlaybookForQuestion(q)}
	if a := ab.Answers[q.ID]; a != nil {
		out["state"] = a
	}
	p.mu.Lock()
	if s, ok := p.lab[q.ID]; ok {
		out["chat"] = p.labVisible[q.ID]
		_ = s
	}
	p.mu.Unlock()
	writeJSONResp(w, out)
}

func (p *Panel) findQuestion(id string) *Question {
	if strings.HasPrefix(id, "EXPLAIN-") {
		persona := explainPersonas[0]
		if ex := p.explainOfTheDay(time.Now()); ex != nil && ex["id"] == id {
			persona = ex["persona"]
		}
		return p.explainQuestion(id, persona)
	}
	for _, q := range p.allQuestions() {
		if strings.EqualFold(q.ID, id) {
			q := q
			return &q
		}
	}
	return nil
}

// recordAnswer saves a scored answer to the answer book and the activity log.
func (p *Panel) recordAnswer(q *Question, res *AnswerResult, mode string) *AnswerState {
	ab := loadAnswers(p.root)
	a := ab.record(q.ID, res.Score, mode, res.Words, time.Now())
	if d := res.Delivery; d != nil {
		a.History[len(a.History)-1].WPM = d.WPM
		a.History[len(a.History)-1].Filler = d.FillersPer100
	}
	ab.save(p.root)
	logAnswerRecord(p.root, p.llm.Model, q, res)
	var missing []string
	for _, m := range res.Must {
		if !m.Hit {
			missing = append(missing, "missing: "+m.Point)
		}
	}
	scores := map[string]int{"score": res.Score}
	if d := res.Delivery; d != nil && d.WPM > 0 {
		scores["wpm"] = d.WPM
		scores["filler10"] = int(d.FillersPer100 * 10)
	}
	activity.Add(p.root, activity.Event{Type: activity.Answer, ID: q.ID, Kind: q.Role, Pattern: q.Section, Outcome: res.Label,
		Scores: scores, Notes: append(missing, res.Caps...), Detail: mode})
	return a
}

func (p *Panel) scoreAnswerHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID   string `json:"id"`
		Text string `json:"text"`
		Secs int    `json:"secs"`
		Mode string `json:"mode"` // practice | memory
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	q := p.findQuestion(req.ID)
	if q == nil {
		http.Error(w, "no such question", 404)
		return
	}
	if req.Mode != "memory" {
		req.Mode = "practice"
	}
	res, err := scoreAnswer(p.llm, p.packs, q, req.Text, "", req.Secs, req.Mode)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	a := p.recordAnswer(q, res, req.Mode)
	md := res.Markdown(q)
	// The coach sees the score so the conversation can pick up from it.
	p.mu.Lock()
	s := p.labFor(q)
	s.Msgs = append(s.Msgs, Message{Role: "user", Content: "My answer (" + req.Mode + "):\n" + req.Text},
		Message{Role: "assistant", Content: "[Scored " + fmt.Sprint(res.Score) + "/10]\n" + md})
	p.labVisible[q.ID] = append(p.labVisible[q.ID], chatLine{"you", req.Text}, chatLine{"system", md})
	p.mu.Unlock()
	writeJSONResp(w, map[string]any{"result": res, "markdown": md, "state": a})
}

func (p *Panel) saveAnswerHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID    string `json:"id"`
		Text  string `json:"text"`
		Story string `json:"story"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	q := p.findQuestion(req.ID)
	if q == nil || strings.TrimSpace(req.Text) == "" {
		http.Error(w, "question and text are required", 400)
		return
	}
	ab := loadAnswers(p.root)
	a := ab.get(q.ID)
	a.Saved, a.Story = true, strings.TrimSpace(req.Story)
	if a.Due.IsZero() {
		a.Due = time.Now().Add(24 * time.Hour)
	}
	ab.save(p.root)
	if err := writeSavedAnswer(p.root, q, req.Text, a.Story, a); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSONResp(w, map[string]any{"ok": true, "path": answerFile(".", q)})
}

func (p *Panel) targetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var t Target
		_ = json.NewDecoder(r.Body).Decode(&t)
		if len(t.Roles) == 0 {
			t.Roles = []string{"se", "backend", "ios", "frontend"}
		}
		if err := saveTarget(p.root, t); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
	}
	writeJSONResp(w, loadTarget(p.root))
}

// labFor returns the coaching conversation for one question (caller holds p.mu).
func (p *Panel) labFor(q *Question) *Session {
	if s, ok := p.lab[q.ID]; ok {
		return s
	}
	role := q.Role
	if role == "all" {
		role = loadTarget(p.root).Primary
	}
	r := &Round{Kind: "lab", ID: q.ID, Title: "answer coaching", Minutes: 30,
		Persona: fmt.Sprintf(labPersona, p.packs.RoleName(role)), Packet: labPacket(p.packs, q, p.root)}
	s := &Session{R: r, L: p.llm, Out: io.Discard, Now: time.Now}
	s.start = time.Now()
	s.Msgs = []Message{{Role: "system", Content: systemPrompt(r)}}
	p.lab[q.ID] = s
	return s
}

func (p *Panel) sayLab(w http.ResponseWriter, req sayReq) {
	q := p.findQuestion(req.ID)
	if q == nil {
		http.Error(w, "open a question first", 409)
		return
	}
	p.mu.Lock()
	s := p.labFor(q)
	p.mu.Unlock()
	send := sseSender(w)
	f := p.packs.Roles.Formats[q.Format]
	text, shown := req.Text, req.Text
	switch req.Kind {
	case "start":
		text, shown = "(I just opened this question. In two or three sentences: what the interviewer is really testing, the shape of a 10/10 answer, and which of my stories might fit if it's a story question. Then ask me to try it out loud.)", ""
	case "rewrite":
		text, shown = rewritePrompt(q, f), "Rewrite my answer to a 10, using only my facts."
	case "model":
		text, shown = modelPrompt(q, f), "Show me what a 10/10 answer looks like."
	case "reword":
		v := p.variantFor(q, true)
		line := "**They might ask it like this:** " + v + "\n\nSame question underneath: " + q.Tests
		p.labVisible[q.ID] = append(p.labVisible[q.ID], chatLine{"you", "Ask it a different way."}, chatLine{"coach", line})
		send("text", line)
		send("done", "")
		return
	case "followup":
		text = "Ask me the follow-up an interviewer would ask after my last answer, in character, one question only."
		shown = "Ask me the follow-up."
	}
	if shown != "" {
		p.labVisible[q.ID] = append(p.labVisible[q.ID], chatLine{"you", shown})
	}
	if req.Kind == "rewrite" {
		// Not streamed: numbers the candidate never gave are flagged before it's shown.
		s.Msgs = append(s.Msgs, Message{Role: "user", Content: text})
		out, err := s.L.Chat(s.Msgs, s.L.Temperature, 900, nil)
		if err != nil {
			s.Msgs = s.Msgs[:len(s.Msgs)-1]
			send("error", err.Error())
			return
		}
		out = stripThinking(out)
		if personalFormat(q) {
			out = guardNumbers(out, candidateWords(s)+readSavedAnswer(p.root, q))
		}
		s.Msgs = append(s.Msgs, Message{Role: "assistant", Content: out})
		p.labVisible[q.ID] = append(p.labVisible[q.ID], chatLine{"coach", out})
		send("text", out)
		send("done", "")
		return
	}
	reply, err := ask(s, text, send)
	if err != nil {
		send("error", err.Error())
		return
	}
	p.labVisible[q.ID] = append(p.labVisible[q.ID], chatLine{"coach", stripTags(reply)})
	send("done", "")
}

// todayAnswers is the communication block on Today: recognise reworded questions, answer
// two out loud, explain one thing simply.
func (p *Panel) todayAnswers() map[string]any {
	now := time.Now()
	due := dueQuestions(p.packs, p.root, now, 2)
	var ids []map[string]string
	for _, q := range due {
		ids = append(ids, map[string]string{"id": q.ID, "q": q.Q, "section": p.packs.Roles.Sections[q.Section], "role": q.Role})
	}
	done := 0
	for _, e := range activity.Load(p.root) {
		if (e.Type == activity.Answer || e.Type == activity.Drill) && e.At.After(startOfDay(now)) {
			done++
		}
	}
	ex := p.explainOfTheDay(now)
	return map[string]any{"answers": ids, "repsToday": done, "explain": ex, "target": loadTarget(p.root)}
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

var explainPersonas = []string{
	"a logistics operations manager who has never written code",
	"a CFO who has five minutes",
	"a school principal",
	"a new junior engineer on their first day",
	"a skeptical IT director",
	"a friend who works in sales",
	"a 12-year-old",
}

// explainOfTheDay picks one technical concept to explain simply. It changes daily.
func (p *Panel) explainOfTheDay(now time.Time) map[string]string {
	var pool []Question
	t := loadTarget(p.root)
	for _, q := range p.packs.Questions {
		if q.Format == "explain" && (t.Primary == "" || q.Role == t.Primary || q.Role == "all") {
			pool = append(pool, q)
		}
	}
	if len(pool) == 0 {
		return nil
	}
	sort.Slice(pool, func(i, j int) bool { return pool[i].ID < pool[j].ID })
	day := now.YearDay() + now.Year()*366
	q := pool[day%len(pool)]
	return map[string]string{"id": "EXPLAIN-" + q.ID, "concept": q.Q, "persona": explainPersonas[day%len(explainPersonas)]}
}

// explainQuestion turns a concept into a 60-second plain-language rep.
func (p *Panel) explainQuestion(id, persona string) *Question {
	base := p.findQuestion(strings.TrimPrefix(id, "EXPLAIN-"))
	if base == nil {
		return nil
	}
	return &Question{ID: id, Role: base.Role, Section: base.Section, Format: "pitch", Level: 1,
		Q:     fmt.Sprintf("In 60 seconds, explain this to %s: %s", persona, strings.TrimSuffix(base.Q, "?")),
		Tests: "Plain-language communication: can a non-expert follow you, and do they know why it matters to them?",
		Ten: []string{"a one-sentence plain definition first", "an everyday analogy or concrete example from their world",
			"why it matters to them specifically", "no unexplained jargon", "ends by checking understanding or with a question"},
		Flags: []string{"jargon the listener wouldn't know", "over 90 seconds"}}
}
