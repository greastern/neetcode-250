import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct TriesKataTests {

    @Test func trie() {
        let t = Trie()
        for w in ["car", "card", "care", "dog"] { t.insert(w) }
        #expect(t.contains("car"))
        #expect(t.contains("card"))
        #expect(!t.contains("ca"))
        #expect(!t.contains("cards"))
        #expect(t.hasPrefix("ca"))
        #expect(t.hasPrefix("do"))
        #expect(!t.hasPrefix("x"))
        #expect(!t.hasPrefix("cart"))
    }
}
