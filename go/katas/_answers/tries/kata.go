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
	//stub: return &Trie{}
	return &Trie{children: map[rune]*Trie{}}
	//end
}

// Insert adds word.
func (t *Trie) Insert(word string) {
	//stub:
	cur := t
	for _, r := range word {
		next, ok := cur.children[r]
		if !ok {
			next = NewTrie()
			cur.children[r] = next
		}
		cur = next
	}
	cur.end = true
	//end
}

// Contains reports whether word was inserted (as a whole word).
func (t *Trie) Contains(word string) bool {
	//stub: return false
	n := t.walk(word)
	return n != nil && n.end
	//end
}

// HasPrefix reports whether any inserted word starts with prefix.
func (t *Trie) HasPrefix(prefix string) bool {
	//stub: return false
	return t.walk(prefix) != nil
	//end
}

// walk is a helper you may want: follow s and return the node you end on, or nil.
func (t *Trie) walk(s string) *Trie {
	//stub: return nil
	cur := t
	for _, r := range s {
		cur = cur.children[r]
		if cur == nil {
			return nil
		}
	}
	return cur
	//end
}
