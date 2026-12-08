from . import q, role

role("se")

STAR = "real story with a specific situation|your own actions, said with 'I'|a measurable result (deal size, time saved, win)|what you learned"

# ---------------------------------------------------------------- why sales engineering
q("SE-WHY-01", "why-se", "Why sales engineering instead of staying a software engineer?",
  "Whether you're running to the role or away from coding, and whether you understand what the job is.", "pitch",
  "a positive pull towards customers and solving their problems|evidence you already enjoy customer-facing technical work (a real example)|you understand the job: discovery, demos, proofs of concept, technical win|how your engineering skill makes you better at it",
  "'I'm tired of coding'|thinks it's mostly presenting slides|thinks it's not technical",
  "What will you miss about engineering?|What part of sales scares you?")
q("SE-WHY-02", "why-se", "What does a sales engineer actually do, day to day?",
  "Whether you understand the role before taking it.", "explain",
  "partners with an account executive on deals|runs technical discovery and qualification|builds and delivers tailored demos|scopes and runs proofs of concept, answers security reviews and RFPs|feeds customer insight back to product",
  "describes it as tech support or pure sales",
  "How is it different from a solutions architect or a customer success engineer?")
q("SE-WHY-03", "why-se", "How would you measure your own success as a sales engineer?",
  "Whether you think commercially.", "framework",
  "technical win rate and revenue influenced|deal velocity (shorter evaluations)|quality of handoff (customers succeed after the sale)|the AE's trust in you|names one leading indicator, e.g. qualified opportunities",
  "only 'happy customers'|no numbers at all",
  "")
q("SE-WHY-04", "why-se", "You haven't carried a quota or worked in sales. Why should we take the risk?",
  "Whether your past work proves the SE skills, even without the title.", "pitch",
  "maps your experience to SE skills: discovery, demo, explaining to non-technical people, live pressure|one concrete example of persuading a client or stakeholder with a demo or prototype|shows you understand the commercial side and are learning it actively|confident, no apology",
  "apologises|claims sales experience you don't have",
  "Tell me about a time you persuaded a customer.")
q("SE-WHY-05", "why-se", "Why do you want to sell this product, at this company?",
  "Belief in the product and preparation. SEs who don't believe in the product lose deals.", "pitch",
  "names the customer problem the product solves, in the customer's words|knows the buyer persona and a competitor|ties your background to their customers' world|something you learned from using or researching the product",
  "generic answer|hasn't looked at the product",
  "Who's our biggest competitor and why do we win?")

# ---------------------------------------------------------------- discovery
q("SE-DISC-01", "discovery", "Walk me through how you run a technical discovery call.",
  "Your discovery method. This is the skill most SE interviews weight highest.", "framework",
  "prepare: research the company, stakeholders and stack before the call|open by confirming agenda, time and their goals for the call|ask open questions that move from current state to pain to impact to desired outcome|uncover technical requirements, integrations and constraints|qualify: decision process, timeline, budget owner, competition|summarise what you heard and agree a concrete next step",
  "demos or pitches before understanding the problem|a checklist interrogation with no follow-up questions",
  "What do you do when the prospect won't open up?|How do you know discovery is complete?")
q("SE-DISC-02", "discovery", "Give me five discovery questions you'd ask a prospect evaluating our product.",
  "Whether your questions uncover pain and impact, not just requirements.", "framework",
  "open questions, not yes/no|at least one about current process and how it works today|at least one about the cost or impact of the problem (time, money, risk)|at least one about what success looks like and how it's measured|at least one about the decision process or who else is involved",
  "'Do you need feature X?' style questions|questions answered by their website",
  "Why that order?|What would you ask next if they said it isn't a big problem?")
q("SE-DISC-03", "discovery", "How do you uncover the real pain when a prospect only talks about features they want?",
  "Getting from requested features to the business problem underneath.", "framework",
  "ask why behind each feature request ('what happens today without it?')|quantify the impact ('how often, how many people, what does it cost?')|find who feels the pain most|play it back in business terms and confirm",
  "just checks features off a list",
  "")
q("SE-DISC-04", "discovery", "What qualification framework do you use, and how do you apply it as an SE?",
  "Whether you help the AE qualify instead of demoing to everyone.", "explain",
  "names a real framework (MEDDPICC, MEDDIC or BANT) and what the letters mean|focuses on the technical parts an SE owns: decision criteria, technical decision process, champion's technical credibility|how you'd flag a deal with no real use case or no path to purchase|an example of disqualifying early to save time",
  "every deal is worth demoing|can't name what the letters stand for",
  "What does the 'C' for champion look like in a technical evaluation?")
q("SE-DISC-05", "discovery", "How do you find and test a champion?",
  "Deal craft. Weak champions lose deals.", "framework",
  "a champion has power or influence and personal gain from the outcome|test them: will they get you access to the decision maker or data?|arm them with material to sell internally (one-pager, ROI, architecture)|watch for a coach who's friendly but can't act",
  "confuses a friendly contact with a champion",
  "")
q("SE-DISC-06", "discovery", "Multiple stakeholders want different things: IT wants security, ops wants speed, finance wants cost. How do you run discovery?",
  "Multi-threading: handling a buying committee.", "framework",
  "separate conversations or a structured agenda per stakeholder|map each person's success criteria and objections|find the shared outcome that ties them together|document requirements and confirm them in writing",
  "talks only to the friendliest person",
  "")
q("SE-DISC-07", "discovery", "What do you send after a discovery call?",
  "Follow-through and clarity.", "framework",
  "recap of their current state, pains and impact in their words|agreed success criteria|open questions and owners|next step with a date",
  "a generic 'nice to meet you' email",
  "")
q("SE-DISC-08", "discovery", "The AE gives you account notes before a call. How much do you trust them?",
  "Whether you validate assumptions rather than repeat them.", "framework",
  "treat notes as hypotheses, not facts|confirm key facts early on the call without embarrassing the AE|update the notes and tell the AE what changed",
  "repeats the notes as facts to the customer",
  "")

# ---------------------------------------------------------------- demo / presentation
q("SE-DEMO-01", "demo", "How do you structure a product demo?",
  "Demo craft. The mock demo is usually the deciding round.", "framework",
  "starts by confirming what they told you in discovery and what they want to see|tell-show-tell: say what you'll show and why it matters, show it, recap the value|leads with the most important outcome first, not a feature tour|personalised to their data, workflow or industry|checks in with questions during, not only at the end|ends with a summary and an agreed next step",
  "logs in and clicks through every menu|no link to their pains",
  "What do you leave out of a demo?|How long should a first demo be?")
q("SE-DEMO-02", "demo", "How would you tailor the same demo for a CTO and for a hands-on engineer?",
  "Audience awareness.", "framework",
  "CTO: outcomes, risk, cost, architecture, roadmap, security in brief|engineer: real workflow, APIs, setup effort, edge cases, docs|same core story, different depth and proof|ask each what they need to believe to say yes",
  "same demo for everyone",
  "")
q("SE-DEMO-03", "demo", "Your demo breaks live in front of the customer. What do you do?",
  "Composure and recovery. 2026 SE interviews break demos on purpose to see this.", "framework",
  "stay calm and acknowledge it plainly, with light humour if it fits|have a fallback ready: screenshots, recorded video or a second environment|redirect to the value point you were making|follow up afterwards with the working version or the explanation|says how you prepare to prevent it (test run, stable demo environment)",
  "blames the product or engineering in front of the customer|freezes or debugs silently for minutes",
  "What's your fallback plan right now for this interview?")
q("SE-DEMO-04", "demo", "Give me a 5-minute demo of a product you know well. (Pick one you've built or used.)",
  "Live demo skill. In the Lab, describe what you'd show and say; in a mock, present it.", "roleplay",
  "opens by naming who it's for and the problem it solves|shows the most valuable outcome in the first 90 seconds|narrates value, not clicks ('this saves your ops team the morning export')|one clear 'wow' moment|closes with a recap and a question that moves to next steps",
  "a feature tour with no audience|over time",
  "Who is the buyer for this?|What would you show a skeptical IT lead?")
q("SE-DEMO-05", "demo", "A prospect asks for a feature you don't have during the demo. What do you say?",
  "Honesty under pressure.", "roleplay",
  "acknowledges honestly that it doesn't do that today|asks why they need it, to find the underlying need|shows how the need is met another way, or a workaround or integration|offers to take it to product and follow up, without promising a roadmap date",
  "says yes to something that isn't true|promises a roadmap date you don't control",
  "")
q("SE-DEMO-06", "demo", "An executive joins halfway through the demo and says 'I have 5 minutes. Why should I care?' What do you do?",
  "Executive communication on the spot.", "roleplay",
  "drops the click-through immediately|answers in business outcomes: the problem, what it costs them, what changes with the product|one proof point (customer result or number)|asks what would matter most to them, and agrees next step",
  "keeps demoing features|technical jargon to an exec",
  "")
q("SE-DEMO-07", "demo", "Someone in the audience is openly skeptical and keeps interrupting. How do you handle it?",
  "Room management.", "roleplay",
  "welcomes the challenge and asks what's behind it|answers concisely with proof, or parks it with a promise to come back|brings the rest of the room back to their priorities|follows up with that person one to one",
  "argues or dismisses them",
  "")
q("SE-DEMO-08", "demo", "How do you prepare for a demo?",
  "Preparation habits.", "framework",
  "reviews discovery notes and agrees the agenda with the AE|builds a storyline mapped to 2 or 3 of their pains|customises data and environment, and does a full dry run|prepares fallbacks and answers to likely objections|knows who will attend and what each cares about",
  "uses the same canned demo every time",
  "")

# ---------------------------------------------------------------- technical depth
q("SE-TECH-01", "technical", "Explain what an API is to a non-technical buyer.",
  "Translating technical concepts. Asked in nearly every SE loop.", "explain",
  "a clear everyday analogy (e.g. a waiter between you and the kitchen)|what it means for their business: systems talk to each other without manual work|one concrete example from their world|checks understanding and avoids jargon",
  "jargon like endpoints or JSON without explanation",
  "Now explain it to their engineer.|What's the difference between an API and an integration?")
q("SE-TECH-02", "technical", "Explain the difference between REST APIs and webhooks, and when a customer would use each.",
  "Integration fluency.", "explain",
  "REST: the client asks for data when it wants it (pull)|webhooks: the system pushes an event to a URL when something happens|webhooks for near-real-time events, REST for queries and actions|webhook concerns: retries, signatures, idempotency|a real example of using both",
  "", "How do you secure a webhook?")
q("SE-TECH-03", "technical", "Explain SSO and SAML or OIDC to an IT admin evaluating our product.",
  "Enterprise readiness: SSO comes up in almost every security review.", "explain",
  "SSO lets users sign in with the company identity provider (Okta, Entra ID, Google)|SAML: XML assertions from the identity provider; OIDC: built on OAuth 2.0 with JSON tokens|benefits: central access control, offboarding, MFA|mentions SCIM for automatic user provisioning",
  "confuses authentication and authorisation",
  "What's SCIM?|What happens when an employee leaves?")
q("SE-TECH-04", "technical", "Whiteboard how our product would integrate with a customer's existing systems.",
  "Solution design: the core technical skill an SE brings.", "framework",
  "asks what systems they have first (CRM, ERP, data warehouse, identity provider)|draws the data flow: source, transform, destination, direction and frequency|identifies the system of record for each object|covers auth, error handling and monitoring|names risks and who does what (customer, partner, us)",
  "draws boxes without data flow|ignores what already exists",
  "What happens when the sync fails at 2 a.m.?")
q("SE-TECH-05", "technical", "A customer asks 'Is your product secure?' How do you answer?",
  "Security conversations: whether you can be specific and honest.", "framework",
  "asks what security means to them (compliance, data residency, access control)|covers certifications (SOC 2 Type II, ISO 27001), encryption in transit and at rest, SSO and role-based access, audit logs|offers the trust centre and security questionnaire process|never claims something you can't back up",
  "'yes, very secure'|invents certifications",
  "What's the difference between SOC 2 Type I and Type II?")
q("SE-TECH-06", "technical", "How would you explain what happens when you type a URL into a browser?",
  "Networking fundamentals, often used to gauge technical depth.", "explain",
  "DNS resolution to an IP address|TCP connection and TLS handshake|HTTP request, server processing, response|browser renders HTML, CSS and JavaScript, fetching more resources|mentions CDNs or caching",
  "", "Where could it be slow?")
q("SE-TECH-07", "technical", "What's the difference between cloud SaaS, single-tenant and on-premise deployment? When does a customer need each?",
  "Deployment models come up in enterprise and regulated deals.", "explain",
  "multi-tenant SaaS: shared infrastructure, fastest to adopt, vendor runs it|single-tenant: dedicated instance, more isolation, higher cost|on-premise: customer runs it, for strict data or network rules|ties choice to security, compliance, cost and operations effort",
  "", "")
q("SE-TECH-08", "technical", "Walk me through how you'd answer a security questionnaire or RFP.",
  "Process and accuracy in a tedious but deal-critical task.", "framework",
  "start from a maintained answer library or trust centre|route unknowns to security, legal or product owners|never guess on compliance answers|track deadlines and review before submitting|use it to learn the buyer's real concerns",
  "makes up answers to save time",
  "")
q("SE-TECH-09", "technical", "Explain JSON and how a data schema mismatch between two systems gets fixed.",
  "Data integration basics, common in integration and AI-automation SE roles.", "explain",
  "JSON: text format of keys and values, nested objects and arrays|schema: the expected fields and types|mismatch examples: names, types, units, date formats, missing fields|fix with a mapping or transform layer, plus validation and error handling",
  "", "How would you test the mapping?")
q("SE-TECH-10", "technical", "Explain latency and bandwidth to a customer, using an analogy.",
  "Clear technical explanation.", "explain",
  "latency: delay for one trip (how long the road is)|bandwidth: how much can travel at once (how many lanes)|which matters for their use case (video vs API calls)|one way to improve each",
  "", "")

# ---------------------------------------------------------------- objection handling
q("SE-OBJ-01", "objections", "'Your product is too expensive.' Respond as you would to the customer.",
  "Objection handling: understanding before answering.", "roleplay",
  "acknowledges the concern without arguing|asks what they're comparing against (competitor, building it, doing nothing)|reframes around cost of the problem and value (time saved, risk avoided), with numbers|brings in the AE for commercial terms rather than discounting yourself",
  "immediately offers a discount|argues that it isn't expensive",
  "")
q("SE-OBJ-02", "objections", "'We'll just build this ourselves.' Respond.",
  "Build versus buy.", "roleplay",
  "respects their team's ability|asks what they'd build and estimates the true cost: initial build, maintenance, on-call, opportunity cost|points to what they'd get on day one that takes years to build|suggests a proof of concept to compare",
  "insults their engineers",
  "")
q("SE-OBJ-03", "objections", "'Competitor X does the same thing cheaper.' Respond.",
  "Competitive positioning without trashing the competitor.", "roleplay",
  "asks what they like about X and what matters most|differentiates on the criteria that matter to them, with proof|sets a fair test (proof of concept, references)|never trashes the competitor",
  "attacks the competitor|unsupported claims",
  "")
q("SE-OBJ-04", "objections", "'Now isn't the right time. Maybe next quarter.' Respond.",
  "Urgency and timing.", "roleplay",
  "asks what's driving the timing and what would change next quarter|quantifies the cost of waiting|offers a smaller first step (pilot, proof of concept)|agrees a concrete follow-up rather than leaving it open",
  "accepts with 'sounds good, talk then'",
  "")
q("SE-OBJ-05", "objections", "'Our security team will never approve a cloud tool.' Respond.",
  "Security objection.", "roleplay",
  "asks what specifically the security team requires|offers the trust package (SOC 2 report, pen test summary, data flow diagram)|proposes a call with their security team and yours|mentions deployment or data options only if they're real",
  "dismisses security concerns",
  "")
q("SE-OBJ-06", "objections", "'Your AI will make mistakes. We can't trust it with our customers.' Respond.",
  "AI-product objections, common at AI startups.", "roleplay",
  "agrees errors are possible and asks what the cost of an error is for them|explains the guardrails: human review, confidence thresholds, audit logs, limited scope to start|compares with today's human error rate if known|proposes a pilot with measured accuracy",
  "claims the AI never makes mistakes",
  "")
q("SE-OBJ-07", "objections", "'Integration will take too long and our IT team is swamped.' Respond.",
  "Implementation fear.", "roleplay",
  "asks which systems and what IT would need to do|lays out the real integration plan and effort, with who does what|reduces load: prebuilt connectors, your team doing the setup, phased rollout|offers a customer reference with a similar stack",
  "promises 'it's plug and play' without knowing their systems",
  "")
q("SE-OBJ-08", "objections", "'We tried something like this before and it failed.' Respond.",
  "Past failure objection.", "roleplay",
  "asks what happened and why it failed, in detail|shows how this approach differs on those specific failure points|proposes success criteria and a pilot that would catch the same failure early",
  "",
  "")
q("SE-OBJ-09", "objections", "How do you handle objections in general? Give me your method.",
  "Whether you have a repeatable approach.", "framework",
  "listen fully and don't interrupt|acknowledge and clarify with a question|respond with proof specific to their situation|confirm the concern is resolved|a short real example",
  "",
  "")

# ---------------------------------------------------------------- proofs of concept
q("SE-POC-01", "poc", "How do you scope a proof of concept so it actually leads to a purchase?",
  "POC discipline. Open-ended POCs waste months.", "framework",
  "written success criteria agreed with the customer before starting|limited scope and a fixed timeline (e.g. 2 to 4 weeks)|named owners on both sides and access to real data or systems|agreed commercial next step if criteria are met|regular check-ins",
  "'let them try it and see'|no exit criteria",
  "What do you do if they keep adding scope?")
q("SE-POC-02", "poc", "Halfway through a proof of concept, a key success criterion is failing. What do you do?",
  "Honesty and problem-solving mid-evaluation.", "framework",
  "tell the AE and the customer early, don't hide it|find the root cause with your engineering team|propose a fix, a workaround or a revised criterion with the customer's agreement|document it and keep the timeline",
  "hides it until the end",
  "")
q("SE-POC-03", "poc", "Tell me about a time you built a prototype or demo to win someone over.",
  "Builder SE skill: valued highly at startups.", "story",
  STAR + "|what you built and how fast|why a prototype persuaded better than slides",
  "", "")
q("SE-POC-04", "poc", "What's a 'technical win', and how do you know you've got it?",
  "Commercial awareness.", "explain",
  "the technical evaluators agree the product meets their requirements and they'd choose it|evidence: success criteria met, champion confirms, no open technical blockers|it's needed but not enough for the deal to close",
  "", "")

# ---------------------------------------------------------------- deals, AE partnership, situations
q("SE-DEAL-01", "deal", "How do you work with an account executive? Who owns what?",
  "Partnership, the most important working relationship for an SE.", "framework",
  "AE owns the commercial relationship, deal strategy and forecast|SE owns technical discovery, demos, POCs, technical win|plan calls together beforehand and debrief after|disagree in private, align in front of the customer",
  "SE as an order-taker|competing with the AE",
  "")
q("SE-DEAL-02", "deal", "Your AE promises a customer a feature that doesn't exist. What do you do?",
  "Integrity under pressure.", "roleplay",
  "doesn't contradict the AE in front of the customer if it can wait|talks to the AE privately right after|corrects the record with the customer quickly and honestly, with an alternative|prevents repeats by agreeing who answers technical questions",
  "lets it stand|embarrasses the AE publicly",
  "")
q("SE-DEAL-03", "deal", "You have three deals asking for your time this week and can only do two well. How do you decide?",
  "Prioritisation by deal value and stage.", "framework",
  "deal size, stage and close date|likelihood of technical win and whether you're the deciding factor|talks to the AEs and manager about the trade-off|finds a lighter way to support the third (recording, enablement doc)",
  "first come, first served",
  "")
q("SE-DEAL-04", "deal", "How do you feed what you hear from customers back to the product team?",
  "Being the voice of the customer.", "framework",
  "logs requests with the business context and deal value|groups patterns across customers rather than one-off asks|brings evidence to product reviews|closes the loop with customers",
  "forwards every request as urgent",
  "")
q("SE-DEAL-05", "deal", "Tell me about a deal or client you lost, or a pitch that failed. What happened?",
  "Reflection on losing.", "story",
  STAR + "|the real reason it was lost|what you'd change in discovery or the demo",
  "blames price or the customer", "")
q("SE-DEAL-06", "deal", "How do you hand a new customer over to implementation or customer success?",
  "Thinking past the signature.", "framework",
  "documented requirements, success criteria, integrations and promises made|introduces the team with context|flags risks|stays reachable for the first weeks",
  "", "")
q("SE-DEAL-07", "deal", "How do you keep up with a technical product that changes every week?",
  "Learning habits.", "framework",
  "release notes and internal demos|hands-on in a sandbox|relationships with product and engineering|teaches others what you learn",
  "", "")

# ---------------------------------------------------------------- AI products (AI-agent startups)
q("SE-AI-01", "ai", "Explain what an AI agent is to a logistics operations manager.",
  "AI fluency without hype, in the buyer's world.", "explain",
  "plain definition: software that takes multi-step actions toward a goal, not just answering questions|an example from their day (e.g. reading load emails, quoting, updating the transport management system)|where a human stays in the loop|what it needs to work: access to systems and clear rules",
  "hype with no concrete workflow",
  "How is that different from a chatbot?|What can go wrong?")
q("SE-AI-02", "ai", "Explain retrieval-augmented generation (RAG) and why a customer would care.",
  "Technical AI depth.", "explain",
  "the model retrieves relevant documents or data first, then answers using them|reduces made-up answers and keeps responses current with the customer's own data|parts: chunking, embeddings, vector search, prompt with sources|limits: retrieval quality, stale data, permissions",
  "", "How would you evaluate whether it works?")
q("SE-AI-03", "ai", "How would you measure whether an AI agent is working well in a customer's pilot?",
  "Evaluation thinking, which is how AI deals get won.", "framework",
  "agree a baseline from today's process (time, error rate, cost)|measure task success rate, accuracy and human override rate on real cases|track time saved and volume handled|review failures by category with the customer|set the go or no-go threshold before starting",
  "'the customer will see it works'",
  "")
q("SE-AI-04", "ai", "A customer's emails, PDFs and spreadsheets are messy. How would an AI system get structured data out of them, and what's the risk?",
  "Practical AI integration.", "explain",
  "extraction into a defined schema (JSON) with validation|confidence scores and human review for low-confidence fields|handling formats: OCR for scans, table parsing|risks: wrong values passed downstream, so validate and audit",
  "", "")
q("SE-AI-05", "ai", "When would browser automation be the right integration approach, and when would an API be better?",
  "Integration judgment for AI-agent products.", "explain",
  "API when available: stable, faster, structured, supported|browser automation when the system has no API (old portals, carrier websites)|browser risks: UI changes break it, logins and MFA, terms of service|monitoring and fallbacks either way",
  "", "")
q("SE-AI-06", "ai", "How would you build a quick demo integration for a prospect in a day?",
  "Scrappy builder skill (Postman, low-code, scripts).", "framework",
  "clarify the one workflow that matters to them|use their sample data (or realistic fake data with their fields)|fastest tool that's honest: API calls in Postman, a script, or a low-code tool|show the end-to-end result and be clear about what's mocked",
  "presents a mock as production",
  "")
q("SE-AI-07", "ai", "Map the data flow when a freight quote request arrives by email and an AI agent responds.",
  "Systems thinking in a logistics workflow.", "framework",
  "email ingested (mailbox integration)|fields extracted (origin, destination, weight, dates) and validated|rates looked up (rate tables, carrier APIs)|quote drafted, checked against rules, approved by a human or sent|record written back to the transport management system or CRM, with logging",
  "", "Where would you put a human review step?")

# ---------------------------------------------------------------- hardware, networking, AV
q("SE-HW-01", "hardware", "Explain VLANs and why you'd use them in a customer's network.",
  "Networking basics for hardware and infrastructure SE roles.", "explain",
  "a VLAN splits one physical network into separate logical networks|uses: separate voice, video, guests, IoT and corporate traffic|benefits: security, broadcast control, quality of service|tagged trunks between switches (802.1Q)",
  "", "How do two VLANs talk to each other?")
q("SE-HW-02", "hardware", "A customer wants AV-over-IP or Dante audio on their existing network. What do you ask and check?",
  "Applied networking for AV.", "framework",
  "switch capabilities: QoS (DSCP), IGMP snooping and querier for multicast, PoE budget|bandwidth per stream and total|separate VLAN for AV traffic|clocking (PTP) and latency needs|whether IT manages the network and their policies",
  "says any network will do",
  "")
q("SE-HW-03", "hardware", "How do you calculate a PoE budget for a switch?",
  "Practical hardware sizing.", "framework",
  "list each device's power draw and PoE class (802.3af, at, bt)|sum the worst-case draw|compare to the switch's total PoE budget and per-port limit|leave headroom (about 20%)",
  "", "")
q("SE-HW-04", "hardware", "Explain the OSI model and how you'd use it to troubleshoot.",
  "Classic networking question.", "explain",
  "names the layers (physical up to application)|bottom-up troubleshooting: cable and link, then IP, then ports, then the app|an example of a problem at a specific layer and the tool you'd use (ping, traceroute, packet capture)",
  "", "")
q("SE-HW-05", "hardware", "Walk me through how you'd run a site survey for a hardware install.",
  "Field SE process.", "framework",
  "requirements from the customer first (rooms, users, use cases)|physical: power, rack space, cabling, mounting|network: switch ports, VLANs, firewall rules, internet|photos and measurements, plus a written report with a bill of materials and risks",
  "", "")
q("SE-HW-06", "hardware", "A customer has Cisco core switches and doesn't want to replace them. How do you position our hardware?",
  "Selling into an existing environment.", "roleplay",
  "respects the existing investment|positions coexistence: what plugs in where, interoperability standards|focuses on the outcome they lack today|offers a pilot in one site",
  "rip-and-replace as the only option",
  "")
q("SE-HW-07", "hardware", "Explain the difference between TCP and UDP and which one live audio or video uses.",
  "Protocol basics applied.", "explain",
  "TCP: reliable, ordered, retransmits; adds delay|UDP: no retransmission, lower latency|real-time media usually uses UDP (RTP) because late data is useless|the app handles loss (buffers, error concealment)",
  "", "")
