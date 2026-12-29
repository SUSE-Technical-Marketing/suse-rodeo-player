# Runs one chapter script on this machine, for the player at the other end of
# standard input and output. The script's own output goes to standard error.
#
# From the player: the files below, each as its size on a line and then its
# bytes; after that one line for every question. To the player: "ask ..." when
# the script calls `agent`, and "exit N" at the end.
umask 077
d=$(mktemp -d "${TMPDIR:-/tmp}/rodeo-player.XXXXXX") && mkdir "$d/bin" || exit 1
trap 'rm -rf "$d"' EXIT
trap '' PIPE
for f in env script bin/agent bin/fail-message; do
  IFS= read -r size && head -c "$size" > "$d/$f" || exit 1
done
chmod 700 "$d/script" "$d/bin/agent" "$d/bin/fail-message"
mkfifo "$d/ask" "$d/answer" || exit 1
. "$d/env"
export PATH="$d/bin:$PATH" RODEO_PLAYER_FAILED="$d/failed"

asks= script= answers=
stop() { [ -z "$script" ] || kill -s KILL -- "-$script"; }
trap 'stop; kill $asks $answers; exit 1' HUP INT TERM # such as a shutdown

# Held open here, or a reader would see the end after every message.
exec 3<> "$d/ask" 4<> "$d/answer" 5<&0
cat <&3 5<&- 4>&- &
asks=$!
if [ "$(head -c 2 "$d/script")" = '#!' ]; then set -- "$d/script"; else set -- /bin/bash "$d/script"; fi
(cd && exec setsid "$@" < /dev/null >&2 3>&- 4>&- 5<&-) &
script=$!
# When the player goes, or gives up, so does the script.
(
  while IFS= read -r line; do printf '%s\n' "$line" >&4; done <&5
  stop
) 2> /dev/null &
answers=$!

wait "$script"
code=$?
if [ "$code" = 0 ] && [ -e "$d/failed" ]; then code=1; fi
kill "$asks" "$answers" 2> /dev/null
echo "exit $code"
