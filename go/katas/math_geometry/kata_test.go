package mathgeo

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

func TestMath(t *testing.T) {
	start(t)
	if GCD(12, 18) != 6 || GCD(7, 0) != 7 || GCD(0, 5) != 5 || GCD(17, 5) != 1 {
		t.Error("GCD is wrong")
	}
	if DigitSum(0) != 0 || DigitSum(9875) != 29 {
		t.Error("DigitSum is wrong")
	}
	// 3x3: top-left goes to top-right, top-right to bottom-right
	if r, c := RotatedPosition(0, 0, 3); r != 0 || c != 2 {
		t.Errorf("(0,0) -> (%d,%d) want (0,2)", r, c)
	}
	if r, c := RotatedPosition(0, 2, 3); r != 2 || c != 2 {
		t.Errorf("(0,2) -> (%d,%d) want (2,2)", r, c)
	}
	if r, c := RotatedPosition(1, 0, 3); r != 0 || c != 1 {
		t.Errorf("(1,0) -> (%d,%d) want (0,1)", r, c)
	}
}
