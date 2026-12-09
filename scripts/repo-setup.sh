#!/usr/bin/env bash
# repo-setup — apply Loom's GitHub settings. Safe to re-run: every step sets a value or updates in place.
#
#   scripts/repo-setup.sh tunnel49/<repo>             product repo: settings, labels, ruleset with ci
#   scripts/repo-setup.sh --new tunnel49/<repo>       create a product repo from tunnel49/loom-template, then set it up
#   scripts/repo-setup.sh --control tunnel49/loom     the control repo: ruleset without a required check
#   scripts/repo-setup.sh --org tunnel49              org-level Actions and member settings
#
# Normally run by the repo-setup workflow (Actions → "Setup · Repo settings" → Run workflow; ADR 0006) as the tunnel49-loom-repo-setup
# App, which has no org permissions, so --org only works locally with an org owner's gh login.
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

usage() { sed -n '2,7p' "$0" | sed 's/^# \{0,1\}//' >&2; exit 2; }

MODE=product
case "${1:-}" in
  --org)     MODE=org;     shift ;;
  --control) MODE=control; shift ;;
  --new)     MODE=new;     shift ;;
  -h|--help|"") usage ;;
esac
TARGET="${1:-}"; [ -n "$TARGET" ] || usage

# GitHub Actions app (the source ci's check runs must come from). The id is the
# same for every repo on github.com; confirmed from check runs on tunnel49/loom-e2e (2026-12-09).
ACTIONS_APP_ID=15368

# ---------------------------------------------------------------------------- org
if [ "$MODE" = org ]; then
  ORG="$TARGET"

  echo "==> Actions: default GITHUB_TOKEN = read; Actions may NOT create or approve PRs"
  # Loom never creates or approves PRs with GITHUB_TOKEN (implement opens them with the Claude App
  # token; merge only merges). Allowing it would let any workflow approve a PR and meet the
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
  echo "==> Done: org $ORG is set up."
  exit 0
fi

# ---------------------------------------------------------------------------- repo
REPO="$TARGET"

if [ "$MODE" = new ]; then
  [ "${REPO#*/}" != loom-template ] || { echo "loom-template is the template itself; create it on github.com/new" >&2; exit 2; }
  echo "==> Create $REPO from ${REPO%%/*}/loom-template (public)"
  api -X POST "repos/${REPO%%/*}/loom-template/generate" \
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

echo "==> Merge options: all methods on; default commit = PR title, blank message (ADR 0011)"
# Only the loom-main ruleset limits main to squash. Other branches (merges inside a flow) may use
# any method, and get the same PR-title commit.
api -X PATCH "repos/$REPO" \
  -F allow_squash_merge=true -F allow_merge_commit=true -F allow_rebase_merge=true \
  -F allow_auto_merge=false \
  -f squash_merge_commit_title=PR_TITLE -f squash_merge_commit_message=BLANK \
  -f merge_commit_title=PR_TITLE -f merge_commit_message=BLANK >/dev/null

if [ "${REPO#*/}" = loom-template ]; then
  echo "==> Template repository: on"
  api -X PATCH "repos/$REPO" -F is_template=true >/dev/null
fi

echo "==> Labels"
create_label() {
  gh label create "$1" --repo "$REPO" --color "$2" --description "$3" --force >/dev/null
}
# Role names (#39): the old weft:* labels are renamed in place, so they stay on their issues.
rename_label() {
  if gh api "repos/$REPO/labels/${1//:/%3A}" >/dev/null 2>&1 &&
     ! gh api "repos/$REPO/labels/${2//:/%3A}" >/dev/null 2>&1; then
    echo "    rename $1 → $2"
    api -X PATCH "repos/$REPO/labels/${1//:/%3A}" -f new_name="$2" >/dev/null
  fi
}
rename_label "weft:queued"  "loom:queued"
rename_label "weft:weaving" "loom:working"
rename_label "weft:snagged" "loom:stuck"
create_label "loom:queued"   "0e8a16" "Ready for the implement agent"
create_label "loom:working"  "fbca04" "An agent is working on it"
create_label "loom:stuck"    "d93f0b" "Agent stuck; needs the operator"

echo "==> Ruleset loom-main on the default branch"
# Every repo: PR required, squash merges only, linear history (ADR 0011), and the pr-title check
# once the repo has its pr-title caller. Product repos add 1 approval (stale approvals dismissed
# on push) and a green ci from GitHub Actions. Control repo: no approval, no ci (loom has none).
# Bypass, PR merges only (never direct pushes): operators, i.e. the repository roles Maintain
# and Admin (ADR 0007), so they can land their own PRs. Role ids: 2 = Maintain, 5 = Admin.
# GitHub Actions can't be a bypass actor on a repo ruleset (422: "Actor GitHub Actions
# integration must be part of the ruleset source or owner organization", 2026-12-09); merge
# meets the rules itself (operator approval + green ci), see docs/setup.md.
if [ "$MODE" = product ]; then
  approvals=1
  # The required check is the CI job's name: `ci`, or `reed` in a repo that still has its
  # pre-#39 reed.yml (and no ci.yml), so setting it up again doesn't block its merges.
  check=ci
  if ! gh api "repos/$REPO/contents/.github/workflows/ci.yml" >/dev/null 2>&1 &&
     gh api "repos/$REPO/contents/.github/workflows/reed.yml" >/dev/null 2>&1; then
    check=reed
    echo "::warning::$REPO still has reed.yml: requiring check 'reed'. Rename it to ci.yml (job ci) and run Set up a repo again."
  fi
  checks=$(jq -n --argjson app "$ACTIONS_APP_ID" --arg check "$check" '[{
    type: "required_status_checks",
    parameters: {
      strict_required_status_checks_policy: false,
      do_not_enforce_on_create: false,
      required_status_checks: [ { context: $check, integration_id: $app } ]
    } }]')
else
  approvals=0
  checks='[]'
fi

# pr-title (ADR 0011): loom runs it directly (check `pr-title`); a product repo through its caller
# (`pr-title / pr-title`). Required only once the workflow is on the default branch, so setting
# up a repo without it doesn't block every merge.
if gh api "repos/$REPO/contents/.github/workflows/pr-title.yml" >/dev/null 2>&1; then
  if [ "$MODE" = product ]; then title_check="pr-title / pr-title"; else title_check=pr-title; fi
  checks=$(jq -n --argjson checks "$checks" --argjson app "$ACTIONS_APP_ID" --arg c "$title_check" '
    { context: $c, integration_id: $app } as $new
    | if any($checks[]; .type == "required_status_checks")
      then $checks | map(if .type == "required_status_checks"
                         then .parameters.required_status_checks += [$new] else . end)
      else $checks + [{ type: "required_status_checks", parameters: {
             strict_required_status_checks_policy: false, do_not_enforce_on_create: false,
             required_status_checks: [$new] } }]
      end')
else
  echo "::warning::$REPO has no .github/workflows/pr-title.yml: the PR title check is not required yet. Add the caller (see loom's pr-title.yml) and run Set up a repo again."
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
    { type: "required_linear_history" },
    { type: "pull_request",
      parameters: {
        allowed_merge_methods: ["squash"],
        required_approving_review_count: $approvals,
        dismiss_stale_reviews_on_push: true,
        require_code_owner_review: false,
        require_last_push_approval: false,
        required_review_thread_resolution: false
      } }
  ] + $checks)
}')

# Create or update a repo ruleset by name (stdin: the ruleset JSON).
apply_ruleset() {
  local name="$1" body id
  body=$(cat)
  id=$(gh api "repos/$REPO/rulesets" --jq ".[] | select(.name == \"$name\") | .id" | head -n1)
  if [ -n "$id" ]; then
    api -X PUT "repos/$REPO/rulesets/$id" --input - >/dev/null <<<"$body"
    echo "    updated ruleset $name ($id)"
  else
    echo "$body" | jq -c . | sed 's/^/    payload: /'
    id=$(api -X POST "repos/$REPO/rulesets" --input - --jq .id <<<"$body")
    echo "    created ruleset $name ($id)"
  fi
}

apply_ruleset loom-main <<<"$ruleset"

echo "==> Ruleset backup on backup/*: read-only, can't be deleted, no bypass"
# Backups of an old main (e.g. backup/main-2026-12-09, kept when main's history was rebuilt)
# stay exactly as they were. To remove one, delete this ruleset's target first, on purpose.
apply_ruleset backup <<'JSON'
{
  "name": "backup",
  "target": "branch",
  "enforcement": "active",
  "conditions": { "ref_name": { "include": ["refs/heads/backup/*"], "exclude": [] } },
  "bypass_actors": [],
  "rules": [
    { "type": "update", "parameters": { "update_allows_fetch_and_merge": false } },
    { "type": "deletion" }
  ]
}
JSON

echo "==> Done: $REPO is set up."
