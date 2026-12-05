package ws

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDetectNewestAcrossLayouts(t *testing.T) {
	root := t.TempDir()
	write := func(rel string, age time.Duration) {
		p := filepath.Join(root, rel)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte("x"), 0o644)
		when := time.Now().Add(-age)
		_ = os.Chtimes(p, when, when)
	}
	write("leetcode/go/0217.contains-duplicate/solution.go", 3*time.Hour)
	write("leetcode/go/0217.contains-duplicate/solution_test.go", time.Second)
	write("leetcode/swift/0853.car-fleet/solution.swift", time.Hour)
	write("go/problems/arrays_hashing/lc242_valid_anagram/solution.go", 2*time.Hour)
	c, err := Detect(root)
	if err != nil || c.Number != 853 || c.Lang != "swift" || c.Source != "leetgo" {
		t.Fatalf("got %+v %v", c, err)
	}
	write("go/problems/variants/v1_2/solution.go", time.Minute)
	if c, _ := Detect(root); c.Number != 1 || c.Source != "variant" {
		t.Fatalf("variant not detected: %+v", c)
	}
}

func TestParseVerdict(t *testing.T) {
	cases := []struct {
		mode, out string
		err       error
		want      string
		pass      bool
	}{
		{"submit", "Submitting...\n Accepted \n Runtime: 4 ms, faster than 90%", nil, "Accepted", true},
		{"submit", "Wrong Answer\n Input: [1,2]", nil, "Wrong Answer", false},
		{"remote", "Time Limit Exceeded", nil, "Time Limit Exceeded", false},
		{"local", "ok  \tleetcode/0217", nil, "Passed", true},
		{"local", "--- FAIL: TestSolution", errors.New("exit 1"), "Failed", false},
	}
	for _, c := range cases {
		v := ParseVerdict(c.mode, c.out, c.err)
		if v.Status != c.want || v.Passed != c.pass {
			t.Errorf("%s %q: got %s %v", c.mode, c.out, v.Status, v.Passed)
		}
	}
}
