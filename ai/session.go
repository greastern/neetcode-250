package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const doneToken = "INTERVIEW_COMPLETE"

// Session runs one interview in the terminal.
type Session struct {
	R   *Round
	L   *LLM
	In  *bufio.Reader
	Out io.Writer
	Now func() time.Time

	start      time.Time
	Msgs       []Message
	Hints      int
	TestRuns   int
	TestPasses int
	CodeShares int
	Submission string // accepted | wrong | tle | none | n/a
	EndReason  string // interviewer | candidate | time | aborted
	Elapsed    time.Duration
	Found      map[string]bool // role-play facts the candidate uncovered
	Disrupted  []string        // demo disruptions the interviewer raised
}

func (s *Session) elapsed() time.Duration { return s.Now().Sub(s.start) }

func clock(d time.Duration) string {
	d = d.Round(time.Second)
	return fmt.Sprintf("%02d:%02d", int(d.Minutes()), int(d.Seconds())%60)
}

func (s *Session) stamp() string {
	return fmt.Sprintf("[elapsed %s of %s]", clock(s.elapsed()), clock(time.Duration(s.R.Minutes)*time.Minute))
}

// say sends a candidate message and prints the interviewer's reply. It reports whether
// the interviewer ended the interview.
func (s *Session) say(text string) (bool, error) {
	limit := time.Duration(s.R.Minutes) * time.Minute
	note := ""
	if s.elapsed() >= limit {
		note = " [time is up: close the interview now]"
	}
	s.Msgs = append(s.Msgs, Message{Role: "user", Content: s.stamp() + note + " " + text})
	fmt.Fprint(s.Out, "\ninterviewer> ")
	hider := &tokenHider{w: s.Out}
	reply, err := s.L.Chat(s.Msgs, s.L.Temperature, 400, hider)
	hider.Flush()
	if err != nil {
		s.Msgs = s.Msgs[:len(s.Msgs)-1]
		return false, err
	}
	fmt.Fprintln(s.Out)
	s.Msgs = append(s.Msgs, Message{Role: "assistant", Content: reply})
	s.noteTags(reply)
	return strings.Contains(reply, doneToken), nil
}

// tokenHider keeps the end-of-interview token off the screen, even when it arrives split
// across streamed chunks.
type tokenHider struct {
	w   io.Writer
	buf string
}

func (t *tokenHider) Write(p []byte) (int, error) {
	t.buf = tagRe.ReplaceAllString(strings.ReplaceAll(t.buf+string(p), doneToken, ""), "")
	hold := 0
	for k := 1; k < len(doneToken) && k <= len(t.buf); k++ {
		if strings.HasSuffix(t.buf, doneToken[:k]) {
			hold = k
		}
	}
	// A tag like [Q:SE-DISC-01] may be split across chunks: hold back an unclosed "[".
	if i := strings.LastIndex(t.buf, "["); i >= 0 && !strings.Contains(t.buf[i:], "]") && len(t.buf)-i <= 40 {
		hold = max(hold, len(t.buf)-i)
	}
	_, err := io.WriteString(t.w, t.buf[:len(t.buf)-hold])
	t.buf = t.buf[len(t.buf)-hold:]
	return len(p), err
}

func (t *tokenHider) Flush() {
	_, _ = io.WriteString(t.w, t.buf)
	t.buf = ""
}

func (s *Session) readInput() (string, bool) {
	fmt.Fprint(s.Out, "\nyou> ")
	var lines []string
	for {
		line, err := s.In.ReadString('\n')
		line = strings.TrimRight(line, "\r\n")
		if strings.HasSuffix(line, `\`) { // continue on the next line
			lines = append(lines, strings.TrimSuffix(line, `\`))
			if err != nil {
				return strings.Join(lines, "\n"), false
			}
			continue
		}
		lines = append(lines, line)
		return strings.TrimSpace(strings.Join(lines, "\n")), err == nil
	}
}

const help = `Commands:  /code [path]  share your code   /run [cmd]  run the tests   /hint  ask for a hint
           /time  time left   /end  you're finished   /quit  abandon (no grade)
End a line with \ to keep typing on the next line. Talk like you would out loud.`

// Run conducts the interview. It returns false if the candidate abandoned it.
func (s *Session) Run() (bool, error) {
	if s.Now == nil {
		s.Now = time.Now
	}
	fmt.Fprintf(s.Out, "\n══════════════════════════════════════════════════════\n%s\n══════════════════════════════════════════════════════\n%s\n", s.R.Brief, help)
	s.start = s.Now()
	s.Msgs = []Message{{Role: "system", Content: systemPrompt(s.R)}}
	done, err := s.say("(The candidate has joined the call. Begin the interview.)")
	if err != nil {
		return false, err
	}
	for !done {
		text, ok := s.readInput()
		if !ok && text == "" {
			s.EndReason = "candidate"
			break
		}
		switch {
		case text == "":
			continue
		case text == "/quit":
			s.EndReason = "aborted"
			return false, nil
		case text == "/time":
			left := time.Duration(s.R.Minutes)*time.Minute - s.elapsed()
			fmt.Fprintf(s.Out, "  %s elapsed, %s left\n", clock(s.elapsed()), clock(left))
			continue
		case text == "/hint":
			s.Hints++
			if s.R.Kind == "tutor" {
				done, err = s.say(fmt.Sprintf("I'm stuck. Can I get a hint? (hint level %d)", min(s.Hints, 5)))
			} else {
				done, err = s.say("I'm stuck. Can I get a hint?")
			}
		case strings.HasPrefix(text, "/code"):
			msg, e := s.shareCode(strings.TrimSpace(strings.TrimPrefix(text, "/code")))
			if e != nil {
				fmt.Fprintln(s.Out, "  ", e)
				continue
			}
			s.CodeShares++
			done, err = s.say(msg)
		case strings.HasPrefix(text, "/run"):
			msg := s.runTests(strings.TrimSpace(strings.TrimPrefix(text, "/run")))
			done, err = s.say(msg)
		case text == "/end":
			s.EndReason = "candidate"
			done, err = s.say("I'm done. That's my final answer.")
			if err == nil && !done {
				done, err = s.say("(The candidate has nothing further. Close the interview.)")
			}
			done = true
		default:
			done, err = s.say(text)
		}
		if err != nil {
			fmt.Fprintln(s.Out, "\n  model error:", err)
			continue
		}
		if s.elapsed() > time.Duration(float64(s.R.Minutes)*1.15*float64(time.Minute)) {
			fmt.Fprintln(s.Out, "\n  ⏰ Time's up. The interviewer has ended the call.")
			s.EndReason = "time"
			break
		}
	}
	if s.EndReason == "" {
		s.EndReason = "interviewer"
	}
	s.Elapsed = s.elapsed()
	return true, nil
}

// ---- code and tests ----

func (s *Session) problemDir() string {
	if s.R.Problem == nil {
		return ""
	}
	m, _ := filepath.Glob(fmt.Sprintf("go/problems/*/lc%d_*", s.R.Problem.Number))
	if len(m) > 0 {
		return m[0]
	}
	return ""
}

func (s *Session) defaultCodePath() string {
	if s.R.Problem == nil {
		return ""
	}
	if s.R.Lang == "swift" {
		m, _ := filepath.Glob(fmt.Sprintf("swift/Sources/Problems/*/LC%d.swift", s.R.Problem.Number))
		if len(m) > 0 {
			return m[0]
		}
		return ""
	}
	if d := s.problemDir(); d != "" {
		return filepath.Join(d, "solution.go")
	}
	return ""
}

func (s *Session) shareCode(path string) (string, error) {
	if path == "" {
		path = s.defaultCodePath()
	}
	if path == "" {
		return "", fmt.Errorf("give a path: /code path/to/file (run `go run ./coach new <n>` to scaffold the problem)")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	code := string(b)
	if len(code) > 12000 {
		code = code[:12000] + "\n... (truncated)"
	}
	lang := strings.TrimPrefix(filepath.Ext(path), ".")
	fmt.Fprintf(s.Out, "  (shared %s, %d lines)\n", path, strings.Count(code, "\n")+1)
	return fmt.Sprintf("Here's my code.\n[CODE %s]\n```%s\n%s\n```", path, lang, code), nil
}

func (s *Session) defaultTestCmd() []string {
	if s.R.Problem != nil {
		if s.R.Lang == "swift" {
			return []string{"sh", "-c", fmt.Sprintf("cd swift && swift test --filter LC%dTests", s.R.Problem.Number)}
		}
		if d := s.problemDir(); d != "" {
			return []string{"go", "test", "./" + d + "/"}
		}
		return nil
	}
	if strings.HasPrefix(s.R.ID, "INV") || strings.Contains(s.R.Packet, "InventoryKit") {
		return []string{"sh", "-c", "cd company/InventoryKit && swift test"}
	}
	return []string{"go", "test", "-race", "./company/..."}
}

func (s *Session) runTests(custom string) string {
	cmd := s.defaultTestCmd()
	if custom != "" {
		cmd = []string{"sh", "-c", custom}
	}
	if cmd == nil {
		return "I tried to run the tests but there's no problem folder yet. [TEST OUTPUT]\n(no tests found)"
	}
	c := exec.Command(cmd[0], cmd[1:]...)
	out, err := c.CombinedOutput()
	text := string(out)
	if len(text) > 4000 {
		text = text[len(text)-4000:]
	}
	s.TestRuns++
	passed := err == nil && !strings.Contains(text, "SKIP") && !strings.Contains(text, "no test files") &&
		!strings.Contains(text, "no tests to run")
	if passed {
		s.TestPasses++
	}
	fmt.Fprintf(s.Out, "  $ %s\n%s\n", strings.Join(cmd, " "), indent(text))
	return fmt.Sprintf("I ran the tests.\n[TEST OUTPUT passed=%v]\n%s", passed, text)
}

func indent(s string) string {
	return "    " + strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\n    ")
}

// askSubmission asks whether the solution was accepted on LeetCode/NeetCode: the only
// trustworthy correctness signal, since their hidden tests are far more thorough than ours.
func (s *Session) askSubmission() {
	if s.R.Kind != "coding" {
		s.Submission = "n/a"
		return
	}
	fmt.Fprint(s.Out, "\nSubmit your code on LeetCode or neetcode.io now. Result? [a]ccepted / [w]rong answer / [t]ime limit / [n]ot submitted: ")
	line, _ := s.In.ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "a", "accepted":
		s.Submission = "accepted"
	case "w", "wrong":
		s.Submission = "wrong"
	case "t", "tle":
		s.Submission = "tle"
	default:
		s.Submission = "none"
	}
}

// candidateText is everything the candidate said, without the clock stamps.
func (s *Session) candidateText() string {
	var b strings.Builder
	for _, m := range s.Msgs[1:] {
		if m.Role != "user" || strings.Contains(m.Content, "(The candidate has") {
			continue
		}
		c := m.Content
		if i := strings.Index(c, "] "); i >= 0 && strings.HasPrefix(c, "[elapsed") {
			c = c[i+2:]
		}
		b.WriteString(c)
		b.WriteString("\n")
	}
	return b.String()
}

func (s *Session) transcript() string {
	var b strings.Builder
	for _, m := range s.Msgs[1:] {
		who := "CANDIDATE"
		if m.Role == "assistant" {
			who = "INTERVIEWER"
		}
		fmt.Fprintf(&b, "%s: %s\n\n", who, strings.TrimSpace(strings.ReplaceAll(m.Content, doneToken, "")))
	}
	return b.String()
}
