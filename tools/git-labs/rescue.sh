#!/bin/bash
source "$(dirname "$0")/_lib.sh"
echo "base" > f.txt && c "Base"
echo "precious work" > precious.txt && c "Precious work (2 hours of effort)"
git reset -q --hard HEAD~1
task "Someone ran git reset --hard and 'Precious work' vanished. It isn't gone.
1. cd $DIR && git log --oneline   (it's not there)
2. git reflog   → find the line for 'Precious work'
3. git reset --hard <that hash>   (or: git branch rescued <hash>)
4. ls → precious.txt is back. Reflog keeps about 90 days of where HEAD has been."
