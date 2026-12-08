"""Graded example answers: the scorer's reference set.

Each example is one answer to a bank question with the grade a strict human interviewer
would give: which checklist points it really covers (with the exact words that cover
them), any red flags or wrong statements, the score out of 10 and the fixes.

They are used three ways:
  1. one example goes into the scorer's prompt, so a small model sees the standard;
  2. `go run ./ai calibrate` (Setup → Test the scorer) measures how far your model is from them;
  3. `go run ./ai export` turns them into fine-tuning data (answer_sft, answer_dpo).

All "personal" answers belong to a fictional candidate, Sam. Add your own: copy an entry,
change the answer and the quotes, run tools/gen_questions.py (it checks every quote).

cal(question id, score, answer, hits {checklist index: exact quote}, flags, errors, fix, why_not_10)
"""

CAL = []


def cal(qid, score, answer, hits, flags=(), errors=(), fix=(), why=""):
    CAL.append({"id": qid, "score": score, "answer": " ".join(answer.split()), "hits": hits,
                "flags": list(flags), "errors": list(errors), "fix": list(fix), "why": why})


# ---------------------------------------------------------------- story: "Tell me about a time you failed."
cal("SH-BEH-02", 10, """
In March last year I was the engineer on call for our booking service, and I shipped a database migration on a Friday
afternoon without testing it against a copy of production data. The migration locked the reservations table and checkout
was down for 47 minutes, which cost us about 300 bookings. That was my failure: I had skipped the staging run because I
was rushing to finish before the weekend. I rolled the migration back myself, then I wrote to the support team and our two
largest customers within the hour to explain what happened and what I was doing about it. The next week I rewrote the
migration to run in small batches, and I added a rule to our pipeline that blocks any migration that has not run against a
production-sized copy first. In the eight months since, we have run 31 migrations with zero downtime. What I learned is
that when I feel rushed, that is exactly the moment to slow down and follow the checklist, so now I never ship schema
changes after Thursday noon.""",
    {0: "In March last year I was the engineer on call", 1: "I rolled the migration back myself",
     2: "we have run 31 migrations with zero downtime", 3: "What I learned is that when I feel rushed",
     4: "The next week I rewrote the migration to run in small batches",
     5: "checkout was down for 47 minutes, which cost us about 300 bookings",
     6: "I had skipped the staging run because I was rushing",
     7: "I added a rule to our pipeline that blocks any migration"})

cal("SH-BEH-02", 6, """
A while back I was on call for our booking service and I shipped a database migration without testing it properly first.
It locked a big table and checkout went down for most of an hour, so customers could not book. It was my mistake because I
skipped the staging run. I rolled it back myself and told the support team what had happened. After that we talked about
it as a team and agreed to be more careful with migrations in future. I think the main lesson was that testing matters and
that you should not rush things on a Friday. Since then things have been a lot better and we have not had the same problem
again, which I am happy about. I also try to communicate more with the team when I am doing something risky, because it is
better for everyone to know what is going on.""",
    {0: "I was on call for our booking service and I shipped", 1: "I rolled it back myself and told the support team",
     5: "checkout went down for most of an hour", 6: "It was my mistake because I skipped the staging run"},
    fix=["Put numbers on it: how long checkout was down, how many bookings it cost, and how many migrations have run cleanly since",
         "Replace 'be more careful' with the specific change you made (a pipeline rule, batching) and the proof it worked",
         "Make the lesson concrete: what do you do differently now, and when did you last apply it?"],
    why="No measured result, no concrete change afterwards, and the lesson is generic.")

cal("SH-BEH-02", 3, """
Honestly I can't think of a big failure. I'm a perfectionist so sometimes I work too hard and take on too much, and we
missed a deadline once because the team was not aligned. But we fixed it and it worked out fine in the end.""",
    {}, flags=[("a humble-brag failure", "I'm a perfectionist so sometimes I work too hard"),
               ("blames others or bad luck", "because the team was not aligned")],
    fix=["Pick a real failure that cost something and that was yours: a bug you shipped, a deadline you missed, a call you got wrong",
         "Tell it as situation, what you did, the measured result, and what you changed afterwards"],
    why="A disguised strength instead of a failure, blame on the team, no story.")

# ---------------------------------------------------------------- pitch: "Tell me about yourself."
cal("SH-SCR-01", 10, """
I'm a back end engineer at a payments company, where I build the Go services that move money between merchants and banks.
Last year I led the rewrite of our refunds service, which cut failed refunds from 3 percent to 0.2 percent. Before
engineering I taught high school physics for four years, and that is where I learned to explain hard ideas simply and to
read a room. Those two threads are why this sales engineering role is the logical next step: I want to be the engineer
who sits with customers, understands their problem and proves the product solves it. What would you most like this hire
to take on first?""",
    {0: "I'm a back end engineer at a payments company", 1: "cut failed refunds from 3 percent to 0.2 percent",
     2: "Before engineering I taught high school physics for four years",
     3: "why this sales engineering role is the logical next step", 4: "What would you most like this hire to take on first"})

cal("SH-SCR-01", 5, """
I'm a back end engineer at a payments company and I mostly work in Go. I have been there about three years and I have
worked on a lot of different services, like refunds, payouts and reporting, so I have seen most of the stack. Before that
I was a teacher for a few years, then I did a bootcamp and got my first job at a small agency, and then I moved to my
current company. I'm looking for a new role now because I want to grow and take on new challenges, and this position
looked really interesting to me when I saw it.""",
    {0: "I'm a back end engineer at a payments company", 2: "Before that I was a teacher for a few years"},
    fix=["Add one accomplishment with a number (what you built and what it changed)",
         "Say why THIS role is the next step, using something specific about it; 'grow and take on new challenges' fits any job",
         "End by handing the conversation back with a question"],
    why="No accomplishment, no specific reason for this role, and it trails off instead of handing back.")

# ---------------------------------------------------------------- framework: discovery
cal("SE-DISC-01", 10, """
I run discovery in four steps. First I prepare: I read the company's site, look up who will be on the call, and check with
my account executive what we already know and what is only a guess. Second, I open by confirming the agenda, how much time
we have, and what they want to get out of the call. Third, I ask open questions that move from how the process works
today, to where it hurts, to what that costs them in hours or money, and then to what a good outcome would look like.
Along the way I ask about the systems involved, what has to integrate, and any security constraints. Fourth, I qualify:
who else is involved in the decision, what the timeline is, who owns the budget, and what else they are looking at. I
close by summarising what I heard in their words and agreeing a concrete next step with a date. On my last discovery call
that summary surfaced a wrong assumption about their CRM before we built the demo.""",
    {0: "I read the company's site, look up who will be on the call", 1: "I open by confirming the agenda, how much time we have",
     2: "to what that costs them in hours or money", 3: "what has to integrate, and any security constraints",
     4: "who owns the budget, and what else they are looking at", 5: "agreeing a concrete next step with a date"})

cal("SE-DISC-01", 6, """
First I research the company and who will be on the call. I open by confirming the agenda and what they want to get out of
the call. Then I ask open questions about how things work today and what is painful about it, and I try to really listen
instead of jumping to the product. I think the most important thing is not to demo too early, because if you do not
understand the problem you end up showing features nobody cares about. I take notes during the call so I can share them
with my account executive afterwards. When we are near the end of the time I thank them, summarise what I heard, and tell
them I will follow up by email. Then I use what I learned to plan the demo around the two or three things that mattered
most to them.""",
    {0: "I research the company and who will be on the call", 1: "I open by confirming the agenda and what they want",
     2: "open questions about how things work today and what is painful"},
    fix=["Add impact: ask what the problem costs in hours, money or lost deals, and say that you do",
         "Add qualification: who else decides, the timeline and what's driving it, who owns the budget, what else they're considering",
         "Replace 'I will follow up by email' with a concrete next step: what, who and when"],
    why="No impact questions, no technical requirements, no qualification and a vague next step.")

cal("SE-DISC-01", 3, """
I would start by introducing our product and showing the main features so they understand what it does. Then I would ask
if they have any questions and whether it fits what they need.""",
    {}, flags=[("demos or pitches before understanding the problem", "start by introducing our product and showing the main features")],
    fix=["Discovery is asking, not showing. Start from how they work today and what hurts",
         "Give your steps: prepare, open, current state, pain and impact, requirements, qualify, summarise and next step"],
    why="This describes a pitch, not discovery.")

# ---------------------------------------------------------------- role-play: "Your product is too expensive."
cal("SE-OBJ-01", 10, """
That's fair, and I appreciate you saying it directly. Can I ask what you're comparing us against: another vendor, building
it yourselves, or leaving things as they are? You told me your nine reps spend about 60 percent of their day on quote
emails and that you lose roughly a quarter of quotes to faster brokers. If we get turnaround from three hours to fifteen
minutes, what would winning back even a third of those be worth in a month? If the value is there but the number still
doesn't work, I'd like to bring in Maria, your account executive, to talk through the commercial options, because that
part is hers to shape.""",
    {0: "That's fair, and I appreciate you saying it directly",
     1: "what you're comparing us against: another vendor, building it yourselves",
     2: "what would winning back even a third of those be worth in a month",
     3: "I'd like to bring in Maria, your account executive"})

cal("SE-OBJ-01", 4, """
I understand, budgets are tight everywhere right now. But honestly when you look at everything the product does, it's
actually very good value. It saves your team a lot of time on quoting and it pays for itself quickly, and most of our
customers see a return within the first few months. I could also check whether we can do something on the price for you,
maybe a discount for the first year, if that helps you get it approved. Would that work?""",
    {0: "I understand, budgets are tight everywhere right now"},
    flags=[("immediately offers a discount", "maybe a discount for the first year"),
           ("argues that it isn't expensive", "it's actually very good value")],
    fix=["Ask what they're comparing against before you answer anything",
         "Use their own numbers from discovery to show what the problem costs them",
         "Never offer a discount yourself: bring in the account executive for commercial terms"],
    why="Argues, offers a discount unprompted, and never finds out what's behind the objection.")

# ---------------------------------------------------------------- explain to a non-technical buyer
cal("SE-TECH-01", 10, """
Think of an API like a waiter in a restaurant. You don't walk into the kitchen and cook; you give your order to the
waiter, the waiter takes it to the kitchen, and brings back exactly what you asked for. An API does the same job between
two pieces of software: one system asks for something in an agreed way, and the other sends back the answer. For your
business that means your systems can talk to each other without someone retyping data. For example, when a load is booked
in your transport management system, an API can send it straight to billing, so nobody copies it into a spreadsheet at
the end of the day. Does that match how you picture it, or would a different example from your team help?""",
    {0: "Think of an API like a waiter in a restaurant", 1: "your systems can talk to each other without someone retyping data",
     2: "when a load is booked in your transport management system", 3: "Does that match how you picture it"})

cal("SE-TECH-01", 4, """
An API is an application programming interface. It is basically a set of endpoints that one application exposes so that
other applications can send requests, usually over HTTP with JSON payloads, and get responses back. So for example a
client can call a GET endpoint to fetch a resource or a POST endpoint to create one, and the server returns a status code.
Companies use APIs to integrate their systems so that data flows automatically between them instead of being entered by
hand, which saves time and reduces errors. Most modern software has an API, and ours does too, which is how we connect to
the tools you already use every day.""",
    {1: "data flows automatically between them instead of being entered by hand"},
    flags=[("jargon like endpoints or JSON without explanation", "usually over HTTP with JSON payloads")],
    fix=["Open with an everyday analogy (a waiter, a power socket) instead of the definition",
         "Give one example from the buyer's own day",
         "Drop endpoints, HTTP, JSON and status codes; check they followed you"],
    why="Correct, but it's an answer for an engineer. A non-technical buyer is lost by the second sentence.")

# ---------------------------------------------------------------- back end: indexes
cal("BE-DB-01", 10, """
An index is a separate sorted structure, usually a B-tree, that lets the database find rows in logarithmic time instead of
scanning the whole table, and it also makes range scans and ORDER BY cheap. With a composite index the column order
matters: an index on customer and created date helps a query that filters on customer, but not one that filters only on
the date, because of the leftmost prefix rule. Indexes are not free. Every insert, update and delete has to maintain each
index, so write-heavy tables get slower and you use more storage. They can also simply not help: on a low-selectivity
column like a boolean status the planner will often ignore the index. So I check with EXPLAIN before and after, and I add
indexes for the queries I actually see in the slow query log.""",
    {0: "usually a B-tree, that lets the database find rows in logarithmic time", 1: "because of the leftmost prefix rule",
     2: "Every insert, update and delete has to maintain each index", 3: "on a low-selectivity column like a boolean status"})

cal("BE-DB-01", 6, """
An index is like the index at the back of a book: instead of reading every page the database jumps straight to the right
place. Under the hood it is usually a B-tree, which keeps the keys sorted so lookups take logarithmic time, and that is
why primary key lookups are so fast. You normally add indexes on the columns you filter and join on. The downside is that
indexes cost something: every insert, update and delete has to maintain each index, so if you add too many, writes slow
down and the table takes more disk space. So my rule is to index the columns in my WHERE clauses and foreign keys, and to
remove indexes nobody uses.""",
    {0: "it is usually a B-tree, which keeps the keys sorted", 2: "every insert, update and delete has to maintain each index"},
    fix=["Add composite indexes: column order matters, with an example of a query the index can't serve",
         "Add when an index doesn't help (low selectivity) and that you verify with EXPLAIN"],
    why="Solid basics, but nothing on composite index order or on checking that the index is used.")

# ---------------------------------------------------------------- iOS: ARC
cal("IOS-MEM-01", 10, """
ARC, automatic reference counting, keeps a count of the strong references to each class instance, and when that count
drops to zero the object is deallocated straight away. The compiler inserts the retain and release calls, so there is no
garbage collector pause. The classic problem is a retain cycle: two objects hold strong references to each other, so
neither count ever reaches zero and both leak. I see it most in three places: a closure stored on an object that captures
self, a delegate declared as a strong property, and a child that points back to its parent. The fix is to make one side
weak or unowned. I use weak for delegates and for self in escaping closures, and unowned only when the other object is
guaranteed to outlive the reference. To find leaks I use the memory graph debugger in Xcode.""",
    {0: "keeps a count of the strong references to each class instance", 1: "two objects hold strong references to each other",
     2: "a closure stored on an object that captures self", 3: "make one side weak or unowned"})

cal("IOS-MEM-01", 6, """
ARC is Swift's garbage collector. It runs in the background and periodically cleans up objects that are no longer used, so
you mostly do not need to think about memory. The main thing to watch for is retain cycles, where two objects hold strong
references to each other and so they never get cleaned up. You fix that by using weak references, for example writing weak
self inside closures, and I usually just add weak self to every closure to be safe. Delegates should also be weak. If the
app uses too much memory you can look at Instruments to see what is going on and find the objects that are leaking.""",
    {1: "two objects hold strong references to each other", 2: "for example writing weak self inside closures",
     3: "You fix that by using weak references"},
    errors=[("ARC is not a garbage collector and nothing runs in the background: the compiler inserts retain and release, and objects are freed the moment the count hits zero",
             "ARC is Swift's garbage collector")],
    fix=["Fix the definition: ARC counts strong references at compile-inserted retain/release points; there is no background collector",
         "Explain when weak self is needed (the object owns the closure) instead of adding it everywhere",
         "Mention unowned and when it's safe"],
    why="The retain cycle part is right, but calling ARC a garbage collector is a factual error interviewers listen for.")

# ---------------------------------------------------------------- front end: the event loop
cal("FE-JS-01", 10, """
JavaScript runs on a single thread with one call stack, so synchronous code always runs to completion before anything else
happens. Asynchronous work like timers, network requests and clicks is handled by the browser, and when it finishes, its
callback is put in a queue. There are two kinds of queue. Promise callbacks go in the microtask queue, and timers and
events go in the macrotask queue. After each task the engine empties the whole microtask queue before it takes the next
macrotask, and the browser can only render between tasks, which is why one long task freezes the page. So if I log A, set
a timeout of zero that logs B, resolve a promise that logs C, and then log D, the output is A, D, C, B: the synchronous
logs first, then the promise, then the timer.""",
    {0: "JavaScript runs on a single thread with one call stack", 1: "its callback is put in a queue",
     2: "empties the whole microtask queue before it takes the next macrotask", 3: "the browser can only render between tasks",
     4: "the output is A, D, C, B"})

cal("FE-JS-01", 7, """
JavaScript is single threaded, so it can only do one thing at a time on the call stack. When you do something
asynchronous, like a fetch or a setTimeout, the browser handles it in the background and when it is done the callback goes
into a queue. The event loop is the thing that keeps checking whether the call stack is empty, and when it is, it takes
the next callback from the queue and runs it. That is how JavaScript can feel like it is doing many things at once even
though it has one thread. Promise callbacks are microtasks, which run before the next timer callback, and async await is
just nicer syntax on top of promises.""",
    {0: "it can only do one thing at a time on the call stack", 1: "when it is done the callback goes into a queue",
     2: "Promise callbacks are microtasks, which run before the next timer callback"},
    fix=["Walk through a small example and give its exact output (log, setTimeout 0, promise, log)",
         "Add rendering: the browser paints between tasks, so a long task blocks the page"],
    why="Correct model, but no worked example and nothing about rendering.")
