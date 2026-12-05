package tries

import (
	"testing"
)

// Flip to true when you start this kata. Every test below is skipped until you do.
const begun = false

func start(t *testing.T) {
	t.Helper()
	if !begun {
		t.Skip("kata not started: set begun = true at the top of kata_test.go")
	}
}

func TestTrie(t *testing.T) {
	start(t)
	tr := NewTrie()
	for _, w := range []string{"car", "card", "care", "dog"} {
		tr.Insert(w)
	}
	for w, want := range map[string]bool{"car": true, "card": true, "ca": false, "cards": false, "dog": true, "": false} {
		if got := tr.Contains(w); got != want {
			t.Errorf("Contains(%q) = %v, want %v", w, got, want)
		}
	}
	for p, want := range map[string]bool{"ca": true, "car": true, "do": true, "x": false, "cart": false, "": true} {
		if got := tr.HasPrefix(p); got != want {
			t.Errorf("HasPrefix(%q) = %v, want %v", p, got, want)
		}
	}
}
