#!/usr/bin/env bash
# app-drift — compare a Loom GitHub App with its manifest in apps/<flow>.json (ADR 0009).
# GitHub has no API to change an App's permissions, so drift is reported, and fixed by hand on
# the App's permissions page (linked in the warning).
#
#   scripts/app-drift.sh --self <flow>   one App, as itself (APP_CLIENT_ID, APP_PRIVATE_KEY in
#                                         env): its permissions and events, and what its tunnel49
#                                         installation has accepted. Used by ops.yaml in every
#                                         privileged run; warnings only.
#
# There is no sweep of every App: the weekly one read them with GITHUB_TOKEN, which gets 403 on a
# private App, so it never compared anything (#102). A weekly check of every App is planned in
# Tackler, which holds the App keys (tunnel49/tackler#156).
#
# Exit 0 = compared (drift is a warning), 2 = usage, other = couldn't compare.
set -euo pipefail

DIR="$(dirname "$0")/../apps"
ORG="${ORG:-tunnel49}"

# diff_perms <label> <wanted json> <actual json> → one Markdown line per difference
diff_perms() {
  jq -rn --arg label "$1" --argjson want "$2" --argjson got "$3" '
    ($want + {metadata: ($want.metadata // "read")}) as $w
    | ([$w, $got] | map(keys) | add | unique)[] as $k
    | select($w[$k] != $got[$k])
    | "- \($label) `\($k)`: manifest \($w[$k] // "none"), GitHub \($got[$k] // "none")"'
}
diff_events() {
  jq -rn --arg label "$1" --argjson want "$2" --argjson got "$3" '
    ($want | sort) as $w | ($got | sort) as $g
    | select($w != $g) | "- \($label): manifest \($w | join(", ") | if . == "" then "none" else . end), GitHub \($g | join(", ") | if . == "" then "none" else . end)"'
}

if [ "${1:-}" != --self ]; then
  echo "usage: scripts/app-drift.sh --self <flow>  (each App checks itself with its own key; the weekly sweep of every App was retired, #102)" >&2
  exit 2
fi

FLOW="${2:?flow}"
: "${APP_CLIENT_ID:?}" "${APP_PRIVATE_KEY:?}"
m="$DIR/$FLOW.json"
[ -f "$m" ] || { echo "::notice::No apps/$FLOW.json; App check skipped"; exit 0; }
key=$(mktemp); trap 'rm -f "$key"' EXIT
printf '%s\n' "$APP_PRIVATE_KEY" > "$key"
b64url() { openssl base64 -A | tr '+/' '-_' | tr -d '='; }
now=$(date +%s)
h=$(printf '{"alg":"RS256","typ":"JWT"}' | b64url)
p=$(printf '{"iat":%d,"exp":%d,"iss":"%s"}' $((now - 60)) $((now + 540)) "$APP_CLIENT_ID" | b64url)
s=$(printf '%s.%s' "$h" "$p" | openssl dgst -sha256 -sign "$key" | b64url)
jwt="$h.$p.$s"; echo "::add-mask::$jwt"
# GitHub only accepts an App JWT as "Bearer"; gh sends "token", so use curl.
jwt_api() { curl -fsS -H "Authorization: Bearer $jwt" -H "Accept: application/vnd.github+json" "https://api.github.com/$1"; }
app=$(jwt_api app)
inst=$(jwt_api app/installations | jq -c --arg org "$ORG" '[.[] | select(.account.login == $org)][0] // {}')
slug=$(jq -r .slug <<<"$app")
report=$(
  diff_perms "App permission" "$(jq -c .default_permissions "$m")" "$(jq -c .permissions <<<"$app")"
  diff_events "App events" "$(jq -c .default_events "$m")" "$(jq -c .events <<<"$app")"
  if [ "$(jq -r '.id // empty' <<<"$inst")" = "" ]; then
    echo "- not installed on $ORG"
  else
    diff_perms "Installation (accepted) permission" "$(jq -c .default_permissions "$m")" "$(jq -c .permissions <<<"$inst")"
  fi
)
if [ -n "$report" ]; then
  # One warning with every difference and the fix. Drift is a finding, not a failure of the
  # check, so exit 0: callers treat a non-zero exit as "couldn't compare".
  echo "::warning title=App $slug differs from apps/$FLOW.json::$(sed 's/^- //' <<<"$report" | paste -sd ';' | sed 's/;/; /g'). Fix on https://github.com/organizations/$ORG/settings/apps/$slug/permissions, then accept on https://github.com/organizations/$ORG/settings/installations"
  exit 0
fi
echo "App $slug matches apps/$FLOW.json (App and installation)."
exit 0
