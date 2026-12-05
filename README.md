# neetcode-250 · interview gym

A daily, adaptive interview-prep workspace for **Go and Swift**:

- **NeetCode 250 in your editor** with LeetCode's real verdicts. Problems come in through leetgo; you write them in GoLand or Xcode; run and submit to get Accepted, Wrong Answer or TLE.
- **A local AI coach panel** next to your editor. It knows which problem you're on, reads your code, and talks with you by voice. It gives hints, explains things more simply, sends videos and reading, and writes new verified practice problems.
- **Strict mock interviews** for every 2026 round type, with pass/fail grading the model can't inflate.
- **Progress tracking** that the AI uses: your weak patterns, repeat mistakes and interview history shape its coaching and a weekly review.
- **A 180-day plan:** 90–180 minutes a day of problems, Go and Swift lessons, Git, APIs, tickets, system design and mocks.
- **Three company codebases with tickets:** a Go back end, a Swift package, and a SwiftUI app.

## Start here

1. `docs/IDE_SETUP.md`: leetgo, GoLand, Xcode, the panel (15 min)
2. `docs/LOCAL_AI.md`: run a local model (10 min)
3. Then every day:

```bash
go run ./coach day start    # today's branch + today's problems pulled into your editors
go run ./ai panel           # coach panel beside GoLand/Xcode — talk, hint, run, submit
go run ./coach day finish   # commit, push, pull request (you type the git commands)
```

## Each day

`PLAN.md` lists all 180 days. A typical day:

| Part | Easy days | Medium / hard days |
|---|---|---|
| Problems | 2–3 easies of one pattern | 1–2 main problems |
| Warm-up | — | An easier problem of the same pattern, re-solved in 10–15 min |
| Review | A problem from an earlier pattern (or whatever the coach says is due) | same |
| Language (days 1–100) | Go lesson + Swift lesson (100 Days of SwiftUI) | same |
| Track | Git every 3rd day; from day 101, the API track and deep-dives | same |
| Weekly | Ticket day · system design day · mock interview day | same |

## What's where

| Folder | What it is |
|---|---|
| `coach/` | Plan, ratings, spaced reviews, unlocks; `run` / `submit` with LeetCode verdicts; git workflow for each day |
| `ai/` | Local AI: `panel`, `tutor`, `similar`, `review`, every interview round, `loop`, `export` (fine-tuning data) |
| `leetcode/go`, `leetcode/swift` | Your solutions (leetgo layout: statement, code, test cases) |
| `go/katas`, `swift/Sources/Katas` | Language mechanics for each pattern, with tests |
| `company/shipments` | Go API: tested tickets + spec tickets |
| `company/InventoryKit`, `company/DispatchApp` | Swift package and SwiftUI app: tested tickets + spec tickets |
| `system-design/` | 73 design problems (back end, iOS, API, object-oriented, staff), template, a flawed doc to review |
| `progress/` | Your progress, last run, weekly reviews, focus |
| `interviews/` | Mock interview reports (and fine-tuning data) |
| `notes/` | Your spoken plan and the tutor's debrief for each problem |
| `tools/git-labs/` | 11 hands-on git scenarios |
| `docs/` | IDE setup, local AI, git track, API track, how to talk in interviews, language tracks, resources |

## Commands

```bash
go run ./coach day [start|finish|n]   today / branch + problems / commit-push-PR / any day
go run ./coach run [-remote]          run the problem you saved last (locally, or on LeetCode)
go run ./coach submit                 submit to LeetCode; Accepted gets logged
go run ./coach today | stats | list <pattern> | log <id> <clean|ok|hint|fail>

go run ./ai panel                     the coach panel (voice, code-aware)
go run ./ai tutor [-p 853]            coached session in the terminal
go run ./ai similar -p 853            a new practice problem, checked against its tests
go run ./ai review                    weekly review → this week's focus
go run ./ai coding | ai-assisted | debug | design | lld | design-api | behavioral | domain -track api | ios-build
go run ./ai loop -l bigtech|backend|startup|ios|senior|api
```

## Honest notes

- The plan is ambitious. Mark days done only when they're done; it waits for you.
- leetgo runs Go locally; Swift runs on LeetCode's servers (Run on LeetCode / Submit).
- The Go code here is tested. The Swift code wasn't compiled when this repo was built; if `swift test` fails to compile, that's your first ticket (or ask Claude).
- "Staff level" here means passing staff-style interviews. Being a staff engineer comes from years of owning real systems.
