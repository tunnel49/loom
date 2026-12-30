#!/usr/bin/env bash
# Runs OpenSpec on the current folder without npm, npx or Node:
#
#   scripts/openspec.sh validate --all --strict
#
# Deno is pinned here with its checksum. OpenSpec and every package below it are pinned by hash in
# config/openspec/deno.lock, and an unlisted one fails the run. No install script runs. OpenSpec can read
# the current folder and nothing else: no writing, network, other programs or environment.
# To take a newer version, change config/openspec/deno.json and run, in that folder, `DENO_NO_PACKAGE_JSON=1 deno
# install --frozen=false --entrypoint npm:@fission-ai/openspec@<version>/openspec`. It skips releases younger than
# 7 days, and refuses one published with weaker proof of its origin than before (.npmrc).
set -euo pipefail

# renovate: datasource=github-release-attachments depName=denoland/deno
DENO_VERSION=2.9.10
DENO_SHA256=8ce63c0f2940d01c56d01c24669876398f2308ace98791f0648e882e09cb2b63

[ "$(uname -sm)" = "Linux x86_64" ] || { echo "openspec.sh: Deno is pinned for Linux x86_64 only" >&2; exit 1; }

config="$(cd "$(dirname "${BASH_SOURCE[0]}")/../config/openspec" && pwd)"
openspec="$(sed -n 's/.*"openspec": "\(npm:[^"]*\)".*/\1/p' "$config/deno.json")"
cache="${XDG_CACHE_HOME:-$HOME/.cache}/loom-openspec"
deno="$cache/deno-$DENO_VERSION/deno"

if [ ! -x "$deno" ]; then
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  curl -fsSL --retry 3 -o "$tmp/deno.zip" \
    "https://github.com/denoland/deno/releases/download/v$DENO_VERSION/deno-x86_64-unknown-linux-gnu.zip"
  echo "$DENO_SHA256  $tmp/deno.zip" | sha256sum --check --quiet
  unzip -q "$tmp/deno.zip" -d "$tmp"
  mkdir -p "$(dirname "$deno")"
  mv "$tmp/deno" "$deno"
fi

# OpenSpec asks for the user's ID and home folder, and looks for its own settings there.
export DENO_DIR="$cache/packages" DENO_NO_PACKAGE_JSON=1 DENO_NO_UPDATE_CHECK=1 OPENSPEC_TELEMETRY=0
"$deno" run --quiet --no-prompt --frozen --config "$config/deno.json" --lock "$config/deno.lock" \
  --allow-read=".,$HOME/.config/openspec" --ignore-env --allow-env=OPENSPEC_TELEMETRY \
  --allow-sys=uid,gid,homedir "$openspec/openspec" "$@"
