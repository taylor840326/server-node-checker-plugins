#!/usr/bin/env bash
# Build static plugin binaries for one target platform.
# Usage: scripts/build.sh linux/arm64 [output-dir]
# The main snc module (plugin SDK) is resolved from SNC_MAIN_REPO when set,
# otherwise from the sibling ../server-node-checker checkout, otherwise from
# the parent directory when this repository is nested inside a local snc
# checkout.
set -euo pipefail
platform="${1:?usage: build.sh <os/arch> [output-dir]}"
out="${2:-dist}"
GOOS="${platform%%/*}"; GOARCH="${platform##*/}"
mkdir -p "$out"

here="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
main_repo="${SNC_MAIN_REPO:-}"
if [[ -z "$main_repo" ]]; then
  if [[ -f "$here/../server-node-checker/go.mod" ]]; then
    main_repo="$(cd "$here/../server-node-checker" && pwd)"
  elif [[ -f "$here/../go.mod" ]] && grep -q '^module github.com/taylor840326/server-node-checker$' "$here/../go.mod"; then
    main_repo="$(cd "$here/.." && pwd)"
  else
    echo "build.sh: cannot locate the server-node-checker checkout; set SNC_MAIN_REPO" >&2
    exit 2
  fi
fi
workdir="$(mktemp -d)"
trap 'rm -rf "$workdir"' EXIT
cat > "$workdir/go.work" <<EOF2
go 1.24.0
use (
	$here
	$main_repo
)
EOF2

for dir in "$here"/cmd/snc-plugin-*; do
  name="${dir##*/snc-plugin-}"
  GOWORK="$workdir/go.work" CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
    go build -trimpath -ldflags "-s -w" \
    -o "$out/snc-plugin-${name}-${GOOS}-${GOARCH}" "$here/cmd/snc-plugin-${name}"
done
