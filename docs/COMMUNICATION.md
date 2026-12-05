# How to talk through a coding interview

Interviewers score four things: **problem solving, coding, testing, and communication**. Two people with the same code can get opposite results because of the last one. Communication isn't a talent. It's a script you practice until it's automatic. Every notes file the coach creates follows this script.

## The script (45 minutes)

### 1. Clarify (2–5 min). Don't touch the keyboard.
- **Restate:** "So I'm given ___ and I need to return ___."
- **Inputs:** "Can the array be empty? Negatives? Duplicates? Is it sorted?"
- **Size:** "Roughly how big can n get?" (n ≤ 10⁴ means O(n²) may be fine; n ≤ 10⁵ or more needs O(n log n) or better.)
- **Output details:** "If there are several answers, any one? Does order matter? Return indexes or values?"
- **Write one small example of your own**, including an edge case.

### 2. Brute force first (1–3 min)
"The straightforward way is ___, which is O(n²) time and O(1) space. It works, but we can do better." Saying this out loud proves you can always get *something* working, and it gives you a baseline to improve on.

### 3. Better idea: name the signal and the pattern (3–7 min)
Don't just say "I'll use a hash map." Say *why*:
- "We keep asking 'have I seen the complement before?', which is an O(1) lookup, so a hash map."
- "The input is sorted and we want a pair, so two pointers from both ends."
- "It's a contiguous subarray with a condition that changes as we grow or shrink it, so a sliding window."
- "We need the next greater element for each item, so a monotonic stack."
- "We want the minimum value of x that works, and if x works, every bigger x also works. That's binary search on the answer."

Then give the complexity, **and check with the interviewer before coding**: "Does that approach sound good, or would you like me to consider something else?"

### 4. Plan in 3–6 lines of pseudocode (1–2 min)
Write it as comments in the editor. Then you can code without thinking out loud about *what* to do, only *how*.

### 5. Code (15–20 min). Narrate the *why*, not the *what*.
- Bad: "Now I'm writing a for loop."
- Good: "I'll loop once and keep the best answer so far. Left only ever moves forward, so this stays O(n)."
- Use clear names (`left`, `seen`, `best`), not `a`, `m`, `x`.
- If you hit a detail you're unsure about, say it and move on: "I'll assume this helper works and come back to it."
- **Silence is fine for 10–20 seconds** if you say "Let me think for a moment about the boundary here."

### 6. Test it yourself, before they ask (5 min)
- Walk through your small example **line by line, tracking variables out loud**.
- Then the edge cases: empty, one element, all the same, negatives, largest input.
- When you find a bug: "Ah, here the window should shrink before I update the answer. Let me fix that." Finding your own bug is a *positive* signal.

### 7. Complexity and wrap-up (1–2 min)
"Time is O(n) because each element enters and leaves the window at most once. Space is O(k) for the map." Then name one improvement or trade-off you'd consider.

## Phrases that buy time without sounding lost
- "Let me make sure I understand the constraints before I pick an approach."
- "My first instinct is ___. Let me check that against this edge case."
- "I'm deciding between A and B. A is simpler; B saves memory. I'll go with A unless memory matters here."
- "Can I take a minute to think through this quietly? I'll explain what I find."
- When given a hint: "That's helpful. So if I ___, then ___." Build on it out loud. Don't just say "oh, right."

## Go-specific things worth saying
- "In Go I'll use `map[int]int`. Reading a missing key gives the zero value, which is handy for counting."
- "I'll check with `v, ok := m[k]` because 0 is a valid value here."
- "I'll pre-size the slice with `make([]int, 0, n)` to avoid reallocations." (Good to mention; don't overdo it.)
- "Go has no built-in heap type, but `container/heap` works once I implement five methods. I can write those quickly."
- "Strings index by byte. The input is ASCII here, so `s[i]` is fine. For Unicode I'd use `[]rune(s)`."

## Swift-specific things worth saying
- "Swift strings aren't Int-indexable, so I'll convert once with `Array(s)`. That's O(n) up front and O(1) access after."
- "Swift has no heap or deque in the standard library, and LeetCode doesn't allow swift-collections, so I'll write a small MinHeap." (You practised this in the heap kata.)
- "`removeFirst()` on an array is O(n), so for BFS I'll keep a head index."
- "I'll use `dict[key, default: 0] += 1` for counting."
- "Arrays are value types, so passing one into a helper copies it (copy-on-write). I'll pass `inout` where I need to mutate."

## Practice drills
1. **Record yourself** on every mock (`coach mock`). Listen back for silences over 20 seconds and sentences that trail off with "so... yeah."
2. **Explain-first reps:** for 5 problems you've already solved, explain the solution in under 2 minutes without code. If you can't, you memorized it instead of understanding it.
3. **Rubber duck with Claude:** "I'm going to explain my approach for 739 Daily Temperatures. Interrupt me like an interviewer whenever I'm vague."
4. **Watch good candidates:** interviewing.io's replays show real mock interviews with the interviewer's feedback (some are in Go). Pause before each answer and try your own first.
