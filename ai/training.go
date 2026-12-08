package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// What the coach and scorer are "trained" on, in three layers:
//
//  1. Playbooks (data/playbooks.json): what a 10/10 looks like per section, the method, the
//     mistakes. They go into the coach's prompt, so they work with any model, today.
//  2. Calibration (data/calibration.json): example answers graded the way a strict human
//     would. One goes into the scorer's prompt as a worked example; `calibrate` measures how
//     far your model's own scores are from them.
//  3. Fine-tuning data (`export`): the calibration set plus every answer you've had scored,
//     as chat JSONL for mlx_lm.lora, including pairs where the hard rules corrected the model.

type Study struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Why   string `json:"why"`
}

type Playbook struct {
	Key      string   `json:"key"`
	Name     string   `json:"name"`
	Roles    []string `json:"roles"`
	Sections []string `json:"sections"`
	Bar      string   `json:"bar"`
	Method   []string `json:"method"`
	Mistakes []string `json:"mistakes"`
	Drills   []string `json:"drills"`
	Study    []Study  `json:"study"`
}

type Calibration struct {
	ID     string      `json:"id"`
	Score  int         `json:"score"`
	Answer string      `json:"answer"`
	Grade  answerGrade `json:"grade"`
}

func (p *Packs) PlaybookByKey(key string) *Playbook {
	for i := range p.Playbooks {
		if p.Playbooks[i].Key == key {
			return &p.Playbooks[i]
		}
	}
	return nil
}

// PlaybookFor finds the playbook for a question's role and section.
func (p *Packs) PlaybookFor(role, section string) *Playbook {
	var fallback *Playbook
	for i := range p.Playbooks {
		pb := &p.Playbooks[i]
		if !contains(pb.Sections, section) {
			continue
		}
		if len(pb.Roles) == 0 || contains(pb.Roles, role) {
			return pb
		}
		fallback = pb
	}
	return fallback
}

// PlaybookForQuestion is the playbook the coach uses for q. The daily explain-it-simply rep
// is about speaking, whatever the topic.
func (p *Packs) PlaybookForQuestion(q *Question) *Playbook {
	if strings.HasPrefix(q.ID, "EXPLAIN-") {
		return p.PlaybookByKey("communication")
	}
	return p.PlaybookFor(q.Role, q.Section)
}

// Prompt is the playbook as the coach reads it.
func (pb *Playbook) Prompt() string {
	return fmt.Sprintf("COACHING PLAYBOOK (%s)\nThe bar: %s\nMethod: %s\nWhat loses offers: %s\nDrills to assign: %s\n",
		pb.Name, pb.Bar, strings.Join(pb.Method, "; "), strings.Join(pb.Mistakes, "; "), strings.Join(pb.Drills, "; "))
}

// designQuestions turns every system design prompt into a question for the Answer Lab, so
// designs get the same /10 scoring and coaching as everything else.
func designQuestions(p *Packs) []Question {
	roleOf := map[string]string{"backend": "backend", "api": "backend", "lld": "backend", "frontend": "ios", "web": "frontend"}
	secOf := map[string]string{"backend": "design-backend", "api": "design-api", "lld": "design-lld", "frontend": "design-ios", "web": "design-web"}
	var out []Question
	for _, d := range p.Designs {
		role, ok := roleOf[d.Track]
		if !ok {
			continue
		}
		ten := append([]string{}, d.MustCover...)
		if d.Track != "lld" {
			ten = append(ten, "requirements with concrete numbers (users, requests per second, data size, latency)")
		}
		ten = append(ten, "at least one explicit trade-off: the alternative you rejected and why")
		q := d.Prompt
		if d.Scale != "" {
			q += " (Scale, if you ask: " + d.Scale + ")"
		}
		out = append(out, Question{ID: d.ID, Role: role, Section: secOf[d.Track], Q: q, Format: "design", Level: d.Level,
			Tests: "System design: scoping with numbers, a design that works end to end, depth on the hard part, and trade-offs. " + d.Title + ".",
			Ten:   ten, Flags: d.RedFlags, Follow: d.DeepDives})
	}
	return out
}

func loadTraining(p *Packs) error {
	for _, f := range []struct {
		name string
		into any
	}{{"data/playbooks.json", &p.Playbooks}, {"data/calibration.json", &p.Calibration}} {
		b, err := dataFS.ReadFile(f.name)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(b, f.into); err != nil {
			return fmt.Errorf("%s: %w", f.name, err)
		}
	}
	p.Roles.Formats["design"] = FormatInfo{Name: "System design", Words: [2]int{250, 1500},
		How: "Requirements and numbers first, then the API and data model, the high-level design, a deep dive on the hardest part, and the trade-offs. Write it like you'd talk it through at a whiteboard."}
	for k, v := range map[string]string{"design-backend": "System design", "design-api": "API design", "design-lld": "Object-oriented design",
		"design-ios": "Mobile system design", "design-web": "Front end system design"} {
		p.Roles.Sections[k] = v
	}
	p.Questions = append(p.Questions, designQuestions(p)...)
	return nil
}

// exampleFor picks one graded example to show the scorer: same answer format, a different
// question, and a middling score so it shows both hits and misses.
func (p *Packs) exampleFor(q *Question) *Calibration {
	var best *Calibration
	rank := func(c *Calibration) int {
		cq := p.Question(c.ID)
		if cq == nil || c.ID == q.ID {
			return -1
		}
		r := 0
		if cq.Format == q.Format {
			r += 10
		} else if cq.Format == "explain" {
			r += 2
		}
		if c.Score >= 5 && c.Score <= 8 {
			r += 5
		} else if c.Score < 10 {
			r += 3
		}
		return r
	}
	bestRank := 0
	for i := range p.Calibration {
		if r := rank(&p.Calibration[i]); r > bestRank {
			best, bestRank = &p.Calibration[i], r
		}
	}
	return best
}

func (p *Packs) exampleBlock(q *Question) string {
	c := p.exampleFor(q)
	if c == nil {
		return ""
	}
	cq := p.Question(c.ID)
	gold, _ := json.Marshal(c.Grade)
	return fmt.Sprintf("\n\nWORKED EXAMPLE (a different question; it shows the standard and the output shape. Never reuse its quotes or its fixes):\nQUESTION: %s\nCHECKLIST: %s\nANSWER: %s\nCORRECT OUTPUT: %s",
		cq.Q, strings.Join(cq.Ten, " | "), c.Answer, gold)
}

// ======================================================================= your scored answers

// answerRecord is one scored answer, kept so it can become fine-tuning data.
type answerRecord struct {
	At     time.Time    `json:"at"`
	ID     string       `json:"id"`
	Mode   string       `json:"mode"`
	Model  string       `json:"model"`
	Prompt []Message    `json:"prompt"`
	Raw    string       `json:"raw"`
	Result AnswerResult `json:"result"`
}

func answersLog(root string) string { return filepath.Join(root, "interviews", "answers.jsonl") }

func logAnswerRecord(root, model string, q *Question, res *AnswerResult) {
	if res == nil || res.raw == "" {
		return
	}
	_ = os.MkdirAll(filepath.Join(root, "interviews"), 0o755)
	f, err := os.OpenFile(answersLog(root), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	b, _ := json.Marshal(answerRecord{At: time.Now(), ID: q.ID, Mode: res.Mode, Model: model, Prompt: res.prompt, Raw: res.raw, Result: *res})
	_, _ = f.Write(append(b, '\n'))
}

func loadAnswerRecords(root string) []answerRecord {
	b, err := os.ReadFile(answersLog(root))
	if err != nil {
		return nil
	}
	var out []answerRecord
	for _, line := range strings.Split(string(b), "\n") {
		var r answerRecord
		if strings.TrimSpace(line) != "" && json.Unmarshal([]byte(line), &r) == nil {
			out = append(out, r)
		}
	}
	return out
}

// correctedGrade is what the scorer should have said, after the hard rules.
func correctedGrade(r *AnswerResult) string {
	g := answerGrade{Must: r.Must, Flags: r.Flags, Errors: r.Errors, Score: r.Score, Strengths: r.Strengths, Fix: r.Fix,
		FollowUp: r.FollowUp, WhyNot10: strings.TrimSpace(r.WhyNot10 + " " + strings.Join(r.Caps, "; "))}
	if g.Flags == nil {
		g.Flags = []FlagHit{}
	}
	if g.Errors == nil {
		g.Errors = []FlagHit{}
	}
	b, _ := json.Marshal(g)
	return string(b)
}

// inflated is the lenient grade a small model tends to give: everything ticked, no quotes.
func inflated(c *Calibration) string {
	g := c.Grade
	g.Must = append([]MustHit{}, g.Must...)
	for i := range g.Must {
		g.Must[i].Hit, g.Must[i].Quote = true, ""
	}
	g.Flags, g.Errors, g.Fix = []FlagHit{}, []FlagHit{}, []string{"Add a little more detail"}
	g.Score, g.WhyNot10 = min(10, c.Score+3), "Minor polish only."
	b, _ := json.Marshal(g)
	return string(b)
}

// answerTrainingRows builds scorer fine-tuning rows: supervised examples and preference
// pairs (chosen = strict and evidenced, rejected = generous).
func answerTrainingRows(root string, p *Packs) (sft, dpo []any) {
	for i := range p.Calibration {
		c := &p.Calibration[i]
		q := p.Question(c.ID)
		if q == nil {
			continue
		}
		msgs := answerGraderMessages(p, p.RoleName(roleOrDefault(q.Role)), q, p.Roles.Formats[q.Format], c.Answer, "")
		gold, _ := json.Marshal(c.Grade)
		sft = append(sft, map[string]any{"messages": append(append([]Message{}, msgs...), Message{Role: "assistant", Content: string(gold)})})
		if c.Score < 10 {
			dpo = append(dpo, map[string]any{"system": msgs[0].Content, "prompt": msgs[1].Content, "chosen": string(gold), "rejected": inflated(c)})
		}
	}
	for _, r := range loadAnswerRecords(root) {
		if len(r.Prompt) != 2 || r.Raw == "" {
			continue
		}
		res := r.Result
		if res.Score == res.ModelSaid && len(res.Caps) == 0 {
			sft = append(sft, map[string]any{"messages": append(append([]Message{}, r.Prompt...), Message{Role: "assistant", Content: r.Raw})})
		} else if res.Score < res.ModelSaid {
			dpo = append(dpo, map[string]any{"system": r.Prompt[0].Content, "prompt": r.Prompt[1].Content,
				"chosen": correctedGrade(&res), "rejected": r.Raw})
		}
	}
	return
}

func roleOrDefault(role string) string {
	if role == "all" {
		return loadTarget(".").Primary
	}
	return role
}

// ======================================================================= testing the scorer

// calibrate scores every graded example with your model and reports how close it is. Run it
// before and after fine-tuning, or when you switch models.
func calibrate(l *LLM, p *Packs, out io.Writer) error {
	fmt.Fprintf(out, "Scoring %d graded examples with %s…\n\n", len(p.Calibration), l.Model)
	var n, rawErr, finalErr, inflate, hitsRight, hitsTotal, failed int
	for i := range p.Calibration {
		c := &p.Calibration[i]
		q := p.Question(c.ID)
		res, err := scoreAnswer(l, p, q, c.Answer, "", 0, "practice")
		if err != nil {
			failed++
			if failed >= 2 && n == 0 {
				return fmt.Errorf("stopped after two failures: %v", err)
			}
			fmt.Fprintf(out, "%-11s should be %2d   → no usable reply (%s)\n", c.ID, c.Score, err)
			continue
		}
		n++
		rawErr += absInt(res.ModelSaid - c.Score)
		finalErr += absInt(res.Score - c.Score)
		inflate += res.ModelSaid - c.Score
		for j, m := range res.Must {
			if j < len(c.Grade.Must) {
				hitsTotal++
				if m.Hit == c.Grade.Must[j].Hit {
					hitsRight++
				}
			}
		}
		fmt.Fprintf(out, "%-11s should be %2d   model said %2d   after the rules %2d\n", c.ID, c.Score, res.ModelSaid, res.Score)
	}
	if n == 0 {
		return fmt.Errorf("the model gave no usable scores; check it in Setup")
	}
	f := float64(n)
	fmt.Fprintf(out, "\n**Result on %d examples**\n", n)
	fmt.Fprintf(out, "- The model alone is off by %.1f points on average, and scores %+.1f points %s than a strict human.\n",
		float64(rawErr)/f, float64(inflate)/f, map[bool]string{true: "higher", false: "lower"}[inflate >= 0])
	fmt.Fprintf(out, "- After the hard rules, scores are off by %.1f points on average.\n", float64(finalErr)/f)
	if hitsTotal > 0 {
		fmt.Fprintf(out, "- It judged %d%% of checklist points the same way as the reference.\n", hitsRight*100/hitsTotal)
	}
	if failed > 0 {
		fmt.Fprintf(out, "- %d examples got no usable reply: the model is struggling with the JSON format.\n", failed)
	}
	switch avg := float64(finalErr) / f; {
	case avg <= 1:
		fmt.Fprintln(out, "\nGood: you can trust the scores to within about a point.")
	case avg <= 2:
		fmt.Fprintln(out, "\nUsable. Fine-tuning on the exported data (docs/TRAINING.md) or a larger model will tighten it.")
	default:
		fmt.Fprintln(out, "\nToo loose. Use a larger model, or fine-tune on the exported data (docs/TRAINING.md), then run this again.")
	}
	return nil
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
