// Kata L0 · Bit Manipulation
// Goal: &, |, ^, <<, >> and the n & (n-1) trick
// Run:  go test ./go/katas/bit_manipulation/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/bit_manipulation/ — log the kata as "hint" if you peek.
package bits

// IsSet reports whether bit i (0 = least significant) of n is 1.
func IsSet(n uint32, i int) bool {
	//stub: return false
	return n>>i&1 == 1
	//end
}

// PopCount counts 1 bits without math/bits. Try n &= n-1, which clears the lowest 1 bit.
func PopCount(n uint32) int {
	//stub: return -1
	c := 0
	for n != 0 {
		n &= n - 1
		c++
	}
	return c
	//end
}

// IsPowerOfTwo reports whether n is 1, 2, 4, 8, ... (n <= 0 is false).
func IsPowerOfTwo(n int) bool {
	//stub: return false
	return n > 0 && n&(n-1) == 0
	//end
}

// SingleOdd: every value appears twice except one. Return it in O(1) space (XOR).
func SingleOdd(nums []int) int {
	//stub: return -1
	x := 0
	for _, n := range nums {
		x ^= n
	}
	return x
	//end
}
