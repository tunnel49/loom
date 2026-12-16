# shellcheck shell=bash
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
#
# The plan's read-only token doesn't see everything Apply's token sees (GitHub returns some repo
# settings and a ruleset's bypass list only to a token that can change them). A script marks each
# value the plan couldn't read with `plan_blind <key>`; PLAN_SHA carries those keys after a `+`.
# When Apply checks the plan, `is_blind <key>` tells the script to treat the same values as
# unread, so both compute the same plan and Apply isn't refused for what the plan couldn't see.
# Sections start with `section "<name>"` or `plan_section "<name>" <function>`; calls go through `api`.

PLAN_MODE=apply
# shellcheck disable=SC2034  # PLAN_ARGS is read by the script that sources this file
if [ "${1:-}" = --plan ]; then PLAN_MODE=plan; shift; PLAN_ARGS=("$@"); else PLAN_ARGS=("$@"); fi
PLAN_LIST=$(mktemp)
PLAN_SEALED=$(mktemp)    # the changes Apply is held to (PLAN_LIST but `change_unsealed` ones)
PLAN_NOTES=$(mktemp)
PLAN_SECTION=$(mktemp)   # the section being worked on (a file, so a subshell can set it)
PLAN_ERROR=$(mktemp)     # GitHub's answer to the last refused call
PLAN_SKIPPED=$(mktemp)   # sections not compared, with the reason
PLAN_BLIND=$(mktemp)     # keys of values the plan's token couldn't read
PLAN_APPROVED=$(mktemp)  # while applying: the changes of the plan Apply was held to
PLAN_CHECKING=""         # set while Apply re-plans to check EXPECT_PLAN_SHA

# PLAN_SCOPE: set by a script that works on several things in one run (e.g. repos): changes,
# notes and blind keys then name it, so the plan says which repo each line is about.
PLAN_SCOPE=""
scoped() { printf '%s' "${PLAN_SCOPE:+\`$PLAN_SCOPE\`: }$1"; }

# plan_blind <key>: the plan couldn't read this value (the script notes what that means).
plan_blind() { echo "${PLAN_SCOPE:+$PLAN_SCOPE:}$1" >> "$PLAN_BLIND"; }
# is_blind <key>: while Apply checks the plan, true for each value the plan couldn't read.
is_blind() {
  [ -n "$PLAN_CHECKING" ] && [[ "${EXPECT_PLAN_SHA:-}" == *+* ]] &&
    tr ',' '\n' <<<"${EXPECT_PLAN_SHA#*+}" | grep -qxF "${PLAN_SCOPE:+$PLAN_SCOPE:}$1"
}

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
  echo "- $(scoped "$1")" >> "$PLAN_SEALED"
  change_unsealed "$@"
}
# change_unsealed <description> <command…>: like change, but left out of PLAN_SHA, so Apply isn't
# held to it: for changes another flow makes without approval in the meantime (intake adds open
# issues to the project, ADR 0013), where Apply makes whatever is still needed then (#221).
change_unsealed() {
  local what; what=$(scoped "$1"); shift
  echo "- $what" >> "$PLAN_LIST"
  if [ "$PLAN_MODE" = apply ]; then
    # To stderr: callers often send the command's output to /dev/null, and this line must stay.
    echo "    $what" >&2
    "$@"
  fi
}

# plan_note <text>: something the operator should know that this run doesn't change (drift
# the API can't fix, settings that can't be read back). Shown under the plan, not hashed.
plan_note() {
  local what; what=$(scoped "$*")
  if [ "$PLAN_MODE" = plan ]; then
    echo "- $what" >> "$PLAN_NOTES"
  else
    echo "::warning title=Not changed by this run::$what"
    [ -z "${GITHUB_STEP_SUMMARY:-}" ] || echo "- $what" >> "$GITHUB_STEP_SUMMARY"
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
  local name rc mark smark why; name=$(scoped "$1"); shift
  section "$name"
  if [ "$PLAN_MODE" = apply ]; then "$@"; return; fi
  : > "$PLAN_ERROR"; mark=$(wc -l < "$PLAN_LIST"); smark=$(wc -l < "$PLAN_SEALED")
  set +e; ( set -e; "$@" ); rc=$?; set -e
  [ "$rc" = 0 ] && { : > "$PLAN_ERROR"; return 0; }
  head -n "$mark" "$PLAN_LIST" > "$PLAN_LIST.tmp"; mv "$PLAN_LIST.tmp" "$PLAN_LIST"
  head -n "$smark" "$PLAN_SEALED" > "$PLAN_SEALED.tmp"; mv "$PLAN_SEALED.tmp" "$PLAN_SEALED"
  if why=$(plan_explain); then
    echo "- **$name**: not compared: $why. GitHub said: \`$(cat "$PLAN_ERROR")\`" >> "$PLAN_SKIPPED"
  else
    echo "PLAN_FAILED=1"
    echo "- **$name**: ⚠ unexpected error (exit $rc)$([ -s "$PLAN_ERROR" ] && echo ": \`$(cat "$PLAN_ERROR")\`"); the Plan job's log has the details" >> "$PLAN_SKIPPED"
  fi
  : > "$PLAN_ERROR"   # handled here; a later failure must not be explained by this one
}

plan_sha() {
  local blind; blind=$(sort -u "$PLAN_BLIND" | paste -sd, -)
  printf '%s%s' "$(sha256sum "$PLAN_SEALED" | cut -c1-16)" "${blind:++$blind}"
}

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
    # Values the plan couldn't read may still differ, so a plan with any is never "No changes":
    # ops then still offers Apply, which can read them (#85).
    [ ! -s "$PLAN_BLIND" ] || echo "PLAN_BLIND=1"
    {
      if [ -s "$PLAN_LIST" ]; then cat "$PLAN_LIST"
      elif [ -s "$PLAN_BLIND" ]; then echo "Nothing to change in what the plan could read. The values listed under **Not changed by this run** weren't read, so they weren't compared."
      else echo "No changes: everything already matches."; fi
      if [ -s "$PLAN_NOTES" ]; then echo; echo "**Not changed by this run:**"; cat "$PLAN_NOTES"; fi
    } > "${PLAN_FILE:-/dev/stdout}"
    return
  fi
  if [ -n "${EXPECT_PLAN_SHA:-}" ]; then
    section "Checking that nothing changed since the plan"
    PLAN_MODE=plan; PLAN_CHECKING=1; "$@" >/dev/null; PLAN_MODE=apply; PLAN_CHECKING=""
    if [ "$(plan_sha)" != "$EXPECT_PLAN_SHA" ]; then
      echo "::error title=Changed since the plan::The current state no longer matches the plan you approved, so nothing was applied. Run the workflow again to get a fresh plan."
      echo "Now it would do:"; cat "$PLAN_LIST"
      exit 1
    fi
    cp "$PLAN_SEALED" "$PLAN_APPROVED"
    : > "$PLAN_LIST"; : > "$PLAN_SEALED"; : > "$PLAN_NOTES"; : > "$PLAN_BLIND"
  fi
  "$@"
  [ -s "$PLAN_LIST" ] || echo "==> No changes were needed."
  plan_report
}

# plan_report: what Apply changed, in the job summary. Changes that weren't in the approved plan
# as shown (they involve values the plan couldn't read) are listed again on their own, so
# nothing changes unseen (#85).
plan_report() {
  local extra
  [ -s "$PLAN_LIST" ] || return 0
  extra=$(grep -vxF -f "$PLAN_APPROVED" "$PLAN_SEALED" || true)
  [ -n "${EXPECT_PLAN_SHA:-}" ] || extra=""
  {
    echo "### Changed by this run"
    cat "$PLAN_LIST"
    if [ -n "$extra" ]; then
      echo; echo "**Not in the plan you approved**, or not as it was shown there, because the plan couldn't read some of these values:"
      echo "$extra"
    fi
  } >> "${GITHUB_STEP_SUMMARY:-/dev/null}"
  [ -z "$extra" ] || echo "::notice title=Changed beyond the plan::$(paste -sd ';' <<<"$extra" | sed 's/^- //; s/;- /; /g'). The plan couldn't read these values; see the run summary."
}
