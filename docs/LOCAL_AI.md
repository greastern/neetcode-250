# Your local AI: coach, problem writer and interviewer

`go run ./ai` runs entirely against a model on your Mac. No tokens and no cost per session, so you can practise as much as you want. It has three jobs:

| Mode | Command | What it does |
|---|---|---|
| **Tutor** | `go run ./ai tutor [-p 853] [-lang swift]` | Coaches you through a problem. It names the complexity of every idea and every piece of code you share, flags brute force, gives hints on a 5-step ladder, and ends with a debrief: the optimal approach, *why* it has that complexity, your mistakes, a video if you needed help, and similar problems. It logs the result to the coach. With no `-p`, it picks your most recent miss. |
| **Similar problems** | `go run ./ai similar -p 853` | Lists the closest NeetCode problems, then writes a **brand-new** problem with the same technique and a twist, in `go/problems/variants/`. The model's reference solution must pass its own tests here before you see anything (up to 3 attempts). You get a blank solution, the tests, and a README; the reference is hidden in `_answer/`. |
| **Interviews** | `go run ./ai coding`, `ai-assisted`, `debug`, `design`, `design-frontend`, `lld`, `behavioral`, `domain -track backend\|ios`, `ios-build`, `coding-hard` | Strict mock interviews with a pass/fail verdict. |
| **Full loop** | `go run ./ai loop -l bigtech` (also `backend`, `startup`, `ios`, `senior`, `phone-screen`) | Several rounds back to back, then a hiring-committee decision. |
| **Fine-tuning data** | `go run ./ai export` | Turns your rated sessions into training files (see below). |

Inside a session: `/code [path]` shares your code (defaults to the scaffolded problem file), `/run` runs your tests and shows the interviewer the output, `/hint`, `/time`, `/end`, `/quit`. End a line with `\` to keep typing.

## Setup (10 minutes)

Any OpenAI-compatible local server works. Pick one:

```
# MLX (Apple Silicon, what you already use for LoRA)
pip install mlx-lm
mlx_lm.server --model <an mlx-community Gemma instruct model> --port 8080

# or Ollama
ollama serve            # then: export GYM_LLM_URL=http://localhost:11434/v1

# or LM Studio: start its server, then: export GYM_LLM_URL=http://localhost:1234/v1
```

```
export GYM_LLM_URL=http://localhost:8080/v1     # default
export GYM_LLM_MODEL=<model name your server expects>
go run ./ai check
```

**Which model:** the interviewer role is easy; **grading** and **writing correct variants** are hard. Use the largest instruct model your memory allows. A Gemma 4 model at around 12B is the minimum worth using. A larger mixture-of-experts model (such as Gemma 4 26B-A4B) is noticeably better at catching wrong code and at producing variants that pass validation on the first try. Models with a "thinking" mode work too: `<think>` blocks are hidden from you and stripped before grading.

## Why it won't flatter you

A small model asked "did they pass?" tends to say yes. So the model doesn't decide. It writes evidence, and Go code applies the rules:

1. **Evidence or it didn't happen.** Every score of 3 or 4 must quote your exact words (5+ consecutive words are checked against the transcript). A score without a real quote becomes a 2.
2. **Hard caps the model can't override**, for example:
   - Failed LeetCode submission → problem solving and coding at most 2.
   - No accepted submission *and* no passing tests → correctness never demonstrated → at most 2.
   - 1 hint → problem solving at most 3; 2 or more hints → at most 2.
   - Never stated time/space complexity → communication at most 2. No clarifying question at the start → at most 3.
   - No code shown to the interviewer → coding 1.
   - System design without numbers (users, QPS, storage) → requirements at most 2; no trade-off talk → trade-offs at most 2.
   - Behavioral answers without numbers → specificity at most 2; more "we" than "I" → ownership at most 2.
3. **The verdict is arithmetic.** Any 1 → No Hire. All dimensions at 3 or more → Hire (Strong Hire with an average of 3.5+). A single 2 passes only if the rest are 4s (Lean Hire). Everything else is Lean No Hire or No Hire.
4. **The submission is the truth.** At the end of a coding round you're asked whether LeetCode/NeetCode accepted your code. Their hidden tests beat any model's opinion.

The report lists every cap that fired, your flaws tied to moments in the transcript, what a strong candidate would have done, and drills for next time. It's saved to `interviews/` and logged to the coach.

**What these interviews reflect (2026–2027):** classic AI-free coding rounds are still standard. Meta has added an AI-assisted coding round, and Google is piloting AI-assisted and code-comprehension rounds. The `ai-assisted` and `debug` rounds practise exactly those formats, using this repo's codebase. Run the `debug` rounds *before* you fix those tickets (or in a fresh checkout), since they use the planted bugs.

## Making it better over time: fine-tuning

**See `docs/TRAINING.md` for the full picture**: the playbooks and graded reference answers the AI works from, how to test your model's scoring, and the answer-scoring training sets. This section covers the interview-round sets.

After each session you rate the interviewer's realism (1–5) and whether the grade was right, too generous or too harsh. If it was off, you enter the scores you think were fair and one sentence on what it missed. That is your training data.

```
go run ./ai export
```

writes three data folders in the layout `mlx_lm.lora` expects:

| Folder | Contents | Use |
|---|---|---|
| `interviews/train/interviewer_sft/` | Chat transcripts you rated 4–5 | LoRA SFT: a more realistic, terser interviewer |
| `interviews/train/grader_sft/` | Grader prompt + grades you marked right | LoRA SFT for the grader |
| `interviews/train/grader_dpo/` | `system`, `prompt`, `chosen` (your corrected grade), `rejected` (the model's) | DPO: teaches the grader to be as strict as you are |

```
mlx_lm.lora --model <base model> --train --data interviews/train/interviewer_sft --iters 400
mlx_lm.fuse  --model <base model> --adapter-path adapters --save-path models/interviewer
```

Use your existing DPO pipeline for `grader_dpo` (the field names follow the common `prompt`/`chosen`/`rejected` convention; rename them if your trainer differs).

**Be realistic about fine-tuning.** It changes *behaviour* (tone, strictness, format), not knowledge. The knowledge lives in `ai/data/*.json`: notes on all 249 problems, 61 system designs, behavioral and deep-dive question banks, and the practical tasks. Expanding those files helps more than training. Wait until you have 50 or more rated sessions before training; fewer than that mostly teaches the model your quirks. Keep a few sessions aside and compare the base and fine-tuned models on them before switching.

## Want a stronger grader sometimes?

Point `GYM_LLM_URL` and `GYM_LLM_KEY` at any OpenAI-compatible cloud endpoint for a few important mocks (for example, before a real onsite). It costs tokens, so keep the local model for daily practice.

## The panel and your progress

`go run ./ai panel` puts all of this in a browser window next to GoLand or Xcode, with voice. See `docs/IDE_SETUP.md`, section 6.

The AI coaches *you*, not a generic learner. Before every tutor session it reads a profile built from your history:

- `progress/progress.json`: every attempt, with ratings per pattern, hints, fails and time
- your notes: the "Recognise it next time" lesson the tutor wrote after each miss
- `interviews/`: every mock's verdict and which rules keep costing you points

So it can say "this is the third sliding-window problem where your window shrank too late", or point you back to a lesson from a problem you missed last week. Run `go run ./ai progress` to see exactly what it knows.

**Weekly review** (`go run ./ai review`, or the button in the panel's Progress tab): the AI reads that history and writes `progress/reviews/<date>.md`: wins, what's holding you back, drills for the week, problems to re-solve, and whether you're on pace. It also writes `progress/focus.json`, and the coach then puts those patterns first when it picks extra practice in `coach today`. Do it every Sunday.
