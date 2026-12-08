package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"gym/internal/activity"
)

// RoleReady is how interview-ready your answers are for one role.
type RoleReady struct {
	Role     string             `json:"role"`
	Name     string             `json:"name"`
	Total    int                `json:"total"`   // questions in the bank for this role
	Tried    int                `json:"tried"`   // answered at least once
	Locked   int                `json:"locked"`  // 9+ from memory
	Average  float64            `json:"average"` // latest score, averaged over tried questions
	Weakest  string             `json:"weakest"` // section with the lowest average
	WeakAvg  float64            `json:"weakAvg"`
	Sections map[string]float64 `json:"sections"`
}

// CommStats tracks how you communicate, day to day.
type CommStats struct {
	Reps14       int       `json:"reps14"`     // answers and drills in the last 14 days
	DaysActive   int       `json:"daysActive"` // of the last 14
	Streak       int       `json:"streak"`     // consecutive days with at least one rep
	AvgScore14   float64   `json:"avgScore14"`
	AvgScorePrev float64   `json:"avgScorePrev"` // the 14 days before, to show the trend
	WPM14        int       `json:"wpm14"`
	Filler14     float64   `json:"filler14"`
	DrillRight   float64   `json:"drillRight"` // share of recognise drills right, last 30 days
	Daily        []DayComm `json:"daily"`      // last 14 days
}

type DayComm struct {
	Day   string  `json:"day"`
	Reps  int     `json:"reps"`
	Score float64 `json:"score"`
	WPM   int     `json:"wpm"`
}

func (p *Profile) fromAnswers(root string, events []activity.Event, now time.Time) {
	packs, err := loadPacks()
	if err != nil {
		return
	}
	latest := map[string]int{}
	sectionOf := map[string]string{}
	type acc struct {
		n, answers, score, wpmN, wpm int
		filler                       float64
	}
	days := map[string]*acc{}
	var drills, drillsRight int
	day := func(t time.Time) string { return t.Local().Format("2006-01-02") }
	cut14, cut28, cut30 := now.AddDate(0, 0, -14), now.AddDate(0, 0, -28), now.AddDate(0, 0, -30)
	var prevSum, prevN int
	for _, e := range events {
		switch e.Type {
		case activity.Answer:
			latest[e.ID] = e.Scores["score"]
			sectionOf[e.ID] = e.Pattern
			if e.At.After(cut14) {
				d := days[day(e.At)]
				if d == nil {
					d = &acc{}
					days[day(e.At)] = d
				}
				d.n++
				d.answers++
				d.score += e.Scores["score"]
				if w := e.Scores["wpm"]; w > 0 {
					d.wpmN++
					d.wpm += w
					d.filler += float64(e.Scores["filler10"]) / 10
				}
			} else if e.At.After(cut28) {
				prevSum += e.Scores["score"]
				prevN++
			}
		case activity.Drill:
			if e.At.After(cut30) {
				drills++
				if e.Outcome == "right" {
					drillsRight++
				}
			}
			if e.At.After(cut14) {
				d := days[day(e.At)]
				if d == nil {
					d = &acc{}
					days[day(e.At)] = d
				}
				d.n++
			}
		}
	}

	c := &p.Comm
	var scoreSum, scoreN, wpmSum, wpmN int
	var fillerSum float64
	for i := 13; i >= 0; i-- {
		k := day(now.AddDate(0, 0, -i))
		dc := DayComm{Day: k}
		if d := days[k]; d != nil {
			dc.Reps = d.n
			c.Reps14 += d.n
			c.DaysActive++
			if d.score > 0 {
				dc.Score = float64(d.score) / float64(max(1, d.answers))
			}
			scoreSum += d.score
			if d.wpmN > 0 {
				dc.WPM = d.wpm / d.wpmN
				wpmSum += d.wpm
				wpmN += d.wpmN
				fillerSum += d.filler
			}
		}
		c.Daily = append(c.Daily, dc)
	}
	for _, e := range events {
		if e.Type == activity.Answer && e.At.After(cut14) {
			scoreN++
		}
	}
	if scoreN > 0 {
		c.AvgScore14 = float64(scoreSum) / float64(scoreN)
	}
	if prevN > 0 {
		c.AvgScorePrev = float64(prevSum) / float64(prevN)
	}
	if wpmN > 0 {
		c.WPM14 = wpmSum / wpmN
		c.Filler14 = fillerSum / float64(wpmN)
	}
	if drills > 0 {
		c.DrillRight = float64(drillsRight) / float64(drills)
	}
	for i := 0; i < 365; i++ {
		if days[day(now.AddDate(0, 0, -i))] == nil {
			if i == 0 {
				continue // today isn't over
			}
			break
		}
		c.Streak++
	}

	// Readiness per role.
	ab := loadAnswers(root)
	for _, r := range packs.Roles.Roles {
		rr := RoleReady{Role: r.ID, Name: r.Name, Sections: map[string]float64{}}
		secSum, secN := map[string]int{}, map[string]int{}
		sum := 0
		for _, q := range packs.ForRole(r.ID) {
			if q.Format == "code" || q.Format == "design" {
				continue
			}
			rr.Total++
			if s, ok := latest[q.ID]; ok {
				rr.Tried++
				sum += s
				secSum[q.Section] += s
				secN[q.Section]++
			}
			if a := ab.Answers[q.ID]; a != nil && a.Locked() {
				rr.Locked++
			}
		}
		if rr.Tried > 0 {
			rr.Average = float64(sum) / float64(rr.Tried)
		}
		rr.WeakAvg = 11
		for s, n := range secN {
			avg := float64(secSum[s]) / float64(n)
			rr.Sections[s] = avg
			if n >= 2 && avg < rr.WeakAvg {
				rr.Weakest, rr.WeakAvg = s, avg
			}
		}
		if rr.Weakest == "" {
			rr.WeakAvg = 0
		}
		p.Roles = append(p.Roles, rr)
	}

	// Needs from answers and delivery.
	add := func(s string) {
		for _, n := range p.Needs {
			if n == s {
				return
			}
		}
		if len(p.Needs) < 8 {
			p.Needs = append(p.Needs, s)
		}
	}
	sort.Slice(p.Roles, func(i, j int) bool { return p.Roles[i].WeakAvg < p.Roles[j].WeakAvg })
	for _, rr := range p.Roles {
		if rr.Weakest != "" && rr.WeakAvg < 7 {
			add(fmt.Sprintf("%s answers, %s: averaging %.1f/10. Rework them in Questions with the coach", rr.Name, packs.Roles.Sections[rr.Weakest], rr.WeakAvg))
		}
	}
	sort.Slice(p.Roles, func(i, j int) bool { return p.Roles[i].Role < p.Roles[j].Role })
	if c.WPM14 > 175 {
		add(fmt.Sprintf("Delivery: you average %d words a minute; slow down to 130-160 and pause after key points", c.WPM14))
	}
	if c.Filler14 > 3 {
		add(fmt.Sprintf("Delivery: %.0f filler words per 100; practise pausing silently instead", c.Filler14))
	}
	if drills >= 6 && c.DrillRight < 0.7 {
		add(fmt.Sprintf("Question recognition: %.0f%% right; do the reworded-question drill daily", c.DrillRight*100))
	}
}

// interviewWeek is the interview-answers and communication part of the weekly review.
func interviewWeek(root string, p *Profile, now time.Time) string {
	var b strings.Builder
	b.WriteString("\n**Interview answers by role**\n")
	for _, r := range p.Roles {
		fmt.Fprintf(&b, "- %s: %d of %d tried, average %.1f/10, %d ready from memory", r.Name, r.Tried, r.Total, r.Average, r.Locked)
		if r.Weakest != "" {
			fmt.Fprintf(&b, "; weakest: %s (%.1f)", r.Weakest, r.WeakAvg)
		}
		b.WriteString("\n")
	}
	c := p.Comm
	fmt.Fprintf(&b, "\n**Communication:** %d reps on %d of the last 14 days, average %.1f/10 (before: %.1f)", c.Reps14, c.DaysActive, c.AvgScore14, c.AvgScorePrev)
	if c.WPM14 > 0 {
		fmt.Fprintf(&b, ", %d words/min, %.1f fillers per 100 words", c.WPM14, c.Filler14)
	}
	b.WriteString(".\n")
	com := loadCommunity(root)
	inbox, week := 0, 0
	for _, it := range com.Items {
		if it.Status == "inbox" {
			inbox++
		}
		if it.FirstSeen.After(now.AddDate(0, 0, -7)) {
			week++
		}
	}
	fmt.Fprintf(&b, "\n**Question bank:** %d new questions found this week; %d waiting in your inbox (Questions → New).\n", week, inbox)
	return b.String()
}
