# What the AI is trained on, and how to train it further

Short version: the coach gets better at giving you feedback in three ways, in this order of payoff.

| Layer | What it is | Needs training? | Where |
|---|---|---|---|
| 1. Knowledge | A playbook per section, a rubric per problem, a checklist per question | No. It's in the prompt, so it works with any model today | `ai/data/`, `docs/PLAYBOOKS.md` |
| 2. Calibration | Example answers graded the way a strict interviewer would | No. One example goes into every scoring prompt | `ai/data/calibration.json` |
| 3. Fine-tuning | Training files built from the reference answers and from your own sessions | Yes: LoRA and DPO with MLX | **Setup → Build training data** |

Fine-tuning changes behaviour: how strict the model is, how it formats its reply, how terse it sounds. It doesn't add knowledge. A fine-tuned small model still won't know system design better than its base model, which is why the knowledge sits in layer 1.

## Layer 1: the material for each section

| Section | What the coach and grader work from |
|---|---|
| Coding | A rubric for each of the 249 problems: key insight, target complexity, pitfalls, follow-up, a 5-step hint ladder. Plus the coding playbook: clarify, example, brute force, pattern, code, trace, complexity |
| System design | 82 prompts, each with what must be covered, likely deep dives and red flags. The design playbook: numbers, API and data model, request path, deep dive, failure, trade-offs |
| Technical questions | 122 back end, iOS and front end questions with a 10/10 checklist, plus a playbook per role |
| Behavioral | 44 shared questions with STAR checklists, and the behavioral playbook: story bank, "I" not "we", a measured result, the lesson |
| Sales engineering | 65 questions, 9 role-play scenarios, and playbooks for the role, discovery, demos and objections |
| Communication | The speaking playbook: answer first, signpost, match the listener, pause. Delivery is measured on every spoken answer |

Every question in the Questions tab shows its playbook: the bar, the method, what loses offers, how to practise, and what to study. `docs/PLAYBOOKS.md` has all 13 in one place.

System design prompts are now in the Questions tab too (pick Back end, iOS or Web front end and search "SD-", "API-", "LLD-", "FSD-" or "WEB-"). Write your design in the answer box and it's scored out of 10 against that prompt's checklist. A design with no scale numbers is capped at 6 (object-oriented designs are exempt), and one with no stated trade-off at 7.

To add knowledge, edit `tools/qbank/playbooks.py` or the question files and run `python3 tools/gen_questions.py`.

## Layer 2: graded reference answers

`tools/qbank/calibration.py` holds 18 example answers to 8 questions (behavioral, recruiter screen, discovery, an objection, and one technical question each for sales engineering, back end, iOS and front end). Each is graded by hand: which checklist points it really covers, the exact words that cover them, the red flags, the score and the fixes. Scores run from 3 to 10. A test checks that every reference answer gets exactly its labelled score from the app's own hard rules.

The personal answers belong to a fictional candidate, Sam.

**Add your own.** This is the most valuable training material you can make: after a real interview, or when you disagree with a score, copy an entry, paste the answer, mark the points and the score you think is right, and run `python3 tools/gen_questions.py`. It refuses any quote that isn't word for word in the answer.

## Test your model: Setup → Test the scorer

This scores all the reference answers with your model and shows, for each one, the labelled score, what the model said, and the score after the hard rules. The summary tells you:

- how many points off the model is on average, and whether it runs generous or harsh
- how far off the final scores are after the rules
- how often it judged a checklist point the same way as the reference

Run it when you first set up, whenever you change model, and before and after fine-tuning. If the final scores are off by more than 2 points, use a larger model or fine-tune.

## Layer 3: fine-tuning

**Setup → Build training data** (or `go run ./ai export`) writes these folders under `interviews/train/`, each with `train.jsonl` and `valid.jsonl`:

| Folder | What's in it | Use |
|---|---|---|
| `answer_sft` | The 18 reference answers with their correct grades, plus every answer of yours where the model's score survived all the rules | LoRA: teaches the scoring format and standard |
| `answer_dpo` | Pairs: `chosen` is the strict, evidenced grade; `rejected` is a generous one. Includes every time the hard rules lowered your model's score | DPO: teaches it not to inflate |
| `interviewer_sft` | Mock interviews you rated 4–5 for realism | LoRA: a more realistic interviewer |
| `grader_sft`, `grader_dpo` | Round grades you marked right, or corrected | LoRA and DPO for whole-round grading |

Every answer you score in the app is saved to `interviews/answers.jsonl`, so the `answer_*` sets grow as you practise. You don't have to rate anything.

```
mlx_lm.lora --model <base model> --train --data interviews/train/answer_sft --iters 300
```

Use your existing DPO pipeline for the `*_dpo` folders. The fields are `system`, `prompt`, `chosen` and `rejected`; rename them if your trainer expects something else. Check the flags against the version of mlx-lm you have installed.

**When to train.** With only the 18 reference answers the model will mostly memorise them. Wait until `answer_sft` and `answer_dpo` hold a few hundred rows between them, which is a few weeks of daily reps. Hold some rows back, train, then run **Test the scorer** on the base and the fine-tuned model and keep whichever is closer to the labels.

## Open material you can add

- **Coding:** you don't need a dataset for feedback. LeetCode's own judge decides correctness, and the per-problem rubrics drive the coaching. If you want one for experiments, Hugging Face hosts several, for example `olegshulyakov/doocs-leetcode-solutions` (CC BY-SA 4.0, built from the Doocs LeetCode repository, with Go solutions) and `codetm/LeetCodeDataset` (Apache 2.0). Check each dataset card's licence before training on it.
- **System design:** the System Design Primer on GitHub is free to read and is linked from the design playbook. Check its licence file before copying text from it into training data.
- **Front end, iOS, back end and behavioral question lists:** the open GitHub collections in `docs/QUESTION_BANK.md` already feed the bank weekly.

## What not to train on

- **Books and paid courses.** The playbooks name the best ones to read. Their text is copyrighted, so it doesn't go into the repo or into training files.
- **Glassdoor, Blind or Reddit dumps.** Their terms don't allow it. Paste individual reports you've read into the question bank instead.
- **Model answers as "your" stories.** Train the scorer, not a ghost-writer. Your behavioral answers have to be true.
