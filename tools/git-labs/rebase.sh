#!/bin/bash
source "$(dirname "$0")/_lib.sh"
echo "v1" > app.txt && c "v1"
git switch -qc my-feature && echo "feature work" > feature.txt && c "Add feature"
git switch -q main && echo "hotfix" > hotfix.txt && c "Hotfix on main" && echo "v2" > app.txt && c "v2"
git switch -q my-feature
task "Your branch is behind main by 2 commits.
1. cd $DIR && git log --oneline --graph --all
2. git rebase main   → your 'Add feature' commit is replayed on top of main.
3. Graph again: a straight line. Compare with what 'git merge main' would have done.
4. Rule: rebase your OWN unpushed branches; never rebase a branch others already pulled."
