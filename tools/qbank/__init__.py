"""The interview question bank, written as compact Python so it's quick to read and grow.

q(id, section, question, tests, format, ten, flags, follow, level)
  ten     "|"-separated: what a 10/10 answer contains. The scorer checks each one.
  flags   "|"-separated: things that sink the answer.
  follow  "|"-separated: the follow-ups a real interviewer asks next.
  format  story | pitch | explain | framework | roleplay | code | ask
  level   1 everyone, 2 mid-level, 3 senior

tools/gen_questions.py turns these into ai/data/questions_*.json.
"""

ROLE = None
BANK = []


def role(r):
    global ROLE
    ROLE = r


def q(id, section, question, tests, fmt, ten, flags="", follow="", level=1):
    split = lambda s: [x.strip() for x in s.split("|") if x.strip()]
    BANK.append({
        "id": id, "role": ROLE, "section": section, "q": question, "tests": tests, "format": fmt,
        "ten": split(ten), "flags": split(flags), "follow": split(follow), "level": level,
    })
