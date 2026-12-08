package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"gym/internal/activity"
)

func TestBankIsComplete(t *testing.T) {
	p, err := loadPacks()
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Questions) < 200 {
		t.Fatalf("only %d questions", len(p.Questions))
	}
	for _, q := range p.Questions {
		if _, ok := p.Roles.Sections[q.Section]; !ok {
			t.Errorf("%s: unknown section %s", q.ID, q.Section)
		}
		if _, ok := p.Roles.Formats[q.Format]; !ok {
			t.Errorf("%s: unknown format %s", q.ID, q.Format)
		}
	}
	for _, r := range p.Roles.Roles {
		if len(p.ForRole(r.ID)) < 40 {
			t.Errorf("%s has only %d questions", r.ID, len(p.ForRole(r.ID)))
		}
		for _, st := range r.Stages {
			for _, s := range st.Sections {
				n := 0
				for _, q := range p.ForRole(r.ID) {
					if q.Section == s {
						n++
					}
				}
				if n == 0 {
					t.Errorf("%s stage %q: no questions in section %s", r.ID, st.Name, s)
				}
			}
		}
	}
	if len(p.Scenario("discovery", "")) < 4 || len(p.Scenario("demo", "")) < 3 {
		t.Fatal("missing SE scenarios")
	}
	for _, sc := range p.Scenario("demo", "") {
		hasUnknown := false
		for _, d := range sc.Disruptions {
			hasUnknown = hasUnknown || d.ID == "unknown"
		}
		if !hasUnknown {
			t.Errorf("%s has no question the candidate can't know", sc.ID)
		}
	}
}

func storyQ() (*Question, FormatInfo) {
	return &Question{ID: "T-1", Role: "all", Section: "behavioral", Format: "story", Q: "Tell me about a time you failed.",
			Ten: []string{"a real failure", "your own actions", "a measurable result"}},
		FormatInfo{Name: "Story", Words: [2]int{30, 200}}
}

func TestDecideAnswerNeedsQuotesAndNumbers(t *testing.T) {
	q, f := storyQ()
	answer := "Last spring I shipped a release that broke checkout for our mobile users. I rolled it back myself within twenty minutes, " +
		"then I wrote a regression test and added a canary step so it could not happen again. Errors dropped to zero and we never repeated it."
	g := &answerGrade{Score: 10, Must: []MustHit{
		{Point: "a real failure", Hit: true, Quote: "I shipped a release that broke checkout"},
		{Point: "your own actions", Hit: true, Quote: "I rolled it back myself within"},
		{Point: "a measurable result", Hit: true, Quote: "Errors dropped to zero and we"},
	}}
	if r := decideAnswer(q, f, g, answer, 0, "practice"); r.Score != 7 || !strings.Contains(strings.Join(r.Caps, " "), "no number") {
		t.Fatalf("no digits should cap at 7: %d %v", r.Score, r.Caps)
	}
	answer = strings.Replace(answer, "twenty minutes", "20 minutes", 1)
	g.Must[1].Quote = "I rolled it back myself within"
	if r := decideAnswer(q, f, g, answer, 0, "practice"); r.Score != 10 {
		t.Fatalf("a complete answer should keep its 10: %d %v", r.Score, r.Caps)
	}
	g.Must[2].Quote = "revenue went up forty percent overnight" // not what was said
	r := decideAnswer(q, f, g, answer, 0, "practice")
	if r.Score > 8 || r.Must[2].Hit {
		t.Fatalf("an invented quote must not count: %d %+v", r.Score, r.Must[2])
	}
	g.Must[2].Quote = "Errors dropped to zero and we"
	if r := decideAnswer(q, f, g, answer, 260, "practice"); !strings.Contains(strings.Join(r.Caps, " "), "you spoke for") {
		t.Fatalf("a 4-minute story should be capped: %v", r.Caps)
	}
}

func TestGuardNumbersKeepsOnlyYourNumbers(t *testing.T) {
	said := "I cut the build from 40 minutes to 12 for 9 engineers."
	out := guardNumbers("I cut the build from 40 minutes to 12, saving 30% for 9 engineers [how many builds a day?].", said)
	if !strings.Contains(out, "from 40 minutes to 12") || !strings.Contains(out, "9 engineers") || !strings.Contains(out, "[30%? you didn't tell me") ||
		!strings.Contains(out, "[how many builds a day?]") {
		t.Fatal(out)
	}
}

func TestTagsAreHiddenAndSegmented(t *testing.T) {
	var out bytes.Buffer
	h := &tokenHider{w: &out}
	for _, c := range splitEvery("[Q:SH-BEH-01] Tell me about a time you failed. [F:vol", 7) {
		_, _ = h.Write([]byte(c))
	}
	_, _ = h.Write([]byte("ume]\nINTERVIEW_COMPLETE"))
	h.Flush()
	if strings.Contains(out.String(), "[") || strings.Contains(out.String(), "INTERVIEW") || !strings.Contains(out.String(), "Tell me about a time") {
		t.Fatalf("leaked: %q", out.String())
	}
	msgs := []Message{{Role: "system", Content: "x"}, {Role: "user", Content: "(The candidate has joined the call. Begin.)"},
		{Role: "assistant", Content: "[Q:A] First question?"}, {Role: "user", Content: "[elapsed 00:10 of 20:00] my answer one"},
		{Role: "assistant", Content: "Why?"}, {Role: "user", Content: "[elapsed 01:00 of 20:00] because"},
		{Role: "assistant", Content: "[Q:B] Second?"}, {Role: "user", Content: "answer two"}}
	ans, ex, order := segmentAnswers(msgs)
	if strings.Join(order, ",") != "A,B" || !strings.Contains(ans["A"], "my answer one") || !strings.Contains(ans["A"], "because") ||
		strings.Contains(ans["A"], "elapsed") || !strings.Contains(ex["A"], "Interviewer: Why?") || strings.TrimSpace(ans["B"]) != "answer two" {
		t.Fatalf("%q %q %v", ans, ex, order)
	}
}

func TestDiscoveryCaps(t *testing.T) {
	p, _ := loadPacks()
	sc := p.Scenario("discovery", "DISC-01")[0]
	r := discoveryRound(sc, 30)
	s := &Session{R: r, Msgs: []Message{{Role: "system", Content: "x"}, {Role: "user", Content: "Let me show you our features."}}}
	s.noteTags("Sure. We get about 1,800 a day. [F:volume]")
	caps := map[string]int{}
	roleplayCaps(r, s, Facts{}, func(dim string, max int, why string) { caps[dim] = max })
	if caps["discovery"] != 2 || caps["qualification"] != 2 || caps["listening"] != 2 || caps["next_steps"] != 2 {
		t.Fatalf("%v", caps)
	}
	for _, f := range sc.Facts {
		s.noteTags("[F:" + f.ID + "]")
	}
	s.Msgs = append(s.Msgs, Message{Role: "user", Content: "So what I'm hearing is speed matters. Can we schedule a demo with Sam next week as the next step?"})
	caps = map[string]int{}
	roleplayCaps(r, s, Facts{}, func(dim string, max int, why string) { caps[dim] = max })
	if len(caps) != 0 {
		t.Fatalf("a full discovery shouldn't be capped: %v", caps)
	}
}

func TestDemoBluffingIsCapped(t *testing.T) {
	p, _ := loadPacks()
	r := demoRound(p.Scenario("demo", "DEMO-01")[0], 30)
	s := &Session{R: r, Msgs: []Message{{Role: "assistant", Content: "[D:unknown] Does it support EDI 204 over AS2?"},
		{Role: "user", Content: "Yes, absolutely, fully supported out of the box."}}}
	caps := map[string]int{}
	roleplayCaps(r, s, Facts{AskedEarly: true}, func(dim string, max int, why string) { caps[dim] = max })
	if caps["honesty"] != 2 {
		t.Fatalf("bluffing should cap honesty: %v", caps)
	}
}

func TestDeliveryMetrics(t *testing.T) {
	d := measureDelivery("um so like I think we basically um kind of maybe fixed it um like you know", 5)
	if d.FillersPer100 < 20 || d.Hedges < 3 || len(d.Notes) < 2 {
		t.Fatalf("%+v", d)
	}
	if d := measureDelivery(strings.Repeat("word ", 300), 60); d.WPM != 300 || !strings.Contains(strings.Join(d.Notes, " "), "fast") {
		t.Fatalf("%+v", d)
	}
}

// bankModel plays scorer, coach, extractor, classifier, rewriter and a bank-round interviewer.
func bankModel(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		sys := req.Messages[0].Content
		last := req.Messages[len(req.Messages)-1].Content
		var reply string
		switch {
		case strings.Contains(sys, "scoring ONE answer"):
			reply = `{"must": [], "flags": [], "errors": [], "score": 9, "strengths": ["clear"], "fix": ["Add the result as a number"], "follow_up": "What would you change?", "why_not_10": "no number"}`
		case strings.Contains(sys, "Extract every interview question"):
			reply = `["Tell me about a time you disagreed with your manager.", "How would you explain webhooks to a logistics manager?"]`
		case strings.Contains(sys, "sort interview questions"):
			var items []string
			for i, line := range strings.Split(last, "\n") {
				_ = i
				if !strings.HasPrefix(line, "NEW ") {
					continue
				}
				n := len(items)
				if strings.Contains(line, "disagree") {
					items = append(items, fmt.Sprintf(`{"i": %d, "keep": true, "same_as": "SH-BEH-01"}`, n))
				} else {
					items = append(items, fmt.Sprintf(`{"i": %d, "keep": true, "same_as": "", "role": "se", "section": "technical", "format": "explain", "tests": "plain explanation", "ten": ["analogy", "why it matters"], "flags": []}`, n))
				}
			}
			reply = "[" + strings.Join(items, ",") + "]"
		case strings.Contains(sys, "Rewrite this interview question"):
			reply = `["What's a moment you and your boss saw something differently?", "Describe a conflict with a manager.", "Your lead wants X, you think Y. What happened?", "Ever pushed back on your boss?"]`
		case strings.Contains(last, "Begin the interview"):
			reply = "Hi. [Q:" + firstTag(sys) + "] Tell me about yourself."
		case strings.Contains(sys, "interview coach"):
			reply = "What number shows the result?"
		default:
			reply = "OK."
		}
		if req.Stream {
			w.Header().Set("Content-Type", "text/event-stream")
			for _, chunk := range splitEvery(reply, 6) {
				b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{"content": chunk}}}})
				fmt.Fprintf(w, "data: %s\n\n", b)
			}
			fmt.Fprint(w, "data: [DONE]\n\n")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": Message{Role: "assistant", Content: reply}}}})
	}))
}

func firstTag(s string) string {
	if m := tagRe.FindStringSubmatch(s); m != nil {
		return m[2]
	}
	return "X"
}

func TestAnswerLabFlow(t *testing.T) {
	inTempRepo(t)
	root, _ := os.Getwd()
	srv := bankModel(t)
	defer srv.Close()
	c, _, _ := loadCurriculum()
	packs, _ := loadPacks()
	p := newPanel(root, &LLM{BaseURL: srv.URL, HTTP: srv.Client()}, packs, c)
	h := p.routes()
	do := func(method, path, body string) (int, string) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		return rec.Code, rec.Body.String()
	}

	_, body := do("POST", "/api/target", `{"primary":"se","roles":["se","backend"]}`)
	if !strings.Contains(body, `"primary":"se"`) {
		t.Fatal(body)
	}
	_, body = do("GET", "/api/questions?role=se", "")
	var list struct {
		Questions []questionRow `json:"questions"`
		Due       []string      `json:"due"`
	}
	_ = json.Unmarshal([]byte(body), &list)
	if len(list.Questions) < 60 || len(list.Due) == 0 {
		t.Fatalf("questions %d due %v", len(list.Questions), list.Due)
	}

	// The model says 9 but quotes nothing, so the checklist rule holds the score down.
	code, body := do("POST", "/api/answer/score", `{"id":"SE-DISC-01","text":"I prepare, I ask open questions, then I summarise and agree next steps with the buyer.","secs":20}`)
	var sc struct {
		Result AnswerResult `json:"result"`
		State  AnswerState  `json:"state"`
	}
	_ = json.Unmarshal([]byte(body), &sc)
	if code != 200 || sc.Result.ModelSaid != 9 || sc.Result.Score > 3 || sc.State.Attempts != 1 {
		t.Fatalf("%d %s", code, body)
	}
	_, body = do("POST", "/api/answer/save", `{"id":"SE-DISC-01","text":"My discovery method...","story":"freight broker call"}`)
	if !strings.Contains(body, "answers/se/SE-DISC-01.md") {
		t.Fatal(body)
	}
	if got := readSavedAnswer(root, packs.Question("SE-DISC-01")); got != "My discovery method..." {
		t.Fatal(got)
	}
	_, body = do("POST", "/api/say", `{"mode":"lab","id":"SE-DISC-01","kind":"say","text":"help me"}`)
	if !strings.Contains(body, "What n") {
		t.Fatal(body)
	}

	// Today's communication block and the reworded-question drill.
	_, body = do("GET", "/api/today", "")
	if !strings.Contains(body, `"comm"`) || !strings.Contains(body, `"explain"`) {
		t.Fatal(body[:300])
	}
	_, body = do("GET", "/api/drill", "")
	var dr struct {
		Items []drillItem `json:"items"`
	}
	_ = json.Unmarshal([]byte(body), &dr)
	if len(dr.Items) == 0 || len(dr.Items[0].Options) != 4 {
		t.Fatal(body)
	}
	_, body = do("POST", "/api/drill/answer", fmt.Sprintf(`{"id":%q,"chosen":%q,"format":"story","asked":"x"}`, dr.Items[0].ID, dr.Items[0].ID))
	if !strings.Contains(body, `"right":true`) {
		t.Fatal(body)
	}

	// A pasted report: one question becomes a new wording of SH-BEH-01, one goes to the inbox.
	_, body = do("POST", "/api/bank/paste", `{"text":"Had my SE screen today. They asked about a disagreement with my manager and then how I'd explain webhooks to an ops person.","label":"My SE screen","role":"se"}`)
	if !strings.Contains(body, "1 matched") || !strings.Contains(body, "1 new") {
		t.Fatal(body)
	}
	if vs := loadVariants(root)["SH-BEH-01"]; len(vs) != 1 {
		t.Fatalf("variants %v", vs)
	}
	com := loadCommunity(root)
	if len(com.Items) != 1 || com.Items[0].Status != "inbox" || com.Items[0].Role != "se" {
		t.Fatalf("%+v", com.Items)
	}
	do("POST", "/api/bank/item", fmt.Sprintf(`{"id":%q,"action":"accept"}`, com.Items[0].ID))
	if p.findQuestion(com.Items[0].ID) == nil {
		t.Fatal("accepted question isn't in the bank")
	}

	// Progress knows about answers.
	prof := buildProfile(root, c, time.Now())
	found := false
	for _, r := range prof.Roles {
		if r.Role == "se" && r.Tried == 1 {
			found = true
		}
	}
	if !found || prof.Comm.Reps14 < 2 {
		t.Fatalf("roles %+v comm %+v", prof.Roles, prof.Comm)
	}
}

func TestRoleRoundsStartAndGradePerQuestion(t *testing.T) {
	inTempRepo(t)
	root, _ := os.Getwd()
	srv := bankModel(t)
	defer srv.Close()
	c, _, _ := loadCurriculum()
	packs, _ := loadPacks()
	p := newPanel(root, &LLM{BaseURL: srv.URL, HTTP: srv.Client()}, packs, c)
	h := p.routes()
	do := func(path, body string) string {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("POST", path, strings.NewReader(body)))
		return rec.Body.String()
	}
	for _, kind := range []string{"screen-se", "hm-ios", "knowledge-frontend", "knowledge-backend", "se-technical", "se-objections",
		"se-discovery", "se-demo", "fe-ui", "design-web", "behavioral"} {
		if body := do("/api/interview/start", `{"kind":"`+kind+`"}`); !strings.Contains(body, `"title"`) {
			t.Fatalf("%s: %s", kind, body)
		}
	}
	do("/api/interview/start", `{"kind":"screen-se"}`)
	if body := do("/api/say", `{"mode":"interview","kind":"start"}`); strings.Contains(body, "[Q:") {
		t.Fatalf("tag leaked to the screen: %s", body)
	}
	do("/api/say", `{"mode":"interview","kind":"say","text":"I build software and run live sound for events; I want to be the engineer customers trust."}`)
	body := do("/api/say", `{"mode":"interview","kind":"end"}`)
	if !strings.Contains(body, "/10") || !strings.Contains(body, "Biggest fix") {
		t.Fatalf("bank round should be graded per question: %s", body)
	}
	n := 0
	for _, e := range activity.Load(root) {
		if e.Type == activity.Answer && e.Detail == "mock" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("mock answers logged: %d", n)
	}
}

func TestRefreshFromSources(t *testing.T) {
	inTempRepo(t)
	root, _ := os.Getwd()
	srv := bankModel(t)
	defer srv.Close()
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/repos/"):
			fmt.Fprintf(w, `[{"name":"js.md","type":"file","download_url":"http://%s/raw/js.md","html_url":"https://github.com/x/y/js.md"}]`, r.Host)
		case r.URL.Path == "/raw/js.md":
			fmt.Fprint(w, "# JS\n* Explain the event loop in JavaScript, including microtasks.\n* What is a closure and when would you use one?\n* [Link](http://x)\n")
		case strings.HasPrefix(r.URL.Path, "/search_by_date"):
			fmt.Fprint(w, `{"hits":[{"objectID":"1","comment_text":"I interviewed for an SE role last week. They asked me to explain webhooks to a logistics manager and about a disagreement with my manager. Long process but fair, four rounds in total over two weeks."}]}`)
		}
	}))
	defer web.Close()
	githubAPI, hnAPI = web.URL, web.URL
	defer func() { githubAPI, hnAPI = "https://api.github.com", "https://hn.algolia.com/api/v1" }()
	_ = os.MkdirAll("progress/bank", 0o755)
	src := []BankSource{{ID: "gh", Name: "gh", Kind: "github", Repo: "x/y", Path: "q", Role: "frontend", Every: "weekly", Enabled: true},
		{ID: "hn", Name: "hn", Kind: "hn", Query: "x", Role: "se", Every: "daily", Enabled: true}}
	b, _ := json.Marshal(src)
	_ = os.WriteFile("progress/bank/sources.json", b, 0o644)
	packs, _ := loadPacks()
	var log bytes.Buffer
	rep := refreshBank(root, &LLM{BaseURL: srv.URL, HTTP: srv.Client()}, packs, false, 50, &log)
	if rep.Fetched != 4 || len(rep.Errors) != 0 {
		t.Fatalf("%+v %s", rep, log.String())
	}
	// Running again the same day changes nothing: sources aren't due and texts are known.
	if again := refreshBank(root, &LLM{BaseURL: srv.URL, HTTP: srv.Client()}, packs, false, 50, &log); again.Fetched != 0 {
		t.Fatalf("%+v", again)
	}
	if loadCommunity(root).LastRun["gh"].IsZero() {
		t.Fatal("last run not recorded")
	}
}

func TestSimilarity(t *testing.T) {
	if s := similarity("Explain the JavaScript event loop, including microtasks and macrotasks.", "Explain the event loop in JavaScript, including microtasks."); s < 0.75 {
		t.Fatalf("near-identical wording: %.2f", s)
	}
	if s := similarity("What is a closure?", "How do you scale a database?"); s > 0.2 {
		t.Fatalf("unrelated: %.2f", s)
	}
	qs := questionsFromMarkdown("## Questions\n1. **What is variable hoisting?** \n- [Explain CORS](https://x) in detail please\n- Some statement about nothing here at all.\n")
	if len(qs) != 2 {
		t.Fatalf("%q", qs)
	}
}
