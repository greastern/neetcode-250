package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeModel is an OpenAI-compatible server that plays interviewer, grader, debriefer and
// problem writer, so the whole flow can be tested without a real model.
func fakeModel(t *testing.T, grade string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		sys := req.Messages[0].Content
		last := req.Messages[len(req.Messages)-1].Content
		var reply string
		switch {
		case strings.Contains(sys, "bar raiser"):
			reply = "<think>let me judge</think>```json\n" + grade + "\n```"
		case strings.Contains(sys, "writing the debrief"):
			reply = `{"solved": true, "optimal": false, "their_complexity": "O(n^2) time, O(1) space", "best_complexity": "O(n) time, O(n) space", "explanation": "Use a map.", "why_complexity": "One pass.", "mistakes": ["brute force"], "remember": "pairs -> map"}`
		case strings.Contains(last, "weekly review"):
			reply = `{"summary": "Steady.", "wins": ["7-day streak"], "problems": ["Sliding window boundaries"], "focus_patterns": ["sliding-window", "made-up"], "redo": [3, 424], "drills": ["Re-solve 3 daily"], "pace": "on track"}`
		case strings.Contains(last, "original coding interview problem"):
			reply = variantJSON
		case strings.Contains(last, "I'm done"):
			reply = "Thanks for your time.\nINTERVIEW_COMPLETE"
		default:
			reply = "<think>hmm</think>OK. What is the time complexity?"
		}
		if req.Stream {
			w.Header().Set("Content-Type", "text/event-stream")
			for _, chunk := range splitEvery(reply, 5) {
				b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{"content": chunk}}}})
				fmt.Fprintf(w, "data: %s\n\n", b)
			}
			fmt.Fprint(w, "data: [DONE]\n\n")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": Message{Role: "assistant", Content: reply}}}})
	}))
}

func splitEvery(s string, n int) []string {
	var out []string
	for len(s) > n {
		out = append(out, s[:n])
		s = s[n:]
	}
	return append(out, s)
}

var variantJSON = func() string {
	b, _ := json.Marshal(map[string]string{
		"title": "Paired Pallets", "statement": "Find two pallet ids whose weights sum to target.", "examples": "w=[1,2], t=3 -> [0,1]",
		"twist":       "weights arrive as kilograms",
		"solution_go": "package PKG\n\n// Pair returns indexes of two weights summing to target.\nfunc Pair(w []int, target int) []int {\n\tseen := map[int]int{}\n\tfor i, x := range w {\n\t\tif j, ok := seen[target-x]; ok {\n\t\t\treturn []int{j, i}\n\t\t}\n\t\tseen[x] = i\n\t}\n\treturn nil\n}\n",
		"stub_go":     "package PKG\n\n// Pair returns indexes of two weights summing to target.\nfunc Pair(w []int, target int) []int {\n\t// TODO\n\treturn nil\n}\n",
		"tests_go":    "package PKG\n\nimport (\n\t\"reflect\"\n\t\"testing\"\n)\n\nfunc TestPair(t *testing.T) {\n\tif got := Pair([]int{1, 2}, 3); !reflect.DeepEqual(got, []int{0, 1}) {\n\t\tt.Fatal(got)\n\t}\n}\n",
	})
	return strings.ReplaceAll(string(b), "PKG", "v1_1")
}()

func inTempRepo(t *testing.T) {
	t.Helper()
	wd, _ := os.Getwd()
	dir := t.TempDir()
	cur, err := os.ReadFile(filepath.Join(wd, "..", "curriculum", "curriculum.json"))
	if err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Join(dir, "curriculum"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "curriculum", "curriculum.json"), cur, 0o644)
	if plan, err := os.ReadFile(filepath.Join(wd, "..", "curriculum", "plan.json")); err == nil {
		_ = os.WriteFile(filepath.Join(dir, "curriculum", "plan.json"), plan, 0o644)
	}
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module tmp\n\ngo 1.22\n"), 0o644)
	_ = os.Chdir(dir)
	t.Cleanup(func() { _ = os.Chdir(wd) })
}

func TestQuoted(t *testing.T) {
	said := "I think we should use a hash map because lookups are constant time."
	if !quoted("we should use a hash map", said) {
		t.Fatal("exact quote should match")
	}
	if quoted("the candidate clearly understood hashing", said) {
		t.Fatal("paraphrase must not count as a quote")
	}
}

func TestDecideCapsGenerousGrader(t *testing.T) {
	r := &Round{Kind: "coding", Dims: dims("problem_solving", "coding", "verification", "communication")}
	g := &Grade{Scores: map[string]DimScore{
		"problem_solving": {Score: 4, Evidence: "use a hash map because lookups are constant"},
		"coding":          {Score: 4, Evidence: "made up words that were never said at all"},
		"verification":    {Score: 4, Evidence: "use a hash map because lookups are constant"},
		"communication":   {Score: 4, Evidence: "use a hash map because lookups are constant"},
	}}
	said := strings.Repeat("I think we should use a hash map because lookups are constant time O(n). ", 20)
	f := Facts{Hints: 2, Submission: "wrong", CodeShares: 1, TestRuns: 1, LimitMin: 45, StatedComplex: true, AskedEarly: true, CandidateChars: len(said)}
	v := decide(r, g, f, said)
	if v.Pass || v.Final["problem_solving"] != 2 || v.Final["coding"] != 2 {
		t.Fatalf("a wrong submission with 2 hints must fail: %+v", v)
	}
	f = Facts{Submission: "accepted", CodeShares: 1, TestRuns: 1, LimitMin: 45, StatedComplex: true, AskedEarly: true, CandidateChars: len(said)}
	g.Scores["coding"] = DimScore{Score: 3, Evidence: "use a hash map because lookups are constant"}
	if v := decide(r, g, f, said); !v.Pass || v.Label != "Strong Hire" {
		t.Fatalf("clean accepted run should pass: %+v", v)
	}
}

func TestThinkFilterStreaming(t *testing.T) {
	var b strings.Builder
	f := &thinkFilter{w: &b}
	for _, c := range splitEvery("Hello <think>secret plan</think>world<thi", 3) {
		f.Write(c)
	}
	f.Write("nk>x</think>!")
	f.Flush()
	if b.String() != "Hello world!" {
		t.Fatalf("got %q", b.String())
	}
}

func TestCodingInterviewEndToEnd(t *testing.T) {
	inTempRepo(t)
	said := "I would scan once with a hash map from value to index"
	grade := fmt.Sprintf(`{"scores": {"problem_solving": {"score": 4, "evidence": %q, "reason": "r"},
	 "coding": {"score": 4, "evidence": %q, "reason": "r"}, "verification": {"score": 4, "evidence": %q, "reason": "r"},
	 "communication": {"score": 4, "evidence": %q, "reason": "r"}}, "correctness": "unclear",
	 "flaws": ["a", "b", "c"], "what_a_strong_candidate_would_have_done": "x", "drills": ["d"]}`, said, said, said, said)
	srv := fakeModel(t, grade)
	defer srv.Close()
	c, _, err := loadCurriculum()
	if err != nil {
		t.Fatal(err)
	}
	r := codingRound(findProblem(c, 1), ProblemRubric{Insight: "map"}, "go", 30)
	input := "what are the constraints? can values repeat?\n" + said + ". Time is O(n) and space O(n).\n/hint\n/end\na\n4\nr\n"
	var out strings.Builder
	clock := time.Unix(0, 0)
	s := &Session{R: r, L: &LLM{BaseURL: srv.URL, Model: "fake", HTTP: srv.Client()}, In: bufio.NewReader(strings.NewReader(input)),
		Out: &out, Now: func() time.Time { clock = clock.Add(time.Minute); return clock }}
	ok, err := s.Run()
	if err != nil || !ok {
		t.Fatalf("run: %v %v", ok, err)
	}
	if strings.Contains(out.String(), "hmm") || strings.Contains(out.String(), "INTERVIEW_COMPLETE") || strings.Contains(out.String(), "<think>") {
		t.Fatalf("hidden text leaked to the candidate:\n%s", out.String())
	}
	rec, err := finish(s)
	if err != nil {
		t.Fatal(err)
	}
	// No code shared -> coding capped at 1 -> No Hire despite the grader's 4s.
	if rec.Pass || rec.Final["coding"] != 1 || rec.Final["problem_solving"] != 3 {
		t.Fatalf("caps not applied: %+v %v", rec.Final, rec.Caps)
	}
	files, _ := filepath.Glob("interviews/data/*.json")
	if len(files) != 1 || rec.Realism != 4 || rec.GradeCheck != "right" {
		t.Fatalf("record not saved/rated: %v %+v", files, rec)
	}
	if err := export(io.Discard); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile("interviews/train/interviewer_sft/train.jsonl")
	if !strings.Contains(string(b), `"messages"`) {
		t.Fatalf("sft export empty: %s", b)
	}
}

func TestTutorDebrief(t *testing.T) {
	inTempRepo(t)
	srv := fakeModel(t, "{}")
	defer srv.Close()
	c, _, _ := loadCurriculum()
	it := findProblem(c, 1)
	var out strings.Builder
	s := &Session{R: tutorRound(it, ProblemRubric{Insight: "map", Time: "O(n)"}, "go", 0), L: &LLM{BaseURL: srv.URL, HTTP: srv.Client()},
		In: bufio.NewReader(strings.NewReader("brute force with two loops\n/end\na\n")), Out: &out}
	if ok, err := s.Run(); !ok || err != nil {
		t.Fatal(err)
	}
	finishTutor(s, nil, c)
	if !strings.Contains(out.String(), "isn't optimal") || !strings.Contains(out.String(), "youtube.com") {
		t.Fatalf("debrief should flag brute force and suggest a video:\n%s", out.String())
	}
	if !strings.Contains(systemPrompt(s.R), "hint level") {
		t.Fatal("tutor prompt missing hint ladder")
	}
}

func TestSimilarValidatesReference(t *testing.T) {
	inTempRepo(t)
	srv := fakeModel(t, "{}")
	defer srv.Close()
	c, _, _ := loadCurriculum()
	if err := generateVariant(&LLM{BaseURL: srv.URL, HTTP: srv.Client()}, findProblem(c, 1), ProblemRubric{}, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"README.md", "solution.go", "solution_test.go", "_answer/solution.go"} {
		if _, err := os.Stat(filepath.Join("go/problems/variants/v1_1", f)); err != nil {
			t.Fatalf("missing %s", f)
		}
	}
	stub, _ := os.ReadFile("go/problems/variants/v1_1/solution.go")
	if !strings.Contains(string(stub), "TODO") {
		t.Fatal("learner should get the blank version")
	}
}
