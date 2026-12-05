# Shipments service: ticket board

You just joined the team that owns this service. It's a small freight-tracking API in Go (standard library only). Work the tickets the way you would at a job. The coach unlocks each one when your fundamentals are ready for it (`go run ./coach today`).

## How to work a ticket

1. `git switch -c ticket/ship-101`
2. Open the ticket's test file and flip its `shipXXXStarted` constant to `true`. Run the tests and **watch them fail**. That proves the test checks the right thing. Commit: `test(SHIP-101): enable failing test`.
3. Read the code before you change it. Write 2–3 sentences in the PR description: what's wrong, why, and what you'll change.
4. Fix it with the smallest change that's clear. Run everything: `go test -race ./company/...`. The existing tests in `handler_test.go` must keep passing.
5. Commit: `fix(SHIP-101): ...` or `feat(SHIP-201): ...`. If you use GitHub, open a PR to your own repo and let CI run.
6. `go run ./coach log SHIP-101 done`

Run the service: `go run ./company/shipments/cmd/shipmentsd`, then `curl -s 'localhost:8080/shipments?limit=2'`.

There are no answer files for tickets, just like at a job. If you're stuck, write down what you tried, then ask Claude to review your diff as if it were a senior engineer on the team.

---

## L1: bugs (first weeks)

**SHIP-101 · Bug · page 2 of the shipments list skips a shipment**
Support: "Customer paged through 5 shipments, 2 per page, and only ever saw 4." Test: `ship101_test.go`. *Skills: reading code, off-by-one errors, slices.*

**SHIP-102 · Bug · GET of an unknown shipment returns 500, should be 404**
Our alerting pages on-call for every 5xx, and this is waking people up. Test: `ship102_test.go`. *Skills: wrapped errors, `errors.Is`, HTTP status codes.*

## L2: concurrency and features

**SHIP-103 · Bug · data race in the store**
Run `go test -race ./company/shipments/` after enabling the test. Read the race report. Which two goroutines, which lines? Explain it in the PR. *Skills: `sync.RWMutex`, the race detector.*

**SHIP-201 · Feature · enforce status transitions**
Rules are in `ship201_test.go`. Illegal move → 409, unknown status → 400, and the shipment stays unchanged. Decide where the rule lives (store or handler) and defend that choice in the PR. *Skills: state machines, maps of maps, error design.*

**SHIP-202 · Feature · search by destination prefix**
`ship202_test.go`. Start with `strings.HasPrefix`. In the PR, answer: at what scale would a trie (or a database index) be worth it? *Links to: Tries.*

## L3: production concerns

**SHIP-203 · Feature · Idempotency-Key on POST /shipments**
`ship203_test.go`. Same key and same body → same 201 response, nothing new created. Same key and a different body → 422. In the PR: what happens if two requests with the same key arrive at the same moment? How long do you keep keys, and what does that cost in memory? *System design: idempotency, a staple of payments and logistics interviews.*

**SHIP-301 · Feature · token-bucket rate limiter middleware**
`ratelimit/`. Fake the clock in tests (it's already injected). In the PR: how would this change with 10 API servers behind a load balancer? (That question is SD-14.) *Links to: Sliding Window; system design: rate limiting.*

**SHIP-302 · Feature · LRU cache for carrier rates**
`lru/`. O(1) `Get` and `Put`. Then, in a follow-up commit, write the doubly linked list yourself instead of `container/list`. That version is the one interviewers ask for (LeetCode 146). *Links to: Linked List, Arrays & Hashing.*

## L4: senior-level

**SHIP-401 · Feature · fastest route between hubs**
`routing/`. Return hours and the path. A simple O(V²) version first, then a heap-based one. Compare them in the PR. *Links to: Advanced Graphs (Dijkstra).*

**SHIP-402 · Feature · webhook worker pool with retries and graceful shutdown**
`notify/`. Workers, retries with exponential backoff, prompt return on cancel. Run it with `-race -count=20` before you call it done. *Skills: goroutines, channels, `select`, `context`, `sync.WaitGroup`.*

## L5: staff-level

**SHIP-501 · Design doc · move the store to Postgres with an outbox**
No code. Write `system-design/designs/SHIP-501.md` from `system-design/TEMPLATE.md`. Cover: schema and indexes, how SHIP-203's idempotency keys and SHIP-402's webhooks survive restarts (transactional outbox), a migration with zero downtime (dual-write or backfill?), rollback, and what you'd measure. Ask Claude to review it as a principal engineer would.
