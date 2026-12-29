#!/bin/sh
# Tells the student what is missing. A script that calls this has failed, also
# when it forgets to exit with an error.
echo "FAIL: $*"
: > "$RODEO_PLAYER_FAILED"
