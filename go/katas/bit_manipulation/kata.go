// Kata L0 · Bit Manipulation
// Goal: &, |, ^, <<, >> and the n & (n-1) trick
// Run:  go test ./go/katas/bit_manipulation/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/bit_manipulation/ — log the kata as "hint" if you peek.
package bits

// IsSet reports whether bit i (0 = least significant) of n is 1.
func IsSet(n uint32, i int) bool {
	// TODO: implement
	return false
}

// PopCount counts 1 bits without math/bits. Try n &= n-1, which clears the lowest 1 bit.
func PopCount(n uint32) int {
	// TODO: implement
	return -1
}

// IsPowerOfTwo reports whether n is 1, 2, 4, 8, ... (n <= 0 is false).
func IsPowerOfTwo(n int) bool {
	// TODO: implement
	return false
}

// SingleOdd: every value appears twice except one. Return it in O(1) space (XOR).
func SingleOdd(nums []int) int {
	// TODO: implement
	return -1
}
