// Kata L0 · Tries
// Goal: a class with a [Character: Trie] dictionary of children
// Run:  cd swift && swift test --filter TriesKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/TriesKata.swift — log the kata as "hint" if you peek.

public final class Trie {
    private var children: [Character: Trie] = [:]
    private var isEnd = false

    public init() {}

    public func insert(_ word: String) {
        // TODO: implement
    }

    /// Was this exact word inserted?
    public func contains(_ word: String) -> Bool {
        // TODO: implement
        return false
    }

    /// Does any inserted word start with prefix?
    public func hasPrefix(_ prefix: String) -> Bool {
        // TODO: implement
        return false
    }

    /// Helper you may want: follow s and return the node you end on, or nil.
    private func walk(_ s: String) -> Trie? {
        // TODO: implement
        return nil
    }
}
