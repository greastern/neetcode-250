#!/bin/bash
source "$(dirname "$0")/_lib.sh"
echo "# Shopping list" > list.md && c "Start the list"
task "1. cd $DIR
2. Add 'milk' to list.md. Run git status and git diff. Read both outputs out loud.
3. Stage it (git add list.md), check git status again: what moved?
4. Commit with a good message (docs/GIT.md #2).
5. Create notes.txt but DON'T stage it. Commit again with -a. Where did notes.txt go? (git status)
6. git log --oneline: you should see 2 commits by you on top of 'Start the list'."
