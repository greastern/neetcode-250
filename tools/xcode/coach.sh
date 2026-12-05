#!/bin/bash
# Xcode Behavior script: starts the coach panel (if it isn't running) and brings it up.
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
export PATH="$HOME/go/bin:/opt/homebrew/bin:/usr/local/go/bin:/usr/local/bin:$PATH"
if curl -s -o /dev/null http://127.0.0.1:4747/api/state; then
  open http://127.0.0.1:4747
else
  cd "$ROOT" && nohup go run ./ai panel >/tmp/coach-panel.log 2>&1 &
fi
