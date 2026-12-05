#!/bin/bash
# Double-click this file in Finder to start the coach. It opens in your browser.
# (First time: right-click → Open, because macOS asks before running downloaded scripts.)
cd "$(dirname "$0")" || exit 1
export PATH="$HOME/go/bin:/opt/homebrew/bin:/usr/local/go/bin:/usr/local/bin:$PATH"
go run ./ai panel
