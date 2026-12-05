# Shared helpers for the git labs. Each lab builds a throwaway repo under ~/git-labs/<lab>.
set -euo pipefail
LAB="$(basename "$0" .sh)"
DIR="$HOME/git-labs/$LAB"
rm -rf "$DIR" && mkdir -p "$DIR" && cd "$DIR"
git init -q -b main
git config user.name "Lab Bot" && git config user.email "lab@example.com"
c() { git add -A && git commit -qm "$1"; }   # commit everything with a message
task() { printf '\n\033[1m%s lab\033[0m  (%s)\n\n%s\n\n' "$LAB" "$DIR" "$1"; }
