package main

import (
	"bufio"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// readSSE collects the text events from a /api/say response.
func readSSE(t *testing.T, body string) string {
	t.Helper()
	var out strings.Builder
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		line := strings.TrimPrefix(sc.Text(), "data: ")
		if line == "" {
			continue
		}
		var ev map[string]string
		if json.Unmarshal([]byte(line), &ev) == nil && ev["kind"] == "text" {
			out.WriteString(ev["text"])
		}
	}
	return out.String()
}

func TestPanelFollowsYourCodeAndTalks(t *testing.T) {
	inTempRepo(t)
	root, _ := os.Getwd()
	srv := fakeModel(t, "{}")
	defer srv.Close()
	c, _, _ := loadCurriculum()
	packs, err := loadPacks()
	if err != nil {
		t.Fatal(err)
	}
	p := newPanel(root, &LLM{BaseURL: srv.URL, HTTP: srv.Client()}, packs, c)
	var coachCalls [][]string
	p.runCmd = func(args ...string) (string, error) { coachCalls = append(coachCalls, args); return "ok", nil }
	h := p.routes()

	// Before any solution file exists the panel says so.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/state", nil))
	if !strings.Contains(rec.Body.String(), "no solution file") {
		t.Fatalf("expected a hint to open a problem: %s", rec.Body)
	}

	// Save a leetgo-style solution: the panel should pick it up with its statement.
	dir := filepath.Join(root, "leetcode/go/0001.two-sum")
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "question.md"), []byte("Given an array..."), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "solution.go"), []byte("package main\nfunc twoSum(nums []int, target int) []int { return nil }\n"), 0o644)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/state", nil))
	var st struct {
		Problem struct {
			Item      CurItem `json:"item"`
			Statement string  `json:"statement"`
			Video     string  `json:"video"`
		} `json:"problem"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &st)
	if st.Problem.Item.Number != 1 || st.Problem.Statement == "" || !strings.Contains(st.Problem.Video, "youtube") {
		t.Fatalf("panel didn't detect the problem: %s", rec.Body)
	}

	// Talking streams a reply, and the model receives the current code.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/say", strings.NewReader(`{"text":"I think a hash map works","kind":"say","mode":"coach"}`)))
	if got := readSSE(t, rec.Body.String()); !strings.Contains(got, "time complexity") || strings.Contains(got, "<think>") {
		t.Fatalf("unexpected reply %q", got)
	}
	cv := p.conv["leetgo/1/go/false"]
	if cv == nil || !strings.Contains(cv.sess.Msgs[1].Content, "[CODE") || cv.sess.CodeShares != 1 {
		t.Fatalf("code wasn't attached to the conversation")
	}

	// Resources and the hint ladder.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/say", strings.NewReader(`{"kind":"resources","mode":"coach"}`)))
	if got := readSSE(t, rec.Body.String()); !strings.Contains(got, "techinterviewhandbook.org/algorithms/") {
		t.Fatalf("resources missing reading: %q", got)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/say", strings.NewReader(`{"kind":"hint","mode":"coach"}`)))
	if cv.sess.Hints != 1 || !strings.Contains(cv.sess.Msgs[len(cv.sess.Msgs)-2].Content, "hint level 1") {
		t.Fatal("hint ladder not applied")
	}

	// A submit verdict reaches the model, and finishing writes a debrief and logs to the coach.
	b, _ := json.Marshal(map[string]any{"verdict": map[string]any{"mode": "submit", "status": "Accepted", "passed": true, "output": "Accepted", "at": time.Now()},
		"problem": map[string]any{"number": 1, "lang": "go", "source": "leetgo"}})
	_ = os.MkdirAll(filepath.Join(root, "progress"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "progress/last_run.json"), b, 0o644)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/say", strings.NewReader(`{"kind":"end","mode":"coach"}`)))
	got := readSSE(t, rec.Body.String())
	if !strings.Contains(got, "Debrief") || len(coachCalls) == 0 || coachCalls[0][0] != "log" {
		t.Fatalf("debrief/log missing: %q %v", got, coachCalls)
	}
	if cv.sess.Submission != "accepted" {
		t.Fatalf("submission verdict not picked up: %q", cv.sess.Submission)
	}

	// The page itself is served.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(rec.Body.String(), "webkitSpeechRecognition") {
		t.Fatal("panel page not served")
	}
}

func TestSimilarIntentFromSpeech(t *testing.T) {
	for s, want := range map[string]bool{
		"can you give me a similar problem": true, "I want another one like this": true,
		"is a hash map similar to a set": false, "this problem is hard": false,
	} {
		if similarIntent.MatchString(s) != want {
			t.Errorf("%q: want %v", s, want)
		}
	}
}
