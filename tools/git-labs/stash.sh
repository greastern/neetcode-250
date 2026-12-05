#!/bin/bash
source "$(dirname "$0")/_lib.sh"
echo "line 1" > work.txt && c "Start"
echo "half-finished idea" >> work.txt
task "You're mid-change and need to switch branches for an urgent fix.
1. cd $DIR && git status   (work.txt is modified)
2. git stash push -m \"half idea\"   → working tree is clean
3. git switch -c hotfix, make a commit, git switch main
4. git stash list, then git stash pop   → your half idea is back."
