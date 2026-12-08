package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Delivery is how you said it, measured from the transcript and the time you spoke.
// Interviewers judge this as much as content: pace, filler, hedging, and whether the
// first sentence answers the question.
type Delivery struct {
	WPM           int      `json:"wpm,omitempty"`
	FillersPer100 float64  `json:"fillersPer100"`
	Hedges        int      `json:"hedges"`
	FirstSentence int      `json:"firstSentence"` // words before the first full stop
	AvgSentence   int      `json:"avgSentence"`
	Notes         []string `json:"notes"`
}

var (
	hedgeRe    = regexp.MustCompile(`(?i)\b(i think|i guess|i feel like|maybe|probably|i'm not sure|kind of|sort of|i believe|hopefully|just)\b`)
	sentenceRe = regexp.MustCompile(`[^.!?]+[.!?]*`)
)

func measureDelivery(text string, secs int) *Delivery {
	text = strings.TrimSpace(stripCode(text))
	words := wordCount(text)
	d := &Delivery{}
	if words == 0 {
		return d
	}
	if secs >= 10 {
		d.WPM = words * 60 / secs
	}
	d.FillersPer100 = float64(len(fillerRe.FindAllString(text, -1))) * 100 / float64(words)
	d.Hedges = len(hedgeRe.FindAllString(text, -1))
	// Dictation often comes back without punctuation; only judge sentences when there is some.
	punctuated := strings.Count(text, ".")+strings.Count(text, "?")+strings.Count(text, "!") >= max(1, words/60)
	var sentences []string
	for _, s := range sentenceRe.FindAllString(text, -1) {
		if wordCount(s) > 0 {
			sentences = append(sentences, s)
		}
	}
	if punctuated && len(sentences) > 0 {
		d.FirstSentence = wordCount(sentences[0])
		d.AvgSentence = words / len(sentences)
	}
	switch {
	case d.WPM > 175:
		d.Notes = append(d.Notes, fmt.Sprintf("%d words a minute is fast; aim for 130 to 160 and pause after key points", d.WPM))
	case d.WPM > 0 && d.WPM < 105:
		d.Notes = append(d.Notes, fmt.Sprintf("%d words a minute is slow; long pauses read as unsure. Aim for 130 to 160", d.WPM))
	}
	if d.FillersPer100 > 3 {
		d.Notes = append(d.Notes, fmt.Sprintf("%.0f filler words per 100 (um, like, basically); replace them with a silent pause", d.FillersPer100))
	}
	if d.Hedges >= 3 {
		d.Notes = append(d.Notes, fmt.Sprintf("%d hedges (I think, maybe, just, kind of); say it like you mean it", d.Hedges))
	}
	if d.FirstSentence > 30 && len(sentences) > 1 {
		d.Notes = append(d.Notes, fmt.Sprintf("your first sentence is %d words; lead with the point in under 20", d.FirstSentence))
	}
	if d.AvgSentence > 28 {
		d.Notes = append(d.Notes, fmt.Sprintf("sentences average %d words; shorter sentences are easier to follow out loud", d.AvgSentence))
	}
	return d
}
