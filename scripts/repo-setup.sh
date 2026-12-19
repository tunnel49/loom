#!/usr/bin/env bash
# repo-setup — apply Loom's GitHub settings. Safe to re-run: every step reads the current value and
# changes only what differs.
#
#   scripts/repo-setup.sh tunnel49/<repo>             product repo: settings, labels, ruleset with ci
#   scripts/repo-setup.sh --new [--template <name>|none] tunnel49/<repo>
#                                                     create a product repo from a template repo in
#                                                     the org (default loom-template), or empty with
#                                                     a README (none), then set it up
#   scripts/repo-setup.sh --control tunnel49/loom     the control repo: 1 approval like every repo; ci required once it has ci.yaml
#   scripts/repo-setup.sh [--control] tunnel49/<a> [--control] tunnel49/<b> …
#                                                     several repos in one plan (one approval); --control
#                                                     marks the repo after it as the control repo
#   scripts/repo-setup.sh --org tunnel49              org-level Actions and member settings
#   --is-template (before the repo, any mode but --org): also mark the repo as a template
#                                                     repository; without it, that setting is left as is
#   scripts/repo-setup.sh --plan <any of the above>   list what would change; change nothing
#                                                     (not for --org)
#
# Normally run by the repo-setup workflow (Actions → "Setup · Repo settings" → Run workflow; ADR 0006) as the tunnel49-loom-repo-setup
# App. Its only org permission is Projects (to link the repo to the planning project), so --org
# only works locally with an org owner's gh login.
# What each step sets, and why, is in docs/setup.md. Keep them in sync.
# Requires: gh (GH_TOKEN or a gh login), jq.
set -euo pipefail

# api() is in lib/plan.sh: it shows GitHub's error body and keeps it for the plan.

usage() { sed -n '2,17p' "$0" | sed 's/^# \{0,1\}//' >&2; exit 2; }

# --plan first: list what would change, change nothing (scripts/lib/plan.sh, ADR 0012).
. "$(dirname "$0")/lib/plan.sh"
set -- "${PLAN_ARGS[@]}"

MODE=product
case "${1:-}" in
  --org)     MODE=org;     shift ;;
  --control) MODE=control; shift ;;
  --new)     MODE=new;     shift ;;
  -h|--help|"") usage ;;
esac
TEMPLATE_NAME=loom-template
IS_TEMPLATE=""
while :; do
  case "${1:-}" in
    --template)    [ "$MODE" = new ] || usage; TEMPLATE_NAME="${2:?template}"; shift 2 ;;
    --is-template) [ "$MODE" != org ] || usage; IS_TEMPLATE=1; shift ;;
    *) break ;;
  esac
done
# The repos, each with its mode: --control applies to the repo after it only.
TARGETS=(); MODES=(); m="$MODE"
while [ $# -gt 0 ]; do
  if [ "$1" = --control ]; then
    case "$MODE" in product|control) m=control; shift; continue ;; *) usage ;; esac
  fi
  TARGETS+=("$1"); MODES+=("$m"); shift
  case "$MODE" in product|control) m=product ;; esac
done
[ "${#TARGETS[@]}" -gt 0 ] || usage
case "$MODE" in org|new) [ "${#TARGETS[@]}" = 1 ] || usage ;; esac
TARGET="${TARGETS[0]}"

# GitHub Actions app (the source ci's check runs must come from). The id is the
# same for every repo on github.com; confirmed from check runs on tunnel49/loom-e2e (2026-12-09).
ACTIONS_APP_ID=15368
# The template to create a new repo from, or none (empty, with a README).
TEMPLATE=""
[ "$TEMPLATE_NAME" = none ] || TEMPLATE="${TARGET%%/*}/$TEMPLATE_NAME"

# ---------------------------------------------------------------------------- org
if [ "$MODE" = org ]; then
  [ "$PLAN_MODE" = apply ] || { echo "--plan is not supported with --org" >&2; exit 2; }
  ORG="$TARGET"

  section "Actions: default GITHUB_TOKEN = read; Actions may NOT create or approve PRs"
  # Loom never creates or approves PRs with GITHUB_TOKEN (implement opens them with the Claude App
  # token; merge only merges). Allowing it would let any workflow approve a PR and meet the
  # ruleset's review requirement.
  gh api -X PUT "orgs/$ORG/actions/permissions/workflow" \
    -f default_workflow_permissions=read \
    -F can_approve_pull_request_reviews=false >/dev/null

  section "Actions: fork PR workflows need approval for all outside contributors"
  gh api -X PUT "orgs/$ORG/actions/permissions/fork-pr-contributor-approval" \
    -f approval_policy=all_external_contributors >/dev/null

  section "Actions: allowed actions = GitHub-owned, anthropics/*, tunnel49/*, oven-sh/setup-bun"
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

  section "Members: base permission = read; members can't create repos"
  gh api -X PATCH "orgs/$ORG" \
    -f default_repository_permission=read \
    -F members_can_create_repositories=false >/dev/null

  section "Check by hand (no API): see docs/setup.md, 'Manual org steps'"
  section "Done: org $ORG is set up."
  exit 0
fi

# ---------------------------------------------------------------------------- repo
REPO="$TARGET"

# want_settings <description> <json>: PATCH the repo with the keys of <json> that differ from what
# GitHub returns. A key GitHub doesn't return can't be compared: it is set on every apply run and
# noted in the plan.
CURRENT_REPO='{}'
# with_titles <diff> <want>: GitHub checks a commit message default together with its title and
# refuses a message sent alone (422 invalid_squash_commit_setting_combo, 2026-12-10; the API docs
# say the title is "Required when using" the message). So a message goes with its title.
with_titles() {
  jq -c --argjson want "$2" '
    if has("squash_merge_commit_message") then .squash_merge_commit_title = $want.squash_merge_commit_title else . end
    | if has("merge_commit_message") then .merge_commit_title = $want.merge_commit_title else . end
    | with_entries(select(.value != null))' <<<"$1"
}
want_settings() {
  local what="$1" want="$2" diff unread
  if [ "$CURRENT_REPO" = '{}' ]; then   # repo not created yet (plan for --new)
    change "$what: set $(jq -r 'to_entries | map("`\(.key)` \(.value | tostring)") | join(", ")' <<<"$want")" \
      api -X PATCH "repos/$REPO" --input - <<<"$want" >/dev/null
    return
  fi
  # What the plan couldn't read counts as unread while Apply checks the plan (lib/plan.sh).
  local cur="$CURRENT_REPO" k
  for k in $(jq -r 'keys[]' <<<"$want"); do
    if is_blind "repo.$k"; then cur=$(jq -c --arg k "$k" 'del(.[$k])' <<<"$cur"); fi
  done
  diff=$(jq -c --argjson cur "$cur" 'with_entries(select(.key as $k | ($cur | has($k)) and $cur[$k] != .value))' <<<"$want")
  unread=$(jq -c --argjson cur "$cur" 'with_entries(select(.key as $k | $cur | has($k) | not))' <<<"$want")
  for k in $(jq -r 'keys[]' <<<"$unread"); do plan_blind "repo.$k"; done
  if [ "$diff" != '{}' ]; then
    change "$what: $(jq -r --argjson cur "$CURRENT_REPO" 'to_entries | map("`\(.key)` \($cur[.key] | tostring) → \(.value | tostring)") | join(", ")' <<<"$diff")" \
      api -X PATCH "repos/$REPO" --input - <<<"$(with_titles "$diff" "$want")" >/dev/null
  else
    echo "    $what: as configured"
  fi
  if [ "$unread" != '{}' ]; then
    plan_note "$what: GitHub doesn't show $(jq -r 'keys | map("`\(.)`") | join(", ")' <<<"$unread") to this token, so the plan can't compare them; Apply compares them and sets any that differ"
    [ "$PLAN_MODE" = plan ] || api -X PATCH "repos/$REPO" --input - <<<"$unread" >/dev/null
  fi
}

# want_issue_policy: issues may be opened by collaborators only (Settings → General → Issues →
# "Creation allowed by"). GitHub has this only in GraphQL: Repository.issueCreationPolicy and
# updateRepository's input of the same name, ALL or COLLABORATORS_ONLY (GraphQL changelog,
# 2026-06-10 and 2026-07-07); the REST repo API neither shows nor sets it. If the plan's token
# can't read it, it is handled like an unread repo setting (want_settings): noted, and set by Apply.
ISSUE_POLICY=COLLABORATORS_ONLY
set_issue_policy() {
  local id
  id=$(api "repos/$REPO" --jq .node_id)
  api graphql -f query='mutation($id: ID!, $p: IssueCreationPolicy!) {
      updateRepository(input: {repositoryId: $id, issueCreationPolicy: $p}) { repository { issueCreationPolicy } } }' \
    -f id="$id" -f p="$ISSUE_POLICY" >/dev/null ||
    plan_note "GitHub refused to limit issues on $REPO to collaborators (its error is in the log above); set it by hand: Settings → General → Issues → Creation allowed by"
}
want_issue_policy() {
  local what="issues: creation allowed by" cur=""
  if [ "$CURRENT_REPO" = '{}' ]; then   # repo not created yet (plan for --new)
    change "$what: \`$ISSUE_POLICY\`" set_issue_policy
    return
  fi
  if ! is_blind repo.issueCreationPolicy; then
    cur=$(api graphql -f query='query($o: String!, $n: String!) { repository(owner: $o, name: $n) { issueCreationPolicy } }' \
      -f o="${REPO%%/*}" -f n="${REPO#*/}" --jq '.data.repository.issueCreationPolicy // empty' 2>/dev/null) || cur=""
    : > "$PLAN_ERROR"   # a refused read is handled below, not reported as this section's failure
  fi
  if [ -z "$cur" ]; then
    plan_blind repo.issueCreationPolicy
    plan_note "$what: GitHub doesn't show \`issueCreationPolicy\` to this token, so the plan can't compare it; Apply sets it to \`$ISSUE_POLICY\`"
    [ "$PLAN_MODE" = plan ] || set_issue_policy
  elif [ "$cur" != "$ISSUE_POLICY" ]; then
    change "$what: \`$cur\` → \`$ISSUE_POLICY\`" set_issue_policy
  else
    echo "    $what: as configured"
  fi
}

# sub(a; b): every value configured in a is in b (GitHub adds defaults of its own); arrays match
# element by element. norm sorts what GitHub may return in another order.
RULESET_SUB='
  def sub($a; $b): if ($a | type) == "object" then ($b | type) == "object" and all($a | keys[]; . as $k | sub($a[$k]; $b[$k]))
                   elif ($a | type) == "array" then ($b | type) == "array" and ($a | length) == ($b | length) and all(range(0; $a | length); . as $i | sub($a[$i]; $b[$i]))
                   else $a == $b end;
  def norm: .rules |= sort_by(.type)
    | (.rules[] | select(.type == "required_status_checks") | .parameters.required_status_checks) |= sort_by(.context)
    | if .bypass_actors then .bypass_actors |= sort_by(.actor_id) else . end;
'

# apply_ruleset <name>, ruleset JSON on stdin: create it, or update it if any configured value
# differs (values GitHub adds itself are ignored).
apply_ruleset() {
  local name="$1" body id cur
  body=$(cat)
  if [ "$PLAN_MODE" = plan ] && [ "$MODE" = new ]; then
    id=""   # the repo isn't created yet: nothing to list, so the ruleset will be created
  else
    id=$(api "repos/$REPO/rulesets" --jq ".[] | select(.name == \"$name\") | .id" | head -n1)
  fi
  if [ -z "$id" ]; then
    change "ruleset \`$name\`: create ($(jq -r '[.rules[].type] | join(", ")' <<<"$body"))" \
      api -X POST "repos/$REPO/rulesets" --input - <<<"$body" >/dev/null
    return
  fi
  cur=$(api "repos/$REPO/rulesets/$id")
  # GitHub shows a ruleset's bypass list only to a token that can edit the ruleset, so the plan
  # can't compare it: it is left out of the comparison, and Apply's check does the same.
  if [ "$(jq -r '.bypass_actors | type' <<<"$cur")" = null ] || is_blind "ruleset.$name.bypass_actors"; then
    plan_blind "ruleset.$name.bypass_actors"
    plan_note "ruleset $name: GitHub doesn't show its bypass list to this token, so the plan doesn't compare it; Apply sets it if it differs"
    cur=$(jq -c 'del(.bypass_actors)' <<<"$cur")
    body=$(jq -c 'del(.bypass_actors)' <<<"$body")
  fi
  # Subset match: every configured value is present in GitHub's copy; rules compared by type.
  if jq -e --argjson cur "$cur" "$RULESET_SUB"'
      sub(norm | {enforcement, conditions, bypass_actors, rules}; $cur | norm)' <<<"$body" >/dev/null; then
    echo "    ruleset $name: as configured"
  else
    local what
    what=$(jq -rn --argjson want "$body" --argjson cur "$cur" "$RULESET_SUB"'
      ($want.rules | map(.type)) as $w | ($cur.rules | map(.type)) as $c
      | [($w - $c)[] | "add rule \(.)"] + [($c - $w)[] | "remove rule \(.)"]
      + [$want.rules[] as $r | $cur.rules[] | select(.type == $r.type and (sub($r; .) | not)) | "change \(.type)"]
      + (if $want.enforcement != $cur.enforcement then ["enforcement \($cur.enforcement) → \($want.enforcement)"] else [] end)
      + (if sub($want.conditions; $cur.conditions) | not then ["change target branches"] else [] end)
      + (if sub($want.bypass_actors; $cur.bypass_actors) | not then ["change bypass list"] else [] end)
      | if length == 0 then "update" else join(", ") end')
    change "ruleset \`$name\`: $what" api -X PUT "repos/$REPO/rulesets/$id" --input - <<<"$body" >/dev/null
  fi
}

setup_repo() {
  local mode="$MODE"
  if [ "$mode" = new ]; then
    if gh api "repos/$REPO" >/dev/null 2>&1; then
      echo "::error::$REPO already exists; use Setup · Repo settings" >&2; exit 1
    fi
    section "Create $REPO"
    if [ -n "$TEMPLATE" ]; then
      # The template must exist and be marked as one; GitHub's generate call answers a bare 404
      # otherwise, after the run was approved (#113: loom-template didn't exist). Checked in the
      # plan too: the template is public, so the readonly token reads it as Apply's does.
      local is_tpl
      if ! is_tpl=$(gh api "repos/$TEMPLATE" --jq .is_template 2>/dev/null); then
        echo "::error title=No template::$TEMPLATE doesn't exist (or this run's App can't see it), so $REPO can't be created from it. Pick another template, or none for an empty repo." >&2
        exit 1
      fi
      if [ "$is_tpl" != true ]; then
        echo "::error title=Not a template::$TEMPLATE isn't marked as a template repository, so $REPO can't be created from it. Turn on its Settings → General → Template repository (Setup · Repo settings with Template repository ticked does that), or pick none for an empty repo." >&2
        exit 1
      fi
      change "create \`$REPO\` from \`$TEMPLATE\` (public), then set it up as below" create_repo
    else
      change "create \`$REPO\` (public, empty with a README), then set it up as below" create_empty_repo
    fi
    mode=product
  fi
  if [ "$PLAN_MODE" = plan ] && [ "$MODE" = new ]; then
    CURRENT_REPO='{}'
  else
    CURRENT_REPO=$(api "repos/$REPO")
  fi

  plan_section "Repo settings: PRs from collaborators only, delete branch on merge, no wiki" \
    want_settings "repo settings" '{"delete_branch_on_merge": true, "has_wiki": false, "pull_request_creation_policy": "collaborators_only"}'

  plan_section "Issues: created by collaborators only (ADR 0002)" want_issue_policy

  # Only the loom-main ruleset limits main to squash. Other branches (merges inside a flow) may use
  # any method, and get the same PR-title commit.
  plan_section "Merge options: all methods on; default commit = PR title and description (ADR 0011)" \
    want_settings "merge options" '{"allow_squash_merge": true, "allow_merge_commit": true, "allow_rebase_merge": true,
    "allow_auto_merge": false, "squash_merge_commit_title": "PR_TITLE", "squash_merge_commit_message": "PR_BODY",
    "merge_commit_title": "PR_TITLE", "merge_commit_message": "PR_BODY"}'

  # Only when asked (the workflow's "Template repository" box): a run without it leaves the
  # setting as it is, so setting up a template again doesn't unmark it.
  if [ -n "$IS_TEMPLATE" ]; then
    plan_section "Template repository: on" want_settings "template repository" '{"is_template": true}'
  fi

  plan_topic() {
  # A topic, not an org custom property: works on the Free plan, needs no extra App permission
  # (Administration covers topics) and is searchable without one: org:<org> topic:loom.
  local topics
  topics=$(jq -c '.topics // []' <<<"$CURRENT_REPO")
  if jq -e 'index("loom")' <<<"$topics" >/dev/null; then
    echo "    topic loom: set"
  else
    change "topic \`loom\`: add" \
      api -X PUT "repos/$REPO/topics" --input - <<<"$(jq -c '{names: (. + ["loom"] | unique)}' <<<"$topics")" >/dev/null
  fi
  }
  plan_section "Topic loom: marks a Loom repo, so planning and other setup can find it" plan_topic

  plan_labels() {
  local labels='[]'
  [ "$CURRENT_REPO" = '{}' ] || labels=$(api "repos/$REPO/labels?per_page=100")
  label_has() { jq -e --arg n "$1" 'any(.[]; .name == $n)' <<<"$labels" >/dev/null; }
  # Role names (#39): the old weft:* labels are renamed in place, so they stay on their issues.
  rename_label() {
    if label_has "$1" && ! label_has "$2"; then
      change "label \`$1\` → \`$2\` (renamed, stays on its issues)" \
        api -X PATCH "repos/$REPO/labels/${1//:/%3A}" -f new_name="$2" >/dev/null
      labels=$(jq -c --arg a "$1" --arg b "$2" 'map(if .name == $a then .name = $b else . end)' <<<"$labels")
    fi
  }
  want_label() {
    local cur; cur=$(jq -c --arg n "$1" '[.[] | select(.name == $n)][0] // empty' <<<"$labels")
    if [ -z "$cur" ]; then
      change "label \`$1\`: create" gh label create "$1" --repo "$REPO" --color "$2" --description "$3" --force
    elif [ "$(jq -r '"\(.color)|\(.description // "")"' <<<"$cur")" != "$2|$3" ]; then
      change "label \`$1\`: update colour or description" gh label create "$1" --repo "$REPO" --color "$2" --description "$3" --force
    else
      echo "    label $1: as configured"
    fi
  }
  rename_label "weft:queued"  "loom:queued"
  rename_label "weft:weaving" "loom:working"
  rename_label "weft:snagged" "loom:stuck"
  want_label "loom:queued"   "0e8a16" "Ready for the implement agent"
  want_label "loom:working"  "fbca04" "An agent is working on it"
  want_label "loom:stuck"    "d93f0b" "Agent stuck; needs the operator"
  want_label "outdated"      "bfbfbf" "No longer matches what was decided; kept as history"
  want_label "idea"          "d876e3" "Capture kind Idea, as a label so REST search finds it"
  }
  plan_section "Labels" plan_labels

  # Loom's repos are MIT-licensed (docs/setup.md). The script doesn't write files, so a missing
  # LICENSE is a note for the operator, not a change. A repo not created yet gets its template's.
  plan_license() {
  local files_repo="$REPO"
  if [ "$PLAN_MODE" = plan ] && [ "$MODE" = new ]; then
    [ -n "$TEMPLATE" ] || { plan_note "the new repo starts without a LICENSE. Add the MIT license (copy loom's LICENSE)."; return; }
    files_repo="$TEMPLATE"
  fi
  if gh api "repos/$files_repo/contents/LICENSE" >/dev/null 2>&1; then
    echo "    LICENSE: present"
  else
    plan_note "$files_repo has no LICENSE. Add the MIT license (copy loom's LICENSE) in a PR."
  fi
  }
  plan_section "License: a LICENSE file (MIT)" plan_license

  link_project
  rulesets "$mode"
}

create_empty_repo() {
  api -X POST "orgs/${REPO%%/*}/repos" -f name="${REPO#*/}" -F private=false -F auto_init=true >/dev/null
  for _ in $(seq 30); do
    gh api "repos/$REPO/branches/main" >/dev/null 2>&1 && break
    sleep 2
  done
}

create_repo() {
  api -X POST "repos/$TEMPLATE/generate" \
    -f owner="${REPO%%/*}" -f name="${REPO#*/}" -F private=false >/dev/null
  # Generation is asynchronous: wait for the default branch before setting rules on it.
  for _ in $(seq 30); do
    gh api "repos/$REPO/branches/main" >/dev/null 2>&1 && break
    sleep 2
  done
}

# Link the repo to the org's planning project (config/planning.json, ADR 0008), so it shows on the
# repo's Projects tab. Done here, not by planning: linking needs repo rights the planning App
# doesn't have ("Resource not accessible by integration" with Contents read, 2026-12-09).
link_project() {
  local title project config
  config="${PLANNING_CONFIG:-$(dirname "$0")/../config/planning.json}"
  title=$(jq -r .project.title "$config")
  PROJECT_NUMBER=$(jq -r '.project.number // empty' "$config")
  section "Project link: $title"
  if [ "$PLAN_MODE" = plan ] && [ "$MODE" = new ]; then
    change "link \`$REPO\` to the project $title" link_repo_to_project "$title"
    return
  fi
  if [ -z "$PROJECT_NUMBER" ]; then
    plan_note "config/planning.json gives no project.number, so $REPO isn't linked to $title; run Setup · Issue types and project first"
    return
  fi
  if ! project=$(find_project); then
    plan_note "couldn't read project #$PROJECT_NUMBER, so $REPO isn't linked to $title: $(plan_explain || echo "GitHub said: $(cat "$PLAN_ERROR")")"
    return
  fi
  if [ -z "$project" ]; then
    plan_note "no open project #$PROJECT_NUMBER in ${REPO%%/*}; run Setup · Issue types and project first"
    return
  fi
  if jq -e --arg r "${REPO#*/}" '.repositories.nodes | any(.name == $r)' <<<"$project" >/dev/null; then
    echo "    linked to $title"
  else
    change "link \`$REPO\` to the project $title" link_repo_to_project "$title"
  fi
}
# find_project: the project by its number (a rename doesn't change it); empty if closed.
# GitHub's NOT_FOUND for the number means no such project yet (planning creates it): empty too.
find_project() {
  local out
  if ! out=$(api graphql -f query='query($org: String!, $n: Int!) { organization(login: $org) {
      projectV2(number: $n) { id title closed repositories(first: 100) { nodes { name } } } } }' \
      -f org="${REPO%%/*}" -F n="$PROJECT_NUMBER" 2>/dev/null); then
    grep -q 'Could not resolve to a ProjectV2' "$PLAN_ERROR" || return 1
    return 0
  fi
  jq -c '.data.organization.projectV2 // empty | select(.closed | not)' <<<"$out"
}
link_repo_to_project() {
  local pid rid
  pid=$(find_project "$1" | jq -r .id)
  rid=$(api "repos/$REPO" --jq .node_id)
  # Not fatal: the settings and rulesets below matter more than the link.
  api graphql -f query='mutation($p: ID!, $r: ID!) {
      linkProjectV2ToRepository(input: {projectId: $p, repositoryId: $r}) { repository { id } } }' \
    -f p="$pid" -f r="$rid" >/dev/null ||
    plan_note "GitHub refused to link $REPO to $1 (its error is in the log above)"
}

# require_check <context> <app id>: add a required check from that App to $checks (rulesets()).
require_check() {
  checks=$(jq -n --argjson checks "$checks" --argjson app "$2" --arg c "$1" '
    { context: $c, integration_id: $app } as $new
    | if any($checks[]; .type == "required_status_checks")
      then $checks | map(if .type == "required_status_checks"
                         then .parameters.required_status_checks += [$new] else . end)
      else $checks + [{ type: "required_status_checks", parameters: {
             strict_required_status_checks_policy: false, do_not_enforce_on_create: false,
             required_status_checks: [$new] } }]
      end')
}

# has_workflow REPO NAME: the repo has .github/workflows/NAME.yaml, or NAME.yml from before the
# .yaml convention (docs/conventions.md), so repos not yet renamed keep their required checks.
has_workflow() {
  gh api "repos/$1/contents/.github/workflows/$2.yaml" >/dev/null 2>&1 \
    || gh api "repos/$1/contents/.github/workflows/$2.yml" >/dev/null 2>&1
}

rulesets() {
  local mode="$1"
  # Every repo: PR required, 1 approval (stale approvals dismissed on push), squash merges only,
  # linear history (ADR 0011), and the pr-title check once the repo has its pr-title caller. loom
  # too: sessions will open PRs as a machine user (#107), which the operator can approve. Product
  # repos add a green ci from GitHub Actions; the control repo once loom has ci.yaml.
  # Bypass, PR merges only (never direct pushes): operators, i.e. the repository roles Maintain
  # and Admin (ADR 0007), so they can land their own PRs. Role ids: 2 = Maintain, 5 = Admin.
  # GitHub Actions can't be a bypass actor on a repo ruleset (422: "Actor GitHub Actions
  # integration must be part of the ruleset source or owner organization", 2026-12-09); merge
  # meets the rules itself (operator approval + green ci), see docs/setup.md.
  # Which repo's workflow files to look at: a repo that doesn't exist yet gets them from its template.
  local files_repo="$REPO"
  if [ "$PLAN_MODE" = plan ] && [ "$MODE" = new ] && [ -n "$TEMPLATE" ]; then files_repo="$TEMPLATE"; fi
  approvals=1
  if [ "$mode" = product ]; then
    # The required check is the CI job's name: `ci`, or `reed` in a repo that still has its
    # pre-#39 reed.yml (and no ci.yaml), so setting it up again doesn't block its merges.
    # Required only once the repo has a ci workflow, like pr-title below, so a repo that starts
    # empty isn't blocked before it has one.
    check=ci
    if ! has_workflow "$files_repo" ci; then
      if has_workflow "$files_repo" reed; then
        check=reed
        plan_note "$files_repo still has reed.yml, so the required check stays \`reed\`. Rename it to ci.yaml (job ci) and run Setup · Repo settings again."
      else
        check=""
        plan_note "$files_repo has no .github/workflows/ci.yaml, so \`ci\` isn't required yet. Add it (job \`ci\`) and run Setup · Repo settings again."
      fi
    fi
    checks='[]'
    [ -z "$check" ] || checks=$(jq -n --argjson app "$ACTIONS_APP_ID" --arg check "$check" '[{
      type: "required_status_checks",
      parameters: {
        strict_required_status_checks_policy: false,
        do_not_enforce_on_create: false,
        required_status_checks: [ { context: $check, integration_id: $app } ]
      } }]')
  else
    checks='[]'
    # loom's own ci (#91): required once loom has ci.yaml, like pr-title below.
    if has_workflow "$files_repo" ci; then
      checks=$(jq -n --argjson app "$ACTIONS_APP_ID" '[{
        type: "required_status_checks",
        parameters: {
          strict_required_status_checks_policy: false,
          do_not_enforce_on_create: false,
          required_status_checks: [ { context: "ci", integration_id: $app } ]
        } }]')
    fi
  fi

  # pr-title (ADR 0011): loom runs it directly (check `pr-title`); a product repo through its caller
  # (`pr-title / pr-title`). Required only once the workflow is on the default branch, so setting
  # up a repo without it doesn't block every merge.
  if has_workflow "$files_repo" pr-title; then
    if [ "$mode" = product ]; then title_check="pr-title / pr-title"; else title_check=pr-title; fi
    require_check "$title_check" "$ACTIONS_APP_ID"
  else
    plan_note "$files_repo has no .github/workflows/pr-title.yaml, so the PR title check isn't required yet. Add the caller (see loom's pr-title.yaml) and run Setup · Repo settings again."
  fi

  # audit (Proposal #110): Temple's audit, on every PR to main. Pinned to the audit App's id, so a
  # status or check named `audit` from anything else doesn't count. Required once that App exists:
  # loom's audit-dispatch then starts an audit for every PR of every repo with the `loom` topic
  # (set above), so no caller is needed in the repo.
  local audit_app audit_id
  audit_app="${REPO%%/*}-temple-audit"
  if audit_id=$(gh api "apps/$audit_app" --jq .id 2>/dev/null) && [ -n "$audit_id" ]; then
    require_check audit "$audit_id"
  else
    plan_note "The audit App $audit_app doesn't exist (or this token can't see it), so the \`audit\` check isn't required yet. Create it from the bootstrap page (docs/setup.md, Governance audit) and run Setup · Repo settings again."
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

  plan_section "Ruleset loom-main on the default branch" apply_ruleset loom-main <<<"$ruleset"

  # (No update_allows_fetch_and_merge: GitHub leaves out its default, false, so asking for it
  # made the ruleset differ on every run.)
  # Backups of an old main (e.g. backup/main-2026-12-09, kept when main's history was rebuilt)
  # stay exactly as they were. To remove one, delete this ruleset's target first, on purpose.
  plan_section "Ruleset backup on backup/*: read-only, can't be deleted, no bypass" apply_ruleset backup <<'JSON'
  {
    "name": "backup",
    "target": "branch",
    "enforcement": "active",
    "conditions": { "ref_name": { "include": ["refs/heads/backup/*"], "exclude": [] } },
    "bypass_actors": [],
    "rules": [
      { "type": "update" },
      { "type": "deletion" }
    ]
  }
JSON
}

# setup_repos: each repo in turn. With several, every change, note and blind value names its repo
# (lib/plan.sh's PLAN_SCOPE), so one plan and one approval cover them all.
setup_repos() {
  local i
  for i in "${!TARGETS[@]}"; do
    REPO="${TARGETS[$i]}"; MODE="${MODES[$i]}"
    # shellcheck disable=SC2034  # PLAN_SCOPE is read by lib/plan.sh
    if [ "${#TARGETS[@]}" -gt 1 ]; then PLAN_SCOPE="$REPO"; section "Repo $REPO"; fi
    setup_repo
  done
}
plan_run setup_repos
[ "$PLAN_MODE" = plan ] || section "Done: ${TARGETS[*]} set up."
