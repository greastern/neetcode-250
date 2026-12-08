# neetcode-250 · interview gym

A daily, adaptive interview-prep workspace for **Go and Swift**, aimed at **sales engineering, back end, iOS and web front end** roles:

- **NeetCode 250 in your editor** with LeetCode's real verdicts. Problems come in through leetgo; you write them in GoLand or Xcode; run and submit to get Accepted, Wrong Answer or TLE.
- **A local AI coach panel** next to your editor. It knows which problem you're on, reads your code, and talks with you by voice. It gives hints, explains things more simply, sends videos and reading, and writes new verified practice problems.
- **Strict mock interviews** for every 2026 round type, with pass/fail grading the model can't inflate. This includes sales engineering discovery and demo role-plays, recruiter screens, hiring-manager rounds and a deep-dive for each role.
- **An Answer Lab with 231 interview questions** across the four roles, plus all 82 system design prompts. Each is scored out of 10 against a checklist, and a coach helps you work each answer up to 10 in your own words. You then rehearse it from memory until it's interview-ready. See `docs/ROLES.md`.
- **A playbook for every section and a tested scorer.** The coach works from 13 playbooks (coding, system design, behavioral, communication, each role). The scorer is calibrated on hand-graded reference answers, and Setup can test your model against them and build fine-tuning data from your own practice. See `docs/TRAINING.md` and `docs/PLAYBOOKS.md`.
- **Fresh questions daily and weekly** from open GitHub collections and Hacker News interview reports, plus reports you paste. They're matched to the questions you have, or added to your inbox. See `docs/QUESTION_BANK.md`.
- **About 15 minutes of communication reps a day**: spot what a reworded question is really asking, answer out loud, and explain something technical simply. Pace and filler words are tracked over time.
- **Progress tracking** that the AI uses: your weak patterns, repeat mistakes and interview history shape its coaching and a weekly review.
- **A 180-day plan:** 90–180 minutes a day of problems, Go and Swift lessons, Git, APIs, tickets, system design and mocks.
- **Three company codebases with tickets:** a Go back end, a Swift package, and a SwiftUI app.

## Start here

1. `docs/IDE_SETUP.md`: leetgo, GoLand, Xcode (15 min)
2. Start a local model (`docs/LOCAL_AI.md`, 10 min)
3. **Double-click `Start Coach.command`** (or run "Coach - Panel" in GoLand). The coach opens in your browser; put it next to your editor. Everything happens there from now on:

| Section | What you do there |
|---|---|
| **Today** | See the day's plan; **Start day** (git branch + problems), open each problem in **GoLand** or **Xcode** with one click, **Finish day** (commit, push, pull request) |
| **Practice** | The problem you have open: statement, your code, **Run / Run on LeetCode / Submit**, and the coach (voice or text): hints, simpler explanations, complexity, code review, videos, similar problems, debrief |
| **Questions** | The Answer Lab: every question for your target roles, scored /10. A coach helps you get each answer to 10, you save it and rehearse it from memory. **New from the web** holds new questions and the paste box |
| **Interview** | Every round type, grouped by role, plus full loops with a hiring-committee decision. Picks aim at your weak spots; grading stays strict |
| **Progress** | Ratings, streak, first-try rate, interview scores, what you need most, and the **weekly review** |
| **Log** | Everything you've done, newest first; this is what the coach and interviewer adapt to |
| **Setup** | Tool checks, your local model's address and name, and the roles you're interviewing for |

The terminal commands below still work, but you never need them.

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
| `progress/` | Your progress, last run, weekly reviews, focus, answer scores (`answers.json`) and the question bank's new finds (`bank/`) |
| `answers/` | Your saved interview answers, one file per question |
| `tools/qbank/` | The question bank's source (`python3 tools/gen_questions.py` rebuilds it) |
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
go run ./ai loop -l bigtech|backend|startup|ios|senior|api|se|frontend
go run ./ai screen-se | hm-se | se-technical | se-discovery | se-demo | se-objections | knowledge-ios | fe-ui | design-web
```

## Honest notes

- **The repo is public.** Saved answers in `answers/` are your real stories, so consider making the repo private.
- **No bank holds every question.** This one covers what's commonly reported for each role, and it grows from what you paste after real interviews.

- The plan is ambitious. Mark days done only when they're done; it waits for you.
- leetgo runs Go locally; Swift runs on LeetCode's servers (Run on LeetCode / Submit).
- Everything is tested in CI on every push (Go on Linux, Swift on macOS). If CI goes red on your branch, `docs/GIT.md` #23 covers reading the failure.
- "Staff level" here means passing staff-style interviews. Being a staff engineer comes from years of owning real systems.
