#!/usr/bin/env bash
# Build a statically linked iperf2 binary for the current Linux architecture.
# Used by .github/workflows/tools-release-iperf2-ethtool.yml and locally via
# Docker (Ubuntu 24.04 or similar).
#
# Usage: scripts/build-iperf2.sh <version> <output-path>
#   version      iperf2 release version, e.g. 2.2.2
#   output-path  destination file (relative paths resolve against the caller's
#                working directory), e.g. dist/iperf2-linux-amd64
set -euo pipefail

VERSION="${1:?usage: build-iperf2.sh <version> <output-path>}"
OUT="${2:?usage: build-iperf2.sh <version> <output-path>}"
case "$OUT" in /*) ;; *) OUT="$PWD/$OUT" ;; esac
TARBALL_URL="${IPERF2_URL:-https://downloads.sourceforge.net/project/iperf2/iperf-${VERSION}.tar.gz}"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

install_deps() {
  if command -v apt-get >/dev/null 2>&1; then
    local sudo_cmd=""
    if [ "$(id -u)" -ne 0 ] && command -v sudo >/dev/null 2>&1; then
      sudo_cmd="sudo"
    fi
    $sudo_cmd apt-get update -qq
    $sudo_cmd apt-get install -y -qq --no-install-recommends \
      build-essential ca-certificates curl file
  elif command -v dnf >/dev/null 2>&1; then
    local sudo_cmd=""
    if [ "$(id -u)" -ne 0 ] && command -v sudo >/dev/null 2>&1; then
      sudo_cmd="sudo"
    fi
    $sudo_cmd dnf install -y gcc make glibc-static curl file
  else
    echo "unsupported Linux distribution: install a C toolchain, make, curl and glibc static libraries" >&2
    exit 1
  fi
}

if ! command -v make >/dev/null 2>&1 || ! command -v cc >/dev/null 2>&1 || ! command -v curl >/dev/null 2>&1; then
  install_deps
fi

echo "==> downloading iperf2 ${VERSION}"
curl -fsSL --retry 3 --retry-delay 3 -o "$WORK/iperf.tar.gz" "$TARBALL_URL"
mkdir -p "$WORK/src"
tar -xzf "$WORK/iperf.tar.gz" -C "$WORK/src" --strip-components=1

echo "==> building static iperf2 ${VERSION}"
cd "$WORK/src"
./configure CFLAGS="-O2" LDFLAGS="-static -s" >/dev/null
make -j"$(nproc)" >/dev/null

mkdir -p "$(dirname "$OUT")"
install -m 0755 src/iperf "$OUT"
strip "$OUT" 2>/dev/null || true
echo "==> built $OUT"
file "$OUT" 2>/dev/null || true
