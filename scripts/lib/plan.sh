# plan.sh — plan-then-apply for Loom's setup scripts (sourced, not run). ADR 0012.
#
# A script puts every write behind `change "<what>" <command…>` and runs its steps through
# `plan_run <function> <args…>`:
#   --plan as the script's first argument: read only. Each change that would happen is written
#     as a Markdown line to $PLAN_FILE (default: stdout at the end); nothing is written to GitHub.
#   otherwise (apply): if EXPECT_PLAN_SHA is set, the plan is computed again first and must hash
#     to the same value, so the run applies exactly what was approved; then the changes are made.
# Reads happen in both modes, so a step only lists (and makes) the changes that are needed.
#
# A plan never fails its job, and the operator still decides:
#   - Expected failures (permission refused, not found, rate limit, bad token) are explained with
#     what to do. In a section run by `plan_section`, only that section is "not compared" and the
#     plan goes on; in shared steps (lookups later sections need) the plan stops there.
#     Either way the plan is marked incomplete (PLAN_INCOMPLETE=1) and keeps what it found.
#   - Anything else is an unexpected error (PLAN_FAILED=1): reported as such, with the error.
# An incomplete plan has no PLAN_SHA, so Apply can't hold the run to it.
# Sections start with `section "<name>"` or `plan_section "<name>" <function>`; calls go through `api`.

PLAN_MODE=apply
if [ "${1:-}" = --plan ]; then PLAN_MODE=plan; shift; PLAN_ARGS=("$@"); else PLAN_ARGS=("$@"); fi
PLAN_LIST=$(mktemp)
PLAN_NOTES=$(mktemp)
PLAN_SECTION=$(mktemp)   # the section being worked on (a file, so a subshell can set it)
PLAN_ERROR=$(mktemp)     # GitHub's answer to the last refused call
PLAN_SKIPPED=$(mktemp)   # sections not compared, with the reason

# section <name>: start a section of the log (and of an incomplete plan's report).
section() { echo "==> $*"; printf '%s' "$*" > "$PLAN_SECTION"; : > "$PLAN_ERROR"; }

# gh api that shows GitHub's error body (e.g. a 422's "errors" list) instead of only the status,
# and keeps it for the plan's report.
api() {
  local out
  if ! out=$(gh api "$@" 2>&1); then
    echo "$out" >&2
    echo "    failed: gh api $*" >&2
    { printf '%s' "$out" | tr '\n' ' ' | cut -c1-600 | tr -d '\n'; printf ' (gh api %s)' "$1"; } > "$PLAN_ERROR"
    return 1
  fi
  printf '%s' "$out"
}

# change <description> <command…>: list it; in apply mode also run it.
change() {
  local what="$1"; shift
  echo "- $what" >> "$PLAN_LIST"
  if [ "$PLAN_MODE" = apply ]; then
    echo "    $what"
    "$@"
  fi
}

# plan_note <text>: something the operator should know that this run doesn't change (drift
# the API can't fix, settings that can't be read back). Shown under the plan, not hashed.
plan_note() {
  if [ "$PLAN_MODE" = plan ]; then
    echo "- $*" >> "$PLAN_NOTES"
  else
    echo "::warning title=Not changed by this run::$*"
    [ -z "${GITHUB_STEP_SUMMARY:-}" ] || echo "- $*" >> "$GITHUB_STEP_SUMMARY"
  fi
}

# plan_explain: GitHub's last refusal as "<what happened> — <what to do>"; fails if it isn't one
# of the expected kinds (then the caller reports an unexpected error).
plan_explain() {
  local e; e=$(cat "$PLAN_ERROR" 2>/dev/null)
  [ -n "$e" ] || return 1
  case "$e" in
    *"rate limit"*|*"HTTP 429"*)
      echo "GitHub's rate limit was hit — run the workflow again in an hour" ;;
    *"Bad credentials"*|*"HTTP 401"*)
      echo "GitHub rejected the readonly App's token — create the App again (docs/setup.md, Creating an App) so environment \`readonly\` gets a working key" ;;
    *"Resource not accessible by integration"*|*FORBIDDEN*|*"do not have permission"*|*"HTTP 403"*)
      echo "the readonly App isn't allowed to read this — if Apply needs it, add the read permission to apps/readonly.json, save it on the App and accept it on the installation" ;;
    *"Not Found"*|*"HTTP 404"*|*NOT_FOUND*|*"Could not resolve"*)
      echo "GitHub found nothing there — the readonly App may not be installed on this repo (install it on all repos), or it doesn't exist yet" ;;
    *) return 1 ;;
  esac
}

# plan_section <name> <function> [args…]: a section that later ones don't depend on. In a plan,
# a failure there marks only this section "not compared" (dropping what it had listed, since that
# came from partial reads) and the plan goes on. In apply mode it just runs.
plan_section() {
  local name="$1" rc mark why; shift
  section "$name"
  if [ "$PLAN_MODE" = apply ]; then "$@"; return; fi
  : > "$PLAN_ERROR"; mark=$(wc -l < "$PLAN_LIST")
  set +e; ( set -e; "$@" ); rc=$?; set -e
  [ "$rc" = 0 ] && { : > "$PLAN_ERROR"; return 0; }
  head -n "$mark" "$PLAN_LIST" > "$PLAN_LIST.tmp"; mv "$PLAN_LIST.tmp" "$PLAN_LIST"
  if why=$(plan_explain); then
    echo "- **$name**: not compared: $why. GitHub said: \`$(cat "$PLAN_ERROR")\`" >> "$PLAN_SKIPPED"
  else
    echo "PLAN_FAILED=1"
    echo "- **$name**: ⚠ unexpected error (exit $rc)$([ -s "$PLAN_ERROR" ] && echo ": \`$(cat "$PLAN_ERROR")\`"); the Plan job's log has the details" >> "$PLAN_SKIPPED"
  fi
  : > "$PLAN_ERROR"   # handled here; a later failure must not be explained by this one
}

plan_sha() { sha256sum "$PLAN_LIST" | cut -c1-16; }

# plan_run <function> <args…>
plan_run() {
  if [ "$PLAN_MODE" = plan ]; then
    local rc why
    # In a subshell with errexit, so a failure ends the plan here and is reported, not fatal.
    : > "$PLAN_ERROR"
    set +e; ( set -e; "$@" ); rc=$?; set -e
    if [ "$rc" != 0 ]; then
      local where; where=$(cat "$PLAN_SECTION" 2>/dev/null); where=${where:-the start}
      if why=$(plan_explain); then
        echo "- **$where** and everything after it: not compared: $why. GitHub said: \`$(cat "$PLAN_ERROR")\`" >> "$PLAN_SKIPPED"
      else
        echo "PLAN_FAILED=1"
        echo "- **$where** and everything after it: ⚠ unexpected error (exit $rc)$([ -s "$PLAN_ERROR" ] && echo ": \`$(cat "$PLAN_ERROR")\`"); the Plan job's log has the details" >> "$PLAN_SKIPPED"
      fi
    fi
    if [ -s "$PLAN_SKIPPED" ]; then
      echo "PLAN_INCOMPLETE=1"
      {
        echo "**Not compared**, so this plan is incomplete:"; cat "$PLAN_SKIPPED"; echo
        echo "**Found in the rest:**"
        if [ -s "$PLAN_LIST" ]; then cat "$PLAN_LIST"; else echo "- no changes"; fi
        if [ -s "$PLAN_NOTES" ]; then echo; echo "**Not changed by this run:**"; cat "$PLAN_NOTES"; fi
      } > "${PLAN_FILE:-/dev/stdout}"
      return 0
    fi
    echo "PLAN_SHA=$(plan_sha)"
    {
      if [ -s "$PLAN_LIST" ]; then cat "$PLAN_LIST"; else echo "No changes: everything already matches."; fi
      if [ -s "$PLAN_NOTES" ]; then echo; echo "**Not changed by this run:**"; cat "$PLAN_NOTES"; fi
    } > "${PLAN_FILE:-/dev/stdout}"
    return
  fi
  if [ -n "${EXPECT_PLAN_SHA:-}" ]; then
    section "Checking that nothing changed since the plan"
    PLAN_MODE=plan; "$@" >/dev/null; PLAN_MODE=apply
    if [ "$(plan_sha)" != "$EXPECT_PLAN_SHA" ]; then
      echo "::error title=Changed since the plan::The current state no longer matches the plan you approved, so nothing was applied. Run the workflow again to get a fresh plan."
      echo "Now it would do:"; cat "$PLAN_LIST"
      exit 1
    fi
    : > "$PLAN_LIST"; : > "$PLAN_NOTES"
  fi
  "$@"
  [ -s "$PLAN_LIST" ] || echo "==> No changes were needed."
}
