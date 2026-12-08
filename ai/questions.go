package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// The question bank: every question the four target roles ask, with what the interviewer
// is testing and what a 10/10 answer contains. Source: tools/qbank/*.py, generated into
// data/questions_*.json by tools/gen_questions.py.

type Question struct {
	ID      string   `json:"id"`
	Role    string   `json:"role"` // all | se | backend | ios | frontend
	Section string   `json:"section"`
	Q       string   `json:"q"`
	Tests   string   `json:"tests"`
	Format  string   `json:"format"` // story | pitch | explain | framework | roleplay | code | ask
	Ten     []string `json:"ten"`
	Flags   []string `json:"flags"`
	Follow  []string `json:"follow"`
	Level   int      `json:"level"`
}

type Stage struct {
	Name     string   `json:"name"`
	Sections []string `json:"sections"`
	Round    string   `json:"round"`
	What     string   `json:"what"`
}

type RoleInfo struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Short   string  `json:"short"`
	Summary string  `json:"summary"`
	Stages  []Stage `json:"stages"`
}

type FormatInfo struct {
	Name  string `json:"name"`
	Words [2]int `json:"words"`
	How   string `json:"how"`
}

type RoleMap struct {
	Roles    []RoleInfo            `json:"roles"`
	Sections map[string]string     `json:"sections"`
	Formats  map[string]FormatInfo `json:"formats"`
}

type ScenarioFact struct {
	ID     string `json:"id"`
	Fact   string `json:"fact"`
	Unlock string `json:"unlock"`
}

type Disruption struct {
	ID  string `json:"id"`
	Say string `json:"say"`
}

// Scenario is a sales engineering role-play: a discovery call or a demo. All fictional.
type Scenario struct {
	ID          string         `json:"id"`
	Kind        string         `json:"kind"` // discovery | demo
	Title       string         `json:"title"`
	Product     string         `json:"product"`
	Buyer       string         `json:"buyer,omitempty"`
	AENotes     string         `json:"ae_notes,omitempty"`
	Opening     string         `json:"opening,omitempty"`
	Facts       []ScenarioFact `json:"facts,omitempty"`
	Audience    string         `json:"audience,omitempty"`
	Discovery   string         `json:"discovery,omitempty"`
	Disruptions []Disruption   `json:"disruptions,omitempty"`
}

func loadBank(p *Packs) error {
	names, _ := fs.Glob(dataFS, "data/questions_*.json")
	sort.Strings(names)
	for _, n := range names {
		b, _ := dataFS.ReadFile(n)
		var qs []Question
		if err := json.Unmarshal(b, &qs); err != nil {
			return fmt.Errorf("%s: %w", n, err)
		}
		p.Questions = append(p.Questions, qs...)
	}
	for _, f := range []struct {
		name string
		into any
	}{{"data/roles.json", &p.Roles}, {"data/scenarios.json", &p.Scenarios}} {
		b, err := dataFS.ReadFile(f.name)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(b, f.into); err != nil {
			return fmt.Errorf("%s: %w", f.name, err)
		}
	}
	return nil
}

func (p *Packs) Question(id string) *Question {
	for i := range p.Questions {
		if strings.EqualFold(p.Questions[i].ID, id) {
			return &p.Questions[i]
		}
	}
	return nil
}

func (p *Packs) Role(id string) *RoleInfo {
	for i := range p.Roles.Roles {
		if p.Roles.Roles[i].ID == id {
			return &p.Roles.Roles[i]
		}
	}
	return nil
}

func (p *Packs) RoleName(id string) string {
	if r := p.Role(id); r != nil {
		return r.Name
	}
	return "software engineering"
}

func (p *Packs) Scenario(kind, id string) []Scenario {
	var out []Scenario
	for _, s := range p.Scenarios {
		if s.Kind == kind && (id == "" || strings.EqualFold(s.ID, id)) {
			out = append(out, s)
		}
	}
	return out
}

// RoleSections are the bank sections a role's interviews draw on (shared ones included).
func (p *Packs) RoleSections(role string) []string {
	r := p.Role(role)
	if r == nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, st := range r.Stages {
		for _, s := range st.Sections {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

// ForRole lists a role's questions: its own plus the shared ones its stages use.
func (p *Packs) ForRole(role string) []Question {
	if role == "" {
		return p.Questions
	}
	secs := map[string]bool{}
	for _, s := range p.RoleSections(role) {
		secs[s] = true
	}
	var out []Question
	for _, q := range p.Questions {
		if q.Role == role || (q.Role == "all" && secs[q.Section]) {
			out = append(out, q)
		}
	}
	return out
}

// ======================================================================= your answers

type AnswerTry struct {
	At     time.Time `json:"at"`
	Score  int       `json:"score"`
	Mode   string    `json:"mode"` // practice | memory | mock
	Words  int       `json:"words,omitempty"`
	WPM    int       `json:"wpm,omitempty"`
	Filler float64   `json:"filler,omitempty"` // filler words per 100
}

type AnswerState struct {
	Best       int         `json:"best"`
	BestMemory int         `json:"bestMemory"` // best score answering from memory (rehearse or mock)
	Last       int         `json:"last"`
	Attempts   int         `json:"attempts"`
	Saved      bool        `json:"saved"`
	Story      string      `json:"story,omitempty"` // the story this answer uses, so stories get reused
	Due        time.Time   `json:"due"`
	Interval   float64     `json:"interval"`
	Updated    time.Time   `json:"updated"`
	History    []AnswerTry `json:"history"`
}

// Locked means you can deliver a 9+ answer from memory: interview-ready.
func (a *AnswerState) Locked() bool { return a.BestMemory >= 9 }

type AnswerBook struct {
	Answers map[string]*AnswerState `json:"answers"`
}

func answersPath(root string) string { return filepath.Join(root, "progress", "answers.json") }

func loadAnswers(root string) *AnswerBook {
	ab := &AnswerBook{Answers: map[string]*AnswerState{}}
	if b, err := os.ReadFile(answersPath(root)); err == nil {
		_ = json.Unmarshal(b, ab)
	}
	if ab.Answers == nil {
		ab.Answers = map[string]*AnswerState{}
	}
	return ab
}

func (ab *AnswerBook) save(root string) {
	_ = os.MkdirAll(filepath.Join(root, "progress"), 0o755)
	b, _ := json.MarshalIndent(ab, "", " ")
	_ = os.WriteFile(answersPath(root), b, 0o644)
}

func (ab *AnswerBook) get(id string) *AnswerState {
	a := ab.Answers[id]
	if a == nil {
		a = &AnswerState{}
		ab.Answers[id] = a
	}
	return a
}

// record schedules the next review. Only answers given from memory (rehearsal or mock)
// earn longer gaps; practising with your notes open keeps the question due tomorrow.
func (ab *AnswerBook) record(id string, score int, mode string, words int, now time.Time) *AnswerState {
	a := ab.get(id)
	a.Attempts++
	a.Last = score
	a.Best = max(a.Best, score)
	a.Updated = now
	a.History = append(a.History, AnswerTry{At: now, Score: score, Mode: mode, Words: words})
	if len(a.History) > 30 {
		a.History = a.History[len(a.History)-30:]
	}
	fromMemory := mode == "memory" || mode == "mock"
	if fromMemory {
		a.BestMemory = max(a.BestMemory, score)
	}
	switch {
	case fromMemory && score >= 9:
		a.Interval = math.Min(45, math.Max(3, a.Interval*2.5))
	case fromMemory && score >= 7:
		a.Interval = 2
	default:
		a.Interval = 1
	}
	a.Due = now.Add(time.Duration(a.Interval*24) * time.Hour)
	return a
}

// Target is which roles you're interviewing for, and the one coming up next.
type Target struct {
	Primary string   `json:"primary"`
	Roles   []string `json:"roles"`
}

func loadTarget(root string) Target {
	t := Target{Roles: []string{"se", "backend", "ios", "frontend"}}
	if b, err := os.ReadFile(filepath.Join(root, "progress", "target.json")); err == nil {
		_ = json.Unmarshal(b, &t)
	}
	return t
}

func saveTarget(root string, t Target) error {
	_ = os.MkdirAll(filepath.Join(root, "progress"), 0o755)
	b, _ := json.MarshalIndent(t, "", " ")
	return os.WriteFile(filepath.Join(root, "progress", "target.json"), b, 0o644)
}

// ======================================================================= saved answers on disk

func answerFile(root string, q *Question) string {
	return filepath.Join(root, "answers", q.Role, q.ID+".md")
}

func readSavedAnswer(root string, q *Question) string {
	b, err := os.ReadFile(answerFile(root, q))
	if err != nil {
		return ""
	}
	s := string(b)
	if i := strings.Index(s, "## My answer\n"); i >= 0 {
		s = s[i+len("## My answer\n"):]
	}
	if i := strings.Index(s, "\n## "); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

func writeSavedAnswer(root string, q *Question, text, story string, a *AnswerState) error {
	path := answerFile(root, q)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s · %s\n\n", q.ID, q.Q)
	if story != "" {
		fmt.Fprintf(&b, "Story: **%s**\n\n", story)
	}
	b.WriteString("## My answer\n" + strings.TrimSpace(text) + "\n\n## The 10/10 checklist\n")
	for _, t := range q.Ten {
		b.WriteString("- " + t + "\n")
	}
	if a != nil && len(a.History) > 0 {
		b.WriteString("\n## Scores\n")
		for _, h := range a.History {
			fmt.Fprintf(&b, "- %s · %d/10 · %s\n", h.At.Local().Format("Jan 2 15:04"), h.Score, h.Mode)
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// stories lists the stories you've tagged on saved answers, with the questions they answer.
func (ab *AnswerBook) stories() map[string][]string {
	out := map[string][]string{}
	for id, a := range ab.Answers {
		if a.Story != "" {
			out[a.Story] = append(out[a.Story], id)
		}
	}
	for k := range out {
		sort.Strings(out[k])
	}
	return out
}

// ======================================================================= picking questions

// dueQuestions are today's answer reps: due reviews first, then new questions from the
// role you're interviewing for next, in the order its interviews happen.
func dueQuestions(p *Packs, root string, now time.Time, n int) []Question {
	ab := loadAnswers(root)
	t := loadTarget(root)
	var due, fresh []Question
	roles := t.Roles
	if t.Primary != "" {
		roles = append([]string{t.Primary}, roles...)
	}
	seen := map[string]bool{}
	for _, r := range roles {
		for _, q := range p.ForRole(r) {
			if seen[q.ID] || q.Format == "code" || q.Format == "design" {
				continue
			}
			seen[q.ID] = true
			if a, ok := ab.Answers[q.ID]; ok && a.Attempts > 0 {
				if !a.Due.After(now) {
					due = append(due, q)
				}
			} else if q.Level <= 2 {
				fresh = append(fresh, q)
			}
		}
	}
	sort.SliceStable(due, func(i, j int) bool { return ab.Answers[due[i].ID].Due.Before(ab.Answers[due[j].ID].Due) })
	out := due
	if len(out) > n {
		out = out[:n]
	}
	for _, q := range fresh {
		if len(out) >= n {
			break
		}
		out = append(out, q)
	}
	return out
}

// pickForRound chooses n questions for a mock round from the given sections: questions you
// haven't answered from memory yet or score lowest on, spread across sections.
func pickForRound(p *Packs, root, role string, sections []string, n int, rng interface{ Intn(int) int }) []Question {
	ab := loadAnswers(root)
	bySec := map[string][]Question{}
	for _, q := range p.Questions {
		if q.Format == "code" || (q.Role != role && q.Role != "all") {
			continue
		}
		bySec[q.Section] = append(bySec[q.Section], q)
	}
	rank := func(q Question) int { // lower is asked first
		a, ok := ab.Answers[q.ID]
		if !ok || a.Attempts == 0 {
			return 0
		}
		return 1 + a.BestMemory
	}
	for _, s := range sections {
		qs := bySec[s]
		for i := len(qs) - 1; i > 0; i-- { // shuffle, then sort stable by need
			j := rng.Intn(i + 1)
			qs[i], qs[j] = qs[j], qs[i]
		}
		sort.SliceStable(qs, func(i, j int) bool { return rank(qs[i]) < rank(qs[j]) })
		bySec[s] = qs
	}
	var out []Question
	for len(out) < n {
		added := false
		for _, s := range sections {
			if len(out) < n && len(bySec[s]) > 0 {
				out = append(out, bySec[s][0])
				bySec[s] = bySec[s][1:]
				added = true
			}
		}
		if !added {
			break
		}
	}
	return out
}
