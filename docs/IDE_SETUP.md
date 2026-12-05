# Setting up GoLand, Xcode, leetgo and the coach panel

The idea: you write code in **GoLand** (Go) or **Xcode** (Swift). Problems come with LeetCode's statement and example tests through **leetgo**. Running and submitting gives LeetCode's real verdict. The **coach panel** sits in a browser window beside your editor, follows whatever you saved last, and talks with you.

## 1. One-time setup (15 minutes)

```bash
git clone https://github.com/greastern/neetcode-250 && cd neetcode-250
go install github.com/j178/leetgo@latest     # or: brew install j178/tap/leetgo
go run ./coach setup                          # checks tools, prepares leetcode/go
```

- **Sign in to leetcode.com in Chrome or Safari.** leetgo reads that browser session (`leetgo.yaml` → `credentials: from: browser`). Nothing is stored in the repo; `.leetgo/` is git-ignored.
- **Start your local model** (see `docs/LOCAL_AI.md`), then check it with `go run ./ai check`.
- Optional: `brew install gh && gh auth login` lets `coach day finish` open pull requests for you.

## 2. Every day

```bash
go run ./coach day start       # prints the git commands to make today's branch, pulls today's problems
go run ./ai panel              # opens the coach panel in your browser; put it next to your editor
```

`coach day start` runs `leetgo pick` for each problem, in Go and in Swift:

```
leetcode/go/0217.contains-duplicate/solution.go      ← open in GoLand
leetcode/go/0217.contains-duplicate/question.md      ← statement (also shown in the panel)
leetcode/go/0217.contains-duplicate/testcases.txt    ← LeetCode's examples; add your own edge cases
leetcode/swift/0217.contains-duplicate/solution.swift ← open in Xcode
```

The panel switches to whichever solution file you saved most recently, in either language.

## 3. Running and submitting

| You want | Command | Panel button | Works for |
|---|---|---|---|
| Run the examples on your machine | `go run ./coach run` | Run tests | Go (leetgo can't run Swift locally yet) |
| Run on LeetCode's servers | `go run ./coach run -remote` | Run on LeetCode | Go and Swift |
| Submit: Accepted, Wrong Answer, TLE… | `go run ./coach submit` | Submit | Go and Swift |

Every run shows a LeetCode-style banner: `✅ Accepted` or `❌ Wrong Answer`, with the failing input. **An Accepted submission is logged to the coach automatically**: `clean` if it was your first submission within the target time, `ok` otherwise. If the tutor helped you, its debrief replaces that log with the honest outcome.

## 4. GoLand

The repo ships shared run configurations in `.run/`, so after opening the folder they appear in GoLand's run menu (top right):

- **Coach - Run tests** · **Coach - Run on LeetCode** · **Coach - Submit**
- **Coach - Today** · **Coach - Panel** · **AI - Tutor current problem**

Bind keys to them: *Settings → Keymap → search "Coach - Submit" → Add Keyboard Shortcut* (for example ⌥⌘S for Submit, ⌥⌘R for Run tests). Output appears in GoLand's Run window, with the verdict banner at the bottom.

GoLand indexes `leetcode/go` as its own Go module. If it shows red imports, open `leetcode/go/go.mod` and click *Sync dependencies* (or run `go run ./coach setup` again).

## 5. Xcode

Xcode can't run arbitrary commands from a menu, but **Behaviors** can run a script on a shortcut:

1. Xcode → Settings → Behaviors → **+** at the bottom-left → name it "LeetCode Submit".
2. Tick **Run**, choose script → `tools/xcode/submit.sh` in this repo.
3. Give the behaviour a shortcut (for example ⌥⌘S).
4. Do the same with `tools/xcode/run-remote.sh` ("LeetCode Run").

Save the file (⌘S), then press the shortcut. A macOS notification shows the verdict, and the panel shows the full output and reacts to it. The scripts need Go on the path Xcode uses; they add the usual Homebrew and Go locations.

To get autocompletion for a leetgo Swift file, open the file directly in Xcode (File → Open). For bigger Swift work (katas, InventoryKit, the Dispatch app), open the `Package.swift` in that folder instead.

## 6. The coach (one window for everything)

Start it by double-clicking **`Start Coach.command`** in the repo folder, by running **Coach - Panel** in GoLand, or with `tools/xcode/coach.sh` as an Xcode Behavior. It's a page at http://127.0.0.1:4747 that only your machine can reach. Sections: **Today · Practice · Interview · Progress · Log · Setup**. Today replaces `coach day start/finish` and `coach new`, Practice replaces `coach run/submit` and `ai tutor`, and Interview replaces every `ai <round>` command.

Every action is written to **`progress/activity.jsonl`** (see it in the Log section). The coach and the interviewer both read that log: your weak patterns, the rules that keep costing you in interviews, your lowest interview dimensions, and your recent mistakes. From that it builds a short list of *needs*, shown on Today and in Progress. The coach works on those needs while it helps you. The interviewer picks problems from your weak patterns and designs you haven't passed, and probes your known weak spots, without going easier on the grade.

The Practice section:

- **Problem / My code / Result / Progress** tabs on the left; the conversation on the right.
- **Talk:** press 🎙 and speak; it sends when you pause. Tick *Hands-free* to keep listening, and *Read replies aloud* to hear the coach. Voice uses the browser's built-in speech recognition, so use **Chrome or Safari** and allow the microphone. Your code and answers go only to your local model.
- **Buttons:** Hint (climbs a 5-step ladder) · Explain simpler · My complexity? · Review my code · Video & reading · Similar problem (writes and verifies a new one) · Finish & debrief.
- **Say it instead:** "give me a similar problem" works out loud too.
- **Interview mode** (top right): the same panel becomes a strict interviewer with a pass/fail grade. It uses your real LeetCode submission result.
- **Progress tab:** plan day, streak, solved count, ratings per pattern, recent misses with their lessons, interview pass rates, and **Weekly review with the AI**.

The coach reacts to every run automatically (untick *Coach reacts to test results* to stop that). It sees your latest saved code with each message, so you never paste code.

## 7. Git, every day

`coach day start` and `coach day finish` print every git command with a one-line explanation. **Type them yourself**: that's the git practice. Add `--auto` once they're second nature. More in `docs/GIT.md`.
