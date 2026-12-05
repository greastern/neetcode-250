#!/usr/bin/env python3
"""Creates the practice (stub) versions of the katas from the answer files.

  python3 tools/make_stubs.py              create any missing kata files (never overwrites)
  python3 tools/make_stubs.py --reset NAME reset one kata to the blank version, e.g. --reset stack
                                           (Go dir name or Swift file stem, e.g. StackKata)

Answer files mark each function body like this:
    //stub: return 0       <- what the blank version returns
    ...real code...
    //end
Lines starting with //stubonly: appear only in the blank version.
"""
import os, re, sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
PAIRS = []  # (answer, stub)
ga = os.path.join(ROOT, "go/katas/_answers")
for d in sorted(os.listdir(ga)):
    PAIRS.append((os.path.join(ga, d, "kata.go"), os.path.join(ROOT, "go/katas", d, "kata.go"), d))
sa = os.path.join(ROOT, "swift/_answers/Katas")
if os.path.isdir(sa):
    for f in sorted(os.listdir(sa)):
        PAIRS.append((os.path.join(sa, f), os.path.join(ROOT, "swift/Sources/Katas", f), f[:-6]))


def stub(src):
    out, skipping = [], False
    for line in src.split("\n"):
        s = line.strip()
        indent = line[: len(line) - len(line.lstrip())]
        if s.startswith("//stubonly:"):
            out.append(indent + s[len("//stubonly:"):].strip())
        elif s.startswith("//stub:"):
            skipping = True
            ret = s[len("//stub:"):].strip()
            out.append(indent + "// TODO: implement")
            if ret:
                out.append(indent + ret)
        elif s == "//end":
            skipping = False
        elif not skipping:
            out.append(line)
    return "\n".join(out)


def main():
    reset = sys.argv[sys.argv.index("--reset") + 1] if "--reset" in sys.argv else None
    for ans, dst, name in PAIRS:
        if reset and name != reset:
            continue
        if os.path.exists(dst) and not reset:
            continue
        os.makedirs(os.path.dirname(dst), exist_ok=True)
        with open(ans) as f, open(dst, "w") as g:
            g.write(stub(f.read()))
        print("wrote", os.path.relpath(dst, ROOT))


if __name__ == "__main__":
    main()
