package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// The interviewer's knowledge lives in data/*.json, compiled into the binary.
// Edit those files (or have your fine-tuned model help you write more) to grow it.

//go:embed data/*.json
var dataFS embed.FS

type ProblemRubric struct {
	Insight  string `json:"insight"`
	Time     string `json:"time"`
	Space    string `json:"space"`
	Pitfalls string `json:"pitfalls"`
	Followup string `json:"followup"`
}

type Design struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Track     string   `json:"track"` // backend | frontend | lld
	Level     int      `json:"level"`
	Prompt    string   `json:"prompt"`
	Scale     string   `json:"scale"`
	MustCover []string `json:"must_cover"`
	DeepDives []string `json:"deep_dives"`
	RedFlags  []string `json:"red_flags"`
}

type Behavioral struct {
	ID         string   `json:"id"`
	Competency string   `json:"competency"`
	Question   string   `json:"question"`
	Followups  []string `json:"followups"`
	Good       []string `json:"good"`
}

type DomainQ struct {
	ID        string   `json:"id"`
	Track     string   `json:"track"` // backend | ios
	Topic     string   `json:"topic"`
	Level     int      `json:"level"`
	Question  string   `json:"question"`
	KeyPoints []string `json:"key_points"`
}

type Practical struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"` // ai-assisted | debug | frontend-build
	Title   string   `json:"title"`
	Brief   string   `json:"brief"`
	Files   []string `json:"files"`
	Hidden  string   `json:"hidden"`
	Minutes int      `json:"minutes"`
}

type Loop struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Note   string   `json:"note"`
	Rounds []string `json:"rounds"`
}

type Packs struct {
	Problems   map[string]ProblemRubric
	Designs    []Design
	Behavioral []Behavioral
	Domain     []DomainQ
	Practical  []Practical
	Loops      []Loop
	Questions  []Question
	Roles      RoleMap
	Scenarios  []Scenario

	Playbooks   []Playbook
	Calibration []Calibration
}

func loadPacks() (*Packs, error) {
	p := &Packs{}
	files := []struct {
		name string
		into any
	}{
		{"data/problems.json", &p.Problems},
		{"data/designs.json", &p.Designs},
		{"data/behavioral.json", &p.Behavioral},
		{"data/domain.json", &p.Domain},
		{"data/practical.json", &p.Practical},
		{"data/loops.json", &p.Loops},
	}
	for _, f := range files {
		b, err := dataFS.ReadFile(f.name)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(b, f.into); err != nil {
			return nil, fmt.Errorf("%s: %w", f.name, err)
		}
	}
	if err := loadBank(p); err != nil {
		return nil, err
	}
	if err := loadTraining(p); err != nil {
		return nil, err
	}
	return p, nil
}

// ---- the coach's curriculum and progress (read-only here) ----

type CurItem struct {
	ID         string  `json:"id"`
	Kind       string  `json:"kind"`
	Pattern    string  `json:"pattern"`
	Number     int     `json:"number"`
	Title      string  `json:"title"`
	Slug       string  `json:"slug"`
	Difficulty string  `json:"difficulty"`
	Rating     float64 `json:"rating"`
	URL        string  `json:"url"`
	Core       bool    `json:"core"`
}

type Curriculum struct {
	Patterns []struct {
		ID      string   `json:"id"`
		Name    string   `json:"name"`
		Prereqs []string `json:"prereqs"`
	} `json:"patterns"`
	Items []CurItem `json:"items"`
}

type progressFile struct {
	Ratings map[string]float64 `json:"ratings"`
	Items   map[string]struct {
		Done        bool   `json:"done"`
		LastOutcome string `json:"lastOutcome"`
		Last        string `json:"last"`
	} `json:"items"`
}

func loadCurriculum() (*Curriculum, *progressFile, error) {
	b, err := os.ReadFile("curriculum/curriculum.json")
	if err != nil {
		return nil, nil, fmt.Errorf("run from the repo root: %w", err)
	}
	var c Curriculum
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, nil, err
	}
	pr := &progressFile{Ratings: map[string]float64{}}
	if b, err := os.ReadFile("progress/progress.json"); err == nil {
		_ = json.Unmarshal(b, pr)
	}
	return &c, pr, nil
}

// stretchProblem picks a problem you haven't solved yet, a bit above your rating in a
// pattern you've unlocked, the way the coach's `mock` does.
func stretchProblem(c *Curriculum, pr *progressFile, seed int64) *CurItem {
	rating := func(p string) float64 {
		if r, ok := pr.Ratings[p]; ok {
			return r
		}
		return 900
	}
	unlocked := map[string]bool{}
	for _, p := range c.Patterns {
		ok := true
		for _, pre := range p.Prereqs {
			if rating(pre) < 1075 {
				ok = false
			}
		}
		unlocked[p.ID] = ok
	}
	var cands []*CurItem
	for i := range c.Items {
		it := &c.Items[i]
		if it.Kind != "problem" || !unlocked[it.Pattern] || pr.Items[it.ID].Done {
			continue
		}
		if d := it.Rating - (rating(it.Pattern) + 125); d > -175 && d < 175 {
			cands = append(cands, it)
		}
	}
	if len(cands) == 0 {
		return nil
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].ID < cands[j].ID })
	return cands[int(seed%int64(len(cands)))]
}
