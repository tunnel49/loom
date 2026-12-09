#!/usr/bin/env bash
# warp — apply Loom's GitHub settings. Safe to re-run: every step sets a value or updates in place.
#
#   scripts/warp.sh tunnel49/<repo>             product repo: settings, labels, ruleset with reed
#   scripts/warp.sh --new tunnel49/<repo>       create a product repo from tunnel49/draft, then warp it
#   scripts/warp.sh --control tunnel49/loom     the control repo: ruleset without a required check
#   scripts/warp.sh --org tunnel49              org-level Actions and member settings
#   scripts/warp.sh --planning tunnel49         issue types and the Loom Project (scripts/planning.sh)
#
# Normally run by the warp workflow (Actions → warp → Run workflow; ADR 0006) as the tunnel49-loom-warp
# App. Its only org permissions are Issue types and Projects (ADR 0008, for --planning), so --org
# only works locally with an org owner's gh login.
# What each step sets, and why, is in docs/setup.md. Keep them in sync.
# Requires: gh (GH_TOKEN or a gh login), jq.
set -euo pipefail

# gh api that shows GitHub's error body (e.g. a 422's "errors" list) instead of only the status.
api() {
  local out
  if ! out=$(gh api "$@" 2>&1); then
    echo "$out" >&2
    echo "    failed: gh api $*" >&2
    return 1
  fi
  printf '%s' "$out"
}

usage() { sed -n '2,8p' "$0" | sed 's/^# \{0,1\}//' >&2; exit 2; }

MODE=product
case "${1:-}" in
  --org)     MODE=org;     shift ;;
  --control) MODE=control; shift ;;
  --new)     MODE=new;     shift ;;
  --planning) MODE=planning; shift ;;
  -h|--help|"") usage ;;
esac
TARGET="${1:-}"; [ -n "$TARGET" ] || usage

if [ "$MODE" = planning ]; then
  exec "$(dirname "$0")/planning.sh" "$TARGET"
fi

# GitHub Actions app (the source reed's check runs must come from). The id is the
# same for every repo on github.com; confirmed from check runs on tunnel49/loom-e2e (2026-12-09).
ACTIONS_APP_ID=15368

# ---------------------------------------------------------------------------- org
if [ "$MODE" = org ]; then
  ORG="$TARGET"

  echo "==> Actions: default GITHUB_TOKEN = read; Actions may NOT create or approve PRs"
  # Loom never creates or approves PRs with GITHUB_TOKEN (shuttle opens them with the Claude App
  # token; batten only merges). Allowing it would let any workflow approve a PR and meet the
  # ruleset's review requirement.
  gh api -X PUT "orgs/$ORG/actions/permissions/workflow" \
    -f default_workflow_permissions=read \
    -F can_approve_pull_request_reviews=false >/dev/null

  echo "==> Actions: fork PR workflows need approval for all outside contributors"
  gh api -X PUT "orgs/$ORG/actions/permissions/fork-pr-contributor-approval" \
    -f approval_policy=all_external_contributors >/dev/null

  echo "==> Actions: allowed actions = GitHub-owned, anthropics/*, tunnel49/*, oven-sh/setup-bun"
  # claude-code-action is a composite action that calls oven-sh/setup-bun; nested actions are
  # checked against this list too.
  gh api -X PUT "orgs/$ORG/actions/permissions" \
    -f enabled_repositories=all -f allowed_actions=selected >/dev/null
  gh api -X PUT "orgs/$ORG/actions/permissions/selected-actions" --input - >/dev/null <<'JSON'
{
  "github_owned_allowed": true,
  "verified_allowed": false,
  "patterns_allowed": ["anthropics/*", "tunnel49/*", "oven-sh/setup-bun@*"]
}
JSON

  echo "==> Members: base permission = read; members can't create repos"
  gh api -X PATCH "orgs/$ORG" \
    -f default_repository_permission=read \
    -F members_can_create_repositories=false >/dev/null

  echo "==> Check by hand (no API): see docs/setup.md, 'Manual org steps'"
  echo "==> Done: org $ORG is warped."
  exit 0
fi

# ---------------------------------------------------------------------------- repo
REPO="$TARGET"

if [ "$MODE" = new ]; then
  [ "${REPO#*/}" != draft ] || { echo "draft is the template itself; create it on github.com/new" >&2; exit 2; }
  echo "==> Create $REPO from ${REPO%%/*}/draft (public)"
  api -X POST "repos/${REPO%%/*}/draft/generate" \
    -f owner="${REPO%%/*}" -f name="${REPO#*/}" -F private=false >/dev/null
  # Generation is asynchronous: wait for the default branch before setting rules on it.
  for _ in $(seq 30); do
    gh api "repos/$REPO/branches/main" >/dev/null 2>&1 && break
    sleep 2
  done
  MODE=product
fi

echo "==> Repo settings: PRs from collaborators only, delete branch on merge, no wiki"
# Issues can't be limited to collaborators (no such setting as of 2026-12); agents only act on
# the operator's labels and comments, see ADR 0002 and docs/setup.md.
api -X PATCH "repos/$REPO" \
  -f pull_request_creation_policy=collaborators_only \
  -F delete_branch_on_merge=true \
  -F has_wiki=false >/dev/null

if [ "$MODE" = product ]; then
  echo "==> Merge options: squash only (batten's default), PR title as commit title"
  api -X PATCH "repos/$REPO" \
    -F allow_squash_merge=true -F allow_merge_commit=false -F allow_rebase_merge=false \
    -F allow_auto_merge=false \
    -f squash_merge_commit_title=PR_TITLE -f squash_merge_commit_message=PR_BODY >/dev/null
fi

if [ "${REPO#*/}" = draft ]; then
  echo "==> Template repository: on"
  api -X PATCH "repos/$REPO" -F is_template=true >/dev/null
fi

echo "==> Labels"
create_label() {
  gh label create "$1" --repo "$REPO" --color "$2" --description "$3" --force >/dev/null
}
create_label "weft:queued"   "0e8a16" "Ready for shuttle"
create_label "weft:weaving"  "fbca04" "Shuttle is working on it"
create_label "weft:snagged"  "d93f0b" "Agent stuck; needs the operator"

echo "==> Ruleset loom-main on the default branch"
# Product repos: PR with 1 approval (stale approvals dismissed on push) and a green reed from
# GitHub Actions. Control repo: PR required, no check (loom has no reed).
# Bypass, PR merges only (never direct pushes): operators, i.e. the repository roles Maintain
# and Admin (ADR 0007), so they can land their own PRs. Role ids: 2 = Maintain, 5 = Admin.
# GitHub Actions can't be a bypass actor on a repo ruleset (422: "Actor GitHub Actions
# integration must be part of the ruleset source or owner organization", 2026-12-09); batten
# meets the rules itself (operator approval + green reed), see docs/setup.md.
if [ "$MODE" = product ]; then
  approvals=1
  checks=$(jq -n --argjson app "$ACTIONS_APP_ID" '[{
    type: "required_status_checks",
    parameters: {
      strict_required_status_checks_policy: false,
      do_not_enforce_on_create: false,
      required_status_checks: [ { context: "reed", integration_id: $app } ]
    } }]')
else
  approvals=0
  checks='[]'
fi

ruleset=$(jq -n \
  --argjson approvals "$approvals" --argjson checks "$checks" '{
  name: "loom-main",
  target: "branch",
  enforcement: "active",
  conditions: { ref_name: { include: ["~DEFAULT_BRANCH"], exclude: [] } },
  bypass_actors: [
    { actor_type: "RepositoryRole", actor_id: 2, bypass_mode: "pull_request" },
    { actor_type: "RepositoryRole", actor_id: 5, bypass_mode: "pull_request" }
  ],
  rules: ([
    { type: "deletion" },
    { type: "non_fast_forward" },
    { type: "pull_request",
      parameters: {
        required_approving_review_count: $approvals,
        dismiss_stale_reviews_on_push: true,
        require_code_owner_review: false,
        require_last_push_approval: false,
        required_review_thread_resolution: false
      } }
  ] + $checks)
}')

id=$(gh api "repos/$REPO/rulesets" --jq '.[] | select(.name == "loom-main") | .id' | head -n1)
if [ -n "$id" ]; then
  api -X PUT "repos/$REPO/rulesets/$id" --input - >/dev/null <<<"$ruleset"
  echo "    updated ruleset $id"
else
  echo "$ruleset" | jq -c . | sed 's/^/    payload: /'
  id=$(api -X POST "repos/$REPO/rulesets" --input - --jq .id <<<"$ruleset")
  echo "    created ruleset $id"
fi

echo "==> Done: $REPO is warped."
