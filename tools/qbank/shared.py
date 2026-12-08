from . import q, role

role("all")

# ---------------------------------------------------------------- recruiter screen
q("SH-SCR-01", "screen", "Tell me about yourself.",
  "A 60 to 90 second story that makes them want the next round: who you are, what you've built, why this role is the next step.",
  "pitch",
  "present: what you do now, in one sentence|one concrete accomplishment with a number or a named result|past: the thread that led here, not a résumé recital|future: why this specific role is the logical next step|ends by handing back the conversation, under 2 minutes",
  "chronological life story from school onwards|over 2 minutes|no link to the role they're hiring for",
  "What are you looking for in your next role?|Why now?")
q("SH-SCR-02", "screen", "Why do you want to work here?",
  "Whether you know what the company does and have a reason beyond 'it's hiring'.",
  "pitch",
  "names something specific about the product, customers or problem space|connects it to your own experience or interests|says what you'd contribute, not only what you'd get|shows you used the product or read about it recently",
  "generic praise that fits any company ('great culture', 'innovative')|talks only about pay, remote or perks",
  "What do you know about our customers?|Who do you think our competitors are?")
q("SH-SCR-03", "screen", "Why are you looking to leave, or why are you looking now?",
  "Whether there's a red flag, and whether you can frame a move positively.",
  "pitch",
  "honest, short reason framed as moving towards something|no criticism of a previous employer or manager|links the reason to what this role offers|moves on in under 45 seconds",
  "complains about a past boss, team or company|sounds like you're running away",
  "What would make you stay where you are?")
q("SH-SCR-04", "screen", "What are your salary expectations?",
  "Whether you'll anchor yourself low, and whether you're in range.",
  "pitch",
  "gives a researched range or asks for theirs first, politely|ties the range to the role's scope and market data|mentions flexibility on total compensation (base, equity, OTE for sales roles)|confident, no apology",
  "names a single low number immediately|'whatever is fair'|reveals current salary unprompted where that's not required",
  "What's the lowest you'd accept?|How did you come up with that number?")
q("SH-SCR-05", "screen", "Where else are you interviewing, and what's your timeline?",
  "Urgency and competition, so they can move at the right speed.",
  "pitch",
  "honest about being in active processes without naming every company|gives a realistic timeline|says this role is a top choice and why|asks about their timeline and next steps",
  "lies about offers|sounds like you're applying everywhere at random",
  "")
q("SH-SCR-06", "screen", "Walk me through your résumé. Why did you make each move?",
  "Coherence: whether your path makes sense and you can explain each decision.",
  "pitch",
  "each move has a clear reason (learning, scope, impact)|the story builds towards this role|owns any gap or non-traditional step without defensiveness|stays under 3 minutes",
  "reads the résumé line by line|can't explain why a move happened",
  "What did you learn at each step?")
q("SH-SCR-07", "screen", "Are you comfortable with the location, travel and working hours this role needs?",
  "Logistics. A quick, clear answer avoids a silent rejection.",
  "pitch",
  "direct yes or no on each requirement|states any real constraint early and plainly|shows flexibility where you genuinely have it",
  "vague answers that hide a deal-breaker",
  "")
q("SH-SCR-08", "screen", "What are you looking for in your next role?",
  "Fit: whether what you want matches what they have.",
  "pitch",
  "2 or 3 specific things (problem type, team, growth)|each one maps to something true about this role|shows you've thought about it, not just 'growth'",
  "only compensation or perks|wants something this role clearly doesn't offer",
  "What would make you turn down an offer?")

# ---------------------------------------------------------------- behavioral
STAR = "real story with a specific situation and when it happened|your own actions, said with 'I' rather than 'we'|a measurable result (number, time saved, outcome)|what you learned or would do differently|2 minutes or less, structured situation, task, action, result"
q("SH-BEH-01", "behavioral", "Tell me about a time you disagreed with a teammate or manager.",
  "Whether you can disagree with data, stay respectful, and commit once a decision is made.", "story",
  STAR + "|disagreed on substance with evidence, not on personality|shows you listened and changed your mind on at least part of it, or committed",
  "the other person is the villain|you 'won' and that's the whole story",
  "What would you do if they had overruled you?|How is your relationship with them now?")
q("SH-BEH-02", "behavioral", "Tell me about a time you failed.",
  "Self-awareness and whether you learn. A fake failure ('I work too hard') is the failure.", "story",
  STAR + "|a real failure that cost something|clear root cause owned by you|a concrete change you made afterwards, and proof it worked",
  "a humble-brag failure|blames others or bad luck",
  "What would you do differently today?|How did you tell your manager or customer?")
q("SH-BEH-03", "behavioral", "Tell me about a project you're most proud of.",
  "Scope, ownership and impact. This story often anchors the whole interview.", "story",
  STAR + "|why it was hard (technical or people)|the decisions you made and the alternatives you rejected|impact on users, customers or the business",
  "describes the team's work with no clear personal role|no result",
  "What would you change if you did it again?|What was the hardest technical decision?")
q("SH-BEH-04", "behavioral", "Tell me about a time you had to learn something new very quickly.",
  "Learning speed and method: the core skill for anyone changing roles or stacks.", "story",
  STAR + "|how you learned (sources, building, asking experts)|how fast and how you knew you were good enough|the outcome of applying it",
  "'I just googled it'|no evidence you actually got good",
  "How do you decide what to learn first?")
q("SH-BEH-05", "behavioral", "Tell me about a time you had to deliver under a tight deadline.",
  "Prioritisation and trade-offs under pressure.", "story",
  STAR + "|what you cut or simplified, and why|how you communicated risk early|quality kept where it mattered",
  "heroic all-nighters as the only strategy|missed the deadline and nobody was told",
  "What did you sacrifice?|Would you make the same trade-off again?")
q("SH-BEH-06", "behavioral", "Tell me about a time you made a mistake that affected a customer, user or event.",
  "Ownership when things go wrong, and how you communicate it.", "story",
  STAR + "|you told the affected people quickly and honestly|you fixed it now and prevented it next time|calm, specific timeline of what happened",
  "hides it or waits to be caught|no prevention step",
  "How did the customer react?|What process changed?")
q("SH-BEH-07", "behavioral", "Tell me about a time you had to work with ambiguous or changing requirements.",
  "Whether you create clarity instead of waiting for it.", "story",
  STAR + "|questions you asked or experiments you ran to reduce ambiguity|how you made progress before everything was known|how you handled the change without drama",
  "waited for someone else to define it|complains about the stakeholders",
  "How did you decide when you had enough information?")
q("SH-BEH-08", "behavioral", "Tell me about a time you went above and beyond your role.",
  "Ownership beyond the job description.", "story",
  STAR + "|you noticed a problem nobody owned|you acted without being asked, and kept people informed|impact beyond your own tasks",
  "doing extra hours on assigned work is the whole story",
  "Why did you take it on?|What did you stop doing to make room?")
q("SH-BEH-09", "behavioral", "Tell me about a time you received critical feedback.",
  "Coachability.", "story",
  STAR + "|the actual feedback, quoted plainly|your first reaction, honestly|what you changed, with evidence it stuck",
  "the feedback was wrong|no change followed",
  "What's the most recent feedback you got?")
q("SH-BEH-10", "behavioral", "Tell me about a time you influenced someone without authority.",
  "Persuasion with evidence and empathy: core for senior engineers and every sales engineer.", "story",
  STAR + "|understood the other person's goals first|used data, a prototype or a demo rather than opinion|they changed course and the outcome was better",
  "escalated to a manager as the first move|influence through pressure",
  "What if they had still said no?")
q("SH-BEH-11", "behavioral", "Tell me about a time you dealt with a difficult customer, client or stakeholder.",
  "Empathy, calm and problem-solving under pressure.", "story",
  STAR + "|what the person actually needed underneath the complaint|how you de-escalated|the outcome and the relationship afterwards",
  "mocks the customer|gives in to everything",
  "When do you say no to a customer?")
q("SH-BEH-12", "behavioral", "Tell me about a time you had to prioritise between several urgent things.",
  "How you decide, and whether you communicate the trade-off.", "story",
  STAR + "|the criteria you used (impact, urgency, who is blocked)|who you told and how|what you deliberately let slip",
  "did everything at once|no criteria",
  "Who disagreed with your order?")
q("SH-BEH-13", "behavioral", "Tell me about a time you improved a process or tool for your team.",
  "Leverage: making others faster, not just yourself.", "story",
  STAR + "|the pain, measured before|what you built or changed|the measured improvement after|how you got people to adopt it",
  "tool nobody used",
  "How did you get buy-in?")
q("SH-BEH-14", "behavioral", "Tell me about a time you simplified something complex for a non-technical person.",
  "Communication across audiences. Critical for sales engineering, valued everywhere.", "story",
  STAR + "|who the audience was and what they cared about|the analogy or visual you used|how you checked they understood|the decision it enabled",
  "jargon in the answer itself",
  "Explain it to me the way you explained it to them.")
q("SH-BEH-15", "behavioral", "Tell me about a time you led a team or a project.",
  "Leadership at your level: planning, delegation, unblocking.", "story",
  STAR + "|how you set the goal and plan|how you split the work and supported people|a problem you handled as the lead|the result",
  "'I told everyone what to do'|no people element",
  "How did you handle someone who wasn't delivering?")
q("SH-BEH-16", "behavioral", "Tell me about a time you were working on something under pressure in front of people, live.",
  "Composure. Live demos, live events and production incidents all test it.", "story",
  STAR + "|what went wrong in the moment|how you stayed calm and communicated|what you did after to prevent it",
  "panicked with no recovery",
  "How do you prepare for live situations now?", 1)
q("SH-BEH-17", "behavioral", "Tell me about a time you had to say no.",
  "Judgment and spine, delivered kindly.", "story",
  STAR + "|why no was the right answer, with reasons|offered an alternative|kept the relationship",
  "just said no with no alternative",
  "")
q("SH-BEH-18", "behavioral", "Tell me about a time you used data to make a decision.",
  "Whether you measure before you decide.", "story",
  STAR + "|what you measured and how|what the data showed that intuition didn't|the decision and its result",
  "data used to justify a decision already made",
  "What if the data had been inconclusive?")
q("SH-BEH-19", "behavioral", "What's your biggest weakness?",
  "Self-awareness and a real improvement plan.", "pitch",
  "a real weakness that matters for work|a specific example of it hurting you|what you're doing about it, with progress so far",
  "'perfectionism' or any disguised strength|a weakness that's core to the role with no plan",
  "How would your last manager describe it?")
q("SH-BEH-20", "behavioral", "Tell me about a time you had to balance quality and speed.",
  "Engineering judgment about when good enough is right.", "story",
  STAR + "|the specific trade-off and the risk you accepted|how you contained the risk (tests, flags, rollback)|what happened later",
  "always quality or always speed as a rule",
  "")

# ---------------------------------------------------------------- hiring manager
q("SH-HM-01", "hm", "What do you want to be doing in three to five years?",
  "Ambition that fits the role, and whether you'll stay long enough.", "pitch",
  "a direction, not a job title fantasy|how this role builds the skills for it|realistic and specific",
  "plans that make this role a stopover|'your job'",
  "")
q("SH-HM-02", "hm", "How do you like to be managed? What do you need from a manager?",
  "Whether you'll thrive with this manager's style.", "pitch",
  "specific preferences (cadence, autonomy, feedback)|an example of when that worked|shows you adapt too",
  "needs constant direction or zero contact",
  "")
q("SH-HM-03", "hm", "How do you handle a week where everything is on fire?",
  "Prioritisation, calm and communication.", "framework",
  "triage by impact and who is blocked|communicates trade-offs up and across|protects focus on the top item|a short real example",
  "'I just work harder'",
  "")
q("SH-HM-04", "hm", "What kind of team environment brings out your best work?",
  "Culture fit.", "pitch",
  "specific traits with examples|what you contribute to that environment",
  "only what you take",
  "")
q("SH-HM-05", "hm", "Why should we hire you over other candidates?",
  "Whether you can make your own case crisply.", "pitch",
  "2 or 3 strengths tied to this role's needs|evidence for each|an honest note of what you're still building, framed positively",
  "arrogance or generic claims ('hard worker')",
  "")
q("SH-HM-06", "hm", "What would you want to accomplish in your first 90 days?",
  "Whether you know how to ramp up and deliver early value.", "framework",
  "first 30: learn the product, people, customers and codebase|first 60: ship or own something small but real|first 90: owning an area with measurable results|asks what success looks like for them",
  "promises to change everything|no learning phase",
  "")

# ---------------------------------------------------------------- project deep-dive
q("SH-PRJ-01", "project", "Walk me through the architecture of something you built.",
  "Depth: whether you really built it and understand every part.", "explain",
  "what it does and who used it, in one sentence|the components and how data flows between them|why you chose each key technology over an alternative|scale or numbers (users, requests, data)|what you'd change now",
  "can't explain a component on your own résumé|all buzzwords, no flow",
  "What breaks first if traffic grows 10 times?|What was the hardest bug?")
q("SH-PRJ-02", "project", "What's the hardest bug you've debugged?",
  "Debugging method under real conditions.", "story",
  "the symptom and why it was hard to reproduce|your hypotheses and how you tested them|the root cause|the fix and how you prevented it recurring|a time or impact number",
  "found it by luck|no method",
  "What tools did you use?|What would have caught it earlier?")
q("SH-PRJ-03", "project", "Tell me about a technical decision you'd make differently today.",
  "Growth and honest engineering judgment.", "story",
  "the original decision and the context|what you learned that changes it|what you'd do now and the trade-off",
  "nothing you'd change",
  "")
q("SH-PRJ-04", "project", "How do you make sure the code you ship works?",
  "Engineering discipline: testing, review, monitoring.", "framework",
  "tests at the right levels (unit, integration) with an example|code review habits|staged rollout or feature flags|monitoring and alerts after release",
  "'I test it manually'",
  "")

# ---------------------------------------------------------------- career pivot / non-traditional path
q("SH-PIV-01", "pivot", "You don't have a computer science degree. How did you learn, and how do we know you can do the job?",
  "Whether your self-taught path produced real, verifiable skill.", "pitch",
  "confident, no apology|specific things you built and shipped as evidence|your learning system (projects, practice, mentors)|invites them to test you on anything",
  "defensive or apologetic|claims credentials you don't have",
  "What's something hard you taught yourself recently?")
q("SH-PIV-02", "pivot", "Your background is mixed: software, live audio and AV, and events. How does it fit together for this role?",
  "Whether you can turn a varied history into an advantage for this specific job.", "pitch",
  "a single thread that connects the experiences (e.g. making technical systems work for real people, live)|a skill from each that transfers to this role|a concrete example of the combination paying off",
  "a list of unrelated jobs|sounds unfocused",
  "Why not stay in AV?")
q("SH-PIV-03", "pivot", "What have you built recently outside of work?",
  "Curiosity and proof of current skill.", "explain",
  "one project described clearly (problem, stack, result)|something technical you learned from it|a link or demo you can share",
  "only tutorials",
  "")

# ---------------------------------------------------------------- questions you ask them
q("SH-ASK-01", "reverse", "Do you have any questions for me? (recruiter or hiring manager)",
  "Your questions are scored too: they show priorities, preparation and seniority.", "ask",
  "2 or 3 prepared questions specific to this company or team|one about what success looks like in the first 6 months|one about challenges the team faces now|no questions answered by the job post or website",
  "'No, you covered everything'|first question is about pay or time off",
  "")
q("SH-ASK-02", "reverse", "Do you have any questions for me? (engineer or peer interviewer)",
  "Curiosity about the real work.", "ask",
  "asks about their day-to-day and a recent hard problem|asks about how code gets reviewed, tested and shipped|follows up on their answer",
  "generic questions any interviewer would get",
  "")
q("SH-ASK-03", "reverse", "Do you have any questions for me? (sales leader, for sales engineering roles)",
  "Commercial curiosity: whether you think about winning deals.", "ask",
  "asks about the SE to AE ratio and how SEs are measured|asks why deals are won and lost right now|asks about the typical buyer and sales cycle",
  "no questions about customers or deals",
  "")
