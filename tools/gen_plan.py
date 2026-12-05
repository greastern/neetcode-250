#!/usr/bin/env python3
"""Generates the 250-day plan: curriculum/plan.json (read by `coach day`) and PLAN.md.

Every day: one NeetCode 250 problem (in roadmap order) + one Go lesson + one Swift lesson
(100 Days of SwiftUI) for days 1-100; from day 101 the language slot becomes an engineering
task (back end or front end tickets, system design, deep-dive questions).
Overlays every week: ticket day, system design day, mock interview day.
Re-run after editing:  python3 tools/gen_plan.py
"""
import json, os
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
cur = json.load(open(os.path.join(ROOT, "curriculum/curriculum.json")))
designs = json.load(open(os.path.join(ROOT, "ai/data/designs.json")))

# ---------------------------------------------------------------- Go: 100 days
# (topic, what to read/do, drill in this repo). Resources: Tour of Go (go.dev/tour),
# Learn Go with Tests (LGWT, quii.gitbook.io/learn-go-with-tests), Go by Example (gobyexample.com),
# Effective Go (go.dev/doc/effective_go).
GO = [
 ("Setup and Hello World", "Install Go; LGWT: Install Go, Hello World", "go test ./go/ds/ and read ds.go"),
 ("Variables, constants, basic types", "Tour of Go: Basics (packages through basic types); Go by Example: Values, Variables, Constants", "Write a func that returns the sum and count of a []int"),
 ("for, if, switch", "Tour of Go: Flow control; LGWT: Iteration", "FizzBuzz with a table-driven test"),
 ("Arrays and slices", "LGWT: Arrays and slices; Go blog: \"Go Slices: usage and internals\"", "Explain len vs cap out loud; append past cap and print both"),
 ("Maps", "LGWT: Maps; Go by Example: Maps", "Kata: go/katas/arrays_hashing (CharCount)"),
 ("The comma-ok idiom and zero values", "Tour of Go: Maps, Mutating maps", "Kata: arrays_hashing (FirstRepeat)"),
 ("Functions and multiple return values", "Go by Example: Functions, Multiple Return Values, Variadic Functions", "Rewrite today's problem as a helper returning (result, ok)"),
 ("Strings, bytes and runes", "Go by Example: Strings and Runes; Go blog: \"Strings, bytes, runes and characters in Go\"", "Count runes vs bytes in \"héllo\""),
 ("Sorting", "Go by Example: Sorting, Sorting by Functions; pkg.go.dev/slices", "Sort []string by length then alphabetically"),
 ("Structs", "Tour of Go: Structs; Go by Example: Structs", "Model a Shipment struct; read company/shipments/shipment.go"),
 ("Methods", "LGWT: Structs, methods & interfaces (first half)", "Add a method to a struct with a value vs pointer receiver; explain the difference"),
 ("Interfaces", "LGWT: Structs, methods & interfaces (second half); Go by Example: Interfaces", "Write a Shape interface with two implementations and a table test"),
 ("Pointers", "LGWT: Pointers & errors (pointers part); Tour of Go: Pointers", "Explain why Store methods use *Store"),
 ("Errors", "LGWT: Pointers & errors (errors part); Go by Example: Errors, Custom Errors", "Read store.go's ErrNotFound and the %w wrapping"),
 ("errors.Is and errors.As", "Go blog: \"Working with Errors in Go 1.13\"", "Write a test using errors.Is on a wrapped error"),
 ("Table-driven tests", "Go wiki: TableDrivenTests; LGWT: Integers", "Convert one of your problem tests to a richer table"),
 ("Closures", "Tour of Go: Function closures; Go by Example: Closures", "Write a counter generator; explain what is captured"),
 ("Recursion", "Go by Example: Recursion", "Recursive and iterative sum of a slice"),
 ("Hash maps in depth", "Go blog: \"Go maps in action\"", "Explain map iteration order and why tests must not depend on it"),
 ("Generics basics", "LGWT: Generics; Go by Example: Generics", "Write Map[T, U any](s []T, f func(T) U) []U"),
 ("Generic data structures", "LGWT: Revisiting arrays and slices with generics", "Kata: go/katas/stack (Stack[T], Queue[T])"),
 ("Review week 1-3", "Effective Go: Names, Control structures, Functions", "Re-type the arrays_hashing kata from memory in under 10 minutes"),
 ("In-place algorithms", "Go by Example: Arrays, Slices (again)", "Kata: go/katas/two_pointers"),
 ("Strings package", "Go by Example: String Functions, String Formatting", "Normalise a string to lowercase alphanumerics two ways; benchmark them"),
 ("strings.Builder and performance", "pkg.go.dev/strings#Builder", "Benchmark += vs Builder with testing.B"),
 ("Benchmarks", "LGWT: Iteration (benchmarking); Go by Example: Testing and Benchmarking", "Benchmark today's problem's brute force vs optimal"),
 ("Packages and modules", "go.dev/doc/tutorial/create-module; LGWT: Command line and package structure", "Read go.mod and how gym/go/ds is imported"),
 ("Visibility and package design", "Effective Go: Names; Go blog: \"Package names\"", "Explain why ds exports ListNode"),
 ("Constants and iota (enums)", "Go by Example: Enums", "Rewrite shipments.Status as a typed constant set and discuss trade-offs"),
 ("Struct embedding", "Go by Example: Struct Embedding; Effective Go: Embedding", "Embed a sync.Mutex in a struct and discuss why that's debated"),
 ("defer, panic, recover", "Go by Example: Defer, Panic, Recover", "Write a func that recovers from a panic and returns an error"),
 ("Dependency injection", "LGWT: Dependency Injection", "Read how Store takes a clock func (now) and why"),
 ("Mocking and fakes", "LGWT: Mocking", "Write a fake clock for a test"),
 ("Testing HTTP handlers", "pkg.go.dev/net/http/httptest", "Read company/shipments/helpers_test.go"),
 ("Review: idiomatic Go", "Effective Go: Data (new vs make, slices, maps)", "Ticket: SHIP-101 if unlocked; otherwise re-do the stack kata"),
 ("Stacks with slices", "Go by Example: Slices (cutting with s[:len(s)-1])", "Kata: go/katas/stack (if not done) and explain amortised append"),
 ("Interfaces from the consumer side", "Go proverbs (go-proverbs.github.io): \"The bigger the interface, the weaker the abstraction\"", "Define a Store interface the handler needs"),
 ("Type switches and assertions", "Tour of Go: Type assertions, Type switches", "Write a func describing any value with a type switch"),
 ("The empty interface and any", "Tour of Go: The empty interface", "Explain why ds.TreeFrom takes ...any"),
 ("fmt verbs and Stringer", "Go by Example: String Formatting; Tour of Go: Stringers", "Give Shipment a String() method"),
 ("Reading files", "LGWT: Reading files; Go by Example: Reading Files", "Read a file line by line with bufio.Scanner"),
 ("Writing files", "Go by Example: Writing Files, Line Filters", "Write a tiny CLI that uppercases stdin"),
 ("Command-line flags", "Go by Example: Command-Line Flags, Command-Line Subcommands", "Read how coach/main.go parses args; add a flag"),
 ("JSON encoding", "Go by Example: JSON; LGWT: JSON, routing and embedding", "Marshal a Shipment; explain struct tags"),
 ("HTTP server basics", "LGWT: HTTP server; Go by Example: HTTP Server", "Run go run ./company/shipments/cmd/shipmentsd and curl it"),
 ("Routing with ServeMux (Go 1.22 patterns)", "Go blog: \"Routing Enhancements for Go 1.22\"", "Read NewHandler in handler.go"),
 ("HTTP client", "Go by Example: HTTP Client", "Write a client that GETs /shipments and decodes JSON"),
 ("Middleware", "Read: wrapping http.Handler (any article on Go middleware)", "Write a logging middleware that records status codes"),
 ("Review: building an API", "LGWT: JSON, routing and embedding (second half)", "Ticket: SHIP-102"),
 ("Binary search in the standard library", "pkg.go.dev/sort#Search, pkg.go.dev/slices#BinarySearch", "Kata: go/katas/binary_search, then compare with sort.Search"),
 ("Integer overflow and math", "Go spec: Arithmetic operators; math package", "Find the overflow in (lo+hi)/2 and fix it"),
 ("Time and durations", "Go by Example: Time, Epoch, Time Formatting; LGWT: Time", "Parse and format an RFC 3339 time"),
 ("Goroutines", "Tour of Go: Concurrency (goroutines); Go by Example: Goroutines", "Launch 10 goroutines that print; see why output order varies"),
 ("Channels", "Go by Example: Channels, Channel Buffering, Channel Synchronization, Channel Directions", "Pipeline: generator -> squarer -> printer"),
 ("select", "LGWT: Select; Go by Example: Select, Timeouts", "Race two fake HTTP calls with a timeout"),
 ("WaitGroup and Mutex", "LGWT: Sync; Go by Example: WaitGroups, Mutexes", "Ticket: SHIP-103 (data race)"),
 ("The race detector", "go.dev/doc/articles/race_detector", "Run go test -race ./company/... and read a race report"),
 ("Context", "LGWT: Context; Go blog: \"Go Concurrency Patterns: Context\"", "Make a handler stop work when the client disconnects"),
 ("Worker pools", "Go by Example: Worker Pools, Rate Limiting", "Process 100 jobs with 4 workers and collect results"),
 ("Pipelines and cancellation", "Go blog: \"Go Concurrency Patterns: Pipelines and cancellation\"", "Add cancellation to your pipeline from day 54"),
 ("Atomic counters", "Go by Example: Atomic Counters, Stateful Goroutines", "Compare mutex vs atomic for a counter with a benchmark"),
 ("errgroup", "pkg.go.dev/golang.org/x/sync/errgroup", "Fetch 3 things concurrently and fail fast on the first error"),
 ("Review: concurrency", "Effective Go: Concurrency", "Explain out loud: when mutex, when channel"),
 ("Sliding windows and slices of slices", "Go blog: \"Arrays, slices (and strings): The mechanics of append\"", "Kata: go/katas/sliding_window"),
 ("Profiling with pprof", "go.dev/blog/pprof; runtime/pprof", "Profile a slow brute force and find the hot loop"),
 ("Escape analysis and allocations", "go build -gcflags=-m; testing.B ReportAllocs", "Reduce allocations in one of your solutions"),
 ("Maps of structs and pointer gotchas", "Go FAQ: why can't I assign to a struct field in a map", "Fix the classic m[k].field = v compile error two ways"),
 ("Iterators (range over func)", "Go by Example: Range over Iterators", "Write an iterator over a linked list"),
 ("Reflection (just enough)", "LGWT: Reflection", "Explain why tests use reflect.DeepEqual and its pitfalls"),
 ("Property-based testing", "LGWT: Intro to property based tests", "Property test: reversing twice gives the original"),
 ("Fuzzing", "go.dev/doc/security/fuzz", "Fuzz IsPalindrome or a parser you wrote"),
 ("Review: testing toolbox", "LGWT: Working without mocks (skim)", "Ticket: SHIP-201"),
 ("Pointers deep dive", "Go spec: Address operators; Tour of Go: Pointers to structs", "Kata: go/katas/linked_list"),
 ("nil: maps, slices, pointers, interfaces", "Go FAQ: \"Why is my nil error value not equal to nil?\"", "Reproduce the nil-interface bug and fix it"),
 ("Memory and the garbage collector", "go.dev/doc/gc-guide (first sections)", "Explain GOGC in two sentences"),
 ("container/list and container/ring", "pkg.go.dev/container/list", "Ticket: SHIP-302 (LRU) with container/list"),
 ("Writing your own doubly linked list", "LeetCode 146 discussion (after solving)", "Replace container/list in your LRU with your own list"),
 ("Databases: database/sql", "go.dev/doc/tutorial/database-access", "Sketch a PostgresStore with the same methods as Store"),
 ("SQL and transactions in Go", "pkg.go.dev/database/sql#Tx", "Write a transfer function with BEGIN/COMMIT/ROLLBACK"),
 ("Migrations", "Read about golang-migrate or goose", "Write the CREATE TABLE for shipments with indexes"),
 ("Docker for Go services", "docs.docker.com/language/golang/", "Write a multi-stage Dockerfile for shipmentsd"),
 ("Config and environment variables", "Go by Example: Environment Variables; 12factor.net/config", "Make the shipments port configurable"),
 ("Structured logging with slog", "Go blog: \"Structured Logging with slog\"", "Ticket: BE-501"),
 ("Graceful shutdown", "pkg.go.dev/net/http#Server.Shutdown; Go by Example: Signals", "Make shipmentsd shut down cleanly on Ctrl-C"),
 ("Review: production basics", "Effective Go: Errors", "Ticket: SHIP-202"),
 ("Recursion and trees", "Go by Example: Recursion (again); review closures over recursive funcs", "Kata: go/katas/trees"),
 ("Interfaces for testability", "Go blog: \"Go interfaces\" (any) / Dave Cheney's SOLID Go Design", "Swap Store for an interface in the handler; test with a fake"),
 ("Idempotency", "Stripe docs: Idempotent requests", "Ticket: SHIP-203"),
 ("Rate limiting", "Go by Example: Rate Limiting; golang.org/x/time/rate", "Ticket: SHIP-301"),
 ("Caching", "Read: cache-aside pattern", "Add an in-memory cache with TTL in front of a slow func"),
 ("HTTP timeouts done right", "Cloudflare blog: \"The complete guide to Go net/http timeouts\"", "Set server and client timeouts in shipmentsd"),
 ("Security basics", "OWASP Top 10 summary; crypto/subtle, bcrypt", "Ticket: BE-504 (API keys)"),
 ("Observability: metrics", "Prometheus client_golang docs (concepts)", "Ticket: BE-502"),
 ("WebSockets", "LGWT: WebSockets", "Push status changes to a browser over a WebSocket"),
 ("gRPC basics", "grpc.io/docs/languages/go/quickstart/", "Define a .proto for GetShipment (code optional)"),
 ("Graphs in Go", "Review adjacency lists with maps of slices", "Kata: go/katas/graphs and go/katas/advanced_graphs"),
 ("Dijkstra in a service", "container/heap docs", "Ticket: SHIP-401"),
 ("Worker pool in a service", "Go blog: \"Go Concurrency Patterns: Timing out, moving on\"", "Ticket: SHIP-402"),
 ("Design doc writing", "Read: Google's design doc culture (industrialempathy.com)", "Ticket: SHIP-501 (design doc)"),
 ("Go 100 review", "Re-read Effective Go end to end", "Write from memory: Stack[T], heap.Interface, worker pool, middleware"),
]
assert len(GO) == 100, len(GO)

SWIFT = """Variables, constants, strings, and numbers|Booleans, string interpolation, and checkpoint 1|Arrays, dictionaries, sets, and enums|Type annotations and checkpoint 2|If, switch, and the ternary operator|Loops, summary, and checkpoint 3|Functions, parameters, and return values|Default values, throwing functions, and checkpoint 4|Closures, passing functions into functions, and checkpoint 5|Structs, computed properties, and property observers|Access control, static properties and methods, and checkpoint 6|Classes, inheritance, and checkpoint 7|Protocols, extensions, and checkpoint 8|Optionals, nil coalescing, and checkpoint 9|Swift review""".split("|")
for n in range(16, 101):
    SWIFT.append(None)
named = {19: "Challenge day", 25: "Milestone: Projects 1-3", 35: "Milestone: Projects 4-6", 47: "Milestone: Projects 7-9",
         48: "Expanding your horizons", 60: "Milestone: Projects 10-12", 61: "Time for SwiftData", 77: "Milestone: Projects 13-15",
         78: "Time for MapKit", 95: "Milestone: Projects 16-18", 100: "Final exam"}
projects = [(16, 18, 1), (20, 22, 2), (23, 24, 3), (26, 28, 4), (29, 31, 5), (32, 34, 6), (36, 38, 7), (39, 42, 8), (43, 46, 9),
            (49, 52, 10), (53, 56, 11), (57, 59, 12), (62, 67, 13), (68, 73, 14), (74, 76, 15), (79, 85, 16), (86, 91, 17), (92, 94, 18), (96, 99, 19)]
parts = "one two three four five six seven".split()
for a, b, p in projects:
    for i, d in enumerate(range(a, b + 1)):
        SWIFT[d - 1] = f"Project {p}, part {parts[i]}"
for d, t in named.items():
    SWIFT[d - 1] = t
assert all(SWIFT) and len(SWIFT) == 100
# Swift tie-ins to this repo for the language days
SWIFT_TIE = {1: "Read swift/Sources/DS/DS.swift", 3: "Kata: ArraysHashingKata (Swift)", 6: "Kata: TwoPointersKata (Swift)",
             9: "Kata: BinarySearchKata (closures!)", 10: "Kata: StackKata (generic structs)", 12: "Ticket: INV-102 (class vs struct)",
             13: "Kata: TriesKata", 14: "Ticket: INV-103 (optionals hiding errors)", 15: "Kata: HeapKata (write MinHeap)",
             25: "Ticket: FE-101", 35: "Ticket: FE-102", 47: "Ticket: FE-201", 60: "Ticket: FE-202", 61: "Ticket: INV-201 (Codable)",
             77: "Ticket: FE-203", 95: "Ticket: INV-202 (actors)", 100: "Ticket: FE-301 (offline cache, spec)"}

# ---------------------------------------------------------------- git and API tracks
GIT = [
 ("Snapshots: init, status, add, commit", "basics"), ("Good commit messages", None), ("Branches: switch -c, branch, switch", None),
 ("Remotes: push -u, pull, fetch, origin", None), ("Pull requests with gh", None), (".gitignore and what never to commit", None),
 ("Reading changes: diff, diff --staged, log -p", None), ("Undo: restore, restore --staged, commit --amend", None),
 ("Merging and fast-forwards", None), ("Merge conflicts", "conflict"), ("Rebase: keep your branch current", "rebase"),
 ("Interactive rebase: squash, reword, fixup", "squash"), ("Stash", "stash"), ("reset --soft / --mixed / --hard", "reset"),
 ("reflog: get lost commits back", "rescue"), ("cherry-pick", "cherry-pick"), ("bisect: find the commit that broke the tests", "bisect"),
 ("blame, log -S, log --grep", None), ("Tags and releases", None), ("Hooks: run go vet and tests before every commit", "hook"),
 ("Branching strategies and small PRs", None), ("Code review: giving and receiving", None), ("Reading CI failures", None),
 ("Worktrees", "worktree"),
]
API = [
 "HTTP anatomy: methods, status codes, headers (curl the shipments API)", "REST resource design", "Status codes and error bodies (RFC 9457)",
 "Strict JSON decoding and validation in Go", "Pagination: offset vs cursor", "Filtering, sorting and field selection",
 "Idempotency and safe retries", "Versioning and deprecation", "Authentication: API keys and bearer tokens", "OAuth 2.0 and OpenID Connect",
 "JWTs: structure, signing, pitfalls", "Rate limits, quotas and their headers", "HTTP caching: Cache-Control and ETags",
 "OpenAPI: spec first", "Consuming APIs in Go: clients, timeouts, retries (GitHub REST)", "Consuming APIs in Swift: URLSession and Codable",
 "GraphQL basics (query GitHub's GraphQL API)", "Building a GraphQL endpoint in Go", "gRPC and Protocol Buffers",
 "WebSockets (Go server, Swift client)", "Server-Sent Events and long polling", "Webhooks: design, signing, retries",
 "Async APIs: 202 Accepted, batch, large uploads", "API design review: a public API end to end",
]

# ---------------------------------------------------------------- problem days
items = cur["items"]
probs = [i for i in items if i["kind"] == "problem"]
pat_order = [p["id"] for p in cur["patterns"]]
prereq = {p["id"]: p["prereqs"] for p in cur["patterns"]}
pname = {p["id"]: p["name"] for p in cur["patterns"]}
by_pat = {pid: [p for p in probs if p["pattern"] == pid] for pid in pat_order}

def brief(p):
    return {"id": p["id"], "number": p["number"], "title": p["title"], "difficulty": p["difficulty"],
            "pattern": pname[p["pattern"]], "url": p["url"], "core": p["core"], "level": p["level"]}

def groups(xs, size):
    """Split into groups of `size`, avoiding a lonely last item."""
    out = [xs[i:i + size] for i in range(0, len(xs), size)]
    if len(out) > 1 and len(out[-1]) == 1 and size > 2:
        out[-2:] = [out[-2][:-1], [out[-2][-1]] + out[-1]]
    return out

problem_days = []  # list of dicts: kind, main[], pattern, kata?
for pid in pat_order:
    ps = by_pat[pid]
    easy = [p for p in ps if p["difficulty"] == "Easy"]
    med2 = [p for p in ps if p["difficulty"] == "Medium" and p["level"] == 2]
    med3 = [p for p in ps if p["difficulty"] == "Medium" and p["level"] == 3]
    hard = [p for p in ps if p["difficulty"] == "Hard"]
    first = True
    for g in groups(easy, 3):
        problem_days.append({"kind": "easy-set", "pattern": pid, "main": g, "kata": first}); first = False
    for g in groups(med2, 2):
        problem_days.append({"kind": "medium", "pattern": pid, "main": g, "kata": first}); first = False
    for p in med3:
        problem_days.append({"kind": "medium", "pattern": pid, "main": [p], "kata": first}); first = False
    for p in hard:
        problem_days.append({"kind": "hard", "pattern": pid, "main": [p], "kata": first}); first = False

# foundation (warm-up) and review picks
done_before = []  # problems scheduled on earlier days, in order
for idx, d in enumerate(problem_days):
    if d["kind"] != "easy-set":
        same = [p for p in done_before if p["pattern"] == d["pattern"]]
        # warm-up: an easier problem of the same pattern you've already done (prefer core, rotate)
        cand = [p for p in same if p["level"] < d["main"][0]["level"]] or same
        if not cand:  # first day of a pattern with no easies: borrow from a prerequisite pattern
            cand = [p for p in done_before if p["pattern"] in prereq[d["pattern"]]]
        if cand:
            cand = sorted(cand, key=lambda p: (not p["core"], p["level"]))
            d["warmup"] = cand[idx % len(cand)]
    # review: a problem from an earlier pattern, at least ~7 days old, rotating through them
    older = [p for p in done_before[:max(0, len(done_before) - 12)] if p["pattern"] != d["pattern"]]
    if older:
        older = sorted(older, key=lambda p: (not p["core"], p["number"]))
        d["review"] = older[(idx * 7) % len(older)]
    done_before.extend(d["main"])

minutes = {"easy-set": lambda d: 20 * len(d["main"]), "medium": lambda d: 40 * len(d["main"]) + 25, "hard": lambda d: 60 + 25}

# ---------------------------------------------------------------- assemble days
tickets = ["SHIP-101", "INV-101", "SHIP-102", "INV-102", "SHIP-103", "INV-103", "FE-101", "SHIP-201", "FE-102", "INV-201",
           "SHIP-202", "FE-103", "SHIP-203", "FE-201", "SHIP-301", "INV-202", "FE-202", "SHIP-302", "FE-203", "INV-203",
           "SHIP-401", "FE-301", "SHIP-402", "FE-302", "BE-501", "FE-303", "BE-502", "FE-304", "BE-503", "FE-305",
           "BE-504", "FE-306", "BE-505", "FE-307", "BE-506", "FE-308", "SHIP-501", "BE-507", "FE-309", "BE-508", "FE-310", "BE-509",
           "BE-510", "FE-311", "BE-511", "FE-312", "BE-512", "FE-313", "BE-513", "FE-314", "BE-514", "FE-315", "BE-515", "BE-516"]
sd_order = [d["id"] for d in sorted(designs, key=lambda d: (d["level"], d["track"] != "concepts", d["id"]))]
mocks = ["coding", "behavioral", "coding", "lld", "debug", "coding", "design", "ai-assisted", "domain-backend", "coding",
         "ios-build", "design-frontend", "domain-ios", "coding-hard", "design", "domain-api", "behavioral"]
domain_topics = [("HTTP and APIs", "api"), ("Databases and indexes", "backend"), ("Caching", "backend"), ("Go concurrency", "backend"),
                 ("Swift value vs reference", "ios"), ("Swift concurrency and actors", "ios"), ("Queues and delivery", "backend"),
                 ("SwiftUI state", "ios"), ("Security", "backend"), ("API design", "api")]

total = len(problem_days) + 5  # + final review week
plan = []
pending = []
ti = si = mi = gi = ai_ = di = 0
for n in range(1, total + 1):
    day = {"day": n, "week": (n - 1) // 7 + 1}
    if n <= len(problem_days):
        d = problem_days[n - 1]
        day["kind"] = d["kind"]
        day["main"] = [brief(p) for p in d["main"]]
        if d.get("kata"):
            day["kata"] = "kata-" + d["pattern"]
        if d.get("warmup"):
            day["warmup"] = brief(d["warmup"])
        if d.get("review"):
            day["review"] = brief(d["review"])
        day["minutes"] = minutes[d["kind"]](d) + (15 if d.get("review") else 0)
    else:
        day["kind"] = "final"
        day["final"] = ["Full onsite: go run ./ai loop -l bigtech", "Full onsite: go run ./ai loop -l backend",
                        "Re-solve your 5 most-missed problems (coach stats → tutor)", "Full onsite: go run ./ai loop -l startup",
                        "Retro: compare your first and latest interview reports in interviews/"][n - len(problem_days) - 1]
        day["minutes"] = 120
    if n <= 100:
        g = GO[n - 1]
        day["go"] = {"n": n, "topic": g[0], "read": g[1], "drill": g[2]}
        day["swift"] = {"n": n, "title": SWIFT[n - 1], "url": "https://www.hackingwithswift.com/100/swiftui/" + str(n),
                        "tie": SWIFT_TIE.get(n, "")}
        day["minutes"] += 60
        if n % 3 == 0 and gi < len(GIT):
            t, lab = GIT[gi]; gi += 1
            day["git"] = {"n": gi, "topic": t, "lab": lab}
            day["minutes"] += 15
    else:
        k = (n - 101) % 3
        if k == 0 and ai_ < len(API):
            ai_ += 1
            day["api"] = {"n": ai_, "topic": API[ai_ - 1]}
        elif k == 1:
            t, tr = domain_topics[di % len(domain_topics)]; di += 1
            day["engineering"] = f"Deep-dive: {t}. Say 3 answers out loud, then: go run ./ai domain -track {tr}"
        else:
            if gi < len(GIT):
                t, lab = GIT[gi]; gi += 1
                day["git"] = {"n": gi, "topic": t, "lab": lab}
            elif si < len(sd_order):
                day["engineering"] = f"Extra system design: {sd_order[si]} (go run ./ai design -s {sd_order[si]})"; si += 1
        day["minutes"] += 50
    if day["minutes"] > 180 and day.get("review"):  # keep the day under 3 hours
        del day["review"]
        day["minutes"] -= 15
    # Weekly overlays land on their slot, or the next day with room (cap 180 min).
    w = n % 7
    if w == 2 and n >= 9 and ti < len(tickets):
        pending.append(("ticket", tickets[ti])); ti += 1
    if w == 4 and si < len(sd_order):
        pending.append(("design", sd_order[si])); si += 1
    if w == 0 and n >= 7:
        pending.append(("mock", mocks[mi % len(mocks)])); mi += 1
    if pending and day["minutes"] + 40 <= 180:
        kind, val = pending.pop(0)
        day[kind] = val
        day["minutes"] += 40
    plan.append(day)

json.dump(plan, open(os.path.join(ROOT, "curriculum/plan.json"), "w"), indent=1)

# ---------------------------------------------------------------- PLAN.md
def link(p):
    return f"[{p['number']}. {p['title']}]({p['url']}){' ⭐' if p['core'] else ''}"

out = ["# The daily plan", "",
       f"{len(plan)} days. Every problem in the NeetCode 250, in roadmap order, built so each day takes **90–180 minutes**:", "",
       "- **Easy days:** 2–3 easy problems of the *same* pattern, so the pattern sticks.",
       "- **Medium and hard days:** 1–2 main problems, plus a **warm-up** (an easier problem of the same pattern you've done before, re-solved in 10–15 minutes) and a **review** (a problem from an earlier pattern, from scratch).",
       "- **Days 1–100:** a Go lesson and a Swift lesson (100 Days of SwiftUI) every day, and a Git lesson every third day.",
       "- **Day 101 on:** the language slot becomes the API track, deep-dives, and the rest of the Git track.",
       "- **Every week:** a ticket day (back end or front end), a system design day, and a mock interview day.", "",
       "`go run ./coach day` shows today. `go run ./coach day start` makes today's git branch and pulls the problems into your editors. "
       "`go run ./coach day finish` walks you through commit, push and pull request. The coach's own spaced reviews replace the planned review when one is due. "
       "Miss a day and the plan waits for you.", ""]
for wk in range(1, plan[-1]["week"] + 1):
    days = [x for x in plan if x["week"] == wk]
    out += [f"## Week {wk}", "", "| Day | Problems | Warm-up / review | Go · Swift · Git / track | Extra | ~min |", "|---|---|---|---|---|---|"]
    for x in days:
        if x["kind"] == "final":
            probs_txt = "**" + x["final"] + "**"
        else:
            probs_txt = " · ".join(link(p) for p in x["main"]) + f" <br>*{x['main'][0]['pattern']}*" + (" · kata first" if x.get("kata") else "")
        wr = []
        if x.get("warmup"): wr.append("🔥 " + link(x["warmup"]))
        if x.get("review"): wr.append("🔁 " + link(x["review"]))
        lang = []
        if "go" in x: lang.append("Go: " + x["go"]["topic"])
        if "swift" in x: lang.append("Swift " + str(x["swift"]["n"]) + ": " + x["swift"]["title"])
        if "git" in x: lang.append(f"Git {x['git']['n']}: {x['git']['topic']}")
        if "api" in x: lang.append(f"API {x['api']['n']}: {x['api']['topic']}")
        if "engineering" in x: lang.append(x["engineering"])
        extra = []
        if "ticket" in x: extra.append(f"🎫 {x['ticket']}")
        if "design" in x: extra.append(f"🏗 {x['design']}")
        if "mock" in x: extra.append(f"🎤 {x['mock']}")
        out.append(f"| {x['day']} | {probs_txt} | {'<br>'.join(wr)} | {'<br>'.join(lang)} | {' '.join(extra)} | {x['minutes']} |")
    out.append("")
open(os.path.join(ROOT, "PLAN.md"), "w").write("\n".join(out))
mins = [x["minutes"] for x in plan]
print(f"plan: {len(plan)} days · minutes min {min(mins)} max {max(mins)} avg {sum(mins)//len(mins)} · git {gi} · api {ai_} · tickets {ti} · designs {si} · mocks {mi}")
