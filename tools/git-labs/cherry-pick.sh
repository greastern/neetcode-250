#!/bin/bash
source "$(dirname "$0")/_lib.sh"
echo "base" > f.txt && c "Base"
git switch -qc experiments
echo "useful fix" > fix.txt && c "Useful fix"
echo "half-baked" > exp.txt && c "Half-baked experiment"
git switch -q main
task "main needs only the 'Useful fix' commit from experiments.
1. cd $DIR && git log --oneline experiments
2. git cherry-pick <hash of Useful fix>
3. ls → fix.txt yes, exp.txt no. Note the new hash: cherry-pick copies, it doesn't move."
