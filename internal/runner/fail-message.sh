#!/bin/sh
# Tells the student what is missing. A script that calls this has failed. Bash
# scripts have it as a function too, which also ends them: see environment.go.
echo "FAIL: $*"
: > "$RODEO_PLAYER_FAILED"
exit 1
