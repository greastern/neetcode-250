// Package ws knows the shape of this workspace: where the repo root is, which problem you're
// working on right now (the solution file you saved most recently), and how to run it
// through leetgo or go test and read the verdict. The coach CLI and the AI panel share it.
package ws

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Root finds the repo root (the directory whose go.mod declares module gym).
func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if b, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil && strings.HasPrefix(string(b), "module gym") {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("not inside the interview-gym repo")
		}
		dir = parent
	}
}

// Current is the problem you're working on.
type Current struct {
	Number   int       `json:"number"`
	Lang     string    `json:"lang"`   // go | swift
	Source   string    `json:"source"` // leetgo | scaffold | variant
	Dir      string    `json:"dir"`    // relative to root
	File     string    `json:"file"`   // relative to root
	Modified time.Time `json:"modified"`
}

var (
	leadingDigits = regexp.MustCompile(`^0*(\d+)`)
	lcDir         = regexp.MustCompile(`^lc(\d+)_`)
	lcSwift       = regexp.MustCompile(`^LC(\d+)\.swift$`)
	variantDir    = regexp.MustCompile(`^v(\d+)_\d+$`)
)

// Detect returns the most recently saved solution file in the workspace.
func Detect(root string) (*Current, error) {
	var best *Current
	consider := func(c *Current) {
		if best == nil || c.Modified.After(best.Modified) {
			best = c
		}
	}
	walk := func(base string, fn func(rel string, d fs.DirEntry, mod time.Time)) {
		_ = filepath.WalkDir(filepath.Join(root, base), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() && (d.Name() == "_answer" || d.Name() == ".build") {
				return filepath.SkipDir
			}
			if d.IsDir() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			fn(rel, d, info.ModTime())
			return nil
		})
	}
	// leetgo layout: leetcode/<lang>/<0217.contains-duplicate>/solution.<ext>
	for _, lang := range []string{"go", "swift"} {
		walk(filepath.Join("leetcode", lang), func(rel string, d fs.DirEntry, mod time.Time) {
			name := d.Name()
			if strings.HasSuffix(name, "_test.go") || !(strings.HasSuffix(name, ".go") || strings.HasSuffix(name, ".swift")) {
				return
			}
			parent := filepath.Base(filepath.Dir(rel))
			if m := leadingDigits.FindStringSubmatch(parent); m != nil {
				n, _ := strconv.Atoi(m[1])
				consider(&Current{Number: n, Lang: lang, Source: "leetgo", Dir: filepath.Dir(rel), File: rel, Modified: mod})
			}
		})
	}
	// this repo's own scaffold and AI-generated variants
	walk(filepath.Join("go", "problems"), func(rel string, d fs.DirEntry, mod time.Time) {
		if d.Name() != "solution.go" {
			return
		}
		parent := filepath.Base(filepath.Dir(rel))
		if m := lcDir.FindStringSubmatch(parent); m != nil {
			n, _ := strconv.Atoi(m[1])
			consider(&Current{Number: n, Lang: "go", Source: "scaffold", Dir: filepath.Dir(rel), File: rel, Modified: mod})
		} else if m := variantDir.FindStringSubmatch(parent); m != nil {
			n, _ := strconv.Atoi(m[1])
			consider(&Current{Number: n, Lang: "go", Source: "variant", Dir: filepath.Dir(rel), File: rel, Modified: mod})
		}
	})
	walk(filepath.Join("swift", "Sources", "Problems"), func(rel string, d fs.DirEntry, mod time.Time) {
		if m := lcSwift.FindStringSubmatch(d.Name()); m != nil {
			n, _ := strconv.Atoi(m[1])
			consider(&Current{Number: n, Lang: "swift", Source: "scaffold", Dir: filepath.Dir(rel), File: rel, Modified: mod})
		}
	})
	if best == nil {
		return nil, errors.New("no solution file found yet: run `go run ./coach new <number>` first")
	}
	return best, nil
}

// Statement returns the problem description leetgo saved next to the code, if any.
func (c *Current) Statement(root string) string {
	for _, name := range []string{"question.md", "README.md"} {
		if b, err := os.ReadFile(filepath.Join(root, c.Dir, name)); err == nil {
			return string(b)
		}
	}
	return ""
}

// Verdict is the result of a run, in LeetCode's vocabulary.
type Verdict struct {
	Mode    string    `json:"mode"`   // local | remote | submit
	Status  string    `json:"status"` // Accepted, Wrong Answer, Time Limit Exceeded, ..., Passed, Failed
	Passed  bool      `json:"passed"`
	Command string    `json:"command"`
	Output  string    `json:"output"`
	At      time.Time `json:"at"`
}

var statuses = []string{"Compile Error", "Runtime Error", "Time Limit Exceeded", "Memory Limit Exceeded",
	"Output Limit Exceeded", "Wrong Answer", "Accepted"}

// ParseVerdict reads leetgo's or go test's output.
func ParseVerdict(mode, out string, runErr error) Verdict {
	v := Verdict{Mode: mode, Output: out, At: time.Now()}
	lower := strings.ToLower(out)
	if mode != "local" {
		for _, s := range statuses {
			if strings.Contains(lower, strings.ToLower(s)) {
				v.Status = s
				break
			}
		}
		if v.Status == "" {
			v.Status = "Unknown (see output)"
			if runErr != nil {
				v.Status = "Error"
			}
		}
		v.Passed = v.Status == "Accepted"
		return v
	}
	failed := runErr != nil || strings.Contains(lower, "fail") || strings.Contains(lower, "wrong answer") ||
		strings.Contains(lower, "panic")
	skipped := strings.Contains(out, "SKIP") || strings.Contains(out, "no test files")
	switch {
	case failed:
		v.Status = "Failed"
	case skipped:
		v.Status = "No tests ran"
	default:
		v.Status, v.Passed = "Passed", true
	}
	return v
}

// Command builds the command for a run mode.
func (c *Current) Command(mode string) ([]string, error) {
	switch c.Source {
	case "leetgo":
		if _, err := exec.LookPath("leetgo"); err != nil {
			return nil, errors.New("leetgo isn't installed: go install github.com/j178/leetgo@latest (then: go run ./coach setup)")
		}
		id := strconv.Itoa(c.Number)
		switch mode {
		case "local":
			if c.Lang != "go" {
				return nil, errors.New("leetgo can't run Swift locally; use `coach run -remote` (runs on LeetCode) or `coach submit`")
			}
			return []string{"leetgo", "test", id, "-L", "-l", c.Lang}, nil
		case "remote":
			return []string{"leetgo", "test", id, "-l", c.Lang}, nil
		case "submit":
			return []string{"leetgo", "submit", id, "-l", c.Lang}, nil
		}
	default:
		if mode != "local" {
			return nil, errors.New("this problem was scaffolded without leetgo, so it can't be sent to LeetCode from here; paste it into leetcode.com, or re-create it with leetgo (coach new <n>)")
		}
		if c.Lang == "swift" {
			return []string{"sh", "-c", fmt.Sprintf("cd swift && swift test --filter LC%dTests", c.Number)}, nil
		}
		return []string{"go", "test", "./" + c.Dir + "/"}, nil
	}
	return nil, fmt.Errorf("unknown mode %q", mode)
}

// Run executes a mode and returns the verdict.
func Run(root string, c *Current, mode string) Verdict {
	cmd, err := c.Command(mode)
	if err != nil {
		return Verdict{Mode: mode, Status: "Not run", Output: err.Error(), At: time.Now()}
	}
	x := exec.Command(cmd[0], cmd[1:]...)
	x.Dir = root
	var buf bytes.Buffer
	x.Stdout, x.Stderr = &buf, &buf
	err = x.Run()
	v := ParseVerdict(mode, buf.String(), err)
	v.Command = strings.Join(cmd, " ")
	return v
}

// Banner renders a verdict the way LeetCode shows it.
func (v Verdict) Banner() string {
	icon := "❌"
	if v.Passed {
		icon = "✅"
	}
	where := map[string]string{"local": "local tests", "remote": "LeetCode test run", "submit": "LeetCode submission"}[v.Mode]
	return fmt.Sprintf("%s  %s  (%s)", icon, v.Status, where)
}
