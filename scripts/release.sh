#!/usr/bin/env bash
# Builds what a release holds into dist/: a program per platform, the licences
# of the code in it, and the checksums an installer pins.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
: "${VERSION:?the version to build, such as 0.1.0}"

rm -rf dist
mkdir dist
for arch in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -ldflags "-s -w -X main.version=$VERSION" \
    -o "dist/suse-rodeo-player_${VERSION}_linux_$arch" ./cmd/suse-rodeo-player
done

{
  cat web/dist/THIRD-PARTY-LICENSES.txt
  printf '\n\n# Go\n\n'
  cat "$(go env GOROOT)/LICENSE"
  go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/suse-rodeo-player | sort -u |
    while read -r module version dir; do
      printf '\n\n# %s %s\n\n' "$module" "$version"
      find "$dir" -maxdepth 1 -type f \( -iname 'LICEN[SC]E*' -o -iname 'COPYING*' -o -iname 'NOTICE*' \) | sort |
        xargs -r -d '\n' cat | grep . || { echo "no licence in $dir" >&2; exit 1; }
    done
} > dist/THIRD-PARTY-LICENSES.txt

(cd dist && sha256sum -- * > SHA256SUMS && cat SHA256SUMS)
