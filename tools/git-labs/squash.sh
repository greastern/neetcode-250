#!/bin/bash
source "$(dirname "$0")/_lib.sh"
echo "base" > a.txt && c "Base"
git switch -qc lc853
echo "attempt" > s.go && c "wip"
echo "attempt 2" > s.go && c "fix typo"
echo "final" > s.go && c "actually works now"
echo "tests" > s_test.go && c "add tests"
task "Four messy commits before a PR. Make them one clean commit.
1. cd $DIR && git rebase -i main
2. Keep the first line as 'pick', change the other three to 'fixup' (or 's' to squash and edit the message).
3. Reword it: git commit --amend -m \"lc853: car fleet with a monotonic stack\"
4. git log --oneline main..   → exactly one commit."
