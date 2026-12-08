# Interviewing for four roles

The gym prepares you for **sales engineering**, **back end**, **iOS** and **web front end** interviews. Each role runs a different loop, asks different questions and scores different things. This page is the map. In the app, the **Questions** tab is where you build the answers and **Interview** is where you're tested on them.

## How the loops differ

| Stage | Sales engineering | Back end | iOS | Web front end |
|---|---|---|---|---|
| Screen | Recruiter: why SE, your story | Recruiter | Recruiter | Recruiter |
| Technical | Explain APIs, SSO, integrations and AI to engineers *and* executives | Coding (NeetCode in Go), back end deep-dive | Coding (NeetCode in Swift), Swift and iOS deep-dive | JavaScript, CSS, browser and React fundamentals; UI coding |
| Design | Whiteboard an integration | System and API design | Mobile system design, live SwiftUI build | Front end system design |
| Role-specific | **Discovery role-play** with hidden facts, **demo** that the panel breaks on purpose, objection handling | Project deep-dive | Portfolio walk-through | Project deep-dive |
| Final | Sales leadership: judgment, integrity, partnership with the AE | Hiring manager, behavioral | Hiring manager, behavioral | Behavioral |

Each mock round in the app is listed under its role in **Interview**, and each role has a full loop (Interview → Full loop): `se`, `backend`, `ios`, `frontend`.

## The 10-point scale

Every answer, in the Answer Lab or a mock, is scored out of 10 by the same rules:

| Score | Signal | What it means |
|---|---|---|
| 9–10 | Strong hire | Every checklist point is there, specific and correct, inside the time limit. 10 means nothing at all to write down against you. |
| 8 | Hire | Solid. One point thin. |
| 7 | Lean hire | Good, but a real gap. |
| 5–6 | Lean no hire | Generic, missing key parts, or a red flag. |
| 1–4 | No hire | Wrong, vague or off-topic. |

The model only gets credit for checklist points it can **quote from your own words**. Then hard rules cap the score whatever the model says:

- **Checklist coverage:** at most 3 + 7 × (points covered ÷ total).
- **Red flags and wrong statements:** a red flag the interviewer would write down caps you at 5. A technically wrong statement caps you at 6.
- **Length:** too thin caps you at 5 or 7. Too long, or speaking past the time limit, caps you at 8.
- **Story answers:**
  - With no number anywhere, the score is capped at 7 because the result isn't measured.
  - If you say "we" more than "I", the score is capped at 6.
- **Customer role-plays:** if you never ask them a question back, the score is capped at 7.
- **Filler:** more than 4 filler words per 100 caps you at 8.

A mock round passes with an average of 7 or more and no answer under 5. Hire needs an average of 8 and no answer under 6.

The sales engineering role-plays are scored on dimensions, with their own hard rules:

- **Discovery:** how many of the buyer's hidden facts you uncovered, whether you found who decides and why now, whether you summarised what you heard back, and whether you agreed a concrete next step.
- **Demo:** whether you confirmed what they care about before showing anything, and whether you admitted the question you couldn't know or bluffed it.

## Using the Answer Lab (Questions tab)

1. **Pick a question.** Pick a role at the top (or set your target role in Setup). The list shows your best score, 🔒 once you can deliver it from memory at 9+, and **due** when it's time to rehearse again.
2. **Read what they're testing**, and how to answer that type of question (story, pitch, explanation, method, role-play, code).
3. **Answer out loud** with 🎙 Speak, or type. Press **Score it /10**. You get:
   - the checklist ticked off with the words that earned each tick
   - the caps that applied
   - the 1 to 3 fixes that would raise the score most
   - the follow-up they'd ask next
   - your pace and filler words
4. **Work it up with the coach**:
   - **Coach me** explains the bar and asks for the facts you're missing.
   - **Ask it differently** shows the question in other wordings.
   - **Ask the follow-up** gives you the next question an interviewer would ask.
   - **Show a 10/10** shows a model answer. Story questions use a fictional person, so you write your own.
   - **Rewrite mine to 10** rewrites your answer using only facts you've given. Any number you didn't say comes back as a placeholder for you to fill in, so nothing made-up ends up in a story you'll repeat in an interview.
5. **Save as my answer.** It goes to `answers/<role>/<ID>.md`. Name the story ("church tech overhaul", "live sound at 200 people") so the coach can suggest reusing it for other questions.
6. **Rehearse from memory.** This hides the checklist and your saved answer. Only answers given from memory (here or in a mock) earn longer gaps before the question is due again. Practising with notes open keeps it due tomorrow.

## Daily communication reps (Today, about 15 minutes)

- **What are they really asking?** You get three questions in a wording you haven't seen. Pick the question underneath and the kind of answer it wants. The feedback teaches you the wording cues, e.g. "What's a moment when…" is a story question.
- **Answer out loud:** two answers that are due, from memory.
- **Explain it simply:** one technical idea in 60 seconds to someone different each day: a CFO, an operations manager, a 12-year-old. This is the single most important habit for sales engineering.

Progress shows your trend over 14 days: reps, average score against the 14 days before, words per minute (aim for 130 to 160), filler words, and how well you recognise reworded questions. The coach and the weekly review read the same numbers.

## Keeping the questions current

See [QUESTION_BANK.md](QUESTION_BANK.md).
