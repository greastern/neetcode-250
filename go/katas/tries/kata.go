// Kata L0 · Tries
// Goal: a node holding a map of children, walking a word character by character
// Run:  go test ./go/katas/tries/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/tries/ — log the kata as "hint" if you peek.
package tries

// Trie stores words for prefix lookups.
type Trie struct {
	children map[rune]*Trie
	end      bool // a word ends here
}

// NewTrie returns an empty trie.
func NewTrie() *Trie {
	// TODO: implement
	return &Trie{}
}

// Insert adds word.
func (t *Trie) Insert(word string) {
	// TODO: implement
}

// Contains reports whether word was inserted (as a whole word).
func (t *Trie) Contains(word string) bool {
	// TODO: implement
	return false
}

// HasPrefix reports whether any inserted word starts with prefix.
func (t *Trie) HasPrefix(prefix string) bool {
	// TODO: implement
	return false
}

// walk is a helper you may want: follow s and return the node you end on, or nil.
func (t *Trie) walk(s string) *Trie {
	// TODO: implement
	return nil
}
