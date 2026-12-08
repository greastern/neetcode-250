# The question bank and how it stays current

## What's built in

| Role | Questions | Sections |
|---|---|---|
| Shared by every role | 44 | recruiter screen, behavioral, hiring manager, project deep-dive, career change, your questions for them |
| Sales engineering | 65 | why SE, discovery, demo, technical depth, objections, proofs of concept, deals, AI products, hardware/networking/AV |
| Back end | 42 | networking, API design, databases, caching, queues, Go, distributed systems, reliability, security, practice |
| iOS | 39 | Swift, memory, concurrency, SwiftUI, UIKit, architecture, persistence and networking, testing, performance, platform |
| Web front end | 41 | JavaScript, TypeScript, HTML and accessibility, CSS, browser, React, performance, tooling, UI coding |

Each question has:
- what the interviewer is really testing
- the answer format
- a 10/10 checklist
- red flags
- the follow-ups interviewers ask

There are also 9 sales engineering role-play scenarios (5 discovery calls with hidden facts, 4 demos with planned disruptions), all with fictional companies, and 10 front end system design prompts.

The source is `tools/qbank/*.py`. Edit it there and run `python3 tools/gen_questions.py`, which writes `ai/data/questions_*.json`, `roles.json` and `scenarios.json`.

## New questions from the web, daily and weekly

While the app is open it checks sources on a schedule:
- **Weekly**, open question collections on GitHub. These are read through the GitHub contents API, and question-like lines are pulled out of the markdown.
- **Daily**, Hacker News comments where people describe interviews. These come from the public Algolia HN API, and your local model extracts the questions actually reported.

You can also run a check yourself: **Questions → New from the web → Check all sources now**.

| Source | Role | Licence |
|---|---|---|
| h5bp/Front-end-Developer-Interview-Questions | front end | MIT |
| sudheerj/javascript-interview-questions, sudheerj/reactjs-interview-questions | front end | see repo |
| arialdomartini/Back-End-Developer-Interview-Questions | back end | GPL-2.0 |
| patelrohan/ios-interview-questions, onthecodepath/iOS-Interview-Questions, shobhakartiwari/swiftui-interview-questions | iOS | see repo |
| yangshun/tech-interview-handbook (behavioral questions) | all | MIT |
| Hacker News: "sales engineer interview", "solutions engineer interview", iOS, front end, system design | each role | public API |

Add, remove or switch off sources in `progress/bank/sources.json` (it's created on first run). If a repository moves a file, the refresh reports the error and the other sources still run.

### What can't be collected automatically, and what to do instead

- **Glassdoor and Blind:** Glassdoor's terms forbid scraping and its public API is closed.
- **Reddit:** RSS feeds stopped on November 13, 2026, and the public Data API closes in March 2027.
- **LeetCode Discuss:** no public API.

For all of these, use **Paste an interview report**. Paste a post you read, a recruiter's email describing the loop, or your own notes straight after a real interview. Your own real interviews are the most valuable source there is. Label it (e.g. "My Pallet SE screen") and pick the role.

## What happens to a new question

1. **It's an existing question in new words.** If it's nearly identical to one you have, it's matched without the model. Otherwise the local model compares it with the three closest questions. Either way it's saved as a new wording of that question in `progress/bank/variants.json`, and the question's "found" count goes up. Mock interviewers and the Ask it differently button use these wordings, so you learn to recognise the question however it's asked.
2. **It's new.** The model sorts it into a role, section and answer format and drafts a checklist. It lands in your **inbox** (Questions → New from the web), where you **Add** it to your bank, **Hide** it, or **Merge** it into an existing question by id. Accepted questions appear in the Answer Lab and in mock rounds.
3. **Most reported lately** lists the questions found most often, so you can see what's trending.

Duplicates are tracked by hash, so a weekly re-read of the same repository adds nothing new. The weekly review reports how many new questions were found and how many are waiting in your inbox.

Everything lives in `progress/bank/`: `sources.json`, `community.json` (inbox, accepted questions, counts) and `variants.json` (wordings).
