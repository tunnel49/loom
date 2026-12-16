#!/usr/bin/env bash
# audit-dispatch — start Temple's audit for each open PR to main that has none yet (Proposal #110).
#
#   scripts/audit-dispatch.sh tunnel49                 every repo with the `loom` topic
#                                                      (config/planning.json): each open PR to the
#                                                      default branch whose head has no `audit`
#                                                      check from the audit App and no audit run
#                                                      queued for it
#   scripts/audit-dispatch.sh tunnel49 <repo>#<pr>     that PR only, even if it was audited (re-run)
#
# Run by the audit-dispatch workflow ("Check · Request audits") every 5 minutes. Reads with GH_TOKEN
# (loom's GITHUB_TOKEN: Loom's repos are public); starts runs with DISPATCH_TOKEN
# (tunnel49-loom-audit-dispatch, Actions write on tunnel49/temple only). Nothing here can post a
# check: only temple's run, as the audit App, can.
#
# Env: GH_TOKEN, DISPATCH_TOKEN, TEMPLE (default temple), WORKFLOW (default audit.yaml),
# AUDIT_APP (default <org>-temple-audit). Requires: gh, jq.
set -euo pipefail

ORG="${1:-}"; [ -n "$ORG" ] || { sed -n '4,10p' "$0" | sed 's/^# *//' >&2; exit 2; }
ONE="${2:-}"
: "${DISPATCH_TOKEN:?}"
TEMPLE="${TEMPLE:-temple}"
WORKFLOW="${WORKFLOW:-audit.yaml}"
AUDIT_APP="${AUDIT_APP:-$ORG-temple-audit}"
CONFIG="${PLANNING_CONFIG:-$(dirname "$0")/../config/planning.json}"
as_dispatch() { GH_TOKEN="$DISPATCH_TOKEN" gh "$@"; }

# Audit runs queued or running in temple, by run-name ("audit <repo>#<pr> <sha>").
pending=$(for status in queued in_progress waiting pending requested; do
  as_dispatch api "repos/$ORG/$TEMPLE/actions/workflows/$WORKFLOW/runs?status=$status&per_page=100" \
    --jq '.workflow_runs[].display_title'
done)

dispatch() {  # <repo> <pr> <sha>
  as_dispatch api -X POST "repos/$ORG/$TEMPLE/actions/workflows/$WORKFLOW/dispatches" --input - >/dev/null \
    <<<"$(jq -nc --arg r "$1" --arg p "$2" --arg s "$3" '{ref: "main", inputs: {repo: $r, pr: $p, sha: $s}}')"
  echo "    started: $1#$2 @ ${3:0:7}"
}

if [ -n "$ONE" ]; then
  [[ "$ONE" =~ ^([A-Za-z0-9._-]+)#([0-9]+)$ ]] || { echo "::error::Give the PR as <repo>#<number>, e.g. loom-e2e#12"; exit 1; }
  repo="${BASH_REMATCH[1]}"; pr="${BASH_REMATCH[2]}"
  sha=$(gh api "repos/$ORG/$repo/pulls/$pr" --jq .head.sha)
  echo "==> Re-auditing $repo#$pr"
  dispatch "$repo" "$pr" "$sha"
  exit 0
fi

# The topic only: repos listed by name in project.repositories (tackler, #155) are on the project
# but aren't Loom repos. tackler is private, GH_TOKEN can't read it, and temple's run names are
# public; its rulesets don't require `audit`.
topic=$(jq -r '.project.repositories_topic // empty' "$CONFIG")
repos=$( [ -z "$topic" ] || gh api "search/repositories?q=org:$ORG+topic:$topic&per_page=100" --jq '.items[].name' | sort -u)
echo "==> Repositories (topic ${topic:-none}): $(echo $repos)"

started=0
while IFS= read -r repo; do
  [ -n "$repo" ] || continue
  base=$(gh api "repos/$ORG/$repo" --jq .default_branch)
  prs=$(gh api "repos/$ORG/$repo/pulls?state=open&base=$base&per_page=100" --jq '.[] | "\(.number) \(.head.sha)"')
  while read -r pr sha; do
    [ -n "$pr" ] || continue
    if grep -qxF "audit $repo#$pr $sha" <<<"$pending"; then
      echo "    queued:  $repo#$pr @ ${sha:0:7}"; continue
    fi
    if [ "$(gh api "repos/$ORG/$repo/commits/$sha/check-runs?check_name=audit&per_page=100" \
            --jq "[.check_runs[] | select(.app.slug == \"$AUDIT_APP\")] | length")" -gt 0 ]; then
      echo "    audited: $repo#$pr @ ${sha:0:7}"; continue
    fi
    dispatch "$repo" "$pr" "$sha"
    started=$((started + 1))
  done <<<"$prs"
done <<<"$repos"
echo "==> Started $started audit(s)."
