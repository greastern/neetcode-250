// Kata L0 · Bit Manipulation
// Goal: &, |, ^, <<, >> on fixed-width integers
// Run:  cd swift && swift test --filter BitsKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/BitsKata.swift — log the kata as "hint" if you peek.

public enum BitsKata {
    /// Is bit i (0 = least significant) of n set?
    public static func isSet(_ n: UInt32, _ i: Int) -> Bool {
        //stub: return false
        (n >> i) & 1 == 1
        //end
    }

    /// Count 1 bits without nonzeroBitCount. n &= n - 1 clears the lowest 1 bit.
    public static func popCount(_ n: UInt32) -> Int {
        //stub: return -1
        var n = n
        var c = 0
        while n != 0 {
            n &= n - 1
            c += 1
        }
        return c
        //end
    }

    /// 1, 2, 4, 8, ... (n <= 0 is false).
    public static func isPowerOfTwo(_ n: Int) -> Bool {
        //stub: return false
        n > 0 && n & (n - 1) == 0
        //end
    }

    /// Every value appears twice except one. Find it in O(1) space.
    public static func singleOdd(_ nums: [Int]) -> Int {
        //stub: return -1
        nums.reduce(0, ^)
        //end
    }
}
