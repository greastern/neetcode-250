#!/usr/bin/env python3
"""Builds the interview question bank, the role map and the sales engineering role-play
scenarios into ai/data/. Source of truth: tools/qbank/*.py and the tables below.

    python3 tools/gen_questions.py
"""
import json
import os
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, os.path.join(ROOT, "tools"))

import qbank  # noqa: E402
from qbank import shared, se, backend, ios, frontend  # noqa: E402,F401
from qbank import playbooks, calibration  # noqa: E402

DATA = os.path.join(ROOT, "ai", "data")

SECTION_NAMES = {
    "screen": "Recruiter screen", "behavioral": "Behavioral", "hm": "Hiring manager", "project": "Project deep-dive",
    "pivot": "Career change and background", "reverse": "Your questions for them",
    "why-se": "Why sales engineering", "discovery": "Discovery", "demo": "Demo and presentation",
    "technical": "Technical depth for SEs", "objections": "Objection handling", "poc": "Proofs of concept",
    "deal": "Deals and working with sales", "ai": "AI products", "hardware": "Hardware, networking and AV",
    "networking": "Networking and HTTP", "apis": "API design", "databases": "Databases", "caching": "Caching",
    "messaging": "Queues and events", "go": "Go", "distributed": "Distributed systems", "reliability": "Reliability and on-call",
    "security": "Security", "practice": "Engineering practice",
    "swift": "Swift language", "memory": "Memory and ARC", "concurrency": "Concurrency", "swiftui": "SwiftUI", "uikit": "UIKit",
    "architecture": "App architecture", "data": "Persistence and networking", "testing": "Testing", "performance": "Performance",
    "platform": "Platform, release and accessibility",
    "javascript": "JavaScript", "typescript": "TypeScript", "html-a11y": "HTML and accessibility", "css": "CSS",
    "browser": "Browser and web security", "react": "React", "tooling": "Testing and tooling", "ui-coding": "UI coding",
}

FORMATS = {
    "story": {"name": "Story (STAR)", "words": [180, 420], "how": "Situation in one or two sentences, then what YOU did, then a measured result, then what you learned. About 2 minutes spoken."},
    "pitch": {"name": "Short pitch", "words": [90, 260], "how": "One clear message in 60 to 90 seconds. Lead with the point, back it with one fact, hand the conversation back."},
    "explain": {"name": "Technical explanation", "words": [110, 340], "how": "Define it in one sentence, explain how it works, give a real example, then when you would NOT use it."},
    "framework": {"name": "Method or framework", "words": [140, 420], "how": "Name your steps up front ('I do three things'), walk each with a short example, close with how you know it worked."},
    "roleplay": {"name": "Say it to the customer", "words": [70, 300], "how": "Answer as you'd speak to the person: acknowledge, ask a question to understand, respond with proof, agree a next step."},
    "code": {"name": "Code it", "words": [60, 900], "how": "Clarify the requirements, say your approach and its edge cases, write the code, then test it on an example out loud."},
    "ask": {"name": "Your questions", "words": [30, 160], "how": "Two or three sharp questions that show you've done your homework and care about doing the job well."},
}

# The loops each role really runs, and which bank sections and mock rounds cover each stage.
ROLES = [
    {"id": "se", "name": "Sales engineering", "short": "SE",
     "summary": "Technical credibility plus commercial judgment. The demo or presentation round usually decides it, and 2026 loops role-play discovery with hidden facts and break demos on purpose.",
     "stages": [
         {"name": "Recruiter screen", "sections": ["screen", "why-se", "pivot"], "round": "screen-se", "what": "Motivation, story, communication, logistics."},
         {"name": "Hiring manager", "sections": ["why-se", "hm", "deal", "behavioral"], "round": "hm-se", "what": "Do you understand the job and will you partner well with sales?"},
         {"name": "Technical evaluation", "sections": ["technical", "ai", "hardware"], "round": "se-technical", "what": "Can you explain and design integrations credibly, to engineers and to executives?"},
         {"name": "Discovery role-play", "sections": ["discovery"], "round": "se-discovery", "what": "A live mock call with a buyer who hides facts until you ask well."},
         {"name": "Demo or presentation", "sections": ["demo"], "round": "se-demo", "what": "A tailored demo where the panel interrupts, breaks things and asks what you can't know."},
         {"name": "Objections and proofs of concept", "sections": ["objections", "poc"], "round": "se-objections", "what": "Handling pushback honestly and scoping evaluations that close."},
         {"name": "Final with sales leadership", "sections": ["deal", "behavioral", "reverse"], "round": "behavioral", "what": "Judgment, integrity, and whether the team wants you in front of customers."},
     ]},
    {"id": "backend", "name": "Back end engineering", "short": "BE",
     "summary": "Coding, a technical deep-dive, system design and behavioral. Infrastructure companies push hard on networking, HTTP and reliability.",
     "stages": [
         {"name": "Recruiter screen", "sections": ["screen", "pivot"], "round": "screen-backend", "what": "Story, motivation, logistics."},
         {"name": "Coding", "sections": [], "round": "coding", "what": "NeetCode problems in Go: the Today plan covers this."},
         {"name": "Back end deep-dive", "sections": ["networking", "apis", "databases", "caching", "messaging", "go", "distributed", "reliability", "security", "practice"], "round": "knowledge-backend", "what": "How well you know the stack you'd work in, to the limit of your knowledge."},
         {"name": "System and API design", "sections": [], "round": "design", "what": "73 design prompts: the design rounds cover this."},
         {"name": "Project deep-dive and behavioral", "sections": ["project", "behavioral", "hm", "reverse"], "round": "hm-backend", "what": "Ownership, depth on what you've built, how you work."},
     ]},
    {"id": "ios", "name": "iOS engineering", "short": "iOS",
     "summary": "Swift and SwiftUI depth, Swift 6 concurrency as a baseline, often a live build, mobile system design, and a coding problem with a twist.",
     "stages": [
         {"name": "Recruiter screen", "sections": ["screen", "pivot"], "round": "screen-ios", "what": "Story, motivation, logistics."},
         {"name": "Coding", "sections": [], "round": "coding", "what": "NeetCode problems in Swift."},
         {"name": "Swift and iOS deep-dive", "sections": ["swift", "memory", "concurrency", "swiftui", "uikit", "architecture", "data", "testing", "performance", "platform"], "round": "knowledge-ios", "what": "ARC, concurrency, SwiftUI state, UIKit lifecycles, architecture."},
         {"name": "Live build", "sections": [], "round": "ios-build", "what": "Build a SwiftUI screen in 45 to 60 minutes."},
         {"name": "Mobile system design", "sections": [], "round": "design-frontend", "what": "Client architecture: networking, offline, caching, feeds."},
         {"name": "Portfolio and behavioral", "sections": ["project", "behavioral", "hm", "reverse"], "round": "hm-ios", "what": "Walk through apps you've shipped; how you work."},
     ]},
    {"id": "frontend", "name": "Web front end engineering", "short": "FE",
     "summary": "JavaScript depth, UI coding without libraries, React, browser fundamentals, front end system design and behavioral.",
     "stages": [
         {"name": "Recruiter screen", "sections": ["screen", "pivot"], "round": "screen-frontend", "what": "Story, motivation, logistics."},
         {"name": "Front end fundamentals", "sections": ["javascript", "typescript", "html-a11y", "css", "browser"], "round": "knowledge-frontend", "what": "JavaScript, the DOM, CSS and the browser, asked directly."},
         {"name": "UI coding", "sections": ["ui-coding"], "round": "fe-ui", "what": "Build a component or utility live: debounce, typeahead, modal, table."},
         {"name": "React and performance", "sections": ["react", "performance", "tooling"], "round": "knowledge-frontend", "what": "Rendering, hooks, state, rendering strategies, Web Vitals."},
         {"name": "Front end system design", "sections": [], "round": "design-web", "what": "Design a client application: data, state, rendering, performance."},
         {"name": "Behavioral", "sections": ["project", "behavioral", "hm", "reverse"], "round": "hm-frontend", "what": "Ownership and collaboration with design and product."},
     ]},
]

# ---------------------------------------------------------------- SE role-play scenarios
# Discovery: the interviewer plays the buyer and reveals each fact only when asked well.
# Demo: the candidate demos a fictional product to a panel that interrupts on purpose.
# All companies and products here are fictional.
SCENARIOS = [
    {"id": "DISC-01", "kind": "discovery", "title": "Freight broker drowning in quote emails",
     "product": "Loadwise: AI agents that read freight emails, quote, book and update the transport management system (TMS).",
     "buyer": "Dana Ruiz, VP of Operations at Crossline Logistics, a mid-size freight brokerage. Busy, practical, skeptical of AI hype.",
     "ae_notes": "Inbound lead. ~200 employees. They want to 'use AI for quoting'. I think they use McLeod as their TMS. Budget unknown. They mentioned a competitor demo last month.",
     "opening": "Thanks for making time, Dana. To make this useful, can I ask a few questions about how quoting works today?",
     "facts": [
         {"id": "volume", "fact": "They get about 1,800 quote request emails a day; 9 reps spend roughly 60% of their day on them.", "unlock": "asks about volume, team size or time spent"},
         {"id": "loss", "fact": "Average quote turnaround is 3 hours; they estimate they lose about 25% of quotes to faster brokers.", "unlock": "asks about speed, turnaround or what slow quoting costs them"},
         {"id": "tms", "fact": "The TMS is NOT McLeod: they moved to Turvo last year, and its API access is limited on their plan.", "unlock": "asks which systems they use or how data gets into the TMS"},
         {"id": "trigger", "fact": "Peak season starts in 10 weeks and they can't hire enough reps in time. That's why now.", "unlock": "asks why now, timeline or what happens if nothing changes"},
         {"id": "decision", "fact": "The CFO signs anything over $50k; the IT director (Sam) has veto on security and has blocked tools before.", "unlock": "asks who else is involved, how decisions get made, or about security review"},
         {"id": "competitor", "fact": "The competitor demo looked good but couldn't handle their PDF rate confirmations.", "unlock": "asks about other solutions they've looked at and what they thought"},
         {"id": "success", "fact": "Success for Dana = quote turnaround under 15 minutes and reps handling 2x the volume without new hires.", "unlock": "asks what success looks like or how they'd measure it"},
     ]},
    {"id": "DISC-02", "kind": "discovery", "title": "Finance team stuck on spreadsheet integrations",
     "product": "Linkwell: an integration platform (iPaaS) with prebuilt connectors for ERPs, CRMs and HR systems.",
     "buyer": "Priya Shah, Director of Finance Systems at a 900-person software company. Technical enough, tired of fragile scripts.",
     "ae_notes": "They use NetSuite and Salesforce. Want to 'automate integrations'. Mid-market, probably a quick deal.",
     "opening": "Thanks Priya. Before I show anything, can you walk me through how data moves between your systems today?",
     "facts": [
         {"id": "scripts", "fact": "Data moves through 14 Python scripts written by a contractor who left; nobody fully understands them.", "unlock": "asks how integrations work today or who maintains them"},
         {"id": "incident", "fact": "Last quarter a failed sync double-billed 140 customers; it took 3 weeks to clean up.", "unlock": "asks about problems, failures or impact"},
         {"id": "close", "fact": "Month-end close takes 9 days; the CFO wants 5.", "unlock": "asks about business goals or what leadership cares about"},
         {"id": "workday", "fact": "They're migrating HR from BambooHR to Workday in Q2, which adds new integrations.", "unlock": "asks about upcoming changes or other systems"},
         {"id": "security", "fact": "SOC 2 Type II and SSO are hard requirements from their security team.", "unlock": "asks about security or IT requirements"},
         {"id": "budget", "fact": "Budget is approved for this fiscal year but must be spent by the end of Q3.", "unlock": "asks about budget or timing"},
     ]},
    {"id": "DISC-03", "kind": "discovery", "title": "School district network refresh",
     "product": "Beacon: cloud-managed switches, Wi-Fi access points and security gateways.",
     "buyer": "Marcus Lee, Network Manager for a 12-school district. Hands-on, overworked, burned by a past vendor.",
     "ae_notes": "Their switches are end of life. E-Rate funding might apply. Wants Wi-Fi 7.",
     "opening": "Thanks Marcus. Can you tell me about the network as it is today and what's prompting the refresh?",
     "facts": [
         {"id": "team", "fact": "Marcus and one technician manage 12 sites and about 9,000 devices.", "unlock": "asks about team size or how the network is managed"},
         {"id": "testing", "fact": "State testing moved online; last spring 3 schools had Wi-Fi outages during testing.", "unlock": "asks about problems or why now"},
         {"id": "erate", "fact": "E-Rate funding requires the bid to be filed by a deadline 8 weeks away.", "unlock": "asks about funding, timeline or procurement"},
         {"id": "poe", "fact": "They're adding 400 PoE cameras next year, which the current switches can't power.", "unlock": "asks about future plans or other devices on the network"},
         {"id": "board", "fact": "The school board approves purchases; the superintendent cares about safety and testing.", "unlock": "asks how decisions are made"},
         {"id": "vendor", "fact": "The last vendor's support took days to respond; support quality matters more than price.", "unlock": "asks about past vendors or what matters most"},
     ]},
    {"id": "DISC-04", "kind": "discovery", "title": "Conference rooms that never work",
     "product": "Clarity Rooms: networked audio, video and control for meeting rooms, managed from the cloud.",
     "buyer": "Jordan Ellis, Head of Workplace Technology at a 2,000-person company with 3 offices.",
     "ae_notes": "60 rooms. They use Teams. Complaints about audio.",
     "opening": "Thanks Jordan. What's happening in the rooms today, from your users' side?",
     "facts": [
         {"id": "tickets", "fact": "Room issues are 30% of all IT helpdesk tickets; meetings start 10 minutes late on average.", "unlock": "asks about impact or support load"},
         {"id": "mix", "fact": "Rooms are a mix of 4 different vendors installed over 6 years; no central monitoring.", "unlock": "asks about current equipment or how rooms are managed"},
         {"id": "network", "fact": "AV is on the corporate network with no QoS or separate VLAN; IT network team is protective.", "unlock": "asks about the network or IT involvement"},
         {"id": "ceo", "fact": "The CEO had an embarrassing failed board call in a showcase room last month.", "unlock": "asks why now or who is pushing for this"},
         {"id": "phases", "fact": "Budget covers 20 rooms this year, the rest next year.", "unlock": "asks about budget or rollout"},
     ]},
    {"id": "DISC-05", "kind": "discovery", "title": "Shipment tracking API for a retailer",
     "product": "Trackline: a shipments API and dashboard (you can demo the shipments service in this repo).",
     "buyer": "Alex Kim, Engineering Manager at an online furniture retailer.",
     "ae_notes": "Wants an API for shipment status. Engineering-led evaluation.",
     "opening": "Thanks Alex. How do your customers and your team find out where an order is today?",
     "facts": [
         {"id": "wism", "fact": "'Where is my order' is 45% of support contacts, about 6,000 a week.", "unlock": "asks about support load or customer impact"},
         {"id": "carriers", "fact": "They ship with 7 carriers including 2 regional freight carriers without good APIs.", "unlock": "asks which carriers or how tracking data is collected"},
         {"id": "webhooks", "fact": "Their stack is event-driven; they need webhooks, not polling, and p95 delivery under 1 minute.", "unlock": "asks about technical requirements or architecture"},
         {"id": "build", "fact": "Two engineers spent 4 months on an in-house tracker that still misses 20% of updates.", "unlock": "asks about what they've tried or build versus buy"},
         {"id": "deadline", "fact": "Black Friday code freeze is in 9 weeks.", "unlock": "asks about timeline"},
     ]},
    {"id": "DEMO-01", "kind": "demo", "title": "Demo Loadwise to Crossline's ops and IT",
     "product": "Loadwise: AI agents for freight brokers. Reads quote emails and PDFs, extracts lane, weight and dates into JSON, prices from rate tables and carrier APIs, drafts a quote for rep approval or auto-sends under rules, writes the load to the TMS via API or browser automation when no API exists. SOC 2 Type II, SSO via Okta or Entra ID, audit log of every agent action, human approval thresholds per customer.",
     "audience": "Dana Ruiz (VP Ops: speed, rep capacity), Sam Patel (IT director: security, integration with Turvo), and later the CFO (cost).",
     "discovery": "1,800 quote emails a day, 9 reps, 3-hour turnaround, losing ~25% of quotes to speed. Peak season in 10 weeks. Turvo TMS with limited API access. A competitor failed on PDF rate confirmations.",
     "disruptions": [
         {"id": "break", "say": "Wait, that extracted weight says 4,000 lbs but the email says 40,000. Is that a bug?"},
         {"id": "exec", "say": "(The CFO joins.) I've got five minutes. What does this cost and what do we get for it?"},
         {"id": "security", "say": "(Sam) Where do our emails go? Who can see them? Do you train your models on our data?"},
         {"id": "unknown", "say": "(Sam) Does it support EDI 204 tenders over AS2 with our custom segment for hazmat endorsements?"},
     ]},
    {"id": "DEMO-02", "kind": "demo", "title": "Demo Linkwell to a finance systems team",
     "product": "Linkwell: iPaaS with 300 prebuilt connectors including NetSuite, Salesforce, Workday and BambooHR. Visual flow builder, field mapping, retries with alerting, run history, versioned flows, SSO, SOC 2 Type II.",
     "audience": "Priya Shah (finance systems), a skeptical senior data engineer who wrote some of the old scripts, the Controller.",
     "discovery": "14 fragile Python scripts, a failed sync that double-billed 140 customers, 9-day month-end close, Workday migration in Q2.",
     "disruptions": [
         {"id": "break", "say": "The flow run just failed with a 401 from NetSuite. What happened?"},
         {"id": "skeptic", "say": "(Engineer) I can write this in Python in an afternoon. Why would we pay for a drag-and-drop tool?"},
         {"id": "exec", "say": "(Controller) How does this get our close from nine days to five?"},
         {"id": "unknown", "say": "(Engineer) Can it read NetSuite saved searches with more than 4 million rows in under a minute?"},
     ]},
    {"id": "DEMO-03", "kind": "demo", "title": "Present a network design to a school district",
     "product": "Beacon: cloud-managed switches (24/48 port, 740W or 1440W PoE budgets, PoE++ on 8 ports), Wi-Fi 7 access points, gateways. Single dashboard, zero-touch provisioning, alerts, 5-year warranty, 4-hour support response SLA.",
     "audience": "Marcus Lee (network manager), the district's Director of Technology, and a school principal.",
     "discovery": "12 schools, 2 staff, outages during online testing, 400 PoE cameras next year, E-Rate deadline in 8 weeks, burned by slow vendor support.",
     "disruptions": [
         {"id": "break", "say": "Your dashboard shows School 4 offline right now. Is that real?"},
         {"id": "exec", "say": "(Principal) I don't follow the tech. Will testing day work this spring or not?"},
         {"id": "skeptic", "say": "(Marcus) Cloud-managed means if your cloud is down, my network is down, right?"},
         {"id": "unknown", "say": "(Director) Is your hardware on our state's approved purchasing contract for next year?"},
     ]},
    {"id": "DEMO-04", "kind": "demo", "title": "Demo the shipments API in this repo",
     "product": "Trackline: the shipments service in company/shipments (REST API: create, list with pagination, get, update status) plus webhooks for status changes, rate limiting and a Swift client app (company/DispatchApp). Run it with `go run ./company/shipments/cmd/shipmentsd` if you want to show it live.",
     "audience": "Alex Kim (engineering manager), a senior back end engineer, and the head of customer support.",
     "discovery": "WISMO is 45% of support contacts, 7 carriers, event-driven stack needs webhooks under 1 minute, failed in-house build, code freeze in 9 weeks.",
     "disruptions": [
         {"id": "break", "say": "That list call returned the same shipment twice on page two. Is pagination broken?"},
         {"id": "exec", "say": "(Head of support) How many tickets does this take off my team, realistically?"},
         {"id": "skeptic", "say": "(Engineer) What happens when our webhook endpoint is down for an hour?"},
         {"id": "unknown", "say": "(Engineer) Do you have a signed BAA for HIPAA? Some of our orders are medical equipment."},
     ]},
]

# Front end (web) system design prompts, appended to designs.json with track "web".
WEB_DESIGNS = [
    ("WEB-01", "Autocomplete search box", 1, "Design the front end of a search box with suggestions, like a store's search.", "100M searches a day; suggestions under 100 ms",
     ["debounce and request cancellation", "caching recent results", "keyboard and screen reader support", "API contract for suggestions", "handling slow and failed requests"],
     ["race conditions between responses", "accessible combobox pattern", "prefetching popular queries"], ["fires a request on every keystroke", "no accessibility"]),
    ("WEB-02", "News feed", 2, "Design the front end of a social news feed with infinite scroll.", "10M daily users; posts with images and video",
     ["data model and pagination API (cursors)", "rendering long lists (virtualisation)", "optimistic likes and comments", "image loading strategy", "state management for feed items"],
     ["virtualisation trade-offs", "new posts arriving while scrolling", "offline and slow network"], ["loads everything at once", "no plan for memory"]),
    ("WEB-03", "Chat application", 2, "Design a web chat client like Slack or Discord.", "1M concurrent users; messages delivered under 1 second",
     ["transport choice (WebSocket vs SSE vs polling)", "message ordering and delivery states", "optimistic sending and retries", "unread counts and presence", "storing history locally"],
     ["reconnects and missed messages", "rendering thousands of messages", "typing indicators without flooding"], ["polling every second", "no reconnect plan"]),
    ("WEB-04", "Collaborative document editor", 4, "Design a collaborative text editor like Google Docs.", "Up to 50 editors on one document",
     ["real-time sync model (OT or CRDT)", "cursor presence", "offline edits and merging", "undo per user", "persistence and versions"],
     ["conflict resolution", "performance with large documents", "permissions"], ["last write wins on whole document"]),
    ("WEB-05", "E-commerce product page and checkout", 2, "Design the product page and checkout flow for an online store.", "Peak 50k checkouts per minute on sale days",
     ["rendering strategy (SSR or static plus client) for SEO and speed", "cart state across tabs and devices", "checkout form validation and accessibility", "payment integration and errors", "performance budget (LCP)"],
     ["inventory changing during checkout", "A/B testing without layout shift", "analytics without slowing the page"], ["client-only rendering for product pages"]),
    ("WEB-06", "Real-time analytics dashboard", 3, "Design a dashboard that shows live metrics with charts and filters.", "Updates every few seconds; 50 charts",
     ["data fetching and update strategy", "chart rendering performance (canvas vs SVG)", "filters in the URL", "caching and stale data", "error and empty states"],
     ["throttling updates", "large datasets in the browser", "accessibility of charts"], ["re-renders everything on every update"]),
    ("WEB-07", "Image carousel and gallery", 1, "Design a reusable image carousel component.", "Used across a large site",
     ["component API", "lazy loading and responsive images", "keyboard, swipe and screen reader support", "animation performance"],
     ["preloading next images", "reduced motion preference"], ["no keyboard support"]),
    ("WEB-08", "Video streaming player", 3, "Design the web player for a video streaming service.", "Millions of viewers; adaptive quality",
     ["adaptive streaming (HLS or DASH) and bitrate switching", "buffering strategy", "controls and accessibility (captions)", "analytics events", "DRM at a high level"],
     ["startup time", "resuming playback across devices"], [""]),
    ("WEB-09", "Design system and component library", 3, "Design a component library used by 20 product teams.", "20 teams, several frameworks",
     ["design tokens", "component API conventions", "accessibility built in", "versioning and release", "documentation and testing"],
     ["theming", "breaking changes and migration"], ["no versioning plan"]),
    ("WEB-10", "Form builder", 3, "Design a drag-and-drop form builder like Typeform or Google Forms.", "100k forms created per day",
     ["schema for forms and fields", "rendering forms from the schema", "validation rules", "drag and drop accessibility", "saving drafts and autosave"],
     ["conditional logic", "large forms performance"], [""]),
]


def main():
    by_role = {}
    seen = set()
    for item in qbank.BANK:
        assert item["id"] not in seen, item["id"]
        seen.add(item["id"])
        assert item["section"] in SECTION_NAMES, item["section"]
        assert item["format"] in FORMATS, (item["id"], item["format"])
        assert len(item["ten"]) >= 2, item["id"]
        by_role.setdefault(item["role"], []).append(item)
    for r, items in by_role.items():
        with open(os.path.join(DATA, f"questions_{r}.json"), "w") as f:
            json.dump(items, f, indent=1)
            f.write("\n")
    with open(os.path.join(DATA, "roles.json"), "w") as f:
        json.dump({"roles": ROLES, "sections": SECTION_NAMES, "formats": FORMATS}, f, indent=1)
        f.write("\n")
    with open(os.path.join(DATA, "scenarios.json"), "w") as f:
        json.dump(SCENARIOS, f, indent=1)
        f.write("\n")

    path = os.path.join(DATA, "designs.json")
    designs = [d for d in json.load(open(path)) if d["track"] != "web"]
    for id, title, level, prompt, scale, must, deep, red in WEB_DESIGNS:
        designs.append({"id": id, "title": title, "track": "web", "level": level, "prompt": prompt, "scale": scale,
                        "must_cover": must, "deep_dives": deep, "red_flags": [x for x in red if x]})
    with open(path, "w") as f:
        json.dump(designs, f, indent=1)
        f.write("\n")

    # Playbooks: the coach's knowledge per section, and a readable copy for you.
    with open(os.path.join(DATA, "playbooks.json"), "w") as f:
        json.dump(playbooks.PLAYBOOKS, f, indent=1)
        f.write("\n")
    md = ["# Playbooks", "", "What a 10/10 looks like in each kind of interview, the method to follow, what loses offers, how to practise,",
          "and what to study. The coach works from these same playbooks. Source: `tools/qbank/playbooks.py`.", ""]
    for pb in playbooks.PLAYBOOKS:
        md += [f"## {pb['name']}", "", f"**The bar:** {pb['bar']}", "", "**Method**", ""]
        md += [f"{i}. {m}" for i, m in enumerate(pb["method"], 1)]
        md += ["", "**What loses offers**", ""] + [f"- {m}" for m in pb["mistakes"]]
        md += ["", "**How to practise**", ""] + [f"- {m}" for m in pb["drills"]]
        md += ["", "**Study**", ""]
        for st in pb["study"]:
            link = f"[{st['title']}]({st['url']})" if st["url"].startswith("http") else f"{st['title']} {st['url']}"
            md.append(f"- {link}: {st['why']}")
        md.append("")
    with open(os.path.join(ROOT, "docs", "PLAYBOOKS.md"), "w") as f:
        f.write("\n".join(md))

    # Calibration: graded example answers. Every quote must be in its answer, word for word.
    bank = {q["id"]: q for q in qbank.BANK}
    out = []
    for c in calibration.CAL:
        q = bank[c["id"]]
        must = []
        for i, point in enumerate(q["ten"]):
            quote = c["hits"].get(i, "")
            assert quote in c["answer"], (c["id"], c["score"], quote)
            must.append({"point": point, "hit": bool(quote), "quote": quote})
        for _, quote in c["flags"] + c["errors"]:
            assert quote in c["answer"], (c["id"], c["score"], quote)
        grade = {"must": must, "flags": [{"flag": f, "quote": qt} for f, qt in c["flags"]],
                 "errors": [{"flag": f, "quote": qt} for f, qt in c["errors"]], "score": c["score"],
                 "strengths": [m["point"] for m in must if m["hit"]][:2], "fix": c["fix"],
                 "follow_up": q["follow"][0] if q["follow"] else "", "why_not_10": c["why"]}
        out.append({"id": c["id"], "score": c["score"], "answer": c["answer"], "grade": grade})
    with open(os.path.join(DATA, "calibration.json"), "w") as f:
        json.dump(out, f, indent=1)
        f.write("\n")
    print(f"playbooks {len(playbooks.PLAYBOOKS)} · calibration examples {len(out)}")

    for r, items in sorted(by_role.items()):
        print(f"{r:9} {len(items)} questions")
    print(f"total     {len(qbank.BANK)} · {len(SCENARIOS)} role-play scenarios · {len(WEB_DESIGNS)} web designs")


if __name__ == "__main__":
    main()
