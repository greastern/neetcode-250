// Kata L0 · Backtracking
// Goal: choose → explore → un-choose, and pruning a branch early
// Run:  go test ./go/katas/backtracking/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/backtracking/ — log the kata as "hint" if you peek.
package backtracking

// BinaryStrings returns every string of n characters made of '0' and '1', in sorted order.
// Build it with a recursive helper that appends a choice, recurses, then removes the choice.
func BinaryStrings(n int) []string {
	//stub: return nil
	out := []string{}
	cur := []byte{}
	var build func()
	build = func() {
		if len(cur) == n {
			out = append(out, string(cur))
			return
		}
		for _, c := range []byte{'0', '1'} {
			cur = append(cur, c)
			build()
			cur = cur[:len(cur)-1]
		}
	}
	build()
	return out
	//end
}

// NoAdjacentOnes is BinaryStrings but skips any string with "11" in it. Don't generate and
// filter: refuse to place a '1' right after a '1' (that's pruning).
func NoAdjacentOnes(n int) []string {
	//stub: return nil
	out := []string{}
	cur := []byte{}
	var build func()
	build = func() {
		if len(cur) == n {
			out = append(out, string(cur))
			return
		}
		cur = append(cur, '0')
		build()
		cur = cur[:len(cur)-1]
		if len(cur) == 0 || cur[len(cur)-1] != '1' {
			cur = append(cur, '1')
			build()
			cur = cur[:len(cur)-1]
		}
	}
	build()
	return out
	//end
}
