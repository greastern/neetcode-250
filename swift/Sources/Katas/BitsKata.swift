// Kata L0 · Bit Manipulation
// Goal: &, |, ^, <<, >> on fixed-width integers
// Run:  cd swift && swift test --filter BitsKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/BitsKata.swift — log the kata as "hint" if you peek.

public enum BitsKata {
    /// Is bit i (0 = least significant) of n set?
    public static func isSet(_ n: UInt32, _ i: Int) -> Bool {
        // TODO: implement
        return false
    }

    /// Count 1 bits without nonzeroBitCount. n &= n - 1 clears the lowest 1 bit.
    public static func popCount(_ n: UInt32) -> Int {
        // TODO: implement
        return -1
    }

    /// 1, 2, 4, 8, ... (n <= 0 is false).
    public static func isPowerOfTwo(_ n: Int) -> Bool {
        // TODO: implement
        return false
    }

    /// Every value appears twice except one. Find it in O(1) space.
    public static func singleOdd(_ nums: [Int]) -> Int {
        // TODO: implement
        return -1
    }
}
