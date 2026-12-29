#!/usr/bin/env bash
# Runs the integration tests against the services a lab host has: Caddy, the player
# and the student's terminal and files, set up as in host/, with stand-ins for the
# products and for a second machine reached over SSH.
#
# Everything happens in namespaces of its own (users, network, mounts, processes):
# no root needed, nothing on this computer is changed, no port can clash, and
# whatever was started ends with this script. That also lets three labs run side by
# side, each with a third of the tests.
#
#   run.sh                      all tests
#   run.sh editor.spec.ts ...   one lab, with these arguments for Playwright
set -euo pipefail
umask 022 # sshd refuses folders that a group may write to
cd "$(dirname "${BASH_SOURCE[0]}")"

WEB=$(cd .. && pwd)
CACHE=$WEB/node_modules/.cache/integration
BIN=$CACHE RESULTS=$WEB/test-results/integration
LABS=3
export PLAYER=$WEB/../bin/suse-rodeo-player

# The same release rodeo-cli installs.
CADDY=https://github.com/caddyserver/caddy/releases/download/v2.11.4/caddy_2.11.4_linux_amd64.tar.gz
CADDY_SHA512=8220d1f013b6f27510247b2360c9e0ca9f018feebd82515f07635318b34ff9777ccc8fd0b6e6f2486ce3a33fe389fbb7db12d05baa474f4587509fb4f5ebf1c9

prepare() { # the part that needs the internet
  mkdir -p "$BIN"
  local file=$BIN/caddy.download
  if ! echo "$CADDY_SHA512  $file" | sha512sum --check --status 2>/dev/null; then
    echo "Downloading $CADDY"
    curl -fsSL --retry 3 -o "$file" "$CADDY"
    echo "$CADDY_SHA512  $file" | sha512sum --check --quiet
  fi
  tar -xzf "$file" -C "$BIN" caddy
}

accounts() { # root, and the student the installer would create
  printf '%s\n' 'root:*:0:0:root:/root:/bin/bash' 'student:x:1000:1000::/srv/student:/bin/bash' \
    'sshd:x:498:498::/:/sbin/nologin' > "$OUT/passwd"
  printf '%s\n' 'root:x:0:' 'student:x:1000:' 'sshd:x:498:' > "$OUT/group"
  printf '%s\n' 'root:*:20000::::::' > "$OUT/shadow"
  printf '%s: files\n' passwd group shadow hosts > "$OUT/nsswitch.conf"
  echo "127.0.0.1 localhost 127-0-0-1.sslip.io hv.127-0-0-1.sslip.io rancher.127-0-0-1.sslip.io" > "$OUT/hosts"
  for f in passwd group shadow nsswitch.conf hosts; do
    for dir in /etc /usr/etc; do
      if [ -f "$dir/$f" ]; then mount --bind "$OUT/$f" "$dir/$f"; fi
    done
  done
  # ssh refuses a system configuration whose owner does not exist in here.
  for dir in /etc/ssh /usr/etc/ssh /var/lib/empty; do
    if [ -d "$dir" ]; then mount -t tmpfs -o mode=755 tmpfs "$dir"; fi
  done
  mount -t tmpfs -o mode=755 tmpfs /run
  mount -t tmpfs -o mode=755 tmpfs /srv
  mount -t tmpfs -o mode=700 tmpfs /root
  mkdir -p /run/sshd /root/.ssh /srv/student/.ssh /srv/remote /srv/sshd
  ssh-keygen -q -t ed25519 -N '' -f /srv/student/.ssh/id_ed25519
  ssh-keygen -q -t ed25519 -N '' -f /srv/sshd/host
  ssh-keygen -q -t ed25519 -N '' -f /root/.ssh/id_ed25519 # for the track's scripts
  cat /srv/student/.ssh/id_ed25519.pub /root/.ssh/id_ed25519.pub > /srv/sshd/authorized
  chown -R student:student /srv/student
  chmod 700 /srv/student/.ssh
}

machines() { # 192.168.122.9 and .10, the lab's machines, on a network of their own
  openssl req -x509 -newkey rsa:2048 -nodes -keyout "$OUT/product.key" -out "$OUT/product.crt" \
    -days 2 -subj /CN=lab 2>/dev/null
  printf '%s\n' 'ListenAddress 192.168.122.9' 'HostKey /srv/sshd/host' 'AuthorizedKeysFile /srv/sshd/authorized' \
    'UsePAM no' 'StrictModes no' 'PidFile none' 'PermitRootLogin prohibit-password' > /srv/sshd/config
  # shellcheck disable=SC2016  # expanded by the inner shell
  unshare --net bash -c '
    until ip link show lab1 >/dev/null 2>&1; do sleep .1; done
    ip link set lo up; ip link set lab1 addrgenmode none up
    ip addr add 192.168.122.9/24 dev lab1; ip addr add 192.168.122.10/24 dev lab1
    "$1" -D -e -f /srv/sshd/config &
    exec bun products.ts' _ "$(PATH=$PATH:/usr/sbin:/sbin command -v sshd)" > "$OUT/machines.log" 2>&1 &
  local pid=$!
  until [ "$(readlink "/proc/$pid/ns/net")" != "$(readlink /proc/self/ns/net)" ]; do sleep .1; done
  ip link add lab0 type veth peer name lab1 netns "$pid"
  ip addr add 192.168.122.1/24 dev lab0
  # Without an automatic IPv6 address: it arrives a second later, and Chromium drops
  # what it is loading when an address changes.
  ip link set lab0 addrgenmode none up
}

configure() { # what the installer writes, and more in chapter 1 for the other machine, vega
  sed "s|@OUT@|$OUT|" host/config.json > "$OUT/config.json"
  echo '[{"label": "SUSE Rancher Prime", "user": "admin", "password": "pw-123"}]' > "$OUT/credentials.json"
  printf '{"secret": "%s", "token": "%s"}' "$(openssl rand -hex 32)" "$(openssl rand -hex 24)" > "$OUT/auth.json"
  cp -r ../e2e/track "$OUT/track"
  local chapter=$OUT/track/01-arrive
  sed -i '0,/^- title: Editor$/s||- title: Remote\n  type: code\n  hostname: vega\n  path: /srv/remote\n- title: Vega\n  type: terminal\n  hostname: vega\n&|' \
    "$chapter/assignment.md"
  # The two setups run together: vega's waits for the other. Here they share a disk.
  echo 'echo "from the host" > /srv/remote/from-host' >> "$chapter/setup-kvm-host"
  cat > "$chapter/setup-vega" <<'SETUP'
until [ -s /srv/remote/from-host ]; do sleep .2; done
echo "$(id -un)|$RANCHER_HOSTNAME|${SSH_CONNECTION##* 192}|$(cat /srv/remote/from-host)|$(agent variable get WHOSE)" > /srv/remote/setup
SETUP
  # The track's own setup, on both machines, with a variable of the same name.
  mkdir "$OUT/track/track_scripts"
  printf '%s\n' 'agent variable set WHOSE "the lab host"' 'agent variable set MINE "a secret & more"' > "$OUT/track/track_scripts/setup-kvm-host"
  echo 'agent variable set WHOSE vega; echo once >> /srv/remote/track' > "$OUT/track/track_scripts/setup-vega"
  sed -i 's|^The password is .*|Set by [[ Instruqt-Var key="WHOSE" hostname="kvm-host" ]] and [[ Instruqt-Var key="WHOSE" hostname="vega" ]]: [[ Instruqt-Var key="MINE" hostname="kvm-host" ]], [[ Instruqt-Var key="MINE" hostname="vega" ]].\n\n&|' "$chapter/assignment.md"
  echo '[ -e /srv/remote/ready ] || fail-message "vega is not ready"' > "$chapter/check-vega"
}

services() { # what the installer's systemd units run; the tests start the player themselves
  # As on SLES, Leap and Tumbleweed, where bash has this off.
  echo 'set enable-bracketed-paste off' > "$OUT/inputrc"
  if [ -f /etc/inputrc ]; then mount --bind "$OUT/inputrc" /etc/inputrc; fi
  env -i PATH=/usr/bin:/bin "$PLAYER" student --user student > "$OUT/student.log" 2>&1 &

  XDG_DATA_HOME=$OUT/caddy XDG_CONFIG_HOME=$OUT/caddy \
    "$BIN/caddy" run --config host/Caddyfile --adapter caddyfile > "$OUT/caddy.log" 2>&1 &

  local url tries
  for url in http://127.0.0.1:7682/healthz \
    https://192.168.122.10/ https://192.168.122.9:30002/ https://127-0-0-1.sslip.io/; do
    # Any answer will do: Caddy refuses everyone while the player is down.
    for ((tries = 0; ; tries++)); do
      curl -ks -o /dev/null --max-time 2 "$url" && break
      [ $tries -lt 100 ] || { echo "No answer from $url"; return 1; }
      sleep .2
    done
  done
}

logs_on_failure() {
  local rc=$? log
  [ "$rc" != 0 ] || return 0
  for log in "$OUT"/*.log; do printf '\n--- %s\n' "$log"; tail -n 15 "$log" | cut -c -300; done
  exit "$rc"
}

lab() { # lab NAME [Playwright arguments]: one lab in its own namespaces
  export OUT=$RESULTS/$1
  mkdir -p "$OUT/state" "$OUT/caddy"
  RODEO_INTEGRATION=inside unshare --user --map-root-user --map-auto --net \
    --pid --fork --kill-child --mount-proc "./$(basename "$0")" "${@:2}"
}

if [ "${RODEO_INTEGRATION:-}" = inside ]; then
  trap logs_on_failure EXIT
  ip link set lo up
  accounts
  configure
  machines
  services
  bunx playwright test -c playwright.config.ts "$@"
  exit
fi

prepare
rm -rf "$RESULTS"
if [ $# -gt 0 ]; then
  lab one "$@"
  exit
fi
mkdir -p "$RESULTS"
labs=()
for ((i = 1; i <= LABS; i++)); do
  lab "$i" --shard="$i/$LABS" > "$RESULTS/$i.txt" 2>&1 &
  labs+=($!)
done
failed=0
for ((i = 1; i <= LABS; i++)); do
  wait "${labs[i - 1]}" || failed=1
  cat "$RESULTS/$i.txt"
done
exit $failed
