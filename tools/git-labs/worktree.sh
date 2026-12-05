#!/bin/bash
source "$(dirname "$0")/_lib.sh"
echo "main work" > a.txt && c "Main"
git branch review-me && echo "in progress" >> a.txt
task "You're mid-change but need to look at another branch without stashing.
1. cd $DIR && git worktree add ../worktree-review review-me
2. cd ../worktree-review → a second checkout of the same repo, different branch.
3. git worktree list; then git worktree remove ../worktree-review"
