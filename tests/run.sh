#!/usr/bin/env bash
# Tests for the setup scripts (repo-setup, planning, intake, app-drift) and their Plan → Apply check (ADR 0012),
# against a fake GitHub: tests/fake-gh/gh, serving tests/fixtures/org.json. No token, no network.
# Issue #79.
#
#   tests/run.sh                 every test
#   tests/run.sh <name>…         only these (names as listed by the run)
#   LOOM_ROOT=<dir> tests/run.sh run the tests against another checkout's scripts/ and config/,
#                                such as one from before a fix, to see the test fail there
#
# Each test plays the two tokens of a real run: the Plan with the readonly App ("readonly": reads
# only, and GitHub leaves out what only an admin may see) and Apply with the flow's App ("app"),
# with EXPECT_PLAN_SHA from the plan, as ops.yaml does. Requires: bash, jq, python3.
set -uo pipefail

HERE=$(cd "$(dirname "$0")" && pwd)
LOOM_ROOT=$(cd "${LOOM_ROOT:-$HERE/..}" && pwd)
export PATH="$HERE/fake-gh:$PATH"
WORK=$(mktemp -d); trap 'rm -rf "$WORK"' EXIT

T=""          # the current test's directory
FAILED=()     # tests that failed
PLAN_SHA=""   # from the last plan

# fresh: a new fake GitHub for this test, from the fixture.
fresh() {
  T=$(mktemp -d "$WORK/t.XXXX")
  export FAKE_GH_STATE="$T/state.json" FAKE_GH_LOG="$T/calls.jsonl"
  jq 'del(._comment)' "$HERE/fixtures/org.json" > "$FAKE_GH_STATE"
  : > "$FAKE_GH_LOG"
  # The scripts read this copy of config/planning.json, so a test can change it.
  export PLANNING_CONFIG="$T/planning.json"
  cp "$LOOM_ROOT/config/planning.json" "$PLANNING_CONFIG"
}
# new_project: planning creates the project (#1 in a fresh fake) and the config gets its number.
# Tackler then sets its Status options, of which intake needs Backlog.
new_project() {
  project_number null; setup planning.sh tunnel49; project_number 1
  edit '(.orgs.tunnel49.projects[0].fields[] | select(.name == "Status") | .options) |= [{id: "optBacklog", name: "Backlog", color: "GRAY", description: ""}] + .'
}
# project_number <n|null>: the project.number config/planning.json gives (null: none yet).
project_number() {
  jq --argjson n "$1" 'if $n == null then del(.project.number) else .project.number = $n end' \
    "$PLANNING_CONFIG" > "$T/planning.tmp" && mv "$T/planning.tmp" "$PLANNING_CONFIG"
}
# edit <jq filter>: change the fake GitHub's state, as if someone changed a setting by hand.
edit() { jq "$1" "$FAKE_GH_STATE" > "$T/state.tmp" && mv "$T/state.tmp" "$FAKE_GH_STATE"; }

# plan <script> <args…>: the Plan job. Sets PLAN_SHA; the plan is in $T/plan.md, the log in $T/out.
plan() {
  local script="$1"; shift
  : > "$T/plan.md"
  GH_TOKEN=readonly PLAN_FILE="$T/plan.md" "$LOOM_ROOT/scripts/$script" --plan "$@" > "$T/out" 2>&1
  RC=$?
  PLAN_SHA=$(sed -n 's/^PLAN_SHA=//p' "$T/out" | tail -n1)
}
# apply <script> <args…>: the Apply job, held to the last plan's PLAN_SHA. Log in $T/out, job
# summary in $T/summary.md.
apply() {
  local script="$1"; shift
  : > "$T/summary.md"
  GH_TOKEN=app EXPECT_PLAN_SHA="$PLAN_SHA" GITHUB_STEP_SUMMARY="$T/summary.md" \
    "$LOOM_ROOT/scripts/$script" "$@" > "$T/out" 2>&1
  RC=$?
}
# setup <script> <args…>: plan and apply, as a run with nothing in between; must succeed.
setup() { plan "$@" && apply "$@" && expect_rc 0 "apply: $*"; }

# ------------------------------------------------------------------------------ asserts
fail() {
  echo "    ✗ $1"
  [ -z "${2:-}" ] || sed 's/^/      | /' "$2" | tail -n 25
  OK=1
}
expect_rc() { [ "$RC" = "$1" ] || fail "${2:-the script} exited $RC, expected $1" "$T/out"; }
expect_in() { grep -qF -- "$2" "$1" || fail "${3:-$(basename "$1")} doesn't say: $2" "$1"; }
expect_not_in() { ! grep -qF -- "$2" "$1" || fail "${3:-$(basename "$1")} says: $2" "$1"; }
# expect_no_changes: the plan lists nothing to change (values it couldn't read aside).
expect_no_changes() {
  [ "$RC" = 0 ] || { fail "plan exited $RC" "$T/out"; return; }
  grep -qE '^(No changes: everything already matches\.|Nothing to change in what the plan could read\.)' "$T/plan.md" ||
    fail "${1:-the plan} lists changes" "$T/plan.md"
  [ -n "$PLAN_SHA" ] || fail "${1:-the plan} has no PLAN_SHA" "$T/out"
}
# writes: the write calls made so far, one JSON object per line; `writes_by readonly` only that token's.
writes() { jq -c 'select(.method != "GET" and (.path != "graphql" or (.body.query | ltrimstr(" ") | startswith("mutation"))))' "$FAKE_GH_LOG"; }
expect_readonly_wrote_nothing() {
  local w; w=$(writes | jq -c 'select(.token == "readonly")')
  [ -z "$w" ] || { echo "$w" > "$T/w"; fail "the readonly token was used to write" "$T/w"; }
}

# ------------------------------------------------------------------------------- tests
# Each test is a function named test_<name>. Plans must never write.

test_app_setup_lists_links_to_copy() {
  # The waiting step's name says what to do, but a step name can't be copied or tapped, so the
  # step before it ends its log with each link alone on a line.
  fresh
  mkdir -p "$T/app-setup"
  printf '%s\n' SLUG=tunnel49-loom-app-setup FLOW=app-setup \
    SETTINGS=https://github.com/organizations/tunnel49/settings/apps/tunnel49-loom-app-setup \
    INSTALL=https://github.com/apps/tunnel49-loom-app-setup/installations/new > "$T/app-setup/app.env"
  RUNNER_TEMP="$T" ACTOR=op REPO=tunnel49/loom "$LOOM_ROOT/scripts/app-setup.sh" prepare-show > "$T/out" 2>&1
  RC=$?
  expect_rc 0 "prepare-show"
  grep -qxF "  https://github.com/apps/tunnel49-loom-app-setup/installations/new" "$T/out" ||
    fail "the install link isn't alone on a line" "$T/out"
  grep -qxF "  https://github.com/organizations/tunnel49/settings/apps/tunnel49-loom-app-setup" "$T/out" ||
    fail "the settings link isn't alone on a line" "$T/out"
}

# fake_conversion <slug>: a curl that answers GitHub's one-time code with that App's credentials.
fake_conversion() {
  mkdir -p "$T/bin"
  cat > "$T/bin/curl" <<EOF
#!/usr/bin/env bash
while [ \$# -gt 0 ]; do [ "\$1" != -o ] || out=\$2; shift; done
printf '%s' '{"slug":"$1","client_id":"Iv-new","id":1,"pem":"-----x\\nkey\\n-----y"}' > "\$out"
printf 201
EOF
  chmod +x "$T/bin/curl"
}
app_setup() {  # app_setup <phase> [NAME=value…]
  local phase="$1"; shift
  env PATH="$T/bin:$PATH" RUNNER_TEMP="$T" ACTOR=op REPO=tunnel49/loom "$@" \
    "$LOOM_ROOT/scripts/app-setup.sh" "$phase" > "$T/out" 2>&1
  RC=$?
}

# Scenario: Setting up another App (spec organization-settings).
test_app_setup_signs_in_through_the_settings_app() {
  fresh
  fake_conversion tunnel49-loom-intake
  app_setup convert CODE=abc APP_SETUP_CLIENT_ID=Iv-settings
  expect_rc 0 "convert"
  expect_in "$T/app-setup/app.env" "SIGNIN_CLIENT=Iv-settings"
}

# Scenario: No App in the settings (spec organization-settings).
test_app_setup_without_its_app_in_the_settings() {
  fresh
  fake_conversion tunnel49-loom-intake
  app_setup convert CODE=abc APP_SETUP_CLIENT_ID=
  expect_rc 1 "convert"
  expect_in "$T/out" "APP_SETUP_CLIENT_ID is missing"
  [ ! -s "$FAKE_GH_LOG" ] || fail "it called GitHub" "$FAKE_GH_LOG"
}

# Scenario: Setting up app-setup's own App (spec organization-settings).
test_app_setup_says_where_its_own_app_goes() {
  fresh
  fake_conversion tunnel49-loom-app-setup
  app_setup convert CODE=abc APP_SETUP_CLIENT_ID=Iv-old
  expect_rc 0 "convert"
  echo a-token > "$T/app-setup/user.token"
  app_setup store
  expect_rc 0 "store"
  expect_in "$T/out" "APP_SETUP_CLIENT_ID=Iv-new"
  expect_in "$T/out" "settings.env on the branch environment"
  [ -z "$(writes)" ] || fail "it changed something in GitHub" "$FAKE_GH_LOG"
}

test_repo_setup_control_round_trip() {
  # A plan, an Apply held to it, and then nothing left to do: the second plan is empty. Catches
  # settings that never settle, like the backup ruleset's update_allows_fetch_and_merge (#74).
  fresh
  new_project
  setup repo-setup.sh --control tunnel49/loom
  expect_in "$T/out" "ruleset \`backup\`: create"
  plan repo-setup.sh --control tunnel49/loom
  expect_no_changes "the second plan"
  expect_readonly_wrote_nothing
}

test_repo_setup_control_requires_its_ci() {
  # loom's own ci is required once loom has ci.yaml (#91), and not before, so a set-up run before
  # the workflow merges doesn't block every PR.
  fresh
  new_project
  setup repo-setup.sh --control tunnel49/loom
  jq -e '[.repos["tunnel49/loom"].rulesets[] | select(.name == "loom-main") | .rules[]
          | select(.type == "required_status_checks") | .parameters.required_status_checks[].context] == ["pr-title"]' \
    "$FAKE_GH_STATE" >/dev/null || fail "loom-main requires more than pr-title before loom has ci.yaml"
  edit '.repos["tunnel49/loom"].files += [".github/workflows/ci.yaml"]'
  plan repo-setup.sh --control tunnel49/loom
  expect_in "$T/plan.md" "ruleset \`loom-main\`: change required_status_checks"
  apply repo-setup.sh --control tunnel49/loom
  expect_rc 0 "Apply"
  jq -e '[.repos["tunnel49/loom"].rulesets[] | select(.name == "loom-main") | .rules[]
          | select(.type == "required_status_checks") | .parameters.required_status_checks[].context] == ["ci", "pr-title"]' \
    "$FAKE_GH_STATE" >/dev/null || fail "loom-main doesn't require ci and pr-title"
  plan repo-setup.sh --control tunnel49/loom
  expect_no_changes "the plan after requiring ci"
}

test_repo_setup_control_requires_an_approval() {
  # Every repo needs 1 approval, loom included: sessions open PRs as a machine user (#107) that
  # the operator approves.
  fresh
  new_project
  setup repo-setup.sh --control tunnel49/loom
  jq -e '[.repos["tunnel49/loom"].rulesets[] | select(.name == "loom-main") | .rules[]
          | select(.type == "pull_request") | .parameters
          | (.required_approving_review_count == 1 and .dismiss_stale_reviews_on_push == true)] == [true]' \
    "$FAKE_GH_STATE" >/dev/null || fail "loom-main doesn't require 1 approval"
}

test_repo_setup_product_round_trip() {
  fresh
  new_project
  setup repo-setup.sh tunnel49/loom-e2e
  expect_in "$T/out" "label \`weft:queued\` → \`loom:queued\`"
  plan repo-setup.sh tunnel49/loom-e2e
  expect_no_changes "the second plan"
  jq -e '.repos["tunnel49/loom-e2e"].rulesets[] | select(.name == "loom-main")
         | .rules[] | select(.type == "required_status_checks")
         | [.parameters.required_status_checks[].context] == ["ci", "pr-title / pr-title"]' "$FAKE_GH_STATE" >/dev/null ||
    fail "loom-main doesn't require ci and pr-title / pr-title"
  expect_readonly_wrote_nothing
}

test_repo_setup_outdated_label() {
  # Every Loom repo gets the label `outdated`, for an issue that no longer matches what was
  # decided and is kept as history.
  fresh
  new_project
  setup repo-setup.sh tunnel49/loom-e2e
  jq -e '.repos["tunnel49/loom-e2e"].labels | any(.name == "outdated")' "$FAKE_GH_STATE" >/dev/null ||
    fail "repo-setup didn't create the label outdated"
}

test_repo_setup_idea_label() {
  # Every Loom repo gets the label `idea`, which mirrors Capture kind Idea so REST search finds
  # ideas (#307).
  fresh
  new_project
  setup repo-setup.sh tunnel49/loom-e2e
  jq -e '.repos["tunnel49/loom-e2e"].labels | any(.name == "idea")' "$FAKE_GH_STATE" >/dev/null ||
    fail "repo-setup didn't create the label idea"
}

test_repo_setup_accepts_yml_workflows() {
  # A repo whose workflows still end in .yml, from before the .yaml convention, keeps ci and
  # pr-title required: setting it up again mustn't drop its checks.
  fresh
  new_project
  edit '.repos["tunnel49/loom-e2e"].files = [".github/workflows/ci.yml", ".github/workflows/pr-title.yml"]'
  setup repo-setup.sh tunnel49/loom-e2e
  jq -e '.repos["tunnel49/loom-e2e"].rulesets[] | select(.name == "loom-main")
         | .rules[] | select(.type == "required_status_checks")
         | [.parameters.required_status_checks[].context] == ["ci", "pr-title / pr-title"]' "$FAKE_GH_STATE" >/dev/null ||
    fail "loom-main doesn't require ci and pr-title / pr-title for .yml workflows"
}

test_repo_setup_hidden_settings_match_apply() {
  # The readonly token doesn't see the merge settings, Apply's token does. Apply must hold the run
  # to the plan without refusing it for what only Apply can see (#69, #73, #74).
  fresh
  new_project
  setup repo-setup.sh --control tunnel49/loom
  edit '.repos["tunnel49/loom"].settings.allow_rebase_merge = false'
  plan repo-setup.sh --control tunnel49/loom
  [[ "$PLAN_SHA" == *+*repo.allow_rebase_merge* ]] || fail "PLAN_SHA doesn't name the values the plan couldn't read: $PLAN_SHA" "$T/out"
  # The only difference is one the plan can't see: the plan must not say "No changes", or ops
  # skips Apply and the drift is never fixed (#85).
  expect_not_in "$T/plan.md" "No changes"
  expect_in "$T/plan.md" "Nothing to change in what the plan could read."
  expect_in "$T/out" "PLAN_BLIND=1"
  apply repo-setup.sh --control tunnel49/loom
  expect_rc 0 "Apply"
  expect_not_in "$T/out" "Changed since the plan"
  jq -e '.repos["tunnel49/loom"].settings.allow_rebase_merge == true' "$FAKE_GH_STATE" >/dev/null ||
    fail "Apply didn't set allow_rebase_merge back"
  # What Apply changed beyond the approved plan is named in its summary (#85).
  expect_in "$T/summary.md" "Not in the plan you approved"
  expect_in "$T/summary.md" "merge options: \`allow_rebase_merge\` false → true"
}

test_repo_setup_issues_from_collaborators_only() {
  # Only collaborators may open issues (ADR 0002). GitHub has the setting only in GraphQL
  # (issueCreationPolicy): the plan reads it and shows the change, Apply sets it, then it settles.
  fresh
  new_project
  plan repo-setup.sh tunnel49/loom-e2e
  expect_in "$T/plan.md" "issues: creation allowed by: \`ALL\` → \`COLLABORATORS_ONLY\`"
  apply repo-setup.sh tunnel49/loom-e2e
  expect_rc 0 "Apply"
  jq -e '.repos["tunnel49/loom-e2e"].issue_creation_policy == "COLLABORATORS_ONLY"' "$FAKE_GH_STATE" >/dev/null ||
    fail "Apply didn't limit issues to collaborators"
  # Changed back by hand: the next plan shows it again.
  edit '.repos["tunnel49/loom-e2e"].issue_creation_policy = "ALL"'
  plan repo-setup.sh tunnel49/loom-e2e
  expect_in "$T/plan.md" "issues: creation allowed by: \`ALL\` → \`COLLABORATORS_ONLY\`"
  expect_readonly_wrote_nothing
}

test_repo_setup_issue_policy_hidden_from_plan() {
  # If the readonly token can't read the policy, the plan says so and Apply, held to that plan,
  # still sets it and names it in its summary.
  fresh
  new_project
  edit '.repos["tunnel49/loom-e2e"].hide_issue_policy_from_readonly = true'
  plan repo-setup.sh tunnel49/loom-e2e
  [[ "$PLAN_SHA" == *+*repo.issueCreationPolicy* ]] || fail "PLAN_SHA doesn't name the unread issue policy: $PLAN_SHA" "$T/out"
  expect_in "$T/plan.md" "doesn't show \`issueCreationPolicy\` to this token"
  apply repo-setup.sh tunnel49/loom-e2e
  expect_rc 0 "Apply"
  expect_not_in "$T/out" "Changed since the plan"
  jq -e '.repos["tunnel49/loom-e2e"].issue_creation_policy == "COLLABORATORS_ONLY"' "$FAKE_GH_STATE" >/dev/null ||
    fail "Apply didn't limit issues to collaborators"
  expect_in "$T/summary.md" "issues: creation allowed by: \`ALL\` → \`COLLABORATORS_ONLY\`"
}

test_repo_setup_issue_policy_refused() {
  # If GitHub refuses the issue setting, Apply says so and still sets up the rest.
  fresh
  new_project
  edit '.repos["tunnel49/loom-e2e"].refuse_issue_policy = true'
  plan repo-setup.sh tunnel49/loom-e2e
  apply repo-setup.sh tunnel49/loom-e2e
  expect_rc 0 "Apply"
  expect_in "$T/out" "GitHub refused to limit issues on tunnel49/loom-e2e to collaborators"
  jq -e '.repos["tunnel49/loom-e2e"].labels | any(.name == "loom:stuck")' "$FAKE_GH_STATE" >/dev/null ||
    fail "Apply stopped before the labels"
}

test_repo_setup_several_repos() {
  # Several repos in one plan and one Apply: each line names its repo, --control applies only to
  # the repo after it, and a value only one repo's plan couldn't read doesn't refuse the run.
  fresh
  new_project
  edit '.repos["tunnel49/loom-e2e"].hide_issue_policy_from_readonly = true'
  plan repo-setup.sh tunnel49/loom-e2e --control tunnel49/loom tunnel49/loom-template
  expect_in "$T/plan.md" "\`tunnel49/loom-e2e\`: label \`weft:queued\` → \`loom:queued\`"
  expect_in "$T/plan.md" "\`tunnel49/loom\`: issues: creation allowed by: \`ALL\` → \`COLLABORATORS_ONLY\`"
  expect_in "$T/plan.md" "\`tunnel49/loom-template\`: ruleset \`loom-main\`: create"
  expect_in "$T/plan.md" "\`tunnel49/loom-e2e\`: issues: creation allowed by: GitHub doesn't show"
  [[ "$PLAN_SHA" == *tunnel49/loom-e2e:repo.issueCreationPolicy* ]] || fail "PLAN_SHA doesn't scope the blind key: $PLAN_SHA" "$T/out"
  [[ "$PLAN_SHA" != *tunnel49/loom:repo.issueCreationPolicy* ]] || fail "loom's issue policy marked unread" "$T/out"
  apply repo-setup.sh tunnel49/loom-e2e --control tunnel49/loom tunnel49/loom-template
  expect_rc 0 "Apply"
  expect_not_in "$T/out" "Changed since the plan"
  for r in loom loom-e2e loom-template; do
    jq -e --arg r "tunnel49/$r" '.repos[$r].issue_creation_policy == "COLLABORATORS_ONLY"' "$FAKE_GH_STATE" >/dev/null ||
      fail "$r: issues not limited to collaborators"
  done
  # loom is the control repo (only pr-title before it has ci.yml); the others are products.
  jq -e '[.repos["tunnel49/loom"].rulesets[] | select(.name == "loom-main") | .rules[]
          | select(.type == "required_status_checks") | .parameters.required_status_checks[].context] == ["pr-title"]' \
    "$FAKE_GH_STATE" >/dev/null || fail "loom didn't get the control ruleset"
  jq -e '[.repos["tunnel49/loom-template"].rulesets[] | select(.name == "loom-main") | .rules[]
          | select(.type == "required_status_checks") | .parameters.required_status_checks[].context] == ["ci", "pr-title / pr-title"]' \
    "$FAKE_GH_STATE" >/dev/null || fail "loom-template didn't get the product ruleset"
  edit '.repos["tunnel49/loom-e2e"].hide_issue_policy_from_readonly = false'
  plan repo-setup.sh tunnel49/loom-e2e --control tunnel49/loom tunnel49/loom-template
  expect_no_changes "the second plan"
  expect_readonly_wrote_nothing
}

test_repo_setup_commit_message_sent_with_title() {
  # Only the squash commit message differs: GitHub refuses it without its title (422, #77).
  fresh
  new_project
  setup repo-setup.sh --control tunnel49/loom
  edit '.repos["tunnel49/loom"].settings.squash_merge_commit_message = "BLANK"'
  plan repo-setup.sh --control tunnel49/loom
  apply repo-setup.sh --control tunnel49/loom
  expect_rc 0 "Apply"
  expect_not_in "$T/out" "invalid_squash_commit_setting_combo"
  writes | jq -e -s 'any(.[]; .method == "PATCH" and .path == "repos/tunnel49/loom"
      and .body.squash_merge_commit_message == "PR_BODY" and .body.squash_merge_commit_title == "PR_TITLE")' >/dev/null ||
    fail "Apply didn't send the squash commit message with its title"
}

test_repo_setup_refuses_a_stale_plan() {
  # Something the plan could see changed between Plan and Apply: nothing is applied.
  fresh
  new_project
  setup repo-setup.sh --control tunnel49/loom
  plan repo-setup.sh --control tunnel49/loom
  edit '.repos["tunnel49/loom"].settings.has_wiki = true'
  : > "$FAKE_GH_LOG"
  apply repo-setup.sh --control tunnel49/loom
  expect_rc 1 "Apply"
  expect_in "$T/out" "Changed since the plan"
  [ -z "$(writes)" ] || fail "Apply wrote after refusing the plan"
}

test_repo_setup_new_repo() {
  fresh
  new_project
  plan repo-setup.sh --new tunnel49/loom-new
  # The plan is complete before the repo exists: both rulesets created, the template's workflows
  # found, no 404 blamed on the readonly App (#86). So Apply can hold the run to it.
  [ -n "$PLAN_SHA" ] || fail "the plan for a new repo is incomplete" "$T/plan.md"
  expect_in "$T/plan.md" "ruleset \`loom-main\`: create"
  expect_in "$T/plan.md" "ruleset \`backup\`: create"
  expect_not_in "$T/plan.md" "pr-title.yaml"
  apply repo-setup.sh --new tunnel49/loom-new
  expect_rc 0 "Apply"
  plan repo-setup.sh tunnel49/loom-new
  expect_no_changes "the plan after creating the repo"
}

test_repo_setup_requires_audit_from_its_app() {
  # Proposal #110: `audit` is required once the audit App exists, pinned to that App's id so an
  # `audit` from anything else doesn't count. Before it exists, the plan says why it isn't.
  fresh
  new_project
  setup repo-setup.sh tunnel49/loom-e2e
  expect_in "$T/summary.md" "tunnel49-temple-audit doesn't exist"
  edit '.apps["tunnel49-temple-audit"] = {id: 4242, permissions: {checks: "write", pull_requests: "read", metadata: "read"}, events: []}'
  plan repo-setup.sh tunnel49/loom-e2e
  expect_in "$T/plan.md" "ruleset \`loom-main\`: change required_status_checks"
  apply repo-setup.sh tunnel49/loom-e2e
  expect_rc 0 "Apply"
  jq -e '[.repos["tunnel49/loom-e2e"].rulesets[] | select(.name == "loom-main") | .rules[]
          | select(.type == "required_status_checks") | .parameters.required_status_checks[]]
         | any(.context == "audit" and .integration_id == 4242)' "$FAKE_GH_STATE" >/dev/null ||
    fail "loom-main doesn't require audit from the audit App"
  plan repo-setup.sh tunnel49/loom-e2e
  expect_no_changes "the plan after requiring audit"
  # loom itself too, as the control repo.
  setup repo-setup.sh --control tunnel49/loom
  jq -e '[.repos["tunnel49/loom"].rulesets[] | select(.name == "loom-main") | .rules[]
          | select(.type == "required_status_checks") | .parameters.required_status_checks[].context] | index("audit")' \
    "$FAKE_GH_STATE" >/dev/null || fail "loom's loom-main doesn't require audit"
  expect_readonly_wrote_nothing
}

# audit_dispatch [<repo>#<pr>]: run audit-dispatch.sh as its workflow does. Log in $T/out.
audit_dispatch() { GH_TOKEN=app DISPATCH_TOKEN=app "$LOOM_ROOT/scripts/audit-dispatch.sh" tunnel49 "$@" > "$T/out" 2>&1; RC=$?; }
# open PRs on loom-e2e: #1 new, #2 audited by the audit App, #3 has an `audit` from someone
# else, #4 is already queued in temple, #5 targets another branch, #6 is closed.
audit_fixture() {
  edit '.repos["tunnel49/loom-e2e"].topics = ["loom"]
    | .repos["tunnel49/temple"] = {node_id: "R_t", settings: {}, topics: [], workflow_runs: {"audit.yaml": [
        {display_title: "audit loom-e2e#4 4444444444444444444444444444444444444444", status: "queued"},
        {display_title: "audit loom-e2e#1 0000000000000000000000000000000000000000", status: "completed"}]}}
    | .repos["tunnel49/loom-e2e"].pulls = [
        {number: 1, head_sha: "1111111111111111111111111111111111111111"},
        {number: 2, head_sha: "2222222222222222222222222222222222222222"},
        {number: 3, head_sha: "3333333333333333333333333333333333333333"},
        {number: 4, head_sha: "4444444444444444444444444444444444444444"},
        {number: 5, head_sha: "5555555555555555555555555555555555555555", base: "feature"},
        {number: 6, head_sha: "6666666666666666666666666666666666666666", state: "closed"}]
    | .repos["tunnel49/loom-e2e"].check_runs = {
        "2222222222222222222222222222222222222222": [{name: "audit", app: "tunnel49-temple-audit"}],
        "3333333333333333333333333333333333333333": [{name: "audit", app: "github-actions"}]}'
}
dispatched() { jq -c '[.repos["tunnel49/temple"].dispatches // [] | .[] | "\(.inputs.repo)#\(.inputs.pr) \(.inputs.sha[0:7])"]' "$FAKE_GH_STATE"; }

test_audit_dispatch_starts_missing_audits() {
  fresh; audit_fixture
  audit_dispatch
  expect_rc 0 "audit-dispatch"
  local got; got=$(dispatched)
  # #3's `audit` isn't from the audit App, so it doesn't count.
  [ "$got" = '["loom-e2e#1 1111111","loom-e2e#3 3333333"]' ] || { echo "$got" > "$T/got"; fail "dispatched the wrong PRs" "$T/got"; }
  jq -e '.repos["tunnel49/temple"].dispatches | all(.ref == "main" and .workflow == "audit.yaml")' "$FAKE_GH_STATE" >/dev/null ||
    fail "not dispatched on temple's main audit.yaml"
}

test_audit_dispatch_skips_repos_listed_by_name() {
  # #155: tackler is on the project by name, not by topic. It is private, so loom's GITHUB_TOKEN
  # can't read it, and temple's run names are public: audit-dispatch must leave it alone.
  fresh; audit_fixture
  edit '.repos["tunnel49/tackler"].pulls = [{number: 9, head_sha: "9999999999999999999999999999999999999999"}]'
  audit_dispatch
  expect_rc 0 "audit-dispatch"
  expect_not_in "$T/out" "tackler"
  [ "$(dispatched)" = '["loom-e2e#1 1111111","loom-e2e#3 3333333"]' ] || fail "dispatched a PR outside the topic's repos"
}

test_audit_dispatch_reruns_one_pr() {
  fresh; audit_fixture
  audit_dispatch "loom-e2e#2"
  expect_rc 0 "audit-dispatch"
  [ "$(dispatched)" = '["loom-e2e#2 2222222"]' ] || fail "didn't re-audit loom-e2e#2"
  audit_dispatch 'loom-e2e; rm -rf /#2'
  expect_rc 1 "audit-dispatch with a bad PR"
}

test_repo_setup_new_repo_without_the_template() {
  # tunnel49/loom-template didn't exist: GitHub answered the generate call with a bare 404, after
  # the run had been approved (#113). A missing template, or a repo not marked as one, must stop
  # the plan; template none creates an empty repo instead.
  local t
  for t in missing not-a-template; do
    fresh
    new_project
    if [ "$t" = missing ]; then edit 'del(.repos["tunnel49/loom-template"])'
    else edit '.repos["tunnel49/loom-template"].settings.is_template = false'; fi
    plan repo-setup.sh --new tunnel49/temple
    expect_in "$T/out" "PLAN_FAILED=1" "($t) the plan"
    apply repo-setup.sh --new tunnel49/temple
    expect_rc 1 "($t) Apply"
    jq -e '.repos | has("tunnel49/temple") | not' "$FAKE_GH_STATE" >/dev/null || fail "($t) the repo was created anyway"
  done
  expect_in "$T/out" "isn't marked as a template repository"
  # An empty repo: no checks required until it has ci.yaml.
  fresh
  new_project
  edit 'del(.repos["tunnel49/loom-template"])'
  plan repo-setup.sh --new --template none tunnel49/temple
  expect_in "$T/plan.md" "create \`tunnel49/temple\` (public, empty with a README)"
  apply repo-setup.sh --new --template none tunnel49/temple
  expect_rc 0 "Apply"
  jq -e '.repos["tunnel49/temple"].settings.private == false' "$FAKE_GH_STATE" >/dev/null || fail "temple wasn't created public"
  jq -e '[.repos["tunnel49/temple"].rulesets[] | select(.name == "loom-main") | .rules[]
          | select(.type == "required_status_checks")] == []' "$FAKE_GH_STATE" >/dev/null ||
    fail "loom-main requires checks that an empty repo can't pass"
  plan repo-setup.sh tunnel49/temple
  expect_no_changes "the plan after creating the repo"
  edit '.repos["tunnel49/temple"].files += [".github/workflows/ci.yaml"]'
  setup repo-setup.sh tunnel49/temple
  jq -e '[.repos["tunnel49/temple"].rulesets[] | select(.name == "loom-main") | .rules[]
          | select(.type == "required_status_checks") | .parameters.required_status_checks[].context] == ["ci"]' \
    "$FAKE_GH_STATE" >/dev/null || fail "loom-main doesn't require ci once the repo has ci.yaml"
  # loom-template itself, the same way, marked as a template with --is-template.
  setup repo-setup.sh --new --template none --is-template tunnel49/loom-template
  jq -e '.repos["tunnel49/loom-template"].settings.is_template == true' "$FAKE_GH_STATE" >/dev/null ||
    fail "loom-template wasn't marked as a template"
  # Another template by name.
  setup repo-setup.sh --new --template loom-template tunnel49/other
  expect_in "$T/out" "from \`tunnel49/loom-template\`"
}

test_repo_setup_marks_a_template_only_when_asked() {
  # The "Template repository" box: any repo can be marked; a run without the box leaves the
  # setting as it is (it used to depend on the name loom-template).
  fresh
  new_project
  setup repo-setup.sh --is-template tunnel49/loom-e2e
  jq -e '.repos["tunnel49/loom-e2e"].settings.is_template == true' "$FAKE_GH_STATE" >/dev/null ||
    fail "loom-e2e wasn't marked as a template"
  plan repo-setup.sh tunnel49/loom-e2e
  expect_no_changes "a plan without the box"
  edit '.repos["tunnel49/loom-template"].settings.is_template = false'
  setup repo-setup.sh tunnel49/loom-template
  jq -e '.repos["tunnel49/loom-template"].settings.is_template == false' "$FAKE_GH_STATE" >/dev/null ||
    fail "loom-template was marked by its name"
}

test_repo_setup_notes_a_missing_license() {
  # Loom's repos are MIT-licensed: the plan notes a repo without a LICENSE, and stops noting it
  # once the file is there. A note, not a change: the plan still matches.
  fresh
  new_project
  setup repo-setup.sh tunnel49/loom-e2e
  plan repo-setup.sh tunnel49/loom-e2e
  expect_in "$T/plan.md" "tunnel49/loom-e2e has no LICENSE"
  expect_no_changes "the plan without a LICENSE"
  edit '.repos["tunnel49/loom-e2e"].files += ["LICENSE"]'
  plan repo-setup.sh tunnel49/loom-e2e
  expect_not_in "$T/plan.md" "no LICENSE"
  # A new repo gets its template's LICENSE.
  edit '.repos["tunnel49/loom-template"].files += ["LICENSE"]'
  plan repo-setup.sh --new tunnel49/loom-new
  expect_not_in "$T/plan.md" "no LICENSE"
}

test_planning_round_trip() {
  fresh
  project_number null
  edit '.repos["tunnel49/loom"].topics = ["loom"]'
  plan planning.sh tunnel49
  expect_in "$T/plan.md" "project \`Weave\`: create"
  expect_in "$T/plan.md" "issue type \`Theme\`: create"
  expect_in "$T/plan.md" "project items: add 3 open issue(s): loom#1, tackler#2, weave#3"
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  # tackler and weave are on the project by name and Repo settings never runs on them, so their
  # missing links are no warning; loom's (topic) still is.
  expect_not_in "$T/out" "tackler isn't linked"
  expect_not_in "$T/out" "weave isn't linked"
  expect_in "$T/out" "loom isn't linked to the project yet"
  # The run says which number to put in the config; the next runs find the project by it.
  expect_in "$T/out" 'Set "number": 1 under project in config/planning.json'
  project_number 1
  plan planning.sh tunnel49
  expect_no_changes "the second plan"
  # The project's workflows can't be switched by the API, and the readonly token can't see them.
  expect_in "$T/plan.md" "built-in workflows not compared"
  jq -e '.orgs.tunnel49.projects[0].items == ["I_loom_1", "I_tackler_2", "I_weave_3"]' \
    "$FAKE_GH_STATE" >/dev/null || fail "the project doesn't have the open issues"
  expect_readonly_wrote_nothing
}

test_planning_turns_off_signal_and_idea() {
  # Signal and Idea were folded into Capture and its Capture kind field (#252, #255): planning
  # turns the two types off and never deletes them, so closed issues keep their type.
  fresh
  new_project
  edit '.orgs.tunnel49.issue_types += [{id: 90, name: "Signal", description: "Old", color: "orange", is_enabled: true},
                                       {id: 91, name: "Idea", description: "Old", color: "pink", is_enabled: true}]'
  plan planning.sh tunnel49
  expect_in "$T/plan.md" "issue type \`Signal\`: update (enabled: false)"
  expect_in "$T/plan.md" "issue type \`Idea\`: update (enabled: false)"
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  jq -e '[.orgs.tunnel49.issue_types[] | select(.name == "Signal" or .name == "Idea") | .is_enabled] == [false, false]' \
    "$FAKE_GH_STATE" >/dev/null || fail "Signal and Idea are still on, or were deleted" "$FAKE_GH_STATE"
}

test_planning_turns_on_the_task_type_for_child_work() {
  # Stories are units of value; the work under them gets GitHub's Task type back, as sub-issues
  # only (#246). The org already has Task (GitHub creates it), so planning updates it in place.
  fresh
  project_number null
  plan planning.sh tunnel49
  expect_in "$T/plan.md" "issue type \`Task\`: update (enabled: true)"
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  jq -e '[.orgs.tunnel49.issue_types[] | select(.name == "Task")]
         | length == 1 and .[0].id == 1 and .[0].is_enabled == true and .[0].color == "gray"
           and (.[0].description | test("sub-issue"))' \
    "$FAKE_GH_STATE" >/dev/null || fail "the org's Task type isn't enabled, gray and described as a sub-issue"
  project_number 1
  plan planning.sh tunnel49
  expect_not_in "$T/plan.md" "issue type \`Task\`"
}

test_planning_turns_off_the_change_type() {
  # A Task is one change, so the Change type is retired (#264). It is turned off, never
  # deleted: an issue that used it keeps it.
  fresh
  edit '.orgs.tunnel49.issue_types += [{"id": 9, "name": "Change", "description": "One OpenSpec change", "color": "blue", "is_enabled": true}]'
  project_number null
  plan planning.sh tunnel49
  expect_in "$T/plan.md" "issue type \`Change\`: update (enabled: false)"
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  jq -e '[.orgs.tunnel49.issue_types[] | select(.name == "Change")]
         | length == 1 and .[0].id == 9 and .[0].is_enabled == false' \
    "$FAKE_GH_STATE" >/dev/null || fail "the org's Change type is not kept and turned off"
}

test_planning_turns_off_the_goal_type() {
  # Themes took over what Goals were for (#812). The type is turned off, never deleted: an issue
  # that used it keeps it.
  fresh
  new_project
  edit '.orgs.tunnel49.issue_types += [{"id": 9, "name": "Goal", "description": "What a release needs", "color": "blue", "is_enabled": true}]'
  plan planning.sh tunnel49
  expect_in "$T/plan.md" "issue type \`Goal\`: update (enabled: false)"
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  jq -e '[.orgs.tunnel49.issue_types[] | select(.name == "Goal")]
         | length == 1 and .[0].id == 9 and .[0].is_enabled == false' \
    "$FAKE_GH_STATE" >/dev/null || fail "the org's Goal type is not kept and turned off"
}

test_planning_leaves_the_projects_settings_to_tackler() {
  # Scenario "Settings and views that loom doesn't know" (spec planning-project, #344): Tackler
  # keeps the title, short description, Status options and views. A renamed project is still
  # found by its number, so no second one is created.
  fresh
  new_project
  edit '.orgs.tunnel49.projects[0] |= (.title = "Renamed" | .shortDescription = "Set elsewhere"
    | (.fields[] | select(.name == "Status") | .options) = [{id: "opt1", name: "Waiting", color: "PINK", description: "Not loom'"'"'s"}]
    | .views = [{id: "PVTV_1", name: "By type", layout: "BOARD_LAYOUT", filter: "is:closed"},
                {id: "PVTV_2", name: "Made elsewhere", layout: "TABLE_LAYOUT", filter: null}])'
  # The issues have one of those options, so intake has no Status to give.
  edit '.orgs.tunnel49.projects[0].statuses = {I_tackler_2: "Waiting", I_weave_3: "Waiting"}'
  local before
  before=$(jq -cS '.orgs.tunnel49.projects' "$FAKE_GH_STATE")
  intake tunnel49
  expect_rc 0 "intake with the project renamed"
  plan planning.sh tunnel49
  expect_rc 0 "the plan"
  expect_no_changes "the plan with settings loom doesn't know"
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  [ "$(jq -cS '.orgs.tunnel49.projects' "$FAKE_GH_STATE")" = "$before" ] ||
    fail "the project's settings or views changed, or a second project was created" "$FAKE_GH_STATE"
}

test_planning_finds_copied_workflows() {
  # A built-in workflow can be duplicated on the project (Auto-add, once per repo). Every copy
  # counts: one switched on is a step by hand, and so is the copy itself.
  fresh
  new_project
  edit '.orgs.tunnel49.projects[0].workflows += [["Auto-add to project", true], ["Auto-add to project (loom-e2e)", false]]'
  plan planning.sh tunnel49
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  expect_in "$T/out" "workflow 'Auto-add to project': turn it off under Workflows"
  expect_in "$T/out" "workflow 'Auto-add to project' is on the project 2 times"
  expect_in "$T/out" "workflow 'Auto-add to project (loom-e2e)' (enabled=false) is not in config/planning.json"
}

test_planning_stops_without_the_numbered_project() {
  # A configured number that doesn't resolve stops the run with GitHub's message: creating a
  # project then would leave the config pointing at nothing.
  fresh
  plan planning.sh tunnel49
  [ -z "$PLAN_SHA" ] || fail "the plan is complete, so Apply could run it" "$T/out"
  expect_in "$T/out" "Can't read project #2 of tunnel49"
  expect_in "$T/out" "Could not resolve to a ProjectV2 with the number 2"
  jq -e '.orgs.tunnel49.projects == []' "$FAKE_GH_STATE" >/dev/null || fail "a project was created"
}

test_repo_setup_links_the_numbered_project() {
  fresh
  new_project
  edit '.orgs.tunnel49.projects[0].title = "Renamed by hand"'
  plan repo-setup.sh --control tunnel49/loom
  expect_in "$T/plan.md" "link \`tunnel49/loom\` to the project Weave"
  apply repo-setup.sh --control tunnel49/loom
  jq -e '.orgs.tunnel49.projects[0].repositories == ["loom"]' "$FAKE_GH_STATE" >/dev/null ||
    fail "loom isn't linked to the numbered project" "$T/out"
}

# intake: run intake.sh as the intake workflow does, with the intake App's token. Log in $T/out.
intake() { GH_TOKEN=app "$LOOM_ROOT/scripts/intake.sh" "$@" > "$T/out" 2>&1; RC=$?; }

test_planning_apply_after_intake_added_the_issue() {
  # Scenario "intake adds the issue between the plan and the approval" (spec planning-run, #221).
  fresh
  edit '.repos["tunnel49/loom"].topics = ["loom"]'
  new_project
  edit '.repos["tunnel49/loom"].issues += [{number: 4, node_id: "I_loom_4", title: "Opened later"}]'
  jq '.issue_types += [{"name": "Added for 221", "color": "orange", "enabled": true, "description": "New"}]' \
    "$PLANNING_CONFIG" > "$T/cfg" && mv "$T/cfg" "$PLANNING_CONFIG"
  plan planning.sh tunnel49
  expect_in "$T/plan.md" "loom#4"
  expect_in "$T/plan.md" "issue type \`Added for 221\`: create"
  intake tunnel49
  expect_in "$T/out" "added loom#4"
  apply planning.sh tunnel49
  expect_rc 0 "Apply after intake added the issue"
  jq -e '[.orgs.tunnel49.issue_types[] | select(.name == "Added for 221")] | length == 1' "$FAKE_GH_STATE" >/dev/null ||
    fail "Apply didn't create the issue type"
  jq -e '[.orgs.tunnel49.projects[0].items[] | select(. == "I_loom_4")] | length == 1' "$FAKE_GH_STATE" >/dev/null ||
    fail "loom#4 isn't on the project exactly once"
}

test_planning_apply_adds_an_issue_opened_after_the_plan() {
  # Scenario "An issue opened between the plan and the approval" (spec planning-run, #221).
  fresh
  edit '.repos["tunnel49/loom"].topics = ["loom"]'
  new_project
  plan planning.sh tunnel49
  edit '.repos["tunnel49/loom"].issues += [{number: 4, node_id: "I_loom_4", title: "Opened later"}]'
  apply planning.sh tunnel49
  expect_rc 0 "Apply after an issue was opened"
  jq -e '[.orgs.tunnel49.projects[0].items[] | select(. == "I_loom_4")] | length == 1' "$FAKE_GH_STATE" >/dev/null ||
    fail "loom#4 isn't on the project"
}

test_planning_apply_stops_when_a_type_changed_after_the_plan() {
  # Scenario "An issue type changed by hand after the plan" (spec planning-run, #221).
  fresh
  new_project
  plan planning.sh tunnel49
  edit '(.orgs.tunnel49.issue_types[] | select(.name == "Story") | .description) = "Changed by hand"'
  apply planning.sh tunnel49
  expect_rc 1 "Apply after a type changed"
  expect_in "$T/out" "The current state no longer matches the plan you approved"
  jq -e '.orgs.tunnel49.issue_types[] | select(.name == "Story") | .description == "Changed by hand"' "$FAKE_GH_STATE" >/dev/null ||
    fail "Apply changed the type anyway"
}

test_intake_adds_new_issues() {
  # Issues opened after planning's last run reach the project without it (ADR 0013).
  fresh
  edit '.repos["tunnel49/loom"].topics = ["loom"]'
  new_project
  # A new issue in loom, and a repo that became a Loom repo after planning ran.
  edit '.repos["tunnel49/loom"].issues += [{number: 4, node_id: "I_loom_4", title: "Opened later"}]
        | .repos["tunnel49/loom-e2e"].topics = ["loom"]'
  intake tunnel49 I_loom_4 loom#4
  expect_rc 0 "intake for one issue"
  expect_in "$T/out" "added loom#4"
  intake tunnel49
  expect_rc 0 "the sweep"
  expect_in "$T/out" "added loom-e2e#5"
  expect_not_in "$T/out" "added loom#"
  intake tunnel49
  expect_in "$T/out" "already on the project: every open issue"
  jq -e '.orgs.tunnel49.projects[0].items | sort == ["I_e2e_5", "I_loom_1", "I_loom_4", "I_tackler_2", "I_weave_3"]' "$FAKE_GH_STATE" >/dev/null ||
    fail "the project doesn't have exactly the open issues"
}

# expect_status <issue node id> <Status, or null for none>: its Status on the project.
expect_status() {
  local got
  got=$(jq -r --arg i "$1" '.orgs.tunnel49.projects[0].statuses[$i] // "null"' "$FAKE_GH_STATE")
  [ "$got" = "$2" ] || fail "$1 has the Status $got, expected $2" "$T/out"
}

test_intake_gives_an_added_issue_backlog() {
  # Scenario "An issue that intake adds" (spec project-intake, #361).
  fresh
  new_project
  edit '.repos["tunnel49/loom"].issues += [{number: 4, node_id: "I_loom_4", title: "Opened later"}]'
  intake tunnel49 I_loom_4 loom#4
  expect_rc 0 "intake for one issue"
  expect_status I_loom_4 Backlog
  expect_in "$T/out" "loom#4: Status Backlog"
}

test_intake_adds_an_issue_of_dialekt() {
  # Scenario "An issue that intake adds" (spec project-intake, loom#848): dialekt is listed by name in
  # loom's config/planning.json, and has no topic.
  fresh
  new_project
  edit '.repos["tunnel49/dialekt"].issues += [{number: 6, node_id: "I_dialekt_6", title: "A dialekt issue"}]'
  intake tunnel49
  expect_rc 0 "the sweep"
  expect_in "$T/out" "added dialekt#6"
  expect_status I_dialekt_6 Backlog
}

test_intake_sweep_gives_backlog_to_issues_added_elsewhere() {
  # Scenario "An issue that something else added" (spec project-intake, #361): planning, and the
  # project's own Auto-add sub-issues, put issues there without a Status.
  fresh
  edit '.repos["tunnel49/loom"].topics = ["loom"]'
  new_project
  expect_status I_loom_1 null
  # Started for one issue that is there already, it gives only that one its Status.
  intake tunnel49 I_loom_1 loom#1
  expect_rc 0 "intake for one issue"
  expect_status I_loom_1 Backlog
  expect_status I_tackler_2 null
  intake tunnel49
  expect_rc 0 "the sweep"
  expect_status I_tackler_2 Backlog
  expect_in "$T/out" "tackler#2: Status Backlog"
}

test_intake_keeps_a_status_that_is_set() {
  # Scenario "A Status that is already set" (spec project-intake, #361).
  fresh
  edit '.repos["tunnel49/loom"].topics = ["loom"]'
  new_project
  # tackler#2 gets its Status after the sweep read the items: a pull request was linked, say.
  edit '.orgs.tunnel49.projects[0] |= (.statuses = {I_loom_1: "Done"} | .statuses_set_meanwhile = {I_tackler_2: "In Progress"})'
  intake tunnel49
  expect_rc 0 "the sweep"
  expect_status I_loom_1 Done
  expect_status I_tackler_2 "In Progress"
}

test_intake_leaves_closed_and_archived_issues() {
  # Scenario "A closed or archived issue without a Status" (spec project-intake, #361).
  fresh
  edit '.repos["tunnel49/loom"].topics = ["loom"]'
  new_project
  edit '.orgs.tunnel49.projects[0] |= (.items += ["I_loom_3"] | .archived = ["I_tackler_2"])'
  intake tunnel49
  expect_rc 0 "the sweep"
  expect_status I_loom_3 null
  expect_status I_tackler_2 null
  expect_status I_loom_1 Backlog
}

test_intake_without_backlog_adds_and_fails() {
  # Scenario "The project has no Backlog" (spec project-intake, #361).
  fresh
  edit '.repos["tunnel49/loom"].topics = ["loom"]'
  new_project
  edit '(.orgs.tunnel49.projects[0].fields[] | select(.name == "Status") | .options) |= map(select(.name != "Backlog"))
        | .repos["tunnel49/loom"].issues += [{number: 4, node_id: "I_loom_4", title: "Opened later"}]'
  intake tunnel49
  expect_rc 1 "the sweep"
  expect_in "$T/out" "added loom#4"
  expect_in "$T/out" "::error::The project's Status field has no option Backlog"
}

test_intake_without_project_says_so() {
  fresh
  intake tunnel49
  expect_rc 1 "intake"
  expect_in "$T/out" "Can't read project #2 of tunnel49"
  expect_in "$T/out" "Could not resolve to a ProjectV2 with the number 2"
}

test_app_drift_has_no_sweep() {
  # The weekly sweep read every App with GITHUB_TOKEN, which can't see a private App: every
  # App came back 403 and nothing was compared (#102). Each App checks itself (--self, ops.yaml).
  fresh
  "$LOOM_ROOT/scripts/app-drift.sh" > "$T/out" 2>&1; RC=$?
  expect_rc 2 "app-drift"
  expect_in "$T/out" "--self <flow>"
  [ ! -s "$FAKE_GH_LOG" ] || fail "app-drift called GitHub without --self" "$FAKE_GH_LOG"
}

# capture_kind: the org's Capture kind field, as the fake holds it ("null" when it has none).
capture_kind() { jq -c '[.orgs.tunnel49.issue_fields // [] | .[] | select(.name == "Capture kind")] | .[0]' "$FAKE_GH_STATE"; }

test_planning_creates_a_missing_issue_field() {
  # Scenario "A declared field is missing" (spec planning-issue-fields, #252).
  fresh
  new_project
  edit 'del(.orgs.tunnel49.issue_fields)'
  plan planning.sh tunnel49
  expect_in "$T/plan.md" "issue field \`Capture kind\`: create"
  expect_readonly_wrote_nothing
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  capture_kind | jq -e '.data_type == "single_select" and .visibility == "all"
      and ([.options[] | [.name, .color]] == [["Signal", "orange"], ["Idea", "pink"]])
      and (.options[0].description | test("triage"))' >/dev/null ||
    fail "the org has no single-select Capture kind field with options Signal and Idea" "$FAKE_GH_STATE"
  plan planning.sh tunnel49
  expect_no_changes "the plan after Apply"
}

# a_capture_kind <jq filter>: the fake org gets the declared issue fields, as planning would make them,
# with Capture kind changed by the filter (as if someone edited it by hand). Its option IDs are 501 and 502.
a_capture_kind() {
  jq --argjson cfg "$(jq -c '[.issue_fields[] | select(has("data_type"))] | sort_by(.name != "Capture kind")' "$PLANNING_CONFIG")" \
    '.orgs.tunnel49.issue_fields = [$cfg | to_entries[] | (500 + 10 * .key) as $id | .value
       | {id: $id, node_id: "IF_\($id)", name, description, data_type, visibility,
          options: [.options | to_entries[] | {id: ($id + 1 + .key), name: .value.name, description: .value.description,
                    color: .value.color, priority: (.key + 1)}]}
       | if .name == "Capture kind" then ('"$1"') else . end]' \
    "$FAKE_GH_STATE" > "$T/state.tmp" && mv "$T/state.tmp" "$FAKE_GH_STATE"
}

test_planning_updates_a_field_that_differs() {
  # Scenario "A declared field differs" (spec planning-issue-fields, #252).
  fresh
  new_project
  a_capture_kind '(.options[1].color = "gray") | (.options[0].description = "Changed by hand")'
  plan planning.sh tunnel49
  expect_in "$T/plan.md" "issue field \`Capture kind\`: update"
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  capture_kind | jq -e '[.options[] | [.id, .name, .color]] == [[501, "Signal", "orange"], [502, "Idea", "pink"]]
      and (.options[0].description | test("triage"))' >/dev/null ||
    fail "Capture kind's options weren't set back as declared with their IDs kept" "$FAKE_GH_STATE"
  plan planning.sh tunnel49
  expect_no_changes "the plan after Apply"
}

test_planning_adds_a_missing_option() {
  # Scenario "A declared option is missing" (spec planning-issue-fields, #252).
  fresh
  new_project
  a_capture_kind '.options |= [.[0]]'
  plan planning.sh tunnel49
  expect_in "$T/plan.md" "issue field \`Capture kind\`: update"
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  capture_kind | jq -e '[.options[] | .name] == ["Signal", "Idea"] and .options[0].id == 501' >/dev/null ||
    fail "Capture kind didn't get Idea beside the Signal it had" "$FAKE_GH_STATE"
}

test_planning_keeps_a_field_made_by_hand() {
  # Scenario "A field made by hand" (spec planning-issue-fields, #252).
  fresh
  new_project
  a_capture_kind '.'
  edit '.orgs.tunnel49.issue_fields += [{id: 900, node_id: "IF_900", name: "Severity", data_type: "number",
         description: null, visibility: "organization_members_only", options: null}]'
  plan planning.sh tunnel49
  expect_in "$T/plan.md" "issue field 'Severity' exists on tunnel49 but is not in config/planning.json"
  expect_no_changes "the plan"
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  jq -e '[.orgs.tunnel49.issue_fields[] | .name] | index("Capture kind") != null and index("Severity") != null' "$FAKE_GH_STATE" >/dev/null ||
    fail "the field made by hand is gone" "$FAKE_GH_STATE"
}

test_planning_keeps_an_option_added_by_hand() {
  # Scenario "An option added by hand" (spec planning-issue-fields, #252).
  fresh
  new_project
  a_capture_kind '.options += [{id: 503, name: "Hunch", description: null, color: "gray", priority: 3}]'
  plan planning.sh tunnel49
  expect_in "$T/plan.md" "option 'Hunch' of issue field 'Capture kind' is not in config/planning.json"
  expect_no_changes "the plan"
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  capture_kind | jq -e '[.options[] | [.id, .name]] == [[501, "Signal"], [502, "Idea"], [503, "Hunch"]]' >/dev/null ||
    fail "the option added by hand is gone" "$FAKE_GH_STATE"
}

test_planning_stops_on_a_field_of_another_type() {
  # Scenario "A field of another type" (spec planning-issue-fields, #252): GitHub can't change
  # a field's data type, so neither the plan nor an Apply goes ahead.
  fresh
  new_project
  a_capture_kind '.data_type = "text" | .options = null'
  plan planning.sh tunnel49
  [ -z "$PLAN_SHA" ] || fail "the plan is complete, so Apply could run it" "$T/out"
  expect_in "$T/out" "issue field \`Capture kind\` is text on GitHub and single_select in config/planning.json"
  # Changed by hand after an approved plan that would have changed something else too.
  fresh
  new_project
  a_capture_kind '.'
  edit '(.orgs.tunnel49.issue_types[] | select(.name == "Story") | .description) = "Changed by hand"'
  plan planning.sh tunnel49
  a_capture_kind '.data_type = "text" | .options = null'
  : > "$FAKE_GH_LOG"
  apply planning.sh tunnel49
  [ "$RC" != 0 ] || fail "Apply went ahead with a field of another type" "$T/out"
  expect_in "$T/out" "issue field \`Capture kind\` is text on GitHub and single_select in config/planning.json"
  [ -z "$(writes)" ] || fail "Apply changed something" "$FAKE_GH_LOG"
}

test_planning_creates_the_capture_type() {
  # Scenario "The org lacks Capture" (spec planning-issue-fields, #252).
  fresh
  project_number null
  plan planning.sh tunnel49
  expect_in "$T/plan.md" "issue type \`Capture\`: create"
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  jq -e '[.orgs.tunnel49.issue_types[] | select(.name == "Capture")] | length == 1 and .[0].is_enabled == true' \
    "$FAKE_GH_STATE" >/dev/null || fail "the org has no enabled Capture type"
  project_number 1
  plan planning.sh tunnel49
  expect_no_changes "the plan after Apply"
}

test_planning_keeps_a_field_named_only() {
  # Scenario "GitHub's default fields" (spec planning-issue-fields, #255).
  fresh
  new_project
  a_capture_kind '.'
  edit '.orgs.tunnel49.issue_fields += [{id: 910, node_id: "IF_910", name: "Priority", data_type: "single_select",
         description: "Level of importance", visibility: "organization_members_only",
         options: [{id: 911, name: "Urgent", description: null, color: "red", priority: 1}]}]'
  jq '.issue_fields += [{"name": "Priority"}]' "$PLANNING_CONFIG" > "$T/planning.tmp" && mv "$T/planning.tmp" "$PLANNING_CONFIG"
  plan planning.sh tunnel49
  expect_no_changes "the plan"
  expect_not_in "$T/plan.md" "Priority"
  apply planning.sh tunnel49
  expect_rc 0 "Apply"
  expect_not_in "$T/out" "Priority' exists"
  jq -e '.orgs.tunnel49.issue_fields[] | select(.name == "Priority") | .options == [{id: 911, name: "Urgent", description: null, color: "red", priority: 1}]' \
    "$FAKE_GH_STATE" >/dev/null || fail "Priority was changed" "$FAKE_GH_STATE"
}

# -------------------------------------------------------------------------------- run
mapfile -t ALL < <(declare -F | sed -n 's/^declare -f test_//p')
WANT=("$@"); [ "${#WANT[@]}" -gt 0 ] || WANT=("${ALL[@]}")
echo "Testing the setup scripts in $LOOM_ROOT"
for t in "${WANT[@]}"; do
  declare -F "test_$t" >/dev/null || { echo "no test $t (have: ${ALL[*]})"; exit 2; }
  OK=0
  "test_$t"
  if [ "$OK" = 0 ]; then echo "ok   $t"; else echo "FAIL $t"; FAILED+=("$t"); fi
done
if [ "${#FAILED[@]}" -gt 0 ]; then
  echo "${#FAILED[@]} of ${#WANT[@]} failed: ${FAILED[*]}"
  exit 1
fi
echo "All ${#WANT[@]} passed."
