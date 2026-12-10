#!/usr/bin/env bash
# shellcheck disable=SC2016  # Markdown backticks in single-quoted printf formats
# app-setup — finish creating a flow App from its manifest (ADR 0009). Run by the app-setup workflow,
# one phase per step. Whatever the operator must do is never only in a log: a short step works
# out the link or code, and the step that waits for the operator carries it in its name:
#
#   scripts/app-setup.sh convert    convert the one-time code; the flow comes from the App's name
#   scripts/app-setup.sh prepare-show / prepare
#                                   (app-setup only) show the links; HOLD until Device Flow is on
#                                   and it's installed
#   scripts/app-setup.sh show       show the install link (other flows) and the device code
#   scripts/app-setup.sh signin     HOLD until the operator signs in
#   scripts/app-setup.sh store      environment + APP_PRIVATE_KEY/APP_CLIENT_ID (or, for app-setup
#                                   itself, the repo variable APP_SETUP_CLIENT_ID)
#   scripts/app-setup.sh install    (other flows) HOLD until the new App is installed (the link
#                                   was shown with the sign-in, so this usually passes at once)
#   scripts/app-setup.sh cleanup    delete the state (key, token)
#
# Only the code is needed: it identifies the App GitHub just created, and the flow is read from
# that App's name (tunnel49-loom-<flow> → apps/<flow>.json). In the workflow the code is read
# from the event payload, so it never appears in a step's env listing. Phases share state in
# $RUNNER_TEMP/app-setup (same job, never uploaded). Nothing secret is printed.
#
# Env: ACTOR (github.actor), REPO (owner/name of loom), CODE (or GITHUB_EVENT_PATH with
# inputs.code), APP_SETUP_CLIENT_ID (repo variable; falls back to apps/app-setup.client-id).
set -euo pipefail

PHASE="${1:?phase}"
: "${ACTOR:?}" "${REPO:?}"
ORG="${REPO%%/*}"
APPS="$(dirname "$0")/../apps"
STATE="${RUNNER_TEMP:-/tmp}/app-setup"
mkdir -p "$STATE"; chmod 700 "$STATE"
say() { printf '\n==> %s\n' "$*"; }
banner() {  # first argument is the heading, the rest are lines
  printf '\n############################################################\n## %s\n##\n' "$1"; shift
  printf '##   %s\n' "$@"
  printf '############################################################\n\n'
}
# What the operator must do, without opening a log. The workflow puts it in the waiting step's
# own name (shown live in the job's step list), from the outputs set here; ask() also adds
# notices and the run summary, which GitHub shows once it has them. Lines are Markdown.
ask() {  # first argument is the heading, the rest are the numbered actions
  local title="$1" i=0 line; shift
  banner "DO THIS NOW: $title (the next step waits up to 15 minutes)" "$@"
  [ -z "${GITHUB_OUTPUT:-}" ] || printf 'install=%s\nsettings=%s\n' "${INSTALL#https://}" "${SETTINGS#https://}" >> "$GITHUB_OUTPUT"
  for line in "$@"; do
    i=$((i + 1))
    echo "::notice title=Do this now ($i of $#)::$(tr -d '`*' <<<"$line")"
  done
  # The step list shows the waiting step's name but you can't copy from it or tap its links, so
  # this step's own log ends with each link and code alone on a line: open the step, tap or copy.
  printf '\nTo copy (tap a link, or long-press a line):\n'
  grep -oE 'https://[^ )*`]+|\*\*[A-Z0-9]{4}-[A-Z0-9]{4}\*\*' <<<"$*" | tr -d '*' | sed 's/^/  /'
  echo
  if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
    { printf '## Do this now: %s
The run waits up to 15 minutes, then gives up.

' "$title"
      i=0; for line in "$@"; do i=$((i + 1)); printf '%d. %s\n' "$i" "$line"; done; echo
    } >> "$GITHUB_STEP_SUMMARY"
  fi
}
# Waits up to 15 minutes for the operator.
HOLD=900

# A JWT for the new App (from its key), to see when it has been installed.
app_jwt() {
  b64url() { openssl base64 -A | tr '+/' '-_' | tr -d '='; }
  local now h p s
  now=$(date +%s)
  h=$(printf '{"alg":"RS256","typ":"JWT"}' | b64url)
  p=$(printf '{"iat":%d,"exp":%d,"iss":"%s"}' $((now - 60)) $((now + 540)) "$CLIENT_ID" | b64url)
  s=$(printf '%s.%s' "$h" "$p" | openssl dgst -sha256 -sign "$STATE/key.pem" | b64url)
  printf '%s.%s.%s' "$h" "$p" "$s"
}
# GitHub only accepts an App JWT as "Bearer"; gh sends "token", so use curl.
# The last answer is kept in LAST_INSTALL_CHECK, so a timeout can say what GitHub answered.
LAST_INSTALL_CHECK=""
installed() {
  local jwt out; jwt=$(app_jwt); echo "::add-mask::$jwt"
  out=$(curl -sS -H "Authorization: Bearer $jwt" -H "Accept: application/vnd.github+json" \
      -w '\n%{http_code}' https://api.github.com/app/installations 2>&1) || true
  LAST_INSTALL_CHECK="HTTP $(tail -n1 <<<"$out"): $(sed '$d' <<<"$out" | jq -r 'if type == "object" then .message // . else "\(length) installation(s)" end' 2>/dev/null | head -c 200)"
  sed '$d' <<<"$out" | jq -e --arg org "$ORG" 'type == "array" and any(.[]; .account.login == $org)' >/dev/null 2>&1
}

if [ "$PHASE" != convert ] && [ "$PHASE" != cleanup ]; then
  # shellcheck source=/dev/null
  . "$STATE/app.env"
fi
# Stops a run that failed after the code was converted but before the key was stored: the App
# exists, its key is gone with this run and the code can't be used again, so say how to start over.
lost() {
  echo "::error::$1 The App $SLUG was created, but its key was not stored and the code can't be used again. Start over: delete $SLUG at $SETTINGS/advanced, create it again from the bootstrap page, then run app-setup with the new code."
  exit 1
}

case "$PHASE" in
# ---------------------------------------------------------------------------- convert
convert)
  if [ -z "${CODE:-}" ] && [ -n "${GITHUB_EVENT_PATH:-}" ]; then
    CODE=$(jq -r '.inputs.code // empty' "$GITHUB_EVENT_PATH" | tr -d '[:space:]')
  fi
  : "${CODE:?}"
  [[ "$CODE" =~ ^[A-Za-z0-9_-]+$ ]] || { echo "::error::That doesn't look like a manifest code; copy it from the bootstrap page"; exit 1; }
  echo "::add-mask::$CODE"
  say "Converting the manifest code"
  status=$(curl -sS -o "$STATE/app.json" -w '%{http_code}' -X POST \
    -H "Accept: application/vnd.github+json" "https://api.github.com/app-manifests/$CODE/conversions")
  if [ "$status" != 201 ]; then
    echo "::error::GitHub refused the code (HTTP $status): $(jq -r '.message // empty' "$STATE/app.json" 2>/dev/null). Codes are single-use and expire after an hour; create the App again from the bootstrap page, after deleting the half-made one in org settings → GitHub Apps."
    exit 1
  fi
  for k in client_secret webhook_secret; do
    v=$(jq -r ".$k // empty" "$STATE/app.json"); [ -z "$v" ] || echo "::add-mask::$v"
  done
  jq -r .pem "$STATE/app.json" > "$STATE/key.pem"
  while IFS= read -r line; do
    case "$line" in -----*|"") ;; *) echo "::add-mask::$line" ;; esac
  done < "$STATE/key.pem"
  SLUG=$(jq -r .slug "$STATE/app.json")
  CLIENT_ID=$(jq -r .client_id "$STATE/app.json")
  APP_ID=$(jq -r .id "$STATE/app.json")
  rm -f "$STATE/app.json"
  echo "    App $SLUG (id $APP_ID, client id $CLIENT_ID)"
  SETTINGS="https://github.com/organizations/$ORG/settings/apps/$SLUG"
  # The flow comes from the App the code created, so a run can't be set up for the wrong one.
  # Loom's Apps (tunnel49-loom-<flow>) keep their key in loom; Temple's (tunnel49-temple-<flow>,
  # Proposal #110) in tunnel49/temple, where their runs are.
  case "$SLUG" in
    "$ORG-temple-"*) FLOW="${SLUG#"$ORG-temple-"}"; TARGET="$ORG/temple" ;;
    *)               FLOW="${SLUG#"$ORG-loom-"}";   TARGET="$REPO" ;;
  esac
  if [ "$FLOW" = "$SLUG" ] || [[ ! "$FLOW" =~ ^[a-z][a-z-]*$ ]] || [ ! -f "$APPS/$FLOW.json" ] ||
     [ "$(jq -r .name "$APPS/$FLOW.json")" != "$SLUG" ]; then
    echo "::error::$SLUG doesn't match any manifest in apps/ (GitHub may have renamed it because the name was taken). Nothing was stored. Delete it at $SETTINGS/advanced and create it again from the bootstrap page."
    exit 1
  fi
  if [ "$FLOW" = app-setup ]; then
    SIGNIN_CLIENT="$CLIENT_ID"
  else
    SIGNIN_CLIENT="${APP_SETUP_CLIENT_ID:-}"
    [ -n "$SIGNIN_CLIENT" ] || SIGNIN_CLIENT=$(tr -d '[:space:]' < "$APPS/app-setup.client-id" 2>/dev/null || true)
    [ -n "$SIGNIN_CLIENT" ] || { echo "::error::No app-setup App known (variable APP_SETUP_CLIENT_ID and apps/app-setup.client-id are empty): create tunnel49-loom-app-setup first. The new App $SLUG exists but its key is lost with this run, so delete it at $SETTINGS/advanced and create it again afterwards."; exit 1; }
  fi
  {
    printf 'SLUG=%q\nCLIENT_ID=%q\nAPP_ID=%q\nFLOW=%q\nSIGNIN_CLIENT=%q\n' "$SLUG" "$CLIENT_ID" "$APP_ID" "$FLOW" "$SIGNIN_CLIENT"
    printf 'SETTINGS=%q\nINSTALL=%q\nTARGET=%q\n' "$SETTINGS" "https://github.com/apps/$SLUG/installations/new" "$TARGET"
  } > "$STATE/app.env"
  echo "    flow: $FLOW (apps/$FLOW.json), key stored in $TARGET"
  [ -z "${GITHUB_OUTPUT:-}" ] || echo "flow=$FLOW" >> "$GITHUB_OUTPUT"
  ;;

# ---------------------------------------------------------------------------- prepare
prepare-show)  # app-setup itself: its sign-in needs Device Flow on, and its token needs it installed
  ask "set up $SLUG" \
      "Open $SETTINGS , tick **Enable Device Flow** and Save." \
      "Install it on **$REPO and $ORG/temple only**: $INSTALL"
  ;;
prepare)
  deadline=$((SECONDS + HOLD)); flow_on=""; inst=""
  while [ "$SECONDS" -lt "$deadline" ]; do
    if [ -z "$flow_on" ]; then
      err=$(curl -sS -X POST -H "Accept: application/json" https://github.com/login/device/code \
        -d client_id="$SIGNIN_CLIENT" | jq -r '.error // empty')
      [ "$err" = device_flow_disabled ] || { flow_on=1; echo "    ✓ Device Flow is on"; }
    fi
    if [ -z "$inst" ] && installed; then inst=1; echo "    ✓ installed"; fi
    [ -n "$flow_on" ] && [ -n "$inst" ] && exit 0
    sleep 10
  done
  lost "Still waiting after 15 minutes (device flow: ${flow_on:-off}, installed: ${inst:-no}; last install check: ${LAST_INSTALL_CHECK:-none})."
  ;;

# ----------------------------------------------------------------------------- signin
show)  # one stop for the operator: install the new App (other flows) and sign in
  curl -sS -X POST -H "Accept: application/json" https://github.com/login/device/code \
    -d client_id="$SIGNIN_CLIENT" > "$STATE/device.json"
  jq -e .device_code "$STATE/device.json" >/dev/null ||
    lost "Could not start the device sign-in: $(jq -r '.error // "unknown"' "$STATE/device.json")."
  DEVICE_CODE=$(jq -r .device_code "$STATE/device.json")
  echo "::add-mask::$DEVICE_CODE"
  USER_CODE=$(jq -r .user_code "$STATE/device.json")
  interval=$(jq -r '.interval // 5' "$STATE/device.json")
  printf 'DEVICE_CODE=%q\nINTERVAL=%q\nEXPIRES_AT=%q\n' "$DEVICE_CODE" "$interval" \
    "$(( $(date +%s) + $(jq -r '.expires_in // 900' "$STATE/device.json") ))" > "$STATE/device.env"
  rm -f "$STATE/device.json"
  [ -z "${GITHUB_OUTPUT:-}" ] || echo "code=$USER_CODE" >> "$GITHUB_OUTPUT"
  signin="Sign in: open https://github.com/login/device and enter **$USER_CODE** (as $ACTOR; anyone else's sign-in is rejected)."
  if [ "$FLOW" = app-setup ]; then
    ask "sign in" "$signin"
  else
    ask "install $SLUG and sign in" "Install $SLUG on $ORG: $INSTALL" "$signin"
  fi
  ;;
signin)
  # shellcheck source=/dev/null
  . "$STATE/device.env"; rm -f "$STATE/device.env"
  interval=$INTERVAL
  while :; do
    sleep "$interval"
    [ "$(date +%s)" -lt "$EXPIRES_AT" ] || lost "Nobody signed in within 15 minutes."
    curl -sS -X POST -H "Accept: application/json" https://github.com/login/oauth/access_token \
      -d client_id="$SIGNIN_CLIENT" -d device_code="$DEVICE_CODE" \
      -d grant_type=urn:ietf:params:oauth:grant-type:device_code > "$STATE/token.json"
    tok=$(jq -r '.access_token // empty' "$STATE/token.json")
    if [ -n "$tok" ]; then echo "::add-mask::$tok"; break; fi
    case "$(jq -r .error "$STATE/token.json")" in
      authorization_pending) ;;
      slow_down) interval=$((interval + 5)) ;;
      *) lost "Sign-in failed: $(jq -r '.error_description // .error' "$STATE/token.json")." ;;
    esac
  done
  rm -f "$STATE/token.json"
  who=$(GH_TOKEN="$tok" gh api user --jq .login)
  # The device code is in a public log: anyone could enter it. Only the actor's own sign-in counts.
  [ "$who" = "$ACTOR" ] || lost "Signed in as '$who', but the run was started by '$ACTOR'."
  printf '%s' "$tok" > "$STATE/user.token"
  echo "    ✓ signed in as $who"
  ;;

# ------------------------------------------------------------------------------ store
store)
  GH_TOKEN=$(cat "$STATE/user.token"); export GH_TOKEN
  echo "::add-mask::$GH_TOKEN"
  if [ "$FLOW" = app-setup ]; then
    say "Repo variable APP_SETUP_CLIENT_ID"
    gh variable set APP_SETUP_CLIENT_ID --repo "$REPO" --body "$CLIENT_ID"
    [ "$(tr -d '[:space:]' < "$APPS/app-setup.client-id" 2>/dev/null)" = "$CLIENT_ID" ] ||
      echo "::notice::The variable now overrides apps/app-setup.client-id; update that file to $CLIENT_ID in a PR."
    say "Done. app-setup is keyless; its key is discarded. Create the other Apps from the bootstrap page."
    exit 0
  fi
  # The App's key goes into an environment of TARGET: loom, or tunnel49/temple for Temple's Apps.
  # app-setup's token reaches only the repos app-setup is installed on, so wait for temple there.
  if [ "$TARGET" != "$REPO" ] && ! gh api "repos/$TARGET" >/dev/null 2>&1; then
    ask "let app-setup reach $TARGET" \
        "Open https://github.com/organizations/$ORG/settings/installations , Configure **$ORG-loom-app-setup**, add **$TARGET** under Repository access and Save."
    deadline=$((SECONDS + HOLD))
    until gh api "repos/$TARGET" >/dev/null 2>&1; do
      [ "$SECONDS" -lt "$deadline" ] || lost "app-setup still can't reach $TARGET after 15 minutes."
      sleep 10
    done
  fi
  REPO="$TARGET"
  if [ "$FLOW" = readonly ] || [ "$FLOW" = intake ] || [ "$FLOW" = audit-dispatch ] || [ "$FLOW" = audit ]; then
    # readonly is read-only and runs before approval (ADR 0012); intake only adds issues to the
    # project, on every new issue (ADR 0013); audit-dispatch only starts audits, and audit only
    # posts the audit check, on every PR (Proposal #110). All: main only, no reviewer.
    say "Environment $FLOW: no reviewer, main only"
    jq -nc '{reviewers: [], deployment_branch_policy: {protected_branches: false, custom_branch_policies: true}}' |
      gh api -X PUT "repos/$REPO/environments/$FLOW" --input - >/dev/null
  else
    say "Environment $FLOW: required reviewer $ACTOR, main only"
    actor_id=$(gh api "users/$ACTOR" --jq .id)
    jq -nc --argjson id "$actor_id" '{
      reviewers: [{type: "User", id: $id}], prevent_self_review: false,
      deployment_branch_policy: {protected_branches: false, custom_branch_policies: true}}' |
      gh api -X PUT "repos/$REPO/environments/$FLOW" --input - >/dev/null
  fi
  if ! gh api "repos/$REPO/environments/$FLOW/deployment-branch-policies" \
       --jq '.branch_policies[] | select(.name == "main" and .type == "branch") | .id' | grep -q .; then
    gh api -X POST "repos/$REPO/environments/$FLOW/deployment-branch-policies" \
      -f name=main -f type=branch >/dev/null
  fi
  say "Secret APP_PRIVATE_KEY and variable APP_CLIENT_ID"
  gh secret set APP_PRIVATE_KEY --env "$FLOW" --repo "$REPO" < "$STATE/key.pem"
  gh variable set APP_CLIENT_ID --env "$FLOW" --repo "$REPO" --body "$CLIENT_ID"
  ;;

# ---------------------------------------------------------------------------- install
install)  # the link was shown by "show", with the sign-in
  deadline=$((SECONDS + HOLD))
  until installed; do
    [ "$SECONDS" -lt "$deadline" ] || { echo "::error::Not installed after 15 minutes (last check: $LAST_INSTALL_CHECK). The key is stored, so just install it: $INSTALL"; exit 1; }
    sleep 10
  done
  echo "    ✓ installed"
  echo "::notice title=Done::$SLUG is ready. Run the $FLOW workflow."
  [ -z "${GITHUB_STEP_SUMMARY:-}" ] || printf '## Done: %s is ready\nRun the `%s` workflow.\n' "$SLUG" "$FLOW" >> "$GITHUB_STEP_SUMMARY"
  ;;

cleanup) rm -rf "$STATE" ;;
*) echo "unknown phase $PHASE" >&2; exit 2 ;;
esac
