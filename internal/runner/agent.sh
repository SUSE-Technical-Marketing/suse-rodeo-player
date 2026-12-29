#!/bin/sh
# `agent` on another machine: asks the player on the lab host. Every word goes as
# base64 behind a dot, which keeps empty ones.
d=${0%/bin/*}
exec 9> "$d/lock"
flock 9
q="ask $$"
for word in "$@"; do q="$q .$(printf %s "$word" | base64 | tr -d '\n')"; done
printf '%s\n' "$q" > "$d/ask"
# An answer to an agent that did not wait for it can still be there.
while read -r to code out err; do [ "$to" != "$$" ] || break; done < "$d/answer"
# What no script set can still be in this script's environment.
if [ "$code" = 1 ] && [ "$1 $2" = "variable get" ]; then exec printenv "$3"; fi
printf %s "${out#.}" | base64 -d
printf %s "${err#.}" | base64 -d >&2
exit "$code"
