// Kata L0 · Math & Geometry
// Goal: integer / and %, Euclid, and matrix index mapping
// Run:  cd swift && swift test --filter MathKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/MathKata.swift — log the kata as "hint" if you peek.

public enum MathKata {
    /// Greatest common divisor (a, b >= 0, not both 0). Use Euclid.
    public static func gcd(_ a: Int, _ b: Int) -> Int {
        //stub: return -1
        var a = a
        var b = b
        while b != 0 { (a, b) = (b, a % b) }
        return a
        //end
    }

    /// Sum of decimal digits of n (n >= 0).
    public static func digitSum(_ n: Int) -> Int {
        //stub: return -1
        var n = n
        var s = 0
        while n > 0 {
            s += n % 10
            n /= 10
        }
        return s
        //end
    }

    /// Rotating an n x n matrix 90° clockwise moves (r, c) where? Draw a 3x3 first.
    public static func rotatedPosition(_ r: Int, _ c: Int, _ n: Int) -> (Int, Int) {
        //stub: return (-1, -1)
        (c, n - 1 - r)
        //end
    }
}
