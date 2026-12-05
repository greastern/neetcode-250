// Kata L0 · 1-D Dynamic Programming
// Goal: the same answer two ways: top-down memo and bottom-up table
// Run:  go test ./go/katas/dp_1d/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/dp_1d/ — log the kata as "hint" if you peek.
package dp1d

// FibMemo returns the nth Fibonacci number (Fib(0)=0, Fib(1)=1) using recursion plus a
// memo map, so each n is computed once.
func FibMemo(n int) int {
	//stub: return -1
	memo := map[int]int{}
	var f func(int) int
	f = func(k int) int {
		if k < 2 {
			return k
		}
		if v, ok := memo[k]; ok {
			return v
		}
		memo[k] = f(k-1) + f(k-2)
		return memo[k]
	}
	return f(n)
	//end
}

// FibTable does the same bottom-up with two variables (O(1) space).
func FibTable(n int) int {
	//stub: return -1
	a, b := 0, 1
	for i := 0; i < n; i++ {
		a, b = b, a+b
	}
	return a
	//end
}
