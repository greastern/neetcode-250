package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"gym/internal/activity"
)

// Keeping the bank current. New questions come from places that allow automated
// collection, plus reports you paste yourself:
//   - open GitHub question collections (read through the GitHub contents API), weekly
//   - Hacker News comments where people describe interviews (the public Algolia HN API), daily
//   - "Paste a report": Glassdoor, Blind, LeetCode Discuss, Reddit, Discord, a recruiter
//     email, or your own notes after a real interview. Glassdoor and Blind forbid scraping
//     and Reddit has closed its feeds, so those come in by paste only.
// Each found question is either matched to one you already have (it becomes a new way of
// asking it, and its "seen" count goes up) or classified by the local model into a role,
// section and format with a draft checklist, and put in your inbox to accept or hide.
// Everything lives in progress/bank/; sources are editable in progress/bank/sources.json.

type BankSource struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"` // github | hn
	Repo    string `json:"repo,omitempty"`
	Path    string `json:"path,omitempty"`  // a file or a folder of .md files
	Query   string `json:"query,omitempty"` // hn search text
	Role    string `json:"role,omitempty"`  // a hint for classification
	License string `json:"license,omitempty"`
	Every   string `json:"every"` // daily | weekly
	Enabled bool   `json:"enabled"`
}

var defaultSources = []BankSource{
	{ID: "h5bp-fe", Name: "h5bp Front-end Developer Interview Questions", Kind: "github", Repo: "h5bp/Front-end-Developer-Interview-Questions", Path: "src/questions", Role: "frontend", License: "MIT", Every: "weekly", Enabled: true},
	{ID: "sudheerj-js", Name: "sudheerj JavaScript interview questions", Kind: "github", Repo: "sudheerj/javascript-interview-questions", Path: "README.md", Role: "frontend", Every: "weekly", Enabled: true},
	{ID: "sudheerj-react", Name: "sudheerj React interview questions", Kind: "github", Repo: "sudheerj/reactjs-interview-questions", Path: "README.md", Role: "frontend", Every: "weekly", Enabled: true},
	{ID: "backend-arialdo", Name: "Back-End Developer Interview Questions", Kind: "github", Repo: "arialdomartini/Back-End-Developer-Interview-Questions", Path: "README.md", Role: "backend", License: "GPL-2.0", Every: "weekly", Enabled: true},
	{ID: "ios-patelrohan", Name: "iOS Interview Questions (patelrohan)", Kind: "github", Repo: "patelrohan/ios-interview-questions", Path: "README.md", Role: "ios", Every: "weekly", Enabled: true},
	{ID: "ios-codepath", Name: "iOS Interview Questions (onthecodepath)", Kind: "github", Repo: "onthecodepath/iOS-Interview-Questions", Path: "README.md", Role: "ios", Every: "weekly", Enabled: true},
	{ID: "swiftui-qs", Name: "SwiftUI interview questions", Kind: "github", Repo: "shobhakartiwari/swiftui-interview-questions", Path: "README.md", Role: "ios", Every: "weekly", Enabled: true},
	{ID: "tih-behavioral", Name: "Tech Interview Handbook: behavioral questions", Kind: "github", Repo: "yangshun/tech-interview-handbook", Path: "apps/website/contents/behavioral-interview-questions.md", Role: "all", License: "MIT", Every: "weekly", Enabled: true},
	{ID: "hn-se", Name: "Hacker News: sales and solutions engineer interviews", Kind: "hn", Query: "\"sales engineer\" interview", Role: "se", Every: "daily", Enabled: true},
	{ID: "hn-se2", Name: "Hacker News: solutions engineer interviews", Kind: "hn", Query: "\"solutions engineer\" interview", Role: "se", Every: "daily", Enabled: true},
	{ID: "hn-ios", Name: "Hacker News: iOS interviews", Kind: "hn", Query: "iOS interview asked", Role: "ios", Every: "daily", Enabled: true},
	{ID: "hn-fe", Name: "Hacker News: frontend interviews", Kind: "hn", Query: "frontend interview asked", Role: "frontend", Every: "daily", Enabled: true},
	{ID: "hn-be", Name: "Hacker News: backend and system design interviews", Kind: "hn", Query: "system design interview asked", Role: "backend", Every: "daily", Enabled: true},
}

type SeenAt struct {
	Source string    `json:"source"`
	URL    string    `json:"url,omitempty"`
	At     time.Time `json:"at"`
}

// CommunityQ is a question found in the wild that isn't in the built-in bank.
type CommunityQ struct {
	Question
	Status    string    `json:"status"` // inbox | accepted | hidden
	Seen      int       `json:"seen"`
	Sources   []SeenAt  `json:"sources"`
	FirstSeen time.Time `json:"firstSeen"`
	LastSeen  time.Time `json:"lastSeen"`
}

type pendingQ struct {
	Text   string    `json:"text"`
	Source string    `json:"source"`
	URL    string    `json:"url,omitempty"`
	Role   string    `json:"role,omitempty"`
	At     time.Time `json:"at"`
}

type Rewording struct {
	Text   string    `json:"text"`
	Source string    `json:"source"` // a source id, "paste", or "generated"
	URL    string    `json:"url,omitempty"`
	At     time.Time `json:"at"`
}

type Community struct {
	Items   []CommunityQ         `json:"items"`
	Pending []pendingQ           `json:"pending"`
	Seen    map[string]int       `json:"seen"`    // built-in question id -> times found in the wild
	LastRun map[string]time.Time `json:"lastRun"` // source id -> last fetch
	Hashes  map[string]bool      `json:"hashes"`  // question text + source already processed
}

func bankDir(root string) string { return filepath.Join(root, "progress", "bank") }

func loadCommunity(root string) *Community {
	c := &Community{}
	if b, err := os.ReadFile(filepath.Join(bankDir(root), "community.json")); err == nil {
		_ = json.Unmarshal(b, c)
	}
	if c.Seen == nil {
		c.Seen = map[string]int{}
	}
	if c.LastRun == nil {
		c.LastRun = map[string]time.Time{}
	}
	if c.Hashes == nil {
		c.Hashes = map[string]bool{}
	}
	return c
}

func (c *Community) save(root string) {
	_ = os.MkdirAll(bankDir(root), 0o755)
	b, _ := json.MarshalIndent(c, "", " ")
	_ = os.WriteFile(filepath.Join(bankDir(root), "community.json"), b, 0o644)
}

func (c *Community) byID(id string) *CommunityQ {
	for i := range c.Items {
		if c.Items[i].ID == id {
			return &c.Items[i]
		}
	}
	return nil
}

func loadSources(root string) []BankSource {
	path := filepath.Join(bankDir(root), "sources.json")
	var s []BankSource
	if b, err := os.ReadFile(path); err == nil && json.Unmarshal(b, &s) == nil && len(s) > 0 {
		return s
	}
	_ = os.MkdirAll(bankDir(root), 0o755)
	b, _ := json.MarshalIndent(defaultSources, "", " ")
	_ = os.WriteFile(path, b, 0o644)
	return append([]BankSource(nil), defaultSources...)
}

func loadVariants(root string) map[string][]Rewording {
	v := map[string][]Rewording{}
	if b, err := os.ReadFile(filepath.Join(bankDir(root), "variants.json")); err == nil {
		_ = json.Unmarshal(b, &v)
	}
	return v
}

func saveVariants(root string, v map[string][]Rewording) {
	_ = os.MkdirAll(bankDir(root), 0o755)
	b, _ := json.MarshalIndent(v, "", " ")
	_ = os.WriteFile(filepath.Join(bankDir(root), "variants.json"), b, 0o644)
}

func addVariant(v map[string][]Rewording, id string, nv Rewording) bool {
	n := normQ(nv.Text)
	for _, x := range v[id] {
		if normQ(x.Text) == n {
			return false
		}
	}
	v[id] = append(v[id], nv)
	return true
}

// allQuestions is the built-in bank plus community questions you've accepted.
func (p *Panel) allQuestions() []Question {
	out := append([]Question(nil), p.packs.Questions...)
	for _, c := range loadCommunity(p.root).Items {
		if c.Status == "accepted" {
			out = append(out, c.Question)
		}
	}
	return out
}

// ======================================================================= matching

var stopwords = map[string]bool{}

func init() {
	for _, w := range strings.Fields("a an the and or of to in on for with is are was were be been do does did you your yours me my i we our us it its this that these those what how why when which who can could would should will about any some have has had there their them they from as at by into than then so if not no yes give tell describe explain walk through example time") {
		stopwords[w] = true
	}
}

func normQ(s string) string {
	return strings.Join(wordRe.FindAllString(strings.ToLower(s), -1), " ")
}

func stem(w string) string {
	for _, suf := range []string{"ing", "ed", "es", "s"} {
		if len(w) > len(suf)+3 && strings.HasSuffix(w, suf) {
			return strings.TrimSuffix(w, suf)
		}
	}
	return w
}

func keyTerms(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range wordRe.FindAllString(strings.ToLower(s), -1) {
		if !stopwords[w] && len(w) > 1 {
			out[stem(w)] = true
		}
	}
	return out
}

// similarity is the Dice overlap of the two questions' key terms, 0 to 1.
func similarity(a, b string) float64 {
	A, B := keyTerms(a), keyTerms(b)
	if len(A) == 0 || len(B) == 0 {
		return 0
	}
	n := 0
	for w := range A {
		if B[w] {
			n++
		}
	}
	return 2 * float64(n) / float64(len(A)+len(B))
}

type match struct {
	ID    string
	Text  string
	Score float64
}

// closest returns the most similar existing questions, built-in and community.
func closest(text string, qs []Question, variants map[string][]Rewording, k int) []match {
	var ms []match
	for _, q := range qs {
		best := similarity(text, q.Q)
		for _, v := range variants[q.ID] {
			best = max(best, similarity(text, v.Text))
		}
		ms = append(ms, match{q.ID, q.Q, best})
	}
	sort.Slice(ms, func(i, j int) bool { return ms[i].Score > ms[j].Score })
	if len(ms) > k {
		ms = ms[:k]
	}
	return ms
}

// ======================================================================= extracting questions

var (
	mdLinkRe    = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	mdMarkRe    = regexp.MustCompile("[*_`#>|]+")
	listPrefix  = regexp.MustCompile(`^\s*([-*+]|\d+[.)]|#{1,6}|\|)\s*`)
	questionish = regexp.MustCompile(`(?i)^(what|why|how|explain|describe|tell me|walk me|design|implement|write|when|can you|could you|have you|give an|give me|difference|compare|is it|do you|would you|which|where|who)\b`)
	htmlTagRe   = regexp.MustCompile(`<[^>]+>`)
)

// questionsFromMarkdown pulls question-like lines out of a markdown question list.
func questionsFromMarkdown(md string) []string {
	var out []string
	seen := map[string]bool{}
	for _, line := range strings.Split(md, "\n") {
		l := listPrefix.ReplaceAllString(line, "")
		l = mdLinkRe.ReplaceAllString(l, "$1")
		l = strings.TrimSpace(mdMarkRe.ReplaceAllString(l, ""))
		l = strings.TrimSpace(strings.TrimLeft(l, "0123456789. )"))
		n := wordCount(l)
		if n < 4 || n > 40 || strings.HasPrefix(l, "http") {
			continue
		}
		if !strings.HasSuffix(l, "?") && !questionish.MatchString(l) {
			continue
		}
		if k := normQ(l); !seen[k] {
			seen[k] = true
			out = append(out, l)
		}
	}
	return out
}

var httpClient = &http.Client{Timeout: 20 * time.Second}

func getBody(u string, accept string) ([]byte, error) {
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "interview-gym (personal study tool)")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%s: HTTP %d", u, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

// GitHub and HN base URLs, replaceable in tests.
var (
	githubAPI = "https://api.github.com"
	hnAPI     = "https://hn.algolia.com/api/v1"
)

type rawItem struct {
	Text string // a question, or a narrative to extract questions from
	URL  string
	Narr bool
}

func fetchSource(s BankSource, since time.Time) ([]rawItem, error) {
	switch s.Kind {
	case "github":
		b, err := getBody(fmt.Sprintf("%s/repos/%s/contents/%s", githubAPI, s.Repo, s.Path), "application/vnd.github+json")
		if err != nil {
			return nil, err
		}
		var files []struct {
			Name        string `json:"name"`
			Type        string `json:"type"`
			DownloadURL string `json:"download_url"`
			HTMLURL     string `json:"html_url"`
		}
		if b[0] == '{' { // a single file
			var f struct {
				Name        string `json:"name"`
				Type        string `json:"type"`
				DownloadURL string `json:"download_url"`
				HTMLURL     string `json:"html_url"`
			}
			_ = json.Unmarshal(b, &f)
			files = append(files, f)
		} else if err := json.Unmarshal(b, &files); err != nil {
			return nil, err
		}
		var out []rawItem
		for _, f := range files {
			if f.Type != "file" || !strings.HasSuffix(strings.ToLower(f.Name), ".md") || f.DownloadURL == "" {
				continue
			}
			md, err := getBody(f.DownloadURL, "")
			if err != nil {
				return out, err
			}
			for _, q := range questionsFromMarkdown(string(md)) {
				out = append(out, rawItem{Text: q, URL: f.HTMLURL})
			}
		}
		return out, nil
	case "hn":
		u := fmt.Sprintf("%s/search_by_date?query=%s&tags=comment&hitsPerPage=40&numericFilters=created_at_i>%d",
			hnAPI, url.QueryEscape(s.Query), since.Unix())
		b, err := getBody(u, "")
		if err != nil {
			return nil, err
		}
		var res struct {
			Hits []struct {
				ObjectID    string `json:"objectID"`
				CommentText string `json:"comment_text"`
			} `json:"hits"`
		}
		if err := json.Unmarshal(b, &res); err != nil {
			return nil, err
		}
		var out []rawItem
		for _, h := range res.Hits {
			t := html.UnescapeString(htmlTagRe.ReplaceAllString(strings.ReplaceAll(h.CommentText, "<p>", "\n"), ""))
			if wordCount(t) < 25 || !regexp.MustCompile(`(?i)\b(asked|interview(ed|er)?|question)\b`).MatchString(t) {
				continue
			}
			out = append(out, rawItem{Text: truncate(t, 2500), URL: "https://news.ycombinator.com/item?id=" + h.ObjectID, Narr: true})
		}
		return out, nil
	}
	return nil, fmt.Errorf("unknown source kind %q", s.Kind)
}

const extractPrompt = `Below is a post where someone describes a job interview or a question list. Extract every interview question the author says was asked (or lists as asked). Rewrite each as the question itself, one sentence, as the interviewer would say it. Skip anything that isn't a question a candidate had to answer. If there are none, return [].
Return ONLY a JSON array of strings.`

func extractQuestions(l *LLM, text string) ([]string, error) {
	out, err := l.Chat([]Message{{Role: "system", Content: extractPrompt}, {Role: "user", Content: text}}, 0.1, 900, nil)
	if err != nil {
		return nil, err
	}
	out = stripThinking(out)
	i, j := strings.Index(out, "["), strings.LastIndex(out, "]")
	if i < 0 || j <= i {
		return nil, fmt.Errorf("no JSON array from the model")
	}
	var qs []string
	if err := json.Unmarshal([]byte(out[i:j+1]), &qs); err != nil {
		return nil, err
	}
	var clean []string
	for _, q := range qs {
		if q = strings.TrimSpace(q); wordCount(q) >= 3 {
			clean = append(clean, q)
		}
	}
	return clean, nil
}

// ======================================================================= the refresh

type RefreshReport struct {
	Fetched  int      `json:"fetched"`
	Matched  int      `json:"matched"` // became a new way of asking a question you have
	New      int      `json:"new"`     // new questions in your inbox
	Waiting  int      `json:"waiting"` // found, waiting for the model to classify
	Errors   []string `json:"errors"`
	Sources  []string `json:"sources"`
	Skipped  int      `json:"skipped"`
	Duration string   `json:"duration"`
}

func due(s BankSource, last time.Time, now time.Time) bool {
	gap := 20 * time.Hour
	if s.Every == "weekly" {
		gap = 6*24*time.Hour + 12*time.Hour
	}
	return now.Sub(last) >= gap
}

// refreshBank fetches due sources (or all, with force), matches what it finds, and has
// the model classify up to limit new questions.
func refreshBank(root string, l *LLM, p *Packs, force bool, limit int, log io.Writer) *RefreshReport {
	start := time.Now()
	rep := &RefreshReport{}
	c := loadCommunity(root)
	for _, s := range loadSources(root) {
		if !s.Enabled || (!force && !due(s, c.LastRun[s.ID], start)) {
			continue
		}
		since := c.LastRun[s.ID]
		if since.IsZero() {
			since = start.AddDate(0, 0, -30)
		}
		fmt.Fprintf(log, "Reading %s…\n", s.Name)
		items, err := fetchSource(s, since)
		if err != nil {
			rep.Errors = append(rep.Errors, s.Name+": "+err.Error())
			continue
		}
		c.LastRun[s.ID] = start
		rep.Sources = append(rep.Sources, s.Name)
		for _, it := range items {
			texts := []string{it.Text}
			if it.Narr {
				h := hashKey(it.Text, it.URL)
				if c.Hashes[h] {
					continue
				}
				c.Hashes[h] = true
				qs, err := extractQuestions(l, it.Text)
				if err != nil {
					rep.Errors = append(rep.Errors, s.Name+": "+err.Error())
					continue
				}
				texts = qs
			}
			for _, t := range texts {
				h := hashKey(t, s.ID)
				if c.Hashes[h] {
					rep.Skipped++
					continue
				}
				c.Hashes[h] = true
				rep.Fetched++
				c.Pending = append(c.Pending, pendingQ{Text: t, Source: s.ID, URL: it.URL, Role: s.Role, At: start})
			}
		}
	}
	c.save(root)
	processPending(root, l, p, c, limit, rep, log)
	rep.Duration = time.Since(start).Round(time.Second).String()
	activity.Add(root, activity.Event{Type: activity.BankRefresh, Detail: fmt.Sprintf("%d found · %d matched · %d new · %d waiting", rep.Fetched, rep.Matched, rep.New, rep.Waiting),
		Notes: rep.Errors})
	return rep
}

// ingestPaste takes a report you pasted (Glassdoor, Blind, Reddit, your own notes).
func ingestPaste(root string, l *LLM, p *Packs, text, label, role string, log io.Writer) (*RefreshReport, error) {
	rep := &RefreshReport{}
	qs, err := extractQuestions(l, text)
	if err != nil {
		return nil, err
	}
	c := loadCommunity(root)
	now := time.Now()
	if label == "" {
		label = "paste"
	}
	for _, q := range qs {
		rep.Fetched++
		c.Pending = append(c.Pending, pendingQ{Text: q, Source: label, Role: role, At: now})
	}
	processPending(root, l, p, c, 60, rep, log)
	activity.Add(root, activity.Event{Type: activity.BankRefresh, Detail: fmt.Sprintf("pasted report (%s): %d questions · %d matched · %d new", label, rep.Fetched, rep.Matched, rep.New)})
	return rep, nil
}

func hashKey(parts ...string) string {
	h := sha1.Sum([]byte(normQ(strings.Join(parts, "|"))))
	return hex.EncodeToString(h[:8])
}

const classifyPrompt = `You sort interview questions into a question bank. For each NEW question decide:
- "same_as": the id of a CANDIDATE that asks the same thing in different words (same skill tested, same kind of answer), or "" if none truly matches.
- "keep": false if it's not a real interview question (a heading, a statement, spam, too vague).
- For questions that are kept and not the same as a candidate: "role" (one of: %s), "section" (one of the sections listed for that role), "format" (one of: %s), "tests" (one sentence: what the interviewer is really testing), "ten" (3 to 5 short items a 10/10 answer must contain), "flags" (0 to 2 red flags).
Sections by role:
%s
Return ONLY a JSON array, one object per NEW question, in order: [{"i": 0, "keep": true, "same_as": "", "role": "", "section": "", "format": "", "tests": "", "ten": [], "flags": []}]`

type classified struct {
	I       int      `json:"i"`
	Keep    bool     `json:"keep"`
	SameAs  string   `json:"same_as"`
	Role    string   `json:"role"`
	Section string   `json:"section"`
	Format  string   `json:"format"`
	Tests   string   `json:"tests"`
	Ten     []string `json:"ten"`
	Flags   []string `json:"flags"`
}

func processPending(root string, l *LLM, p *Packs, c *Community, limit int, rep *RefreshReport, log io.Writer) {
	variants := loadVariants(root)
	known := append([]Question(nil), p.Questions...)
	for _, it := range c.Items {
		known = append(known, it.Question)
	}
	now := time.Now()
	seenAt := func(src, u string) SeenAt { return SeenAt{Source: src, URL: u, At: now} }
	bump := func(id string, pq pendingQ) {
		if it := c.byID(id); it != nil {
			it.Seen++
			it.LastSeen = now
			it.Sources = append(it.Sources, seenAt(pq.Source, pq.URL))
		} else {
			c.Seen[id]++
		}
		if normQ(pq.Text) != normQ(findText(known, id)) {
			addVariant(variants, id, Rewording{Text: pq.Text, Source: pq.Source, URL: pq.URL, At: now})
		}
		rep.Matched++
	}

	// 1. Near-identical wording: match without the model.
	var rest []pendingQ
	for _, pq := range c.Pending {
		if ms := closest(pq.Text, known, variants, 1); len(ms) > 0 && ms[0].Score >= 0.75 {
			bump(ms[0].ID, pq)
			continue
		}
		rest = append(rest, pq)
	}

	// 2. The model decides the rest, in batches, up to the limit.
	roles := []string{"se", "backend", "ios", "frontend", "all"}
	var secLines strings.Builder
	for _, r := range p.Roles.Roles {
		fmt.Fprintf(&secLines, "- %s: %s\n", r.ID, strings.Join(p.RoleSections(r.ID), ", "))
	}
	fmt.Fprintf(&secLines, "- all: screen, behavioral, hm, project, pivot, reverse\n")
	var formats []string
	for f := range p.Roles.Formats {
		formats = append(formats, f)
	}
	sort.Strings(formats)
	sys := fmt.Sprintf(classifyPrompt, strings.Join(roles, ", "), strings.Join(formats, ", "), secLines.String())

	done := 0
	var waiting []pendingQ
	for len(rest) > 0 {
		n := min(10, len(rest))
		batch := rest[:n]
		if done >= limit {
			waiting = append(waiting, rest...)
			break
		}
		rest = rest[n:]
		var u strings.Builder
		for i, pq := range batch {
			fmt.Fprintf(&u, "NEW %d (source hint: role %s): %s\n", i, orDash(pq.Role), pq.Text)
			for _, m := range closest(pq.Text, known, variants, 3) {
				fmt.Fprintf(&u, "   CANDIDATE %s: %s\n", m.ID, m.Text)
			}
		}
		out, err := l.Chat([]Message{{Role: "system", Content: sys}, {Role: "user", Content: u.String()}}, 0.1, 2500, nil)
		var res []classified
		if err == nil {
			out = stripThinking(out)
			i, j := strings.Index(out, "["), strings.LastIndex(out, "]")
			if i >= 0 && j > i {
				err = json.Unmarshal([]byte(out[i:j+1]), &res)
			} else {
				err = fmt.Errorf("no JSON array")
			}
		}
		if err != nil {
			rep.Errors = append(rep.Errors, "classifying: "+err.Error())
			waiting = append(waiting, batch...)
			waiting = append(waiting, rest...)
			break
		}
		done += n
		fmt.Fprintf(log, "Sorted %d of %d new questions…\n", done, done+len(rest))
		for _, r := range res {
			if r.I < 0 || r.I >= len(batch) || !r.Keep {
				continue
			}
			pq := batch[r.I]
			if r.SameAs != "" && findText(known, r.SameAs) != "" {
				bump(r.SameAs, pq)
				continue
			}
			if _, ok := p.Roles.Formats[r.Format]; !ok {
				r.Format = "explain"
			}
			if _, ok := p.Roles.Sections[r.Section]; !ok || !contains(roles, r.Role) || len(r.Ten) < 2 {
				continue
			}
			prefix := map[string]string{"se": "SE", "backend": "BE", "ios": "IOS", "frontend": "FE", "all": "SH"}[r.Role]
			q := Question{ID: "C-" + prefix + "-" + hashKey(pq.Text)[:6], Role: r.Role, Section: r.Section, Q: pq.Text,
				Tests: r.Tests, Format: r.Format, Ten: r.Ten, Flags: r.Flags, Level: 2}
			if c.byID(q.ID) != nil {
				continue
			}
			c.Items = append(c.Items, CommunityQ{Question: q, Status: "inbox", Seen: 1, Sources: []SeenAt{seenAt(pq.Source, pq.URL)},
				FirstSeen: now, LastSeen: now})
			known = append(known, q)
			rep.New++
		}
	}
	c.Pending = waiting
	rep.Waiting = len(waiting)
	c.save(root)
	saveVariants(root, variants)
}

func findText(qs []Question, id string) string {
	for _, q := range qs {
		if q.ID == id {
			return q.Q
		}
	}
	return ""
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// ======================================================================= rewordings

// variantFor returns another way of asking q: a real one found in the wild if there is
// one, otherwise one the model writes (and that gets saved).
func (p *Panel) variantFor(q *Question, generate bool) string {
	vs := loadVariants(p.root)
	if list := vs[q.ID]; len(list) > 0 && (!generate || rand.Intn(3) > 0) {
		return list[rand.Intn(len(list))].Text
	}
	if !generate {
		return q.Q
	}
	gen, err := generateVariants(p.llm, q)
	if err != nil || len(gen) == 0 {
		return q.Q
	}
	now := time.Now()
	for _, g := range gen {
		addVariant(vs, q.ID, Rewording{Text: g, Source: "generated", At: now})
	}
	saveVariants(p.root, vs)
	return gen[rand.Intn(len(gen))]
}

const rewordPrompt = `Rewrite this interview question 4 different ways that real interviewers use, keeping exactly what it tests: one casual, one formal, one framed as a specific scenario, and one that hides the question type (for example "What's a moment where..." instead of "Tell me about a time"). Return ONLY a JSON array of 4 strings.`

func generateVariants(l *LLM, q *Question) ([]string, error) {
	out, err := l.Chat([]Message{{Role: "system", Content: rewordPrompt}, {Role: "user", Content: q.Q + "\n(What it tests: " + q.Tests + ")"}}, 0.7, 500, nil)
	if err != nil {
		return nil, err
	}
	out = stripThinking(out)
	i, j := strings.Index(out, "["), strings.LastIndex(out, "]")
	if i < 0 || j <= i {
		return nil, fmt.Errorf("no JSON array")
	}
	var vs []string
	err = json.Unmarshal([]byte(out[i:j+1]), &vs)
	return vs, err
}

// formatCues teaches you to hear the question type behind any wording.
var formatCues = map[string]string{
	"story":     `"Tell me about a time…", "Give me an example of…", "Describe a situation…", "Have you ever…", "What's a moment when…": they want ONE real story. Use STAR and end with a number.`,
	"pitch":     `"Why…", "Tell me about yourself", "What are you looking for…", "Why should we…": a short, confident pitch. Point first, one fact, hand back.`,
	"explain":   `"What is…", "Explain…", "How does … work?", "What's the difference between…": define it, how it works, a real example, when you wouldn't use it.`,
	"framework": `"How would you…", "How do you…", "Walk me through your approach…", "What's your process…": name your steps up front, then walk each one with an example.`,
	"roleplay":  `A customer's words in quotes, "What would you say if…", "Respond to…": talk TO them. Acknowledge, ask a question, answer with proof, agree a next step.`,
	"code":      `"Implement…", "Build…", "Write a function…": clarify, state the approach and edge cases, code, then test out loud.`,
	"ask":       `"Any questions for me?": two or three prepared, specific questions. Never "no".`,
}
