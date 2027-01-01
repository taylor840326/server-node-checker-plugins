#!/usr/bin/env bash
# Build a statically linked ethtool binary for the current Linux architecture.
# Used by .github/workflows/tools-release-iperf2-ethtool.yml and locally via
# Docker (Ubuntu 24.04 or similar). Static libmnl is required for netlink.
#
# Usage: scripts/build-ethtool.sh <version> <output-path>
#   version      ethtool release version, e.g. 7.2
#   output-path  destination file (relative paths resolve against the caller's
#                working directory), e.g. dist/ethtool-linux-amd64
set -euo pipefail

VERSION="${1:?usage: build-ethtool.sh <version> <output-path>}"
OUT="${2:?usage: build-ethtool.sh <version> <output-path>}"
case "$OUT" in /*) ;; *) OUT="$PWD/$OUT" ;; esac
TARBALL_URL="${ETHTOOL_URL:-https://www.kernel.org/pub/software/network/ethtool/ethtool-${VERSION}.tar.gz}"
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
      build-essential ca-certificates curl file pkg-config libmnl-dev
  elif command -v dnf >/dev/null 2>&1; then
    local sudo_cmd=""
    if [ "$(id -u)" -ne 0 ] && command -v sudo >/dev/null 2>&1; then
      sudo_cmd="sudo"
    fi
    $sudo_cmd dnf install -y gcc make glibc-static libmnl-devel pkgconf-pkg-config curl file
  else
    echo "unsupported Linux distribution: install a C toolchain, make, curl, pkg-config, glibc-static and libmnl-devel" >&2
    exit 1
  fi
}

if ! command -v make >/dev/null 2>&1 || ! command -v cc >/dev/null 2>&1 || ! command -v pkg-config >/dev/null 2>&1 || ! pkg-config --exists libmnl 2>/dev/null; then
  install_deps
fi

echo "==> downloading ethtool ${VERSION}"
curl -fsSL --retry 3 --retry-delay 3 -o "$WORK/ethtool.tar.gz" "$TARBALL_URL"
mkdir -p "$WORK/src"
tar -xzf "$WORK/ethtool.tar.gz" -C "$WORK/src" --strip-components=1

echo "==> building static ethtool ${VERSION}"
cd "$WORK/src"
LDFLAGS="-static -s" ./configure >/dev/null
make -j"$(nproc)" >/dev/null

mkdir -p "$(dirname "$OUT")"
install -m 0755 ethtool "$OUT"
strip "$OUT" 2>/dev/null || true
echo "==> built $OUT"
file "$OUT" 2>/dev/null || true
