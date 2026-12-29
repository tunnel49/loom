#!/bin/sh
# OpenSpec for the agent, started as scripts/openspec.sh starts it in ci: the same Deno, packages,
# environment, permissions and arguments, with no network. Nothing is written: /opt/openspec is
# read-only to the agent.
set -eu
dir=/opt/openspec
openspec="$(sed -n 's/.*"openspec": "\(npm:[^"]*\)".*/\1/p' "$dir/deno.json")"
export DENO_DIR="$dir/packages" DENO_NO_PACKAGE_JSON=1 DENO_NO_UPDATE_CHECK=1 OPENSPEC_TELEMETRY=0
exec "$dir/deno" run --quiet --no-prompt --frozen --config "$dir/deno.json" --lock "$dir/deno.lock" \
  --allow-read=".,$HOME/.config/openspec" --ignore-env --allow-env=OPENSPEC_TELEMETRY \
  --allow-sys=uid,gid,homedir "$openspec/openspec" "$@"
