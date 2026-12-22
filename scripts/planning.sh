#!/usr/bin/env bash
# shellcheck disable=SC2016  # GraphQL variables live in single-quoted queries
# planning — apply config/planning.json: the org's issue types and fields, and the Weave Project's items.
# Safe to re-run: every step finds by name and creates or updates in place. ADR 0008.
#
#   scripts/planning.sh tunnel49
#   scripts/planning.sh --plan tunnel49    list what would change; change nothing (ADR 0012)
#
# Normally run by the planning workflow (Actions → "Setup · Issue types and project" → Run workflow, then Approve) as the
# tunnel49-loom-planning App: org Issue types and Projects (read and write), repo Issues (read).
# Linking a repo to the project is done by repo-setup, which has the repo rights it needs.
# Locally it needs an org owner's gh login with the `project` and `admin:org` scopes.
#
# What the API (or the App) can't do is collected as steps to do by hand and reported as one
# warning at the end, not a failure:
#   - switch a project's built-in workflows on or off: compared with config only;
#     workflows the config doesn't name (such as the issue-status sync) are listed, not changed.
# The project's title, short description, Status options and views are kept by Tackler, not here.
# Requires: gh (GH_TOKEN or a gh login), jq.
set -euo pipefail

. "$(dirname "$0")/lib/plan.sh"
set -- "${PLAN_ARGS[@]}"
ORG="${1:-}"; [ -n "$ORG" ] || { sed -n '6,7p' "$0" | sed 's/^# *//' >&2; exit 2; }
CONFIG="${PLANNING_CONFIG:-$(dirname "$0")/../config/planning.json}"

# api() is in lib/plan.sh: it shows GitHub's error body and keeps it for the plan.
gql() { api graphql "$@"; }

DRIFT=0
drift() { DRIFT=$((DRIFT + 1)); plan_note "$*"; }

# Differences the API can't fix (built-in workflows). Listed in the log as they
# are found and reported together as one warning at the end, with what to do in the UI.
MANUAL=()
manual() {
  MANUAL+=("$*")
  if [ "$PLAN_MODE" = plan ]; then plan_note "by hand: $*"; else echo "    by hand: $*"; fi
}

cfg() { jq -c "$@" "$CONFIG"; }

setup_planning() {
MANUAL=()
# GitHub can't change an issue field's data type: a declared field of another type stops the run
# before anything changes. A field list the token can't read is left to the Issue fields section.
if fields=$(api "orgs/$ORG/issue-fields" 2>/dev/null); then
  while IFS=$'\t' read -r fname have_type want_type; do
    echo "::error::issue field \`$fname\` is $have_type on GitHub and $want_type in config/planning.json. GitHub can't change a field's type: rename the field on GitHub or in the config." >&2
    exit 1
  done < <(jq -r --argjson want "$(cfg '[.issue_fields // [] | .[] | select(has("data_type")) | {name: (.name | ascii_downcase), data_type}]')" \
    '.[] | (.name | ascii_downcase) as $n | . as $f | $want[] | select(.name == $n and .data_type != $f.data_type)
     | [$f.name, $f.data_type, .data_type] | @tsv' <<<"$fields")
fi
: > "$PLAN_ERROR"
# ------------------------------------------------------------------------ issue types
plan_issue_types() {
existing=$(api "orgs/$ORG/issue-types")
while IFS= read -r t; do
  name=$(jq -r .name <<<"$t")
  enabled=$(jq -r .enabled <<<"$t")
  id=$(jq -r --arg n "$name" 'map(select(.name | ascii_downcase == ($n | ascii_downcase))) | .[0].id // empty' <<<"$existing")
  body=$(jq -c '{name, is_enabled: .enabled}
               + (if has("description") then {description} else {} end)
               + (if has("color") then {color} else {} end)' <<<"$t")
  if [ -n "$id" ]; then
    # Compare only the keys the config sets, so unchanged types aren't rewritten every run.
    if jq -e --argjson want "$body" --arg id "$id" '.[] | select((.id | tostring) == $id)
        | .name == $want.name and (if has("is_enabled") then .is_enabled else .enabled end) == $want.is_enabled
          and ($want.description // .description) == .description
          and ($want.color // .color) == .color' <<<"$existing" >/dev/null; then
      echo "    $name: ok"
    else
      change "issue type \`$name\`: update (enabled: $enabled)" \
        api -X PUT "orgs/$ORG/issue-types/$id" --input - <<<"$body" >/dev/null
    fi
  elif [ "$enabled" = true ]; then
    change "issue type \`$name\`: create" api -X POST "orgs/$ORG/issue-types" --input - <<<"$body" >/dev/null
  else
    echo "    $name: absent, declared disabled (nothing to do)"
  fi
done < <(cfg '.issue_types[]')

# Types on GitHub that the config doesn't mention: report, never delete (issues may use them).
while IFS= read -r extra; do
  drift "issue type '$extra' exists on $ORG but is not in config/planning.json"
done < <(jq -r --argjson declared "$(cfg '[.issue_types[].name | ascii_downcase]')" \
  '.[] | select((.name | ascii_downcase) as $n | $declared | index($n) | not) | .name' <<<"$existing")
}
plan_section "Issue types" plan_issue_types

# ----------------------------------------------------------------------- issue fields
# The org's issue fields (#252). Created as declared; never deleted.
plan_issue_fields() {
existing=$(api "orgs/$ORG/issue-fields")
while IFS= read -r f; do
  name=$(jq -r .name <<<"$f")
  # Named only (GitHub's default fields, #255): kept as GitHub has it, neither compared nor made.
  if ! jq -e 'has("data_type")' <<<"$f" >/dev/null; then
    echo "    $name: named only, kept as GitHub has it"
    continue
  fi
  body=$(jq -c '{name, data_type} + (if has("description") then {description} else {} end)
               + (if has("visibility") then {visibility} else {} end)
               + {options: [.options // [] | to_entries[] | .value + {priority: (.key + 1)}
                   | {name, color, priority} + (if has("description") then {description} else {} end)]}' <<<"$f")
  have=$(jq -c --arg n "$name" 'map(select(.name | ascii_downcase == ($n | ascii_downcase))) | .[0] // empty' <<<"$existing")
  if [ -z "$have" ]; then
    change "issue field \`$name\`: create" api -X POST "orgs/$ORG/issue-fields" --input - <<<"$body" >/dev/null
    continue
  fi
  # An update replaces the whole option set: options GitHub has keep their ID (so issues keep
  # their values), declared ones as declared, the rest as they are after them; new ones last.
  want=$(jq -c --argjson have "$have" '
      def key: .name | ascii_downcase;
      ($have.options // [] | sort_by(.priority // 0)) as $old
      | [.options[] | . as $o | ($old | map(select(key == ($o | key))) | .[0]) as $m
          | (if $m then {id: $m.id} else {} end) + {name: $o.name, color: $o.color, description: $o.description}]
        + [$old[] | . as $x | select([$o_names[] | . == ($x | key)] | any | not)
           | {id, name, color, description}]
      | to_entries | map(.value + {priority: (.key + 1)})' \
      --argjson o_names "$(jq -c '[.options // [] | .[] | .name | ascii_downcase]' <<<"$body")" <<<"$body")
  while IFS= read -r extra; do
    drift "option '$extra' of issue field '$name' is not in config/planning.json"
  done < <(jq -r --argjson o_names "$(jq -c '[.options[] | .name | ascii_downcase]' <<<"$body")" \
    '.options // [] | .[] | select((.name | ascii_downcase) as $n | $o_names | index($n) | not) | .name' <<<"$have")
  same=$(jq -n --argjson h "$have" --argjson b "$body" --argjson w "$want" '
      ($h.options // [] | sort_by(.priority // 0) | map({id, name, color, description})) == ($w | map(del(.priority)))
      and (($b.description // $h.description) == $h.description)
      and ((($b.visibility // $h.visibility) | sub("restricted"; "organization_members_only")) == $h.visibility)')
  if [ "$same" = true ]; then
    echo "    $name: ok"
  else
    change "issue field \`$name\`: update" api -X PATCH "orgs/$ORG/issue-fields/$(jq -r .id <<<"$have")" --input - \
      <<<"$(jq -c --argjson w "$want" '{description, visibility, options: $w} | with_entries(select(.value != null))' <<<"$body")" >/dev/null
  fi
done < <(cfg '.issue_fields // [] | .[]')

# Fields on GitHub that the config doesn't name: report, never delete (issues may hold values).
while IFS= read -r extra; do
  drift "issue field '$extra' exists on $ORG but is not in config/planning.json"
done < <(jq -r --argjson declared "$(cfg '[.issue_fields // [] | .[].name | ascii_downcase]')" \
  '.[] | select((.name | ascii_downcase) as $n | $declared | index($n) | not) | .name' <<<"$existing")
}
plan_section "Issue fields" plan_issue_fields

# --------------------------------------------------------------------------- project
# The project is found by its number, which never changes; the config's title only names it in
# messages. With no number yet, the project is created with that title and
# the run says which number to put in the config.
TITLE=$(jq -r .project.title "$CONFIG")
WANT_NUMBER=$(jq -r '.project.number // empty' "$CONFIG")
section "Project #${WANT_NUMBER:-new} '$TITLE'"

find_project() {
  local found
  if ! found=$(gql -f query='query($org: String!, $n: Int!) {
      organization(login: $org) { projectV2(number: $n) { id number title closed } } }' \
      -f org="$ORG" -F n="$WANT_NUMBER"); then
    echo "::error::Can't read project #$WANT_NUMBER of $ORG (project.number in config/planning.json). GitHub said: $(cat "$PLAN_ERROR")" >&2
    return 1
  fi
  found=$(jq -c '.data.organization.projectV2' <<<"$found")
  if [ "$(jq -r .closed <<<"$found")" = true ]; then
    echo "::error::Project #$WANT_NUMBER of $ORG is closed. Reopen it, or point project.number in config/planning.json at another project." >&2
    return 1
  fi
  printf '%s' "$found"
}

create_project() {
  local owner_id
  owner_id=$(api "orgs/$ORG" --jq .node_id)
  project=$(gql -f query='mutation($owner: ID!, $title: String!) {
      createProjectV2(input: {ownerId: $owner, title: $title}) { projectV2 { id number title } } }' \
    -f owner="$owner_id" -f title="$TITLE" | jq -c .data.createProjectV2.projectV2)
  echo "::notice title=Project created::Project #$(jq -r .number <<<"$project") '$TITLE' was created. Set \"number\": $(jq -r .number <<<"$project") under project in config/planning.json, so the next runs find it."
}
if [ -n "$WANT_NUMBER" ]; then
  project=$(find_project) || exit 1
else
  project=""
  change "project \`$TITLE\`: create (private); then set its number in config/planning.json" create_project
fi
# In a plan for a project that doesn't exist yet, everything below is listed as new.
[ -n "$project" ] || project='{}'
PID=$(jq -r '.id // empty' <<<"$project")
NUMBER=$(jq -r '.number // "new"' <<<"$project")
echo "    #$NUMBER: https://github.com/orgs/$ORG/projects/$NUMBER"

# The project's repos, to report which aren't linked. Its title, short description, Status options
# and views are Tackler's (tofu/2-github, #344): not read or written here.
state='{"repositories":{"nodes":[]}}'
[ -z "$PID" ] || state=$(gql -f query='query($id: ID!) { node(id: $id) { ... on ProjectV2 {
    repositories(first: 100) { nodes { name } } } } }' -f id="$PID" | jq -c .data.node)

# The project's repos: every repo in the org with the topic in config (repo-setup sets `loom`),
# plus any listed by name. Search returns public repos and repos this token can read.
topic=$(jq -r '.project.repositories_topic // empty' "$CONFIG")
LISTED=$(jq -r '.project.repositories // [] | .[]' "$CONFIG")
REPOS=$( {
  jq -r '.project.repositories // [] | .[]' "$CONFIG"
  if [ -n "$topic" ] && ! api "search/repositories?q=org:$ORG+topic:$topic&per_page=100" --jq '.items[].name'; then
    plan_note "repos with topic \`$topic\` not found: $(plan_explain || echo "GitHub said: $(cat "$PLAN_ERROR")"); only the repos listed in config/planning.json are used" >&2
  fi
} | sort -u)
section "Repositories (topic ${topic:-none}): $(echo $REPOS)"

plan_linked() {
while IFS= read -r repo; do
  [ -n "$repo" ] || continue
  if jq -e --arg r "$repo" '.repositories.nodes | any(.name == $r)' <<<"$state" >/dev/null; then
    echo "    $repo: linked"
  elif grep -qxF "$repo" <<<"$LISTED"; then
    # Listed by name (tackler, #155): Repo settings, which links, never runs on it.
    echo "    $repo: listed by name, not linked (Setup · Repo settings doesn't run on it)"
  else
    plan_note "$repo isn't linked to the project yet: run Setup · Repo settings for $repo"
  fi
done <<<"$REPOS"
}
plan_section "Linked repositories (linked by Setup · Repo settings, which has the repo rights)" plan_linked

plan_items() {
# Issues already on the project, so only missing ones are listed and added.
on_project='[]'
if [ -n "$PID" ]; then
  cursor=null
  while :; do
    after=(); [ "$cursor" = null ] || after=(-f after="$cursor")
    page=$(gql -f query='query($id: ID!, $after: String) { node(id: $id) { ... on ProjectV2 {
        items(first: 100, after: $after) { pageInfo { hasNextPage endCursor }
          nodes { content { ... on Issue { id } } } } } } }' -f id="$PID" "${after[@]}" | jq -c .data.node.items)
    on_project=$(jq -c --argjson p "$page" '. + [$p.nodes[].content.id // empty]' <<<"$on_project")
    [ "$(jq -r .pageInfo.hasNextPage <<<"$page")" = true ] || break
    cursor=$(jq -r .pageInfo.endCursor <<<"$page")
  done
fi
missing='[]'
while IFS= read -r repo; do
  [ -n "$repo" ] || continue
  pg=1
  while :; do
    batch=$(api "repos/$ORG/$repo/issues?state=open&per_page=100&page=$pg")
    [ "$(jq length <<<"$batch")" -gt 0 ] || break
    # The issues endpoint also lists pull requests; only issues go on the project here.
    # Pass the page on stdin, not as an argument: 100 issues with their bodies are too long for
    # an argument list ("Argument list too long").
    missing=$(jq -c --argjson have "$on_project" --argjson acc "$missing" \
      '$acc + [.[] | select(.pull_request | not) | select(.node_id as $n | $have | index($n) | not) | {node_id, ref: "\(.repository_url | split("/") | last)#\(.number)"}]' <<<"$batch")
    pg=$((pg + 1))
  done
done <<<"$REPOS"
add_items() {
  local node
  for node in $(jq -r '.[].node_id' <<<"$missing"); do
    gql -f query='mutation($p: ID!, $c: ID!) {
        addProjectV2ItemById(input: {projectId: $p, contentId: $c}) { item { id } } }' \
      -f p="$PID" -f c="$node" >/dev/null
  done
}
if [ "$(jq length <<<"$missing")" -gt 0 ]; then
  change_unsealed "project items: add $(jq length <<<"$missing") open issue(s): $(jq -r 'map(.ref) | join(", ")' <<<"$missing")" add_items
else
  echo "    every open issue is on the project"
fi
}
plan_section "Items: open issues of the configured repositories" plan_items

plan_workflows() {
# Asked for on their own: GitHub only shows a project's workflows to a token that can write the
# project, so the read-only plan token gets FORBIDDEN here. Then the plan says so, in GitHub's
# words, instead of failing.
workflows='{"nodes":[]}'
if [ -n "$PID" ]; then
  if out=$(gql -f query='query($id: ID!) { node(id: $id) { ... on ProjectV2 {
        workflows(first: 50) { nodes { name enabled } } } } }' -f id="$PID" 2>&1); then
    workflows=$(jq -c .data.node.workflows <<<"$out")
  else
    echo "    GitHub refused to show the workflows: $out"
    plan_note "built-in workflows not compared: only a token that can edit the project may see them — check them on the project's Workflows page. GitHub said: \"$(grep -o 'gh: .*' <<<"$out" | head -n1 | sed 's/^gh: //')\""
    workflows=""
  fi
fi
[ -z "$workflows" ] || while IFS=$'\t' read -r wname want; do
  # A workflow that GitHub doesn't list (such as Auto-add before it's set up) is off. A copy of
  # one (Duplicate, e.g. Auto-add once per repo) counts too: on if any copy is on.
  got=$(jq -r --arg n "$wname" '[.nodes[] | select(.name == $n) | .enabled] | any' <<<"$workflows")
  copies=$(jq -r --arg n "$wname" '[.nodes[] | select(.name == $n)] | length' <<<"$workflows")
  [ "$copies" -le 1 ] ||
    manual "workflow '$wname' is on the project $copies times: delete the copies under Workflows"
  if [ "$got" = "$want" ]; then
    echo "    $wname: enabled=$got, as configured"
  else
    manual "workflow '$wname': turn it $([ "$want" = true ] && echo on || echo off) under Workflows"
  fi
done < <(jq -r '.project.workflows | to_entries[] | [.key, (.value | tostring)] | @tsv' "$CONFIG")
# Workflows the project has that the config doesn't name (such as the issue-status sync, whose
# exact name isn't documented): list them, so they can be added to config/planning.json.
[ -z "$workflows" ] || while IFS=$'\t' read -r wname got; do
  [ -n "$wname" ] || continue
  plan_note "workflow '$wname' (enabled=$got) is not in config/planning.json; add it with the state you want"
done < <(jq -r --argjson known "$(cfg '.project.workflows | keys')" \
  '.nodes[] | select(.name as $n | $known | index($n) | not) | [.name, (.enabled | tostring)] | @tsv' <<<"$workflows")
}
plan_section "Built-in workflows (compare only; the API can't switch them)" plan_workflows

if [ "$PLAN_MODE" = apply ] && [ "${#MANUAL[@]}" -gt 0 ]; then
  # One warning for everything the API can't do, with the steps; the log has the same list.
  steps=$(printf '%s; ' "${MANUAL[@]}")
  echo "::warning title=planning: ${#MANUAL[@]} step(s) to do by hand on the project::${steps%; } (https://github.com/orgs/$ORG/projects/$NUMBER)"
  if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
    echo "### By hand on [the project](https://github.com/orgs/$ORG/projects/$NUMBER) (the API can't do these)"
    printf -- '- %s\n' "${MANUAL[@]}"
  fi >> "${GITHUB_STEP_SUMMARY:-/dev/null}"
fi
section "Done: $DRIFT drift warning(s), ${#MANUAL[@]} step(s) by hand. Project: https://github.com/orgs/$ORG/projects/$NUMBER"
}

plan_run setup_planning
