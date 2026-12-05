// Kata L0 · Tries
// Goal: a class with a [Character: Trie] dictionary of children
// Run:  cd swift && swift test --filter TriesKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/TriesKata.swift — log the kata as "hint" if you peek.

public final class Trie {
    private var children: [Character: Trie] = [:]
    private var isEnd = false

    public init() {}

    public func insert(_ word: String) {
        //stub:
        var node = self
        for ch in word {
            if let next = node.children[ch] {
                node = next
            } else {
                let next = Trie()
                node.children[ch] = next
                node = next
            }
        }
        node.isEnd = true
        //end
    }

    /// Was this exact word inserted?
    public func contains(_ word: String) -> Bool {
        //stub: return false
        walk(word)?.isEnd ?? false
        //end
    }

    /// Does any inserted word start with prefix?
    public func hasPrefix(_ prefix: String) -> Bool {
        //stub: return false
        walk(prefix) != nil
        //end
    }

    /// Helper you may want: follow s and return the node you end on, or nil.
    private func walk(_ s: String) -> Trie? {
        //stub: return nil
        var node = self
        for ch in s {
            guard let next = node.children[ch] else { return nil }
            node = next
        }
        return node
        //end
    }
}
