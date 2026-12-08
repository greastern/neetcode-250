package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"gym/internal/activity"
	"gym/internal/ws"
)

// The panel is the app: Today (the plan, start/finish the day), Practice (coaching on the
// problem you have open in GoLand or Xcode), Interview (every round type, chosen around
// your weak spots), Progress, Log and Setup. Everything you did with `go run` lives here.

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

type chatLine struct {
	Who  string `json:"who"` // you | coach | interviewer | system
	Text string `json:"text"`
}

// convo is a coaching conversation about one problem.
type convo struct {
	sess      *Session
	lastCode  string
	lastRunAt time.Time
	visible   []chatLine
	finished  bool
}

// interview is the running interview (or loop of interviews).
type interview struct {
	sess       *Session
	visible    []chatLine
	lastCode   map[string]string
	lastRunAt  time.Time
	pendingRun string
	loop       *Loop
	loopIdx    int
	results    []string // verdicts so far in a loop
	passes     int
	noHires    int
	done       bool
	tuned      []string
}

type Panel struct {
	root   string
	llm    *LLM
	packs  *Packs
	cur    *Curriculum
	mu     sync.Mutex
	conv   map[string]*convo
	iv     *interview
	busy   bool
	rng    *rand.Rand
	runCmd func(args ...string) (string, error) // runs the coach; replaceable in tests
	opener func(path, app string) error

	lab        map[string]*Session // Answer Lab conversations, by question id
	labVisible map[string][]chatLine
	refreshing bool
	refreshLog string
}

func newPanel(root string, llm *LLM, packs *Packs, cur *Curriculum) *Panel {
	p := &Panel{root: root, llm: llm, packs: packs, cur: cur, conv: map[string]*convo{}, lab: map[string]*Session{}, labVisible: map[string][]chatLine{}, rng: rand.New(rand.NewSource(time.Now().UnixNano()))}
	p.runCmd = func(args ...string) (string, error) {
		c := exec.Command("go", append([]string{"run", "./coach"}, args...)...)
		c.Dir = root
		out, err := c.CombinedOutput()
		return string(out), err
	}
	p.opener = func(path, app string) error {
		if _, err := exec.LookPath("open"); err != nil {
			return fmt.Errorf("opening editors needs macOS; open %s yourself", path)
		}
		return exec.Command("open", "-a", app, path).Start()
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
	mux.HandleFunc("GET /api/today", p.today)
	mux.HandleFunc("POST /api/day", p.day)
	mux.HandleFunc("POST /api/pick", p.pick)
	mux.HandleFunc("POST /api/open", p.open)
	mux.HandleFunc("POST /api/say", p.say)
	mux.HandleFunc("POST /api/run", p.run)
	mux.HandleFunc("GET /api/catalog", p.catalog)
	mux.HandleFunc("POST /api/interview/start", p.startInterview)
	mux.HandleFunc("POST /api/interview/run", p.interviewRun)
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
	mux.HandleFunc("GET /api/questions", p.questions)
	mux.HandleFunc("GET /api/question", p.question)
	mux.HandleFunc("POST /api/answer/score", p.scoreAnswerHandler)
	mux.HandleFunc("POST /api/answer/save", p.saveAnswerHandler)
	mux.HandleFunc("GET /api/target", p.targetHandler)
	mux.HandleFunc("POST /api/target", p.targetHandler)
	mux.HandleFunc("GET /api/drill", p.drill)
	mux.HandleFunc("POST /api/drill/answer", p.drillAnswer)
	mux.HandleFunc("GET /api/bank", p.bank)
	mux.HandleFunc("POST /api/bank/refresh", p.bankRefresh)
	mux.HandleFunc("POST /api/bank/paste", p.bankPaste)
	mux.HandleFunc("POST /api/bank/item", p.bankItem)
	mux.HandleFunc("POST /api/calibrate", p.calibrateHandler)
	mux.HandleFunc("POST /api/export", p.exportHandler)
	mux.HandleFunc("GET /api/log", p.log)
	mux.HandleFunc("GET /api/health", p.health)
	mux.HandleFunc("POST /api/settings", func(w http.ResponseWriter, r *http.Request) {
		var s Settings
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil || s.URL == "" || s.Model == "" {
			http.Error(w, "url and model are required", 400)
			return
		}
		b, _ := json.MarshalIndent(s, "", " ")
		_ = os.MkdirAll(filepath.Join(p.root, "progress"), 0o755)
		_ = os.WriteFile(filepath.Join(p.root, "progress", "settings.json"), b, 0o644)
		p.mu.Lock()
		p.llm.BaseURL, p.llm.Model = s.URL, s.Model
		p.mu.Unlock()
		writeJSONResp(w, map[string]string{"ok": "1"})
	})
	return mux
}

func servePanel(p *Panel, addr string) error {
	url := "http://" + addr
	fmt.Printf("Coach on %s  (keep it in a browser window next to your editor; Chrome or Safari for voice)\n", url)
	if _, err := exec.LookPath("open"); err == nil {
		_ = exec.Command("open", url).Start()
	}
	go p.autoRefresh()
	return http.ListenAndServe(addr, p.routes())
}

func writeJSONResp(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "\n…"
	}
	return s
}

// ======================================================================= problem context

type probInfo struct {
	Item      *CurItem    `json:"item"`
	Current   *ws.Current `json:"current"`
	Statement string      `json:"statement"`
	Code      string      `json:"code"`
	Video     string      `json:"video"`
	Reading   []string    `json:"reading"`
	Pattern   string      `json:"pattern"`
}

func (p *Panel) findItem(number int) *CurItem {
	for i := range p.cur.Items {
		if p.cur.Items[i].Kind == "problem" && p.cur.Items[i].Number == number {
			return &p.cur.Items[i]
		}
	}
	return nil
}

func (p *Panel) patternName(id string) string {
	for _, pt := range p.cur.Patterns {
		if pt.ID == id {
			return pt.Name
		}
	}
	return id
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
	if it := p.findItem(c.Number); it != nil {
		info.Item = it
		info.Video = videoURL(it)
		info.Reading = readingByPattern[it.Pattern]
		info.Pattern = p.patternName(it.Pattern)
	}
	return info, nil
}

func convoKey(c *ws.Current) string { return fmt.Sprintf("%s/%d/%s", c.Source, c.Number, c.Lang) }

func (p *Panel) convoFor(info *probInfo) *convo {
	key := convoKey(info.Current)
	if c, ok := p.conv[key]; ok && !c.finished {
		return c
	}
	it := info.Item
	if it == nil {
		it = &CurItem{ID: fmt.Sprintf("lc%d", info.Current.Number), Number: info.Current.Number, Title: "this problem", Difficulty: "Medium"}
	}
	r := tutorRound(it, p.packs.Problems[it.ID], info.Current.Lang, 0)
	if info.Current.Source == "variant" && info.Statement != "" {
		r.Packet += "\n\nThe learner is solving a generated VARIANT of this problem, not the original. Its statement:\n" + info.Statement
	} else if info.Statement != "" {
		r.Packet += "\n\nProblem statement (for your reference):\n" + truncate(info.Statement, 4000)
	}
	if pb := p.packs.PlaybookByKey("coding"); pb != nil {
		r.Packet += "\n\n" + pb.Prompt()
	}
	r.Packet += "\n\n" + buildProfile(p.root, p.cur, time.Now()).Brief()
	s := &Session{R: r, L: p.llm, Out: io.Discard, Now: time.Now}
	s.start = time.Now()
	s.Msgs = []Message{{Role: "system", Content: systemPrompt(r)}}
	c := &convo{sess: s}
	p.conv[key] = c
	return c
}

func (p *Panel) lastRun(number int) *ws.Verdict {
	b, err := os.ReadFile(filepath.Join(p.root, "progress", "last_run.json"))
	if err != nil {
		return nil
	}
	var lr struct {
		Verdict ws.Verdict  `json:"verdict"`
		Problem *ws.Current `json:"problem"`
	}
	if json.Unmarshal(b, &lr) != nil || lr.Problem == nil || lr.Problem.Number != number {
		return nil
	}
	return &lr.Verdict
}

// ======================================================================= state

func (p *Panel) state(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := map[string]any{"busy": p.busy}
	if info, err := p.problem(); err != nil {
		out["error"] = err.Error()
	} else {
		out["problem"] = info
		if c, ok := p.conv[convoKey(info.Current)]; ok {
			out["chat"] = c.visible
			out["elapsed"] = time.Since(c.sess.start).Seconds()
			out["minutes"] = c.sess.R.Minutes
		}
		if lr := p.lastRun(info.Current.Number); lr != nil {
			out["lastRun"] = lr
		}
	}
	if p.iv != nil {
		iv := map[string]any{"title": p.iv.sess.R.Title, "id": p.iv.sess.R.ID, "kind": p.iv.sess.R.Kind, "brief": p.iv.sess.R.Brief,
			"chat": p.iv.visible, "elapsed": time.Since(p.iv.sess.start).Seconds(), "minutes": p.iv.sess.R.Minutes,
			"done": p.iv.done, "tuned": p.iv.tuned}
		if p.iv.loop != nil {
			iv["loop"] = fmt.Sprintf("%s · round %d of %d", p.iv.loop.Name, p.iv.loopIdx+1, len(p.iv.loop.Rounds))
		}
		out["interview"] = iv
	}
	writeJSONResp(w, out)
}

// ======================================================================= today

func (p *Panel) today(w http.ResponseWriter, r *http.Request) {
	var plan []map[string]any
	b, err := os.ReadFile(filepath.Join(p.root, "curriculum", "plan.json"))
	if err == nil {
		_ = json.Unmarshal(b, &plan)
	}
	var prog struct {
		Day   int `json:"day"`
		Items map[string]struct {
			Done        bool      `json:"done"`
			Due         time.Time `json:"due"`
			Attempts    int       `json:"attempts"`
			LastOutcome string    `json:"lastOutcome"`
		} `json:"items"`
	}
	if b, err := os.ReadFile(filepath.Join(p.root, "progress", "progress.json")); err == nil {
		_ = json.Unmarshal(b, &prog)
	}
	n := max(prog.Day, 1)
	if d, err := strconv.Atoi(r.URL.Query().Get("day")); err == nil && d > 0 {
		n = d
	}
	out := map[string]any{"day": n, "planDays": len(plan), "comm": p.todayAnswers()}
	if n <= len(plan) {
		day := plan[n-1]
		mark := func(v any) {
			if m, ok := v.(map[string]any); ok {
				if id, ok := m["id"].(string); ok {
					m["done"] = prog.Items[id].Done
				}
			}
		}
		if mains, ok := day["main"].([]any); ok {
			for _, m := range mains {
				mark(m)
			}
		}
		mark(day["warmup"])
		mark(day["review"])
		if k, ok := day["kata"].(string); ok {
			day["kataDone"] = prog.Items[k].Done
		}
		out["plan"] = day
	}
	var due []map[string]any
	for id, st := range prog.Items {
		if st.Attempts > 0 && !st.Due.IsZero() && st.Due.Before(time.Now()) && strings.HasPrefix(id, "lc") {
			n, _ := strconv.Atoi(strings.TrimPrefix(id, "lc"))
			if it := p.findItem(n); it != nil {
				due = append(due, map[string]any{"id": id, "number": n, "title": it.Title, "difficulty": it.Difficulty,
					"url": it.URL, "last": st.LastOutcome, "due": st.Due})
			}
		}
	}
	sort.Slice(due, func(i, j int) bool { return due[i]["due"].(time.Time).Before(due[j]["due"].(time.Time)) })
	if len(due) > 5 {
		due = due[:5]
	}
	out["due"] = due
	prof := buildProfile(p.root, p.cur, time.Now())
	out["needs"] = prof.Needs
	out["focus"] = prof.Focus
	out["reviewDue"] = reviewDue(p.root)
	out["branch"] = gitBranch(p.root)
	writeJSONResp(w, out)
}

func reviewDue(root string) bool {
	files, _ := filepath.Glob(filepath.Join(root, "progress", "reviews", "*.md"))
	if len(files) == 0 {
		return len(activity.Load(root)) > 20 // only once there's something to review
	}
	sort.Strings(files)
	last, err := time.Parse("2006-01-02", strings.TrimSuffix(filepath.Base(files[len(files)-1]), ".md"))
	return err == nil && time.Since(last) > 7*24*time.Hour
}

func gitBranch(root string) string {
	c := exec.Command("git", "branch", "--show-current")
	c.Dir = root
	out, _ := c.Output()
	return strings.TrimSpace(string(out))
}

func (p *Panel) day(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"` // start | finish | done
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Action != "start" && req.Action != "finish" && req.Action != "done" {
		http.Error(w, "unknown action", 400)
		return
	}
	args := []string{"day", req.Action}
	if req.Action != "done" {
		args = append(args, "--auto")
	}
	out, _ := p.runCmd(args...)
	writeJSONResp(w, map[string]string{"output": out})
}

// pick pulls a problem with leetgo (or the scaffold) and opens it in GoLand or Xcode.
func (p *Panel) pick(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Number int    `json:"number"`
		Lang   string `json:"lang"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Lang != "swift" {
		req.Lang = "go"
	}
	out, _ := p.runCmd("new", strconv.Itoa(req.Number), "-l", req.Lang)
	file := p.findSolution(req.Number, req.Lang)
	msg := ""
	if file != "" {
		app := map[string]string{"go": "GoLand", "swift": "Xcode"}[req.Lang]
		if err := p.opener(filepath.Join(p.root, file), app); err != nil {
			msg = err.Error()
		} else {
			msg = "Opened " + file + " in " + app
		}
	}
	writeJSONResp(w, map[string]string{"output": out, "file": file, "message": msg})
}

func (p *Panel) findSolution(n int, lang string) string {
	pats := []string{
		filepath.Join("leetcode", lang, fmt.Sprintf("%04d.*", n), "solution."+map[string]string{"go": "go", "swift": "swift"}[lang]),
		filepath.Join("leetcode", lang, fmt.Sprintf("%04d.*", n), "*."+lang),
	}
	if lang == "go" {
		pats = append(pats, filepath.Join("go", "problems", "*", fmt.Sprintf("lc%d_*", n), "solution.go"))
	} else {
		pats = append(pats, filepath.Join("swift", "Sources", "Problems", "*", fmt.Sprintf("LC%d.swift", n)))
	}
	for _, pat := range pats {
		if m, _ := filepath.Glob(filepath.Join(p.root, pat)); len(m) > 0 {
			rel, _ := filepath.Rel(p.root, m[0])
			return rel
		}
	}
	return ""
}

func (p *Panel) open(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
		App  string `json:"app"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	full := filepath.Join(p.root, filepath.Clean("/"+req.Path))
	if req.App != "GoLand" && req.App != "Xcode" {
		req.App = "GoLand"
	}
	if err := p.opener(full, req.App); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	writeJSONResp(w, map[string]string{"ok": "1"})
}

// ======================================================================= log and health

func (p *Panel) log(w http.ResponseWriter, r *http.Request) {
	events := activity.Load(p.root)
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	if n <= 0 {
		n = 300
	}
	var out []activity.Event
	for i := len(events) - 1; i >= 0 && len(out) < n; i-- {
		out = append(out, events[i])
	}
	writeJSONResp(w, out)
}

func (p *Panel) health(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"model": p.llm.Model, "url": p.llm.BaseURL, "branch": gitBranch(p.root)}
	quick := *p.llm
	quick.HTTP = &http.Client{Timeout: 20 * time.Second}
	if reply, err := quick.Chat([]Message{{Role: "user", Content: "Reply with exactly: ready"}}, 0, 8, nil); err != nil {
		out["modelError"] = err.Error()
	} else {
		out["modelReply"] = reply
	}
	for _, tool := range []string{"go", "git", "leetgo", "gh", "swift"} {
		_, err := exec.LookPath(tool)
		out["has_"+tool] = err == nil
	}
	writeJSONResp(w, out)
}

// ======================================================================= talking

type sayReq struct {
	Text string `json:"text"`
	Kind string `json:"kind"` // say | start | hint | simpler | complexity | review | resources | similar | run-result | end
	Mode string `json:"mode"` // coach | interview | lab
	ID   string `json:"id"`   // lab: the question
}

var similarIntent = regexp.MustCompile(`(?i)\b(similar|another|new|different)\b.*\b(problem|question|one)\b`)

func sseSender(w http.ResponseWriter) func(kind, text string) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	flusher, _ := w.(http.Flusher)
	return func(kind, text string) {
		b, _ := json.Marshal(map[string]string{"kind": kind, "text": text})
		fmt.Fprintf(w, "data: %s\n\n", b)
		if flusher != nil {
			flusher.Flush()
		}
	}
}

type sseWriter struct{ send func(kind, text string) }

func (s *sseWriter) Write(p []byte) (int, error) {
	if len(p) > 0 {
		s.send("text", string(p))
	}
	return len(p), nil
}

// ask streams one model turn and records it.
func ask(s *Session, text string, send func(string, string)) (string, error) {
	s.Msgs = append(s.Msgs, Message{Role: "user", Content: text})
	hider := &tokenHider{w: &sseWriter{send: send}}
	reply, err := s.L.Chat(s.Msgs, s.L.Temperature, 600, hider)
	hider.Flush()
	if err != nil {
		s.Msgs = s.Msgs[:len(s.Msgs)-1]
		return "", err
	}
	s.Msgs = append(s.Msgs, Message{Role: "assistant", Content: reply})
	return reply, nil
}

func (p *Panel) say(w http.ResponseWriter, r *http.Request) {
	var req sayReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if req.Mode == "interview" {
		p.sayInterview(w, req)
		return
	}
	if req.Mode == "lab" {
		p.sayLab(w, req)
		return
	}
	p.mu.Lock()
	info, err := p.problem()
	if err != nil {
		p.mu.Unlock()
		http.Error(w, err.Error(), 409)
		return
	}
	c := p.convoFor(info)
	p.mu.Unlock()
	send := sseSender(w)
	if req.Kind == "say" && similarIntent.MatchString(req.Text) {
		req.Kind = "similar"
	}
	switch req.Kind {
	case "resources":
		msg := p.resources(info)
		c.visible = append(c.visible, chatLine{"you", "Send me something to watch or read."}, chatLine{"coach", msg})
		send("text", msg)
		send("done", "")
		return
	case "similar":
		p.similar(info, c, send)
		return
	case "end":
		p.endCoaching(info, c, send)
		return
	}
	text, shown := req.Text, req.Text
	switch req.Kind {
	case "start":
		text = fmt.Sprintf("(I just opened this problem in %s. Greet me in one sentence, then ask me to explain the problem in my own words. If my history shows a habit I need to work on, mention the one that matters for this problem in a few words.)", langName(info.Current.Lang))
		shown = ""
	case "hint":
		c.sess.Hints++
		activity.Add(p.root, activity.Event{Type: activity.Hint, ID: fmt.Sprintf("lc%d", info.Current.Number), Detail: fmt.Sprintf("level %d", c.sess.Hints)})
		text = fmt.Sprintf("I'm stuck. Can I get a hint? (hint level %d)", min(c.sess.Hints, 5))
		shown = "Can I get a hint?"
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
	if info.Code != "" && info.Code != c.lastCode {
		c.lastCode = info.Code
		c.sess.CodeShares++
		text = fmt.Sprintf("[CODE %s]\n```%s\n%s\n```\n%s", info.Current.File, info.Current.Lang, truncate(info.Code, 12000), text)
	}
	if lr := p.lastRun(info.Current.Number); lr != nil && lr.At.After(c.lastRunAt) {
		c.lastRunAt = lr.At
		c.sess.TestRuns++
		if lr.Passed {
			c.sess.TestPasses++
		}
		if lr.Mode == "submit" {
			c.sess.Submission = map[bool]string{true: "accepted", false: "wrong"}[lr.Passed]
		}
		text = fmt.Sprintf("[TEST OUTPUT %s: %s]\n%s\n%s", lr.Mode, lr.Status, truncate(lr.Output, 3000), text)
	}
	if shown != "" {
		c.visible = append(c.visible, chatLine{"you", shown})
	}
	reply, err := ask(c.sess, text, send)
	if err != nil {
		send("error", err.Error())
		return
	}
	c.visible = append(c.visible, chatLine{"coach", stripTags(reply)})
	send("done", "")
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
	if err := generateVariant(p.llm, info.Item, p.packs.Problems[info.Item.ID], &log); err != nil {
		b.WriteString("\n" + err.Error())
		send("text", "\n"+err.Error())
	} else {
		msg := "\n" + strings.TrimSpace(log.String()) + "\nOpen it from the folder above; I'll follow you as soon as you save solution.go."
		b.WriteString(msg)
		send("text", msg)
	}
	c.visible = append(c.visible, chatLine{"coach", b.String()})
	send("done", "")
}

func (p *Panel) endCoaching(info *probInfo, c *convo, send func(string, string)) {
	s := c.sess
	s.EndReason, s.Elapsed = "candidate", time.Since(s.start)
	if s.Submission == "" {
		s.Submission = "none"
		if lr := p.lastRun(info.Current.Number); lr != nil && lr.Mode == "submit" {
			s.Submission = map[bool]string{true: "accepted", false: "wrong"}[lr.Passed]
		}
	}
	c.finished = true
	send("text", "Writing your debrief...\n\n")
	md, outcome, _ := debrief(s, p.cur)
	if it := s.R.Problem; it != nil {
		appendFile(filepath.Join(p.root, fmt.Sprintf("notes/%s-%s.md", it.ID, it.Slug)), md)
		if out, err := p.runCmd("log", it.ID, outcome, "-l", s.R.Lang, "-m", fmt.Sprint(int(s.Elapsed.Minutes()))); err == nil {
			md += "\n" + strings.TrimSpace(out)
		}
	}
	send("text", md)
	c.visible = append(c.visible, chatLine{"you", "I'm done. Debrief me."}, chatLine{"system", md})
	send("done", "")
}

// ======================================================================= running code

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

// ======================================================================= interviews

type catalogEntry struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Track string `json:"track,omitempty"`
	Level int    `json:"level,omitempty"`
	Kind  string `json:"kind,omitempty"`
}

func (p *Panel) catalog(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{}
	var designs, practical, loops []catalogEntry
	for _, d := range p.packs.Designs {
		if d.Track != "concepts" {
			designs = append(designs, catalogEntry{ID: d.ID, Title: d.Title, Track: d.Track, Level: d.Level})
		}
	}
	for _, x := range p.packs.Practical {
		practical = append(practical, catalogEntry{ID: x.ID, Title: x.Title, Kind: x.Kind})
	}
	for _, l := range p.packs.Loops {
		loops = append(loops, catalogEntry{ID: l.ID, Title: l.Name + ": " + strings.Join(l.Rounds, ", ")})
	}
	var scenarios, ui []catalogEntry
	for _, sc := range p.packs.Scenarios {
		scenarios = append(scenarios, catalogEntry{ID: sc.ID, Title: sc.Title, Kind: sc.Kind})
	}
	for _, q := range p.packs.Questions {
		if q.Section == "ui-coding" {
			ui = append(ui, catalogEntry{ID: q.ID, Title: q.Q})
		}
	}
	out["scenarios"], out["ui"] = scenarios, ui
	out["designs"], out["practical"], out["loops"] = designs, practical, loops
	out["needs"] = buildProfile(p.root, p.cur, time.Now()).Needs
	writeJSONResp(w, out)
}

// passedIDs are interview ids you've already passed (so adaptive picks move on).
func passedIDs(root string) map[string]bool {
	out := map[string]bool{}
	for _, e := range activity.Load(root) {
		if e.Type == activity.InterviewEnd && (e.Outcome == "Hire" || e.Outcome == "Strong Hire" || e.Outcome == "Lean Hire") {
			out[e.ID] = true
		}
	}
	return out
}

// chooseRound builds a round of the given kind, aimed at your weak spots.
func (p *Panel) chooseRound(kind, id, lang string, minutes int, prof *Profile) (*Round, []string, error) {
	var tuned []string
	passed, attempted := passedIDs(p.root), attemptedIDs(p.root)
	switch kind {
	case "coding-current":
		info, err := p.problem()
		if err != nil || info.Item == nil {
			return nil, nil, fmt.Errorf("open a problem in your editor first")
		}
		return codingRound(info.Item, p.packs.Problems[info.Item.ID], info.Current.Lang, minutes), nil, nil
	case "coding", "coding-hard":
		c, pr, err := loadCurriculum()
		if err != nil {
			return nil, nil, err
		}
		weakIDs := map[string]bool{}
		for _, s := range prof.Patterns {
			for _, w := range prof.Weak {
				if s.Name == w {
					weakIDs[s.ID] = true
				}
			}
		}
		boost := 125.0
		if kind == "coding-hard" {
			boost = 325
		}
		var cands, weakCands []*CurItem
		for i := range c.Items {
			it := &c.Items[i]
			st := prof.patternStat(it.Pattern)
			if it.Kind != "problem" || pr.Items[it.ID].Done || st == nil || !st.Unlocked {
				continue
			}
			if d := it.Rating - (st.Rating + boost); d > -175 && d < 175 {
				cands = append(cands, it)
				if weakIDs[it.Pattern] {
					weakCands = append(weakCands, it)
				}
			}
		}
		pool := cands
		if len(weakCands) > 0 && p.rng.Intn(3) > 0 { // two times in three, aim at a weak pattern
			pool = weakCands
			tuned = append(tuned, "Problem picked from a weak pattern: "+p.patternName(weakCands[0].Pattern))
		}
		if len(pool) == 0 {
			if it := stretchProblem(c, pr, p.rng.Int63()); it != nil {
				pool = []*CurItem{it}
			} else {
				return nil, nil, fmt.Errorf("solve a few problems first so I can pick one at your level")
			}
		}
		it := pool[p.rng.Intn(len(pool))]
		return codingRound(it, p.packs.Problems[it.ID], lang, minutes), tuned, nil
	case "design", "design-frontend", "design-api", "lld", "design-web":
		track := map[string]string{"design": "backend", "design-frontend": "frontend", "design-api": "api", "lld": "lld", "design-web": "web"}[kind]
		var fresh, retake []Design
		for _, d := range p.packs.Designs {
			if id != "" && strings.EqualFold(d.ID, id) {
				return designRound(d, minutes), nil, nil
			}
			if d.Track != track || d.Level > maxDesignLevel() || passed[d.ID] {
				continue
			}
			if attempted[d.ID] {
				retake = append(retake, d)
			} else {
				fresh = append(fresh, d)
			}
		}
		pool := fresh
		if len(retake) > 0 && (len(fresh) == 0 || p.rng.Intn(3) == 0) {
			pool = retake
			tuned = append(tuned, "A design you haven't passed yet: retake")
		}
		if len(pool) == 0 {
			return nil, nil, fmt.Errorf("nothing left at your level in this track; pick one by id")
		}
		return designRound(pool[p.rng.Intn(len(pool))], minutes), tuned, nil
	case "behavioral", "screen-se", "screen-backend", "screen-ios", "screen-frontend", "hm-se", "hm-backend", "hm-ios", "hm-frontend",
		"knowledge-backend", "knowledge-ios", "knowledge-frontend", "se-technical", "se-objections":
		return p.roleRound(kind, minutes)
	case "se-discovery", "se-demo":
		pool := p.packs.Scenario(strings.TrimPrefix(kind, "se-"), id)
		if len(pool) == 0 {
			return nil, nil, fmt.Errorf("no %s scenario %q", kind, id)
		}
		var fresh []Scenario
		for _, sc := range pool {
			if !passed[sc.ID] {
				fresh = append(fresh, sc)
			}
		}
		if len(fresh) > 0 && id == "" {
			pool = fresh
		}
		sc := pool[p.rng.Intn(len(pool))]
		if kind == "se-demo" {
			return demoRound(sc, minutes), nil, nil
		}
		return discoveryRound(sc, minutes), nil, nil
	case "fe-ui":
		var pool []Question
		for _, q := range p.packs.Questions {
			if q.Section == "ui-coding" && (id == "" || strings.EqualFold(q.ID, id)) && (id != "" || !passed["UI-"+q.ID]) {
				pool = append(pool, q)
			}
		}
		if len(pool) == 0 {
			return nil, nil, fmt.Errorf("no UI coding task left; pick one by id")
		}
		return uiRound(pool[p.rng.Intn(len(pool))], minutes), nil, nil
	case "behavioral-classic":
		var qs []Behavioral
		seen := map[string]bool{}
		for _, i := range p.rng.Perm(len(p.packs.Behavioral)) {
			q := p.packs.Behavioral[i]
			if !seen[q.Competency] && len(qs) < 3 {
				seen[q.Competency] = true
				qs = append(qs, q)
			}
		}
		return behavioralRound(qs, minutes), nil, nil
	case "domain-backend", "domain-ios", "domain-api":
		track := strings.TrimPrefix(kind, "domain-")
		var qs []DomainQ
		for _, i := range p.rng.Perm(len(p.packs.Domain)) {
			if p.packs.Domain[i].Track == track && len(qs) < 5 {
				qs = append(qs, p.packs.Domain[i])
			}
		}
		return domainRound(track, qs, minutes), nil, nil
	case "ai-assisted", "debug", "ios-build":
		want := map[string]string{"ai-assisted": "ai-assisted", "debug": "debug", "ios-build": "frontend-build"}[kind]
		var pool []Practical
		for _, x := range p.packs.Practical {
			if x.Kind == want && (id == "" || strings.EqualFold(x.ID, id)) && (id != "" || !passed[x.ID]) {
				pool = append(pool, x)
			}
		}
		if len(pool) == 0 {
			return nil, nil, fmt.Errorf("you've passed every %s task; pick one by id to repeat it", kind)
		}
		return practicalRound(pool[p.rng.Intn(len(pool))], minutes), nil, nil
	}
	return nil, nil, fmt.Errorf("unknown round %q", kind)
}

func (prof *Profile) patternStat(id string) *PatternStat {
	for i := range prof.Patterns {
		if prof.Patterns[i].ID == id {
			return &prof.Patterns[i]
		}
	}
	return nil
}

func attemptedIDs(root string) map[string]bool {
	out := map[string]bool{}
	for _, e := range activity.Load(root) {
		if e.Type == activity.InterviewEnd {
			out[e.ID] = true
		}
	}
	return out
}

func (p *Panel) beginRound(r *Round, tuned []string, prof *Profile) {
	if brief := prof.InterviewBrief(); brief != "" {
		r.Packet += "\n\n" + brief
		if len(prof.Needs) > 0 {
			tuned = append(tuned, "Probing your known weak spots: "+strings.Join(prof.Needs[:min(3, len(prof.Needs))], "; "))
		}
	}
	s := &Session{R: r, L: p.llm, Out: io.Discard, Now: time.Now}
	s.start = time.Now()
	s.Msgs = []Message{{Role: "system", Content: systemPrompt(r)}}
	loop, idx, results, passes, noHires := (*Loop)(nil), 0, []string(nil), 0, 0
	if p.iv != nil && p.iv.loop != nil && !p.iv.done {
		loop, idx, results, passes, noHires = p.iv.loop, p.iv.loopIdx, p.iv.results, p.iv.passes, p.iv.noHires
	}
	p.iv = &interview{sess: s, lastCode: map[string]string{}, tuned: tuned, loop: loop, loopIdx: idx, results: results, passes: passes, noHires: noHires}
}

func (p *Panel) startInterview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind    string `json:"kind"`
		ID      string `json:"id"`
		Lang    string `json:"lang"`
		Minutes int    `json:"minutes"`
		Loop    string `json:"loop"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Lang != "swift" {
		req.Lang = "go"
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	prof := buildProfile(p.root, p.cur, time.Now())
	if req.Loop != "" {
		var loop *Loop
		for i := range p.packs.Loops {
			if p.packs.Loops[i].ID == req.Loop {
				loop = &p.packs.Loops[i]
			}
		}
		if loop == nil {
			http.Error(w, "unknown loop", 400)
			return
		}
		p.iv = &interview{loop: loop}
		req.Kind = loop.Rounds[0]
	} else {
		p.iv = nil
	}
	round, tuned, err := p.chooseRound(req.Kind, req.ID, req.Lang, req.Minutes, prof)
	if err != nil {
		http.Error(w, err.Error(), 409)
		return
	}
	p.beginRound(round, tuned, prof)
	writeJSONResp(w, map[string]any{"title": round.Title, "brief": round.Brief, "tuned": p.iv.tuned})
}

// newestCompanyFile is the file under company/ you saved most recently since the round began.
func newestCompanyFile(root string, since time.Time) (string, string) {
	var best string
	var when time.Time
	_ = filepath.WalkDir(filepath.Join(root, "company"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if d != nil && d.IsDir() && (d.Name() == ".build" || d.Name() == ".swiftpm") {
				return filepath.SkipDir
			}
			return nil
		}
		if ext := filepath.Ext(path); ext != ".go" && ext != ".swift" {
			return nil
		}
		info, err := d.Info()
		if err == nil && info.ModTime().After(since) && info.ModTime().After(when) {
			best, when = path, info.ModTime()
		}
		return nil
	})
	if best == "" {
		return "", ""
	}
	b, _ := os.ReadFile(best)
	rel, _ := filepath.Rel(root, best)
	return rel, string(b)
}

func (p *Panel) interviewRun(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	iv := p.iv
	p.mu.Unlock()
	if iv == nil {
		http.Error(w, "no interview running", 409)
		return
	}
	cur, _ := os.Getwd()
	_ = os.Chdir(p.root)
	msg := iv.sess.runTests("")
	_ = os.Chdir(cur)
	iv.pendingRun = msg
	writeJSONResp(w, map[string]string{"output": msg})
}

func (p *Panel) sayInterview(w http.ResponseWriter, req sayReq) {
	p.mu.Lock()
	iv := p.iv
	p.mu.Unlock()
	if iv == nil {
		http.Error(w, "start an interview first", 409)
		return
	}
	send := sseSender(w)
	s := iv.sess
	if req.Kind == "end" {
		p.endInterview(iv, send)
		return
	}
	text, shown := req.Text, req.Text
	switch req.Kind {
	case "start":
		text, shown = "(The candidate has joined the call. Begin the interview.)", ""
	case "hint":
		s.Hints++
		activity.Add(p.root, activity.Event{Type: activity.Hint, ID: s.R.ID, Detail: "interview"})
		text, shown = "I'm stuck. Can I get a hint?", "Can I get a hint?"
	case "run-result":
		text, shown = "I ran the tests.", ""
	}
	// Attach fresh code: your open problem for coding rounds, the company file you saved for practical rounds.
	switch s.R.Kind {
	case "coding":
		if info, err := p.problem(); err == nil && s.R.Problem != nil && info.Current.Number == s.R.Problem.Number && info.Code != iv.lastCode[info.Current.File] {
			iv.lastCode[info.Current.File] = info.Code
			s.CodeShares++
			text = fmt.Sprintf("[CODE %s]\n```%s\n%s\n```\n%s", info.Current.File, info.Current.Lang, truncate(info.Code, 12000), text)
		}
		if s.R.Problem != nil {
			if lr := p.lastRun(s.R.Problem.Number); lr != nil && lr.At.After(iv.lastRunAt) && lr.At.After(s.start) {
				iv.lastRunAt = lr.At
				s.TestRuns++
				if lr.Passed {
					s.TestPasses++
				}
				if lr.Mode == "submit" {
					s.Submission = map[bool]string{true: "accepted", false: "wrong"}[lr.Passed]
				}
				text = fmt.Sprintf("[TEST OUTPUT %s: %s]\n%s\n%s", lr.Mode, lr.Status, truncate(lr.Output, 3000), text)
			}
		}
	case "ai-assisted", "debug", "frontend-build":
		if path, code := newestCompanyFile(p.root, s.start); path != "" && code != iv.lastCode[path] {
			iv.lastCode[path] = code
			s.CodeShares++
			text = fmt.Sprintf("[CODE %s]\n```\n%s\n```\n%s", path, truncate(code, 12000), text)
		}
	}
	if iv.pendingRun != "" {
		text = iv.pendingRun + "\n" + text
		iv.pendingRun = ""
	}
	if shown != "" {
		iv.visible = append(iv.visible, chatLine{"you", shown})
	}
	reply, err := ask(s, s.stamp()+" "+text, send)
	if err != nil {
		send("error", err.Error())
		return
	}
	s.noteTags(reply)
	iv.visible = append(iv.visible, chatLine{"interviewer", stripTags(reply)})
	if strings.Contains(reply, doneToken) {
		send("text", "\n\n(The interviewer ended the call. Press “End & grade”.)")
	}
	send("done", "")
}

func (p *Panel) endInterview(iv *interview, send func(string, string)) {
	s := iv.sess
	if iv.done {
		send("text", "This round is already graded.")
		send("done", "")
		return
	}
	s.EndReason, s.Elapsed = "candidate", time.Since(s.start)
	if s.Submission == "" {
		s.Submission = "none"
		if s.R.Kind != "coding" {
			s.Submission = "n/a"
		}
	}
	iv.done = true
	send("text", "Grading (the bar raiser is reading the transcript)...\n\n")
	cur, _ := os.Getwd()
	_ = os.Chdir(p.root)
	rec, md, v := gradeSession(s)
	path := saveRecord(s, rec, md)
	if s.R.Kind == "coding" {
		if out, err := p.runCmd("log", s.R.ID, map[string]string{"Strong Hire": "clean", "Hire": "clean", "Lean Hire": "ok",
			"Lean No Hire": "hint", "No Hire": "fail"}[v.Label], "-l", s.R.Lang, "-m", fmt.Sprint(int(s.Elapsed.Minutes()))); err == nil {
			md += "\n" + strings.TrimSpace(out)
		}
	} else if s.R.Kind == "design" && v.Pass {
		_, _ = p.runCmd("log", s.R.ID, "done")
	}
	_ = os.Chdir(cur)
	send("text", md+"\nSaved "+path)
	iv.visible = append(iv.visible, chatLine{"system", md})

	if iv.loop != nil {
		iv.results = append(iv.results, fmt.Sprintf("%s (%s): %s", s.R.Title, s.R.ID, v.Label))
		if v.Pass {
			iv.passes++
		}
		if v.Label == "No Hire" {
			iv.noHires++
		}
		if iv.loopIdx+1 < len(iv.loop.Rounds) {
			p.mu.Lock()
			prof := buildProfile(p.root, p.cur, time.Now())
			next := iv.loop.Rounds[iv.loopIdx+1]
			round, tuned, err := p.chooseRound(next, "", s.R.Lang, 0, prof)
			if err == nil {
				iv.done = false
				iv.loopIdx++
				p.beginRound(round, tuned, prof)
				p.iv.loopIdx = iv.loopIdx
				p.iv.visible = append(p.iv.visible, chatLine{"system", fmt.Sprintf("Round %d result: **%s**. Full report: %s", iv.loopIdx, v.Label, path)})
				send("text", fmt.Sprintf("\n\n— Take a 5-minute break. Next: round %d of %d, %s. Press “Start round” when ready.", iv.loopIdx+1, len(iv.loop.Rounds), round.Title))
			}
			p.mu.Unlock()
		} else {
			decision := fmt.Sprintf("NO OFFER. %d of %d rounds passed; one No Hire or two misses usually ends a loop.", iv.passes, len(iv.results))
			if iv.noHires == 0 && iv.passes >= len(iv.results)-1 && iv.passes >= 2 {
				decision = "OFFER. The committee will still ask about your weakest round; fix it anyway."
			}
			summary := "\n\n## Hiring committee\n- " + strings.Join(iv.results, "\n- ") + "\n\n**Decision: " + decision + "**"
			send("text", summary)
			iv.visible = append(iv.visible, chatLine{"system", summary})
			activity.Add(p.root, activity.Event{Type: activity.InterviewEnd, ID: iv.loop.ID, Kind: "loop", Outcome: strings.SplitN(decision, ".", 2)[0], Notes: iv.results, Detail: iv.loop.Name})
		}
	}
	send("done", "")
}
