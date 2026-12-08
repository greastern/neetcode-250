package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// The reference answers must score exactly what they're labelled once the hard rules run:
// otherwise the examples would teach the model a standard the app itself doesn't hold.
func TestCalibrationMatchesTheRules(t *testing.T) {
	p, err := loadPacks()
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Calibration) < 15 {
		t.Fatalf("only %d examples", len(p.Calibration))
	}
	for i := range p.Calibration {
		c := &p.Calibration[i]
		q := p.Question(c.ID)
		if q == nil {
			t.Fatalf("%s: no such question", c.ID)
		}
		g := c.Grade
		res := decideAnswer(q, p.Roles.Formats[q.Format], &g, c.Answer, 0, "practice")
		if res.Score != c.Score {
			t.Errorf("%s labelled %d but the rules give %d (%d words): %v", c.ID, c.Score, res.Score, res.Words, res.Caps)
		}
		for j, m := range res.Must {
			if m.Hit != c.Grade.Must[j].Hit {
				t.Errorf("%s point %d: quote not accepted: %q", c.ID, j, c.Grade.Must[j].Quote)
			}
		}
		if ex := p.exampleFor(q); ex == nil || ex.ID == q.ID {
			t.Errorf("%s: bad worked example %+v", c.ID, ex)
		}
	}
}

func TestEveryQuestionHasAPlaybook(t *testing.T) {
	p, _ := loadPacks()
	for _, q := range p.Questions {
		if p.PlaybookFor(q.Role, q.Section) == nil {
			t.Errorf("%s (%s/%s) has no playbook", q.ID, q.Role, q.Section)
		}
	}
	if pb := p.PlaybookFor("ios", "performance"); pb == nil || pb.Key != "ios" {
		t.Fatalf("role-specific lookup: %+v", pb)
	}
	if p.PlaybookByKey("coding") == nil || p.PlaybookByKey("communication") == nil {
		t.Fatal("missing coding or communication playbook")
	}
	d := p.Question("SD-01")
	if d == nil || d.Format != "design" || len(d.Ten) < 3 || p.PlaybookFor(d.Role, d.Section).Key != "system-design" {
		t.Fatalf("design questions not in the lab: %+v", d)
	}
}

func TestDesignAnswersNeedNumbersAndTradeoffs(t *testing.T) {
	p, _ := loadPacks()
	q := p.Question("SD-01")
	f := p.Roles.Formats["design"]
	body := strings.Repeat("The service stores each record in a table keyed by id and serves reads from a cache. ", 20)
	g := &answerGrade{Score: 10}
	for _, t := range q.Ten {
		g.Must = append(g.Must, MustHit{Point: t, Hit: true, Quote: "The service stores each record in a table"})
	}
	if r := decideAnswer(q, f, g, body, 0, "practice"); r.Score != 6 || !strings.Contains(strings.Join(r.Caps, " "), "scale numbers") {
		t.Fatalf("%v", r.Caps)
	}
	body += " We expect 2,000 requests per second. I chose a relational database instead of a key-value store because we need transactions."
	if r := decideAnswer(q, f, g, body, 0, "practice"); r.Score != 10 {
		t.Fatalf("%v", r.Caps)
	}
}

func TestExportAndCalibrate(t *testing.T) {
	inTempRepo(t)
	srv := bankModel(t)
	defer srv.Close()
	p, _ := loadPacks()
	l := &LLM{BaseURL: srv.URL, HTTP: srv.Client(), Model: "fake"}

	// A scored answer the rules corrected becomes a preference pair.
	q := p.Question("SE-DISC-01")
	res, err := scoreAnswer(l, p, q, "I prepare, ask open questions, summarise and agree next steps with the buyer every time.", "", 0, "practice")
	if err != nil || res.raw == "" || len(res.prompt) != 2 || !strings.Contains(res.prompt[0].Content, "WORKED EXAMPLE") {
		t.Fatalf("%v %+v", err, res)
	}
	logAnswerRecord(".", "fake", q, res)
	sft, dpo := answerTrainingRows(".", p)
	nonTen := 0
	for _, c := range p.Calibration {
		if c.Score < 10 {
			nonTen++
		}
	}
	if len(sft) != len(p.Calibration) || len(dpo) != nonTen+1 {
		t.Fatalf("sft %d dpo %d", len(sft), len(dpo))
	}
	var out bytes.Buffer
	if err := export(&out); err != nil || !strings.Contains(out.String(), "answer_dpo") {
		t.Fatalf("%v %s", err, out.String())
	}
	if b, err := os.ReadFile("interviews/train/answer_sft/train.jsonl"); err != nil || !strings.Contains(string(b), `"role":"assistant"`) {
		t.Fatalf("%v", err)
	}

	out.Reset()
	if err := calibrate(l, p, &out); err != nil || !strings.Contains(out.String(), "Result on") || !strings.Contains(out.String(), "higher") {
		t.Fatalf("%v %s", err, out.String())
	}
}
