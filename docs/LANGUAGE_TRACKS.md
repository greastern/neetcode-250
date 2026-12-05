# Language tracks: Go and Swift side by side

The goal is muscle memory: reaching for the right type, loop, and standard-library call without thinking, in both languages. Run each track alongside the coach. The katas in this repo are the bridge between "I read about maps" and "I can use maps under interview pressure."

## Weeks 1–3: foundations (before most NeetCode problems)

| Day block | Go | Swift (100 Days of SwiftUI; day numbers approximate, follow the site) | Then in this repo |
|---|---|---|---|
| 1–2 | Tour of Go: Basics (packages, functions, variables, flow control) | 100 Days of SwiftUI days 1–3 (variables, strings, arrays, dictionaries, sets, enums) | — |
| 3–4 | Tour of Go: More types (pointers, structs, slices, maps, closures) | Days 4–7 (type annotations, conditions, loops, functions, default params, throwing) | `kata-arrays-hashing` in both languages |
| 5–6 | Learn Go with Tests: Hello World, Integers, Iteration, Arrays and slices | Days 8–9 (closures) | `kata-two-pointers`, `kata-stack` |
| 7–8 | LGWT: Structs, methods & interfaces; Pointers & errors; Maps | Days 10–12 (structs, access control, static, classes, inheritance) | `kata-binary-search`, `kata-sliding-window` |
| 9–10 | LGWT: Generics; Revisiting arrays and slices with generics | Days 13–14 (protocols, extensions, optionals) | `kata-linked-list` (pointers vs optionals!) |
| 11–12 | Go by Example: sorting, sorting by functions, `container/heap` docs | Day 15 (Swift review) | `kata-trees`, then the coach takes over |

After week 3, let the coach drive. Keep going with the next blocks one or two evenings a week:

## Weeks 4–12: production-style code

| Go (back end) | Swift (server and client) | Tickets this unlocks |
|---|---|---|
| LGWT: Dependency injection, Mocking, Concurrency, Select, Sync, Context | The Swift Programming Language book: *Error Handling*, *Concurrency* | SHIP-101/102/103, INV-101/102/103 |
| LGWT: HTTP server, JSON routing and embedding, IO and sorting | `Codable` and `JSONDecoder` docs; Swift Testing docs | SHIP-201/202, INV-201 |
| Effective Go (read it once, all the way through) | *Structures and Classes* (value vs reference), *Generics*, *Opaque types* | — |
| Exercism Go track: 2–3 exercises a week, ask for mentor feedback | Exercism Swift track (uses Swift Testing), same rhythm | — |

## Weeks 13+: depth

| Go | Swift | Tickets |
|---|---|---|
| `context` deadlines everywhere; worker pools; `errgroup`; profiling with `pprof` | Actors, `Sendable`, structured concurrency (`TaskGroup`), reentrancy | SHIP-203/301/302, INV-202/203 |
| `database/sql` with Postgres, migrations, transactions | Vapor (Swift on the server): a small CRUD API, so you can say you've shipped server Swift | SHIP-401/402 |
| Read the Go source of `net/http`'s `ServeMux` or `container/heap`: short, readable, idiomatic | SwiftUI (100 Days of SwiftUI projects) if you also want client roles | SHIP-501 (design doc) |

## Daily language reps (5 minutes, optional)
Before a session, re-type one kata from memory in the language you used *less* this week. When you can write `MinHeap` in Swift and `heap.Interface` in Go from memory in under 5 minutes each, you're ready for any heap problem.

## Gotchas that cost people interviews

| Topic | Go | Swift |
|---|---|---|
| Missing map key | returns the zero value (use `v, ok :=`) | returns `nil` (use `?? 0` or `[k, default: 0]`) |
| String indexing | `s[i]` is a **byte** | not allowed. Use `Array(s)` |
| Heap | `container/heap` + 5 methods | none. Write `MinHeap` |
| Queue | slice with `q = q[1:]` | array + head index (`removeFirst` is O(n)) |
| Sort | `sort.Slice(a, less)` / `slices.Sort` | `a.sort()` / `a.sorted(by:)` |
| Integer overflow | wraps silently | **crashes** (use `&+` if you mean wrapping) |
| Copying | slices share memory (`append` may or may not copy!) | arrays are values (copy-on-write) |
| Max int | `math.MaxInt` | `Int.max` |
| Recursion depth | fine for 10⁵ | stack can overflow around 10⁵; prefer iteration in hot paths |
