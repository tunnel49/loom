#!/usr/bin/env bash
# warp — prepare a repo for Loom: settings, labels, ruleset.
# Usage: scripts/warp.sh tunnel49/<repo>
# Requires: gh (authenticated as an org admin), jq.
# STUB: verify the collaborator-only PR/issue API fields against current GitHub docs.
set -euo pipefail

REPO="${1:?usage: warp.sh owner/repo}"

echo "==> Repo settings: auto-merge (for manual use; batten merges itself, ADR 0005), delete branches on merge"
gh api -X PATCH "repos/$REPO" \
  -F allow_auto_merge=true \
  -F delete_branch_on_merge=true \
  -F has_wiki=false >/dev/null

echo "==> Pull requests and issues: collaborators only"
# TODO: confirm field names (added 2026). Until confirmed, set these by hand:
#   Settings → General → Features → Pull requests: Collaborators only
#   Settings → General → Features → Issues: Collaborators only
echo "    (manual step — see TODO in script)"

echo "==> Labels"
create_label() {
  gh label create "$1" --repo "$REPO" --color "$2" --description "$3" --force >/dev/null
}
create_label "weft:queued"   "0e8a16" "Ready for shuttle"
create_label "weft:weaving"  "fbca04" "Shuttle is working on it"
create_label "weft:snagged"  "d93f0b" "Agent stuck; needs the operator"

echo "==> Ruleset on default branch: PR required, reed must pass"
gh api -X POST "repos/$REPO/rulesets" --input - >/dev/null <<'JSON'
{
  "name": "loom-main",
  "target": "branch",
  "enforcement": "active",
  "conditions": { "ref_name": { "include": ["~DEFAULT_BRANCH"], "exclude": [] } },
  "rules": [
    { "type": "deletion" },
    { "type": "non_fast_forward" },
    { "type": "pull_request",
      "parameters": {
        "required_approving_review_count": 1,
        "dismiss_stale_reviews_on_push": true,
        "require_code_owner_review": false,
        "require_last_push_approval": false,
        "required_review_thread_resolution": false
      } },
    { "type": "required_status_checks",
      "parameters": {
        "strict_required_status_checks_policy": false,
        "required_status_checks": [ { "context": "reed" } ]
      } }
  ]
}
JSON

echo "==> Done: $REPO is warped."
