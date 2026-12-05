#!/bin/bash
source "$(dirname "$0")/_lib.sh"
for i in 1 2 3; do echo "change $i" >> f.txt && c "Change $i"; done
task "Three ways to undo the last commit. Try each, re-running this script in between.
1. git reset --soft HEAD~1   → commit gone, changes still STAGED (git status)
2. git reset HEAD~1          → (mixed) commit gone, changes UNSTAGED
3. git reset --hard HEAD~1   → commit AND changes gone (dangerous!)
Explain out loud when you'd use each. Then do the next lab: rescue."
