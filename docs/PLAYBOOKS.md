# Playbooks

What a 10/10 looks like in each kind of interview, the method to follow, what loses offers, how to practise,
and what to study. The coach works from these same playbooks. Source: `tools/qbank/playbooks.py`.

## Coding interviews

**The bar:** You reach the optimal solution yourself, explain it before you code, write clean code that runs, and test it out loud. The interviewer never has to pull information out of you.

**Method**

1. Restate the problem and ask 2-3 clarifying questions (input size, duplicates, empty input, what to return)
2. Work one small example by hand, out loud
3. Say the brute force and its complexity in one sentence, then look for the repeated work it does
4. Name the pattern that removes the repeated work and state the target complexity before coding
5. Code in small steps, saying what each block does; keep names meaningful
6. Trace your example through the code line by line, then try empty, one element, duplicates, extremes
7. State final time and space complexity and one thing you'd improve

**What loses offers**

- Coding before agreeing an approach
- Silence for more than a minute
- Never stating complexity
- Saying 'done' without tracing an example
- Memorised code you can't explain when the problem is changed slightly

**How to practise**

- Solve each NeetCode problem twice: once slowly with the coach, once from a blank file against the clock
- Say the pattern and complexity of 5 solved problems from memory each morning
- Record yourself explaining one solution in 2 minutes; listen for filler and gaps
- Ask the coach for a similar problem after every solve

**Study**

- [NeetCode roadmap and videos](https://neetcode.io/roadmap): the 250 problems in pattern order, with walkthroughs
- [Tech Interview Handbook: coding interview techniques](https://www.techinterviewhandbook.org/coding-interview-techniques/): how to find an approach when stuck
- docs/COMMUNICATION.md in this repo (repo): the script for talking through a problem

## System and API design

**The bar:** You scope the problem with numbers, propose a simple design that works end to end, go deep on the real bottleneck, and name the trade-off behind every major choice.

**Method**

1. Requirements: 3-5 functional, then non-functional with numbers (users, requests per second, data size, latency, availability). Say what's out of scope
2. Back-of-envelope: requests per second, storage per year, read to write ratio. Let the numbers pick the design
3. API and data model: the main endpoints and the tables or documents, with keys
4. High-level design: draw the request path for the main use case from client to storage and back
5. Deep dive: pick the hardest part (hot keys, fan-out, consistency, ordering) and explain the mechanism
6. Failure and scale: what breaks first at 10 times the load, what happens when a component dies
7. Trade-offs: for each big choice, name the alternative and why you rejected it. Summarise in 30 seconds

**What loses offers**

- Drawing boxes before asking about scale
- Naming technologies without saying why (Kafka, Redis)
- No numbers anywhere
- A design that never explains how data is stored or found
- Waiting for the interviewer to drive the deep dive

**How to practise**

- Write one design a week in system-design/designs/ using the template, then take the mock on it
- Learn the numbers: latency of memory, disk and network; what one server can handle
- Explain one building block a day in 60 seconds (cache, queue, replica, shard, CDN)
- Redo a failed design from a blank page three days later

**Study**

- [System Design Primer](https://github.com/donnemartin/system-design-primer): free, broad coverage of the building blocks
- Designing Data-Intensive Applications, Martin Kleppmann (book): the why behind storage, replication and consistency
- [Hello Interview system design guides](https://www.hellointerview.com/learn/system-design): worked answers in the interview's own structure
- system-design/LADDER.md in this repo (repo): every design prompt by level

## Behavioral, hiring manager and project questions

**The bar:** One real story per question, told in under two minutes: the situation in two sentences, what you personally did, a result with a number, and what you changed afterwards.

**Method**

1. Build a story bank of 8-10 real stories (a failure, a conflict, a deadline, leading, learning fast, a difficult customer, going beyond your role, a project you're proud of)
2. For each story write the STAR beats: Situation, Task, Action, Result. Spend most of the time on Action
3. Say 'I', not 'we'. If the team did it, say what your part was
4. End on a measured result: a number, time saved, money, users, or a clear outcome
5. Add the lesson: what you do differently now, and one time you applied it
6. Map stories to questions: one good story answers five differently worded questions

**What loses offers**

- Hypotheticals ('I would...') when they asked for an example
- No result, or a result with no number
- Blaming a colleague, manager or customer
- A fake failure or weakness
- Rambling past three minutes

**How to practise**

- Tag every saved answer with its story name so you can see which stories you lean on
- Rehearse two stories a day from memory, out loud, timed
- Do the reworded-question drill daily so you spot which story fits
- After every mock, rewrite the lowest-scoring story with the coach

**Study**

- [Tech Interview Handbook: behavioral interviews](https://www.techinterviewhandbook.org/behavioral-interview/): question lists and what each one is testing
- [Amazon's Leadership Principles](https://www.amazon.jobs/content/en/our-workplace/leadership-principles): the most copied list of what behavioral rounds look for

## Recruiter screens and your questions for them

**The bar:** In 20 minutes the recruiter hears a clear 90-second story, a specific reason you want this company, no red flags, and two sharp questions from you.

**Method**

1. Prepare a 90-second 'about me': what you do now, one result with a number, the thread that led here, why this role
2. Research before every call: what the company sells, to whom, one recent piece of news, one competitor
3. Have a positive reason for moving, a salary range from market data, and your real timeline
4. Answer logistics questions directly: location, travel, start date
5. Close with 2-3 questions that show you've done the homework, and ask what the next step is

**What loses offers**

- A life story instead of a pitch
- Generic reasons that fit any company
- Criticising a past employer
- Naming a low salary number first
- 'No questions'

**How to practise**

- Record your 90-second pitch daily until it's under time with no filler
- Write a one-page brief on each company before the screen
- Keep a list of ten questions to ask, by interviewer type

**Study**

- [Tech Interview Handbook: questions to ask](https://www.techinterviewhandbook.org/final-questions/): good questions by topic

## Speaking clearly

**The bar:** The first sentence answers the question. Each point has one example. You speak at 130 to 160 words a minute, pause instead of saying 'um', and stop when you're done.

**Method**

1. Answer first, then explain (point, reason, example, point again)
2. Signpost: 'There are three parts' and then give exactly three
3. Match the listener: outcomes and money for executives, mechanisms for engineers, an everyday analogy for everyone else
4. One idea per sentence. Short sentences survive nerves
5. Pause after a key point. Silence reads as confidence
6. Finish by handing back: 'Does that answer it, or should I go deeper on one part?'

**What loses offers**

- Warming up for 30 seconds before the point
- Jargon the listener doesn't know
- Hedging every claim (I think, maybe, kind of)
- Talking faster when nervous
- Not noticing the listener is lost

**How to practise**

- The daily reps on Today: reworded questions, two answers out loud, one 60-second explanation
- Read your delivery line after each answer: words per minute, fillers, first-sentence length
- Once a week, explain something you learned to a friend or family member with no technical background
- Record one answer a week on video and watch it once

**Study**

- The Pyramid Principle, Barbara Minto (book): the source of 'answer first, then support it'
- [Toastmasters](https://www.toastmasters.org/): weekly live speaking practice with feedback

## Sales engineering: the role, deals and technical depth

**The bar:** You sound like an engineer customers would trust and a partner a salesperson would want: technically precise, clear to a non-technical buyer, and always tying the technology to what it's worth to them.

**Method**

1. Know the job: discovery, demo, proof of concept, technical win, hand-off. Say how each moves a deal
2. Explain every technical idea twice: once for an engineer, once for an executive, with an analogy from the buyer's world
3. Tie features to value: what it saves, earns or de-risks, in their numbers
4. Be exact about limits. 'It doesn't do that today; here's how customers handle it' builds more trust than a vague yes
5. Speak the commercial language: champion, decision criteria, technical win, qualification (MEDDPICC)
6. Show you partner with the account executive: plan before calls, debrief after, disagree in private

**What loses offers**

- Treating the role as an escape from coding
- Feature lists with no customer outcome
- Bluffing a technical answer
- Talking only to the most technical person in the room
- Ignoring how deals are won

**How to practise**

- Explain one concept a day in 60 seconds to a named persona (the Today rep)
- Read one customer case study from a target company and retell it as problem, solution, result
- Whiteboard an integration for a product you know: systems, data flow, auth, failure
- Learn the product of every company you interview with well enough to demo one workflow

**Study**

- Mastering Technical Sales, John Care (book): the standard handbook for the sales engineer's job
- The Six Habits of Highly Effective Sales Engineers, Chris White (book): short, practical, strong on partnering with sales
- [PreSales Collective](https://www.presalescollective.com/): community, job board and articles for presales

## Sales engineering: discovery

**The bar:** By the end of the call you know how they work today, what hurts, what it costs, what they need technically, who decides and why now, and they've agreed your summary and a dated next step. You haven't pitched.

**Method**

1. Prepare: the company, the people on the call, their stack, and which of your account executive's notes are facts and which are guesses
2. Open: confirm the agenda, the time, and what they want from the call
3. Current state: 'Walk me through how that works today.' Let them talk
4. Pain and impact: 'What happens when that goes wrong? How often? What does it cost in hours or money?'
5. Requirements: the systems involved, integrations, security, constraints
6. Qualify: who else decides, the timeline and what's driving it, budget owner, what else they're considering
7. Close: play it back in their words, correct what you got wrong, agree the next step with a date and names

**What loses offers**

- Pitching or demoing before you understand the problem
- Yes/no questions
- Accepting the first answer instead of asking why
- Never getting to money, time or risk
- Ending with 'I'll follow up'

**How to practise**

- Run a discovery role-play twice a week; read how many hidden facts you found
- Write 10 open questions for a product you know, then rank them by what they'd uncover
- After each role-play, write the recap email you'd send
- Practise the 'why now' and 'who else' questions until they're natural

**Study**

- SPIN Selling, Neil Rackham (book): situation, problem, implication and need questions; the research behind good discovery
- MEDDICC by Andy Whyte (book): the qualification checklist most software sales teams use

## Sales engineering: demos and presentations

**The bar:** The demo is their story, not a product tour: you confirm what matters, show the outcome first, tie each screen to a pain they named, stay calm when something breaks, admit what you don't know, and leave with a next step.

**Method**

1. Open by restating what you heard in discovery and asking what's changed
2. Show the best outcome in the first two minutes ('do the last thing first')
3. For each part: say what you'll show and why it matters to them, show it, then say what it means for them
4. Ask a question every few minutes; a silent room is a lost room
5. When it breaks: name it calmly, switch to your fallback, return to the point
6. When you don't know: say so, write it down, give a date for the answer. Never guess
7. Close: recap the three things that matter to them and agree the next step

**What loses offers**

- Starting with the login screen and the settings menu
- Showing every feature
- Talking through an interruption from an executive
- Blaming engineering when something fails
- Promising features or dates you don't control

**How to practise**

- Demo the shipments API in this repo to the role-play panel until you pass
- Record a 5-minute demo of any product you know; cut everything that isn't tied to a pain
- Prepare a fallback (screenshots or a recording) for every demo and practise switching to it
- Practise the sentence: 'I don't know, and I won't guess. I'll confirm by Thursday.'

**Study**

- Great Demo!, Peter Cohan (book): 'do the last thing first' and how to structure a demo around the buyer
- Demonstrating to Win!, Robert Riefstahl (book): tell-show-tell and handling the room

## Sales engineering: objections and proofs of concept

**The bar:** You never argue. You acknowledge the concern, ask what's behind it, answer with proof that fits their situation, check it landed, and keep the evaluation small, measured and time-boxed.

**Method**

1. Listen to the whole objection without interrupting
2. Acknowledge it honestly ('That's a fair concern')
3. Ask a question to find the real issue: compared with what? what happened last time? who is worried?
4. Respond with proof for their case: a number from their own discovery, a customer like them, a test
5. Check: 'Does that address it?' and agree what happens next
6. For proofs of concept: written success criteria, a fixed length, named owners, and what happens if it succeeds

**What loses offers**

- Answering before understanding
- Offering a discount yourself
- Attacking a competitor
- Saying the AI or the product never fails
- An open-ended trial with no success criteria

**How to practise**

- Run the objection round weekly; each objection is scored out of 10
- Write your best two-sentence answer to the five most common objections for each target company
- Draft a one-page proof-of-concept plan for a product you know

**Study**

- The Challenger Sale, Dixon and Adamson (book): teaching the customer something and reframing how they see the problem
- Mastering Technical Sales, John Care (book): chapters on objections and evaluations

## Back end technical questions

**The bar:** You define the thing in one sentence, explain how it works one level below the textbook, give an example from something you built, and say when you would not use it.

**Method**

1. Definition in one sentence
2. Mechanism: what actually happens (the B-tree, the handshake, the scheduler)
3. A real example, ideally from this repo's shipments service or your own project
4. The cost or failure mode, and how you'd detect it
5. When you'd choose something else
6. If you don't know, say what you do know and how you'd find out

**What loses offers**

- Reciting a definition with no example
- Buzzwords without mechanism
- Stating something wrong with confidence
- 'It depends' with no criteria
- Never mentioning failure, cost or measurement

**How to practise**

- Answer six deep-dive questions a week in the Answer Lab until each is 9+ from memory
- Do the company/shipments tickets: every one is an interview story
- Read one section of Go's Effective Go or the Postgres manual a day and explain it in 60 seconds
- For each API-track lesson, explain the trade-off out loud

**Study**

- Designing Data-Intensive Applications, Martin Kleppmann (book): databases, replication, consistency, queues
- [Effective Go](https://go.dev/doc/effective_go): idiomatic Go, straight from the Go team
- [Use The Index, Luke](https://use-the-index-luke.com/): how database indexes really work
- docs/API_TRACK.md in this repo (repo): REST, GraphQL, gRPC, webhooks and auth, with exercises

## Swift and iOS technical questions

**The bar:** You explain the language feature or framework behaviour precisely, show the bug it prevents or causes with a short example, and connect it to an app you built.

**Method**

1. Definition in one sentence, in Swift's own terms (value type, actor isolation, view identity)
2. How it works underneath (reference counts, suspension points, dependency tracking)
3. The bug: a short example of it going wrong, and the fix
4. What you use in practice and why (@Observable over ObservableObject, actors over locks)
5. How you'd find the problem in a real app: Instruments, the memory graph, Thread Sanitizer
6. For UIKit questions, map the answer to its SwiftUI equivalent

**What loses offers**

- Describing ARC as garbage collection
- [weak self] everywhere without knowing why
- Silencing Swift 6 errors with @unchecked Sendable
- No shipped app to talk about
- Knowing SwiftUI but nothing about UIKit lifecycles

**How to practise**

- Follow 100 Days of SwiftUI on the Today plan and explain each day's idea in 60 seconds
- Do the InventoryKit and DispatchApp tickets: each one is a concurrency, state or testing story
- Turn on Swift 6 strict concurrency in a small project and fix every error
- Ship one small app to TestFlight; it becomes your portfolio answer

**Study**

- [100 Days of SwiftUI](https://www.hackingwithswift.com/100/swiftui): the course the daily plan follows
- [The Swift Programming Language: Concurrency](https://docs.swift.org/swift-book/documentation/the-swift-programming-language/concurrency/): the official explanation of async/await, tasks and actors
- [Hacking with Swift interview questions](https://www.hackingwithswift.com/interview-questions): a large list by topic and level

## Web front end technical questions

**The bar:** You explain what the browser or the language actually does, predict the behaviour of a small example correctly, and connect it to accessibility and performance.

**Method**

1. Definition in one sentence
2. Mechanism: what the engine or browser does (call stack and queues, layout and paint, reconciliation)
3. A tiny example and its exact output or behaviour
4. The bug it causes in real code, and the fix
5. The accessibility and performance angle, where there is one
6. How you'd measure or debug it (DevTools Performance panel, Lighthouse, React Profiler)

**What loses offers**

- Framework knowledge with no JavaScript underneath
- Getting the order of a promise and timer example wrong
- div-and-onClick instead of a button
- Optimising without measuring
- Ignoring keyboard and screen reader users

**How to practise**

- Answer five fundamentals questions a week until each is 9+ from memory
- Build debounce, Promise.all, an event emitter, tabs, a modal and a typeahead from a blank file, timed
- Predict the output of one event-loop snippet a day before running it
- Run Lighthouse on a site you use and explain the top three findings

**Study**

- [MDN Web Docs](https://developer.mozilla.org/): the reference for JavaScript, CSS, HTML and browser APIs
- [javascript.info](https://javascript.info/): a clear, deep JavaScript course, free
- [React documentation](https://react.dev/learn): the official guide, including when not to use effects
- [GreatFrontEnd](https://www.greatfrontend.com/): front end interview questions and system design, partly free

## Front end UI coding

**The bar:** A working component in 30 to 45 minutes with a clear API, correct state, keyboard and screen reader support, and the edge cases named out loud.

**Method**

1. Clarify: inputs, behaviour, what's out of scope, whether libraries are allowed
2. State the component's API and its state before writing markup
3. Build the simplest working version first, then add states: loading, empty, error
4. Handle the race: cancel or ignore stale async results
5. Accessibility: semantic elements, labels, focus, arrow keys, Escape
6. Say how you'd test it and what you'd do with more time

**What loses offers**

- Starting with styling
- State duplicated in two places
- No handling of slow or failed requests
- Mouse-only interaction
- Silent coding

**How to practise**

- One UI build a week in the mock interview, pasting code as you go
- Rebuild each component a second time from memory in half the time
- Test your build with only the keyboard, then with VoiceOver

**Study**

- [WAI-ARIA Authoring Practices](https://www.w3.org/WAI/ARIA/apg/patterns/): the expected keyboard and ARIA behaviour for tabs, dialogs, comboboxes and more
- [BFE.dev](https://bigfrontend.dev/): JavaScript and UI coding questions to practise
