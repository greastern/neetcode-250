package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"gym/internal/ws"
)

// The coach panel: a local web page you keep next to GoLand or Xcode. It watches which
// solution file you saved last, reads your code, runs and submits through the coach, and
// lets you talk to your local model (by voice in the browser, or typing).

//go:embed panel.html
var panelHTML []byte

var readingByPattern = map[string][]string{
	"arrays-hashing":   {"https://www.techinterviewhandbook.org/algorithms/array/", "https://www.techinterviewhandbook.org/algorithms/hash-table/"},
	"two-pointers":     {"https://www.techinterviewhandbook.org/algorithms/array/", "https://www.techinterviewhandbook.org/algorithms/string/"},
	"stack":            {"https://www.techinterviewhandbook.org/algorithms/stack/"},
	"binary-search":    {"https://www.techinterviewhandbook.org/algorithms/sorting-searching/"},
	"sliding-window":   {"https://www.techinterviewhandbook.org/algorithms/string/", "https://www.techinterviewhandbook.org/algorithms/array/"},
	"linked-list":      {"https://www.techinterviewhandbook.org/algorithms/linked-list/"},
	"trees":            {"https://www.techinterviewhandbook.org/algorithms/tree/", "https://www.techinterviewhandbook.org/algorithms/recursion/"},
	"tries":            {"https://www.techinterviewhandbook.org/algorithms/trie/"},
	"heap":             {"https://www.techinterviewhandbook.org/algorithms/heap/"},
	"backtracking":     {"https://www.techinterviewhandbook.org/algorithms/recursion/"},
	"graphs":           {"https://www.techinterviewhandbook.org/algorithms/graph/", "https://www.techinterviewhandbook.org/algorithms/matrix/"},
	"advanced-graphs":  {"https://www.techinterviewhandbook.org/algorithms/graph/"},
	"dp-1d":            {"https://www.techinterviewhandbook.org/algorithms/dynamic-programming/"},
	"dp-2d":            {"https://www.techinterviewhandbook.org/algorithms/dynamic-programming/", "https://www.techinterviewhandbook.org/algorithms/matrix/"},
	"greedy":           {"https://www.techinterviewhandbook.org/algorithms/array/"},
	"intervals":        {"https://www.techinterviewhandbook.org/algorithms/interval/"},
	"math-geometry":    {"https://www.techinterviewhandbook.org/algorithms/math/", "https://www.techinterviewhandbook.org/algorithms/geometry/"},
	"bit-manipulation": {"https://www.techinterviewhandbook.org/algorithms/binary/"},
}

type convo struct {
	key       string
	sess      *Session
	lastCode  string
	lastRunAt time.Time
	visible   []chatLine // what the panel shows (no hidden context)
	interview bool
	finished  bool
}

type chatLine struct {
	Who  string `json:"who"` // you | coach | interviewer | system
	Text string `json:"text"`
}

type Panel struct {
	root   string
	llm    *LLM
	packs  *Packs
	cur    *Curriculum
	mu     sync.Mutex
	conv   map[string]*convo
	busy   bool
	runCmd func(args ...string) (string, error) // runs the coach; replaceable in tests
}

func newPanel(root string, llm *LLM, packs *Packs, cur *Curriculum) *Panel {
	p := &Panel{root: root, llm: llm, packs: packs, cur: cur, conv: map[string]*convo{}}
	p.runCmd = func(args ...string) (string, error) {
		c := exec.Command("go", append([]string{"run", "./coach"}, args...)...)
		c.Dir = root
		out, err := c.CombinedOutput()
		return string(out), err
	}
	return p
}

func (p *Panel) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(panelHTML)
	})
	mux.HandleFunc("GET /api/state", p.state)
	mux.HandleFunc("POST /api/say", p.say)
	mux.HandleFunc("POST /api/run", p.run)
	mux.HandleFunc("POST /api/mode", p.mode)
	mux.HandleFunc("GET /api/progress", func(w http.ResponseWriter, r *http.Request) {
		writeJSONResp(w, buildProfile(p.root, p.cur, time.Now()))
	})
	mux.HandleFunc("POST /api/review", func(w http.ResponseWriter, r *http.Request) {
		md, err := weeklyReview(p.root, p.llm, p.cur)
		if err != nil {
			md = "Couldn't write the review: " + err.Error()
		}
		writeJSONResp(w, map[string]string{"review": md})
	})
	return mux
}

func servePanel(p *Panel, addr string) error {
	url := "http://" + addr
	fmt.Printf("Coach panel on %s  (keep it in a browser window next to your editor; Chrome or Safari for voice)\n", url)
	if _, err := exec.LookPath("open"); err == nil {
		_ = exec.Command("open", url).Start()
	}
	return http.ListenAndServe(addr, p.routes())
}

// ---- problem context ----

type probInfo struct {
	Item      *CurItem    `json:"item"`
	Current   *ws.Current `json:"current"`
	Statement string      `json:"statement"`
	Code      string      `json:"code"`
	Video     string      `json:"video"`
	Reading   []string    `json:"reading"`
	Pattern   string      `json:"pattern"`
}

func (p *Panel) problem() (*probInfo, error) {
	c, err := ws.Detect(p.root)
	if err != nil {
		return nil, err
	}
	info := &probInfo{Current: c, Statement: c.Statement(p.root)}
	if b, err := os.ReadFile(filepath.Join(p.root, c.File)); err == nil {
		info.Code = string(b)
	}
	for i := range p.cur.Items {
		it := &p.cur.Items[i]
		if it.Kind == "problem" && it.Number == c.Number {
			info.Item = it
			info.Video = videoURL(it)
			info.Reading = readingByPattern[it.Pattern]
			for _, pt := range p.cur.Patterns {
				if pt.ID == it.Pattern {
					info.Pattern = pt.Name
				}
			}
		}
	}
	return info, nil
}

func (p *Panel) convoFor(info *probInfo, interview bool) *convo {
	key := fmt.Sprintf("%s/%d/%s/%v", info.Current.Source, info.Current.Number, info.Current.Lang, interview)
	if c, ok := p.conv[key]; ok && !c.finished {
		return c
	}
	var r *Round
	it := info.Item
	if it == nil {
		it = &CurItem{ID: fmt.Sprintf("lc%d", info.Current.Number), Number: info.Current.Number, Title: "this problem", Difficulty: "Medium"}
	}
	rub := p.packs.Problems[it.ID]
	if interview {
		r = codingRound(it, rub, info.Current.Lang, 0)
	} else {
		r = tutorRound(it, rub, info.Current.Lang, 0)
		r.Packet += "\n\n" + buildProfile(p.root, p.cur, time.Now()).Brief()
	}
	if info.Current.Source == "variant" && info.Statement != "" {
		r.Packet += "\n\nThe learner is solving a generated VARIANT of this problem, not the original. Its statement:\n" + info.Statement
	}
	if info.Statement != "" && info.Current.Source != "variant" {
		r.Packet += "\n\nProblem statement (for your reference):\n" + truncate(info.Statement, 4000)
	}
	s := &Session{R: r, L: p.llm, Out: io.Discard, Now: time.Now}
	s.start = time.Now()
	s.Msgs = []Message{{Role: "system", Content: systemPrompt(r)}}
	c := &convo{key: key, sess: s, interview: interview}
	p.conv[key] = c
	return c
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "\n…"
	}
	return s
}

func (p *Panel) state(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := map[string]any{"busy": p.busy}
	info, err := p.problem()
	if err != nil {
		out["error"] = err.Error()
	} else {
		out["problem"] = info
		interview := r.URL.Query().Get("mode") == "interview"
		if c, ok := p.conv[fmt.Sprintf("%s/%d/%s/%v", info.Current.Source, info.Current.Number, info.Current.Lang, interview)]; ok {
			out["chat"] = c.visible
			out["elapsed"] = time.Since(c.sess.start).Seconds()
			out["minutes"] = c.sess.R.Minutes
			out["hints"] = c.sess.Hints
		}
	}
	if b, err := os.ReadFile(filepath.Join(p.root, "progress", "last_run.json")); err == nil {
		var lr map[string]any
		if json.Unmarshal(b, &lr) == nil {
			out["lastRun"] = lr
		}
	}
	writeJSONResp(w, out)
}

func writeJSONResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// ---- talking ----

type sayReq struct {
	Text string `json:"text"`
	Kind string `json:"kind"` // say | start | hint | simpler | complexity | review | resources | similar | run-result | end
	Mode string `json:"mode"` // coach | interview
}

var similarIntent = regexp.MustCompile(`(?i)\b(similar|another|new|different)\b.*\b(problem|question|one)\b`)

func (p *Panel) say(w http.ResponseWriter, r *http.Request) {
	var req sayReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	p.mu.Lock()
	info, err := p.problem()
	if err != nil {
		p.mu.Unlock()
		http.Error(w, err.Error(), 409)
		return
	}
	c := p.convoFor(info, req.Mode == "interview")
	p.mu.Unlock()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	flusher, _ := w.(http.Flusher)
	send := func(kind, text string) {
		b, _ := json.Marshal(map[string]string{"kind": kind, "text": text})
		fmt.Fprintf(w, "data: %s\n\n", b)
		if flusher != nil {
			flusher.Flush()
		}
	}
	who := "coach"
	if c.interview {
		who = "interviewer"
	}
	if req.Kind == "say" && !c.interview && similarIntent.MatchString(req.Text) {
		req.Kind = "similar"
	}

	switch req.Kind {
	case "resources":
		msg := p.resources(info)
		c.visible = append(c.visible, chatLine{"you", "Send me something to watch or read."}, chatLine{who, msg})
		send("text", msg)
		send("done", "")
		return
	case "similar":
		p.similar(info, c, send)
		return
	case "end":
		p.end(info, c, send)
		return
	}

	text := req.Text
	shown := req.Text
	switch req.Kind {
	case "start":
		if c.interview {
			text, shown = "(The candidate has joined the call. Begin the interview.)", ""
		} else {
			text = fmt.Sprintf("(I just opened this problem in %s. Greet me in one sentence, then ask me to explain the problem in my own words.)", langName(info.Current.Lang))
			shown = ""
		}
	case "hint":
		c.sess.Hints++
		if c.interview {
			text = "I'm stuck. Can I get a hint?"
		} else {
			text = fmt.Sprintf("I'm stuck. Can I get a hint? (hint level %d)", min(c.sess.Hints, 5))
		}
		shown = text
	case "simpler":
		text = "I don't get your last explanation. Explain it again much more simply, as if I'm new to programming, with a tiny concrete example I can trace by hand."
		shown = "Explain that more simply."
	case "complexity":
		text = "What's the time and space complexity of my current code, and what's the target for this problem? Count the work step by step so I understand why."
		shown = "What's the complexity of my code?"
	case "review":
		text = fmt.Sprintf("Review my current code like a senior engineer: bugs (give me an input that breaks it, don't fix it), edge cases, naming, idiomatic %s.", langName(info.Current.Lang))
		shown = "Review my code."
	case "run-result":
		text = "I just ran my code. React to the result in 1 to 3 sentences: if it failed, help me find why without giving the fix; if it passed, ask about complexity or edge cases."
		shown = ""
	}
	// Attach fresh code and fresh test results the model hasn't seen.
	if info.Code != "" && info.Code != c.lastCode {
		c.lastCode = info.Code
		c.sess.CodeShares++
		text = fmt.Sprintf("[CODE %s]\n```%s\n%s\n```\n%s", info.Current.File, info.Current.Lang, truncate(info.Code, 12000), text)
	}
	if lr := p.lastRun(info); lr != nil && lr.At.After(c.lastRunAt) {
		c.lastRunAt = lr.At
		c.sess.TestRuns++
		if lr.Passed {
			c.sess.TestPasses++
		}
		if lr.Mode == "submit" {
			c.sess.Submission = map[bool]string{true: "accepted", false: "wrong"}[lr.Passed]
			if lr.Status == "Time Limit Exceeded" {
				c.sess.Submission = "tle"
			}
		}
		text = fmt.Sprintf("[TEST OUTPUT %s: %s]\n%s\n%s", lr.Mode, lr.Status, truncate(lr.Output, 3000), text)
	}
	if shown != "" {
		c.visible = append(c.visible, chatLine{"you", shown})
	}
	stamp := ""
	if c.interview {
		stamp = c.sess.stamp() + " "
	}
	c.sess.Msgs = append(c.sess.Msgs, Message{Role: "user", Content: stamp + text})
	sw := &sseWriter{send: send}
	hider := &tokenHider{w: sw}
	reply, err := c.sess.L.Chat(c.sess.Msgs, c.sess.L.Temperature, 600, hider)
	hider.Flush()
	if err != nil {
		c.sess.Msgs = c.sess.Msgs[:len(c.sess.Msgs)-1]
		send("error", err.Error())
		return
	}
	c.sess.Msgs = append(c.sess.Msgs, Message{Role: "assistant", Content: reply})
	c.visible = append(c.visible, chatLine{who, strings.TrimSpace(strings.ReplaceAll(reply, doneToken, ""))})
	if strings.Contains(reply, doneToken) && c.interview {
		send("text", "\n\n(The interviewer ended the call. Press “End & grade”.)")
	}
	send("done", "")
}

type sseWriter struct{ send func(kind, text string) }

func (s *sseWriter) Write(p []byte) (int, error) {
	if len(p) > 0 {
		s.send("text", string(p))
	}
	return len(p), nil
}

func (p *Panel) lastRun(info *probInfo) *ws.Verdict {
	b, err := os.ReadFile(filepath.Join(p.root, "progress", "last_run.json"))
	if err != nil {
		return nil
	}
	var lr struct {
		Verdict ws.Verdict  `json:"verdict"`
		Problem *ws.Current `json:"problem"`
	}
	if json.Unmarshal(b, &lr) != nil || lr.Problem == nil || lr.Problem.Number != info.Current.Number {
		return nil
	}
	return &lr.Verdict
}

func (p *Panel) resources(info *probInfo) string {
	var b strings.Builder
	if info.Item != nil {
		fmt.Fprintf(&b, "**Watch:** NeetCode's walkthrough of %d. %s: %s\n", info.Item.Number, info.Item.Title, info.Video)
		b.WriteString("Watch only the explanation first (pause before the code), then try again yourself.\n\n")
	}
	if len(info.Reading) > 0 {
		fmt.Fprintf(&b, "**Read:** %s pattern guide: %s\n", info.Pattern, strings.Join(info.Reading, " · "))
	}
	b.WriteString("\nThe code for this problem in Go and Swift is on its neetcode.io page; read it only after your own attempt.")
	return b.String()
}

func (p *Panel) similar(info *probInfo, c *convo, send func(string, string)) {
	c.visible = append(c.visible, chatLine{"you", "Give me a similar problem."})
	if info.Item == nil {
		send("text", "I can only make variants of NeetCode problems.")
		send("done", "")
		return
	}
	var b strings.Builder
	b.WriteString("Same technique, already in your list:\n")
	for _, x := range similarFromCurriculum(p.cur, info.Item, 3) {
		fmt.Fprintf(&b, "- %d. %s (%s) %s\n", x.Number, x.Title, x.Difficulty, x.URL)
	}
	b.WriteString("\nWriting you a brand-new one and checking its tests (this takes a minute)...\n")
	send("text", b.String())
	var log strings.Builder
	err := generateVariant(p.llm, info.Item, p.packs.Problems[info.Item.ID], &log)
	if err != nil {
		b.WriteString("\nI couldn't produce a verified variant this time: " + err.Error())
		send("text", "\n"+err.Error())
	} else {
		msg := "\n" + strings.TrimSpace(log.String()) + "\nOpen its folder in GoLand; I'll follow you there as soon as you save solution.go."
		b.WriteString(msg)
		send("text", msg)
	}
	c.visible = append(c.visible, chatLine{"coach", b.String()})
	send("done", "")
}

func (p *Panel) end(info *probInfo, c *convo, send func(string, string)) {
	s := c.sess
	s.EndReason = "candidate"
	s.Elapsed = time.Since(s.start)
	if s.Submission == "" {
		s.Submission = "none"
		if lr := p.lastRun(info); lr != nil && lr.Mode == "submit" {
			s.Submission = map[bool]string{true: "accepted", false: "wrong"}[lr.Passed]
		}
	}
	c.finished = true
	if c.interview {
		send("text", "Grading (the bar raiser is reading the transcript)...\n\n")
		rec, md, v := gradeSession(s)
		path := saveRecord(s, rec, md)
		logToCoach(s, v)
		send("text", md+"\nSaved "+path)
		c.visible = append(c.visible, chatLine{"system", md})
	} else {
		send("text", "Writing your debrief...\n\n")
		md, outcome := debrief(s, p.cur)
		if it := s.R.Problem; it != nil {
			appendFile(filepath.Join(p.root, fmt.Sprintf("notes/%s-%s.md", it.ID, it.Slug)), md)
			if out, err := p.runCmd("log", it.ID, outcome, "-l", s.R.Lang, "-m", fmt.Sprint(int(s.Elapsed.Minutes()))); err == nil {
				md += "\n" + strings.TrimSpace(out)
			}
		}
		send("text", md)
		c.visible = append(c.visible, chatLine{"system", md})
	}
	send("done", "")
}

// ---- running and mode ----

func (p *Panel) run(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"` // local | remote | submit
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	p.mu.Lock()
	if p.busy {
		p.mu.Unlock()
		http.Error(w, "already running", 409)
		return
	}
	p.busy = true
	p.mu.Unlock()
	defer func() { p.mu.Lock(); p.busy = false; p.mu.Unlock() }()
	args := []string{"run"}
	switch req.Mode {
	case "remote":
		args = []string{"run", "-remote"}
	case "submit":
		args = []string{"submit"}
	}
	out, _ := p.runCmd(args...)
	writeJSONResp(w, map[string]string{"output": out})
}

func (p *Panel) mode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode    string `json:"mode"`
		Restart bool   `json:"restart"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	p.mu.Lock()
	defer p.mu.Unlock()
	info, err := p.problem()
	if err != nil {
		http.Error(w, err.Error(), 409)
		return
	}
	if req.Restart {
		key := fmt.Sprintf("%s/%d/%s/%v", info.Current.Source, info.Current.Number, info.Current.Lang, req.Mode == "interview")
		delete(p.conv, key)
	}
	writeJSONResp(w, map[string]string{"ok": "1"})
}
