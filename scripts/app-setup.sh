#!/usr/bin/env bash
# app-setup — finish creating a flow App from its manifest (ADR 0009). Run by the app-setup workflow.
#
#   CODE=<code from the bootstrap page> scripts/app-setup.sh
#
# Only the code is needed: it identifies the App GitHub just created, and the flow is read from
# that App's name (tunnel49-loom-<flow> → apps/<flow>.json). In the workflow the code is read
# from the event payload, so it never appears in the step's env listing.
#
# 1. Converts the one-time manifest code into the new App's id, client id and private key.
#    Nothing secret is printed; the key only exists in a temp file until step 3 stores it.
# 2. Signs the operator in with GitHub's device flow, through the keyless tunnel49-loom-app-setup
#    App (or the new App itself, when FLOW is app-setup). The log shows a code to enter at
#    github.com/login/device. The token must belong to the actor who started the run.
# 3. With that token: creates the `<flow>` environment (operator as required reviewer, `main`
#    only) and stores APP_PRIVATE_KEY and APP_CLIENT_ID in it. For app-setup itself it only sets
#    the repo variable APP_SETUP_CLIENT_ID; its key is discarded, it never needs one.
# 4. Prints the link to install the new App.
#
# Env: ACTOR (github.actor), REPO (owner/name of loom), CODE (or GITHUB_EVENT_PATH with
# inputs.code), APP_SETUP_CLIENT_ID (repo variable; falls back to apps/app-setup.client-id).
set -euo pipefail

if [ -z "${CODE:-}" ] && [ -n "${GITHUB_EVENT_PATH:-}" ]; then
  CODE=$(jq -r '.inputs.code // empty' "$GITHUB_EVENT_PATH" | tr -d '[:space:]')
fi
: "${CODE:?}" "${ACTOR:?}" "${REPO:?}"
ORG="${REPO%%/*}"
APPS="$(dirname "$0")/../apps"
[[ "$CODE" =~ ^[A-Za-z0-9_-]+$ ]] || { echo "::error::That doesn't look like a manifest code; copy it from the bootstrap page"; exit 1; }
echo "::add-mask::$CODE"

work=$(mktemp -d); chmod 700 "$work"
trap 'rm -rf "$work"' EXIT
say() { printf '\n==> %s\n' "$*"; }
banner() { printf '\n##########\n## %s\n##########\n' "$*"; }

# ------------------------------------------------------------------------- 1. convert
say "Converting the manifest code"
status=$(curl -sS -o "$work/app.json" -w '%{http_code}' -X POST \
  -H "Accept: application/vnd.github+json" "https://api.github.com/app-manifests/$CODE/conversions")
if [ "$status" != 201 ]; then
  echo "::error::GitHub refused the code (HTTP $status): $(jq -r '.message // empty' "$work/app.json" 2>/dev/null). Codes are single-use and expire after an hour; create the App again from the bootstrap page, after deleting the half-made one in org settings → GitHub Apps."
  exit 1
fi
for k in client_secret webhook_secret; do
  v=$(jq -r ".$k // empty" "$work/app.json"); [ -z "$v" ] || echo "::add-mask::$v"
done
jq -r .pem "$work/app.json" > "$work/key.pem"
while IFS= read -r line; do
  case "$line" in -----*|"") ;; *) echo "::add-mask::$line" ;; esac
done < "$work/key.pem"
SLUG=$(jq -r .slug "$work/app.json")
CLIENT_ID=$(jq -r .client_id "$work/app.json")
APP_ID=$(jq -r .id "$work/app.json")
rm -f "$work/app.json"
echo "    App $SLUG (id $APP_ID, client id $CLIENT_ID)"
SETTINGS="https://github.com/organizations/$ORG/settings/apps/$SLUG"
# The flow comes from the App the code created, so a run can't be set up for the wrong one.
FLOW="${SLUG#"$ORG-loom-"}"
if [ "$FLOW" = "$SLUG" ] || [[ ! "$FLOW" =~ ^[a-z][a-z-]*$ ]] || [ ! -f "$APPS/$FLOW.json" ] ||
   [ "$(jq -r .name "$APPS/$FLOW.json")" != "$SLUG" ]; then
  echo "::error::$SLUG doesn't match any manifest in apps/ (GitHub may have renamed it because the name was taken). Nothing was stored. Delete it at $SETTINGS/advanced and create it again from the bootstrap page."
  exit 1
fi
echo "    flow: $FLOW (apps/$FLOW.json)"
INSTALL="https://github.com/apps/$SLUG/installations/new"

# ----------------------------------------------------------------------- 2. sign in
if [ "$FLOW" = app-setup ]; then
  SIGNIN_CLIENT="$CLIENT_ID"
  banner "Before signing in: on $SETTINGS tick 'Enable Device Flow' and Save; then install it on $REPO only: $INSTALL"
else
  SIGNIN_CLIENT="${APP_SETUP_CLIENT_ID:-}"
  [ -n "$SIGNIN_CLIENT" ] || SIGNIN_CLIENT=$(tr -d '[:space:]' < "$APPS/app-setup.client-id" 2>/dev/null || true)
  [ -n "$SIGNIN_CLIENT" ] || { echo "::error::No app-setup App known (variable APP_SETUP_CLIENT_ID and apps/app-setup.client-id are empty): create tunnel49-loom-app-setup first. The new App $SLUG exists but its key is lost with this run, so delete it at $SETTINGS/advanced and create it again afterwards."; exit 1; }
fi

say "Requesting a device code"
deadline=$((SECONDS + 900))
while :; do
  curl -sS -X POST -H "Accept: application/json" https://github.com/login/device/code \
    -d client_id="$SIGNIN_CLIENT" > "$work/device.json"
  jq -e .device_code "$work/device.json" >/dev/null && break
  err=$(jq -r '.error // "unknown"' "$work/device.json")
  if [ "$err" = device_flow_disabled ] && [ "$SECONDS" -lt "$deadline" ]; then
    echo "    device flow is not enabled on the App yet; waiting (tick 'Enable Device Flow' on $SETTINGS)"
    sleep 15; continue
  fi
  echo "::error::Could not start the device sign-in: $err"; exit 1
done
DEVICE_CODE=$(jq -r .device_code "$work/device.json")
echo "::add-mask::$DEVICE_CODE"
USER_CODE=$(jq -r .user_code "$work/device.json")
interval=$(jq -r '.interval // 5' "$work/device.json")
expires=$((SECONDS + $(jq -r '.expires_in // 900' "$work/device.json")))
banner "Open https://github.com/login/device and enter  $USER_CODE  (signed in as $ACTOR)"

while :; do
  sleep "$interval"
  [ "$SECONDS" -lt "$expires" ] || { echo "::error::The device code expired; run app-setup again."; exit 1; }
  curl -sS -X POST -H "Accept: application/json" https://github.com/login/oauth/access_token \
    -d client_id="$SIGNIN_CLIENT" -d device_code="$DEVICE_CODE" \
    -d grant_type=urn:ietf:params:oauth:grant-type:device_code > "$work/token.json"
  tok=$(jq -r '.access_token // empty' "$work/token.json")
  if [ -n "$tok" ]; then echo "::add-mask::$tok"; break; fi
  case "$(jq -r .error "$work/token.json")" in
    authorization_pending) ;;
    slow_down) interval=$((interval + 5)) ;;
    *) echo "::error::Sign-in failed: $(jq -r '.error_description // .error' "$work/token.json")"; exit 1 ;;
  esac
done
rm -f "$work/token.json" "$work/device.json"
export GH_TOKEN="$tok"
who=$(gh api user --jq .login)
# The device code is in a public log: anyone could enter it. Only the actor's own sign-in counts.
[ "$who" = "$ACTOR" ] || { echo "::error::Signed in as '$who', but the run was started by '$ACTOR'. Nothing was stored."; exit 1; }
echo "    signed in as $who"

# Retry while the App isn't installed yet (its user token can't reach the repo until then).
retry() {
  local i
  for i in $(seq 40); do
    "$@" && return 0
    [ "$i" = 1 ] && echo "    waiting for $([ "$FLOW" = app-setup ] && echo "$SLUG" || echo tunnel49-loom-app-setup) to be installed on $REPO…"
    sleep 15
  done
  return 1
}

# --------------------------------------------------------------------------- 3. store
if [ "$FLOW" = app-setup ]; then
  say "Repo variable APP_SETUP_CLIENT_ID"
  retry gh variable set APP_SETUP_CLIENT_ID --repo "$REPO" --body "$CLIENT_ID"
  [ "$(tr -d '[:space:]' < "$APPS/app-setup.client-id" 2>/dev/null)" = "$CLIENT_ID" ] ||
    echo "::notice::The variable now overrides apps/app-setup.client-id; update that file to $CLIENT_ID in a PR."
  say "Done. app-setup is keyless; its private key was discarded. Create the other Apps from the bootstrap page."
  exit 0
fi

say "Environment $FLOW: required reviewer $ACTOR, main only"
actor_id=$(gh api "users/$ACTOR" --jq .id)
env_body=$(jq -nc --argjson id "$actor_id" '{
  reviewers: [{type: "User", id: $id}], prevent_self_review: false,
  deployment_branch_policy: {protected_branches: false, custom_branch_policies: true}}')
retry gh api -X PUT "repos/$REPO/environments/$FLOW" --input - <<<"$env_body" >/dev/null
if ! gh api "repos/$REPO/environments/$FLOW/deployment-branch-policies" \
     --jq '.branch_policies[] | select(.name == "main" and .type == "branch") | .id' | grep -q .; then
  gh api -X POST "repos/$REPO/environments/$FLOW/deployment-branch-policies" \
    -f name=main -f type=branch >/dev/null
fi

say "Secret APP_PRIVATE_KEY and variable APP_CLIENT_ID"
gh secret set APP_PRIVATE_KEY --env "$FLOW" --repo "$REPO" < "$work/key.pem"
gh variable set APP_CLIENT_ID --env "$FLOW" --repo "$REPO" --body "$CLIENT_ID"
rm -f "$work/key.pem"

banner "Last step: install $SLUG on $ORG: $INSTALL"
[ -z "${GITHUB_STEP_SUMMARY:-}" ] || cat >> "$GITHUB_STEP_SUMMARY" <<EOF
### $SLUG is ready
- Environment \`$FLOW\` has the App's key and client id.
- **Install it**: [$INSTALL]($INSTALL)
- Then run the \`$FLOW\` workflow.
EOF
