#!/bin/bash
source "$(dirname "$0")/_lib.sh"
printf 'package main\n\nconst Greeting = "hello"\n' > main.go && c "Add greeting"
git switch -qc feature && printf 'package main\n\nconst Greeting = "hello, dispatcher"\n' > main.go && c "Personalise greeting"
git switch -q main && printf 'package main\n\nconst Greeting = "Hello"\n' > main.go && c "Capitalise greeting"
task "Two branches changed the same line.
1. cd $DIR && git merge feature   → CONFLICT
2. git status, then open main.go and read the <<<<<<< ======= >>>>>>> markers. Which side is which?
3. Keep both ideas: \"Hello, dispatcher\". Remove the markers.
4. git add main.go && git commit   (git fills in a merge message)
5. git log --oneline --graph --all   → see the two lines joining.
Bonus: git merge --abort is your escape hatch. Re-run this script and try it."
