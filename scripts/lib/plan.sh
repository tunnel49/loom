# plan.sh — plan-then-apply for Loom's setup scripts (sourced, not run). ADR 0012.
#
# A script puts every write behind `change "<what>" <command…>` and runs its steps through
# `plan_run <function> <args…>`:
#   --plan as the script's first argument: read only. Each change that would happen is written
#     as a Markdown line to $PLAN_FILE (default: stdout at the end); nothing is written to GitHub.
#   otherwise (apply): if EXPECT_PLAN_SHA is set, the plan is computed again first and must hash
#     to the same value, so the run applies exactly what was approved; then the changes are made.
# Reads happen in both modes, so a step only lists (and makes) the changes that are needed.

PLAN_MODE=apply
if [ "${1:-}" = --plan ]; then PLAN_MODE=plan; shift; PLAN_ARGS=("$@"); else PLAN_ARGS=("$@"); fi
PLAN_LIST=$(mktemp)
PLAN_NOTES=$(mktemp)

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
    "$@"
    echo "PLAN_SHA=$(plan_sha)"
    {
      if [ -s "$PLAN_LIST" ]; then cat "$PLAN_LIST"; else echo "No changes: everything already matches."; fi
      if [ -s "$PLAN_NOTES" ]; then echo; echo "**Not changed by this run:**"; cat "$PLAN_NOTES"; fi
    } > "${PLAN_FILE:-/dev/stdout}"
    return
  fi
  if [ -n "${EXPECT_PLAN_SHA:-}" ]; then
    echo "==> Checking that nothing changed since the plan"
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
