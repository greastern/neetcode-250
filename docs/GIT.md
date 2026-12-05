# Git track: 24 lessons, learned by using it every day

You use git daily in this repo: `coach day start` creates the day's branch and `coach day finish` walks you through commit, push and pull request. **Type the commands yourself** (the coach prints them with what each one does). Add `--auto` only once you could type them in your sleep.

The plan schedules one lesson every third day. Lessons with a 🧪 have a lab: a script that builds a small throwaway repo in `~/git-labs/<lab>` with a scenario to fix. Run it as many times as you like.

Free extras: [Learn Git Branching](https://learngitbranching.js.org) (visual, interactive) and the [Pro Git book](https://git-scm.com/book) (chapters 1–3 cover 80% of daily use).

| # | Lesson | What to learn | Practise |
|---|---|---|---|
| 1 | Snapshots: init, status, add, commit | Working tree → staging area → commit. `git status` is the command you run most. | 🧪 `tools/git-labs/basics.sh` |
| 2 | Good commit messages | Short imperative subject ("Fix pagination off-by-one"), a blank line, then *why*. Conventional prefixes (`fix:`, `feat:`, `test:`). | Rewrite your last 3 messages in your head |
| 3 | Branches | `git switch -c name`, `git branch`, `git switch -`. A branch is just a movable pointer to a commit. | Your daily `day-NNN` branch |
| 4 | Remotes | `origin`, `git push -u origin branch`, `git fetch` vs `git pull`, `--ff-only`. | `coach day finish` |
| 5 | Pull requests | `gh pr create --fill`, reading the diff on GitHub, CI checks, `gh pr merge --squash --delete-branch`. | Every day from now on |
| 6 | .gitignore | Never commit secrets (leetgo cookies), build output, `.DS_Store`. `git rm --cached` to untrack. | Read this repo's `.gitignore` |
| 7 | Reading changes | `git diff`, `git diff --staged`, `git log -p`, `git show <hash>`. | Before every commit |
| 8 | Undo safely | `git restore file`, `git restore --staged file`, `git commit --amend`. | Amend a typo'd message |
| 9 | Merging | Fast-forward vs merge commit; `git log --graph --oneline --all`. | Merge a day branch locally once |
| 10 | Merge conflicts | Reading `<<<<<<< ======= >>>>>>>`, resolving, `git merge --abort`. | 🧪 `conflict.sh` |
| 11 | Rebase | Replaying your commits on top of the latest main. **Never rebase commits others already pulled.** | 🧪 `rebase.sh` |
| 12 | Interactive rebase | `git rebase -i`: squash, fixup, reword, reorder messy commits before a PR. | 🧪 `squash.sh` |
| 13 | Stash | Park unfinished work: `git stash push -m`, `list`, `pop`. | 🧪 `stash.sh` |
| 14 | Reset | `--soft` (keep staged), `--mixed` (keep unstaged), `--hard` (discard). | 🧪 `reset.sh` |
| 15 | Reflog | Nothing committed is really lost for ~90 days: `git reflog`. | 🧪 `rescue.sh` |
| 16 | Cherry-pick | Copy one commit onto another branch. | 🧪 `cherry-pick.sh` |
| 17 | Bisect | Binary-search history for the commit that broke the tests: `git bisect run go test ./...`. | 🧪 `bisect.sh` |
| 18 | Archaeology | `git blame`, `git log -S "text"`, `git log --grep`, `git log -- path`. | Find when `Store.List` changed |
| 19 | Tags and releases | `git tag -a v1.0 -m`, `git push --tags`, GitHub releases. | Tag the day you finish a pattern |
| 20 | Hooks | A pre-commit hook that runs `go vet` and the tests. | 🧪 `hook.sh` |
| 21 | Branching strategies | Trunk-based development vs Git Flow; why small PRs win; feature flags. | Interview question: "How does your team branch?" |
| 22 | Code review | Reviewing: questions, not orders; blocking vs nit. Being reviewed: small PRs, a clear description, not taking it personally. | Have Claude review a PR as a teammate |
| 23 | Reading CI failures | Find the failing step in GitHub Actions, reproduce it locally, fix it, push. | Break a test on purpose on a branch |
| 24 | Worktrees | Two branches checked out at once without stashing. | 🧪 `worktree.sh` |

**Interview-ready git answers** (asked in behavioral and practical rounds): explain merge vs rebase and when you'd use each; how you'd recover a commit after `reset --hard`; how you'd find which commit introduced a bug; what makes a good PR.
