// Kata L0 · Math & Geometry
// Goal: integer division and modulo, Euclid, and matrix index mapping
// Run:  go test ./go/katas/math_geometry/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/math_geometry/ — log the kata as "hint" if you peek.
package mathgeo

// GCD returns the greatest common divisor of a and b (both >= 0, not both 0). Use Euclid.
func GCD(a, b int) int {
	//stub: return -1
	for b != 0 {
		a, b = b, a%b
	}
	return a
	//end
}

// DigitSum returns the sum of the decimal digits of n (n >= 0) using % 10 and / 10.
func DigitSum(n int) int {
	//stub: return -1
	s := 0
	for n > 0 {
		s += n % 10
		n /= 10
	}
	return s
	//end
}

// RotatedPosition: rotating an n x n matrix 90° clockwise moves cell (r, c) where?
// (Work it out on a 3x3 drawing first. This is the key to Rotate Image, LeetCode 48.)
func RotatedPosition(r, c, n int) (int, int) {
	//stub: return -1, -1
	return c, n - 1 - r
	//end
}
