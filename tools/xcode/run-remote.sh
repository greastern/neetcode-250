#!/bin/bash
# Xcode Behavior script: Settings > Behaviors > + (custom) > "Run" this script.
# Make two behaviours with shortcuts, e.g. ⌥⌘R -> "leetcode.sh run-remote", ⌥⌘S -> "leetcode.sh submit".
# Xcode can't pass arguments to a behaviour script, so copy this file to
# tools/xcode/run-remote.sh and tools/xcode/submit.sh (they're included) and pick those.
MODE="${1:-$(basename "$0" .sh)}"
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
export PATH="$HOME/go/bin:/opt/homebrew/bin:/usr/local/go/bin:/usr/local/bin:$PATH"
cd "$ROOT" || exit 1
case "$MODE" in
  submit) OUT=$(go run ./coach submit 2>&1) ;;
  run-remote) OUT=$(go run ./coach run -remote 2>&1) ;;
  *) OUT=$(go run ./coach run 2>&1) ;;
esac
VERDICT=$(echo "$OUT" | grep -E "✅|❌" | tail -1)
echo "$OUT" > "$ROOT/progress/last_run.txt"
osascript -e "display notification \"${VERDICT:-See the coach panel}\" with title \"LeetCode\" sound name \"Glass\"" >/dev/null 2>&1
