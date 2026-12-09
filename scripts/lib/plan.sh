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
# A plan never fails its job: if a read is refused (or anything else stops the script), the plan
# is marked incomplete, names the section it stopped in and GitHub's answer, and still lists
# what it found before that. Sections start with `section "<name>"`; calls go through `api`.

PLAN_MODE=apply
if [ "${1:-}" = --plan ]; then PLAN_MODE=plan; shift; PLAN_ARGS=("$@"); else PLAN_ARGS=("$@"); fi
PLAN_LIST=$(mktemp)
PLAN_NOTES=$(mktemp)
PLAN_SECTION=$(mktemp)   # the section being worked on (a file, so a subshell can set it)
PLAN_ERROR=$(mktemp)     # GitHub's answer to the last refused call

# section <name>: start a section of the log (and of an incomplete plan's report).
section() { echo "==> $*"; printf '%s' "$*" > "$PLAN_SECTION"; }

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

plan_sha() { sha256sum "$PLAN_LIST" | cut -c1-16; }

# plan_run <function> <args…>
plan_run() {
  if [ "$PLAN_MODE" = plan ]; then
    local rc
    # In a subshell with errexit, so a failure ends the plan here and is reported, not fatal.
    set +e; ( set -e; "$@" ); rc=$?; set -e
    if [ "$rc" != 0 ]; then
      echo "PLAN_INCOMPLETE=1"
      {
        echo "**Plan incomplete.** It stopped in **$(cat "$PLAN_SECTION" 2>/dev/null || echo "the start")**, so that section and the ones after it weren't compared."
        if [ -s "$PLAN_ERROR" ]; then echo; echo "GitHub said: \`$(cat "$PLAN_ERROR")\`"
        else echo; echo "The script failed (exit $rc) without a GitHub error; the Plan job's log has the details."; fi
        echo; echo "**Found before that:**"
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
