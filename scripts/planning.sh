#!/usr/bin/env bash
# shellcheck disable=SC2016  # GraphQL variables live in single-quoted queries
# planning — apply config/planning.json: the org's issue types and the Loom GitHub Project.
# Safe to re-run: every step finds by name and creates or updates in place. ADR 0008.
#
#   scripts/planning.sh tunnel49
#   scripts/planning.sh --plan tunnel49    list what would change; change nothing (ADR 0012)
#
# Normally run by the planning workflow (Actions → "Setup · Issue types and project" → Run workflow, then Approve) as the
# tunnel49-loom-planning App: org Issue types and Projects (read and write), repo Issues (read).
# Locally it needs an org owner's gh login with the `project` and `admin:org` scopes.
#
# What the API (or the App) can't do is collected as steps to do by hand and reported as one
# warning at the end, not a failure:
#   - change or delete an existing view: views are created when missing, compared otherwise;
#   - switch a project's built-in workflows on or off: compared with config only;
#   - link a repository to the project: the App is refused, so it's linked from the repo.
# Requires: gh (GH_TOKEN or a gh login), jq.
set -euo pipefail

. "$(dirname "$0")/lib/plan.sh"
set -- "${PLAN_ARGS[@]}"
ORG="${1:-}"; [ -n "$ORG" ] || { sed -n '6,7p' "$0" | sed 's/^# *//' >&2; exit 2; }
CONFIG="${PLANNING_CONFIG:-$(dirname "$0")/../config/planning.json}"
# The REST project views endpoint is only in this API version (docs, 2026-12).
VIEWS_API_VERSION=2026-03-10

api() {
  local out
  if ! out=$(gh api "$@" 2>&1); then
    echo "$out" >&2
    echo "    failed: gh api $*" >&2
    return 1
  fi
  printf '%s' "$out"
}
gql() { api graphql "$@"; }

DRIFT=0
drift() { DRIFT=$((DRIFT + 1)); plan_note "$*"; }

# Differences the API can't fix (views, built-in workflows, repo links). Listed in the log as they
# are found and reported together as one warning at the end, with what to do in the UI.
MANUAL=()
manual() {
  MANUAL+=("$*")
  if [ "$PLAN_MODE" = plan ]; then plan_note "by hand: $*"; else echo "    by hand: $*"; fi
}

cfg() { jq -c "$@" "$CONFIG"; }

setup_planning() {
MANUAL=()
# ------------------------------------------------------------------------ issue types
echo "==> Issue types"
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

# --------------------------------------------------------------------------- project
TITLE=$(jq -r .project.title "$CONFIG")
echo "==> Project '$TITLE'"

find_project() {
  gql -f query='query($org: String!, $q: String!) {
      organization(login: $org) { projectsV2(first: 50, query: $q) { nodes { id number title closed } } } }' \
    -f org="$ORG" -f q="$TITLE" |
    jq -c --arg t "$TITLE" '[.data.organization.projectsV2.nodes[] | select(.title == $t and (.closed | not))] | .[0] // empty'
}

create_project() {
  local owner_id
  owner_id=$(api "orgs/$ORG" --jq .node_id)
  project=$(gql -f query='mutation($owner: ID!, $title: String!) {
      createProjectV2(input: {ownerId: $owner, title: $title}) { projectV2 { id number title } } }' \
    -f owner="$owner_id" -f title="$TITLE" | jq -c .data.createProjectV2.projectV2)
}
project=$(find_project)
[ -n "$project" ] || change "project \`$TITLE\`: create (private)" create_project
# In a plan for a project that doesn't exist yet, everything below is listed as new.
[ -n "$project" ] || project='{}'
PID=$(jq -r '.id // empty' <<<"$project")
NUMBER=$(jq -r '.number // "new"' <<<"$project")
echo "    #$NUMBER: https://github.com/orgs/$ORG/projects/$NUMBER"

load_state() {
  [ -n "$PID" ] || { echo '{"shortDescription":null,"repositories":{"nodes":[]},"fields":{"nodes":[]},"workflows":{"nodes":[]},"views":{"nodes":[]}}'; return; }
  gql -f query='query($id: ID!) { node(id: $id) { ... on ProjectV2 { shortDescription
    repositories(first: 100) { nodes { name } }
    fields(first: 50) { nodes { ... on ProjectV2FieldCommon { name databaseId dataType } } }
    workflows(first: 50) { nodes { name enabled } }
    views(first: 50) { nodes { name layout filter
      groupByFields(first: 5) { nodes { ... on ProjectV2FieldCommon { name } } }
      verticalGroupByFields(first: 5) { nodes { ... on ProjectV2FieldCommon { name } } } } } } } }' \
  -f id="$PID" | jq -c .data.node; }
state=$(load_state)

want_desc=$(jq -r '.project.short_description // ""' "$CONFIG")
if [ "$(jq -r '.shortDescription // ""' <<<"$state")" != "$want_desc" ]; then
  change "project description: \"$want_desc\"" gql -f query='mutation($id: ID!, $d: String!) {
      updateProjectV2(input: {projectId: $id, shortDescription: $d}) { projectV2 { id } } }' \
    -f id="$PID" -f d="$want_desc" >/dev/null
fi

echo "==> Linked repositories"
while IFS= read -r repo; do
  if jq -e --arg r "$repo" '.repositories.nodes | any(.name == $r)' <<<"$state" >/dev/null; then
    echo "    $repo: linked"
  else
    # The planning App can't link (GitHub answers "Resource not accessible by integration"), and
    # adding the repo's issues below doesn't depend on the link, so this is a step by hand.
    manual "link $repo: in $repo, Projects tab, Link a project, $TITLE"
  fi
done < <(jq -r '.project.repositories[]' "$CONFIG")

echo "==> Items: open issues of the configured repositories"
# Issues already on the project, so only missing ones are listed and added.
on_project='[]'
if [ -n "$PID" ]; then
  cursor=null
  while :; do
    page=$(gql -f query='query($id: ID!, $after: String) { node(id: $id) { ... on ProjectV2 {
        items(first: 100, after: $after) { pageInfo { hasNextPage endCursor }
          nodes { content { ... on Issue { id } } } } } } }' -f id="$PID" $( [ "$cursor" = null ] || echo -f after="$cursor") | jq -c .data.node.items)
    on_project=$(jq -c --argjson p "$page" '. + [$p.nodes[].content.id // empty]' <<<"$on_project")
    [ "$(jq -r .pageInfo.hasNextPage <<<"$page")" = true ] || break
    cursor=$(jq -r .pageInfo.endCursor <<<"$page")
  done
fi
missing='[]'
while IFS= read -r repo; do
  pg=1
  while :; do
    batch=$(api "repos/$ORG/$repo/issues?state=open&per_page=100&page=$pg")
    [ "$(jq length <<<"$batch")" -gt 0 ] || break
    # The issues endpoint also lists pull requests; only issues go on the project here.
    missing=$(jq -c --argjson b "$batch" --argjson have "$on_project" \
      '. + [$b[] | select(.pull_request | not) | select(.node_id as $n | $have | index($n) | not) | {node_id, ref: "\(.repository_url | split("/") | last)#\(.number)"}]' <<<"$missing")
    pg=$((pg + 1))
  done
done < <(jq -r '.project.repositories[]' "$CONFIG")
add_items() {
  local node
  for node in $(jq -r '.[].node_id' <<<"$missing"); do
    gql -f query='mutation($p: ID!, $c: ID!) {
        addProjectV2ItemById(input: {projectId: $p, contentId: $c}) { item { id } } }' \
      -f p="$PID" -f c="$node" >/dev/null
  done
}
if [ "$(jq length <<<"$missing")" -gt 0 ]; then
  change "project items: add $(jq length <<<"$missing") open issue(s): $(jq -r 'map(.ref) | join(", ")' <<<"$missing")" add_items
else
  echo "    every open issue is on the project"
fi
# Fields such as Type can appear only once items are on the project, so read them again.
[ "$PLAN_MODE" = plan ] || state=$(load_state)

echo "==> Views"
# Field ids for the REST views endpoint. The issue type field may be called "Type" or "Issue type".
field_id() {
  jq -r --arg n "$1" '[.fields.nodes[] | select(.name != null)
      | select((.name | ascii_downcase) == ($n | ascii_downcase)
               or (($n | ascii_downcase) == "type" and .dataType == "ISSUE_TYPE"))] | .[0].databaseId // empty' <<<"$state"
}
layout_enum() { case "$1" in table) echo TABLE_LAYOUT ;; board) echo BOARD_LAYOUT ;; roadmap) echo ROADMAP_LAYOUT ;; esac; }

while IFS= read -r v; do
  name=$(jq -r .name <<<"$v")
  layout=$(jq -r .layout <<<"$v")
  filter=$(jq -r '.filter // ""' <<<"$v")
  group=$(jq -r '.group_by // ""' <<<"$v")
  vgroup=$(jq -r '.vertical_group_by // ""' <<<"$v")
  actual=$(jq -c --arg n "$name" '.views.nodes[] | select(.name == $n)' <<<"$state" | head -n1)
  if [ -z "$actual" ]; then
    body=$(jq -nc --arg name "$name" --arg layout "$layout" --arg filter "$filter" '{name: $name, layout: $layout}
      + (if $filter != "" then {filter: $filter} else {} end)')
    for pair in "group_by:$group" "vertical_group_by:$vgroup"; do
      key="${pair%%:*}"; fname="${pair#*:}"
      [ -n "$fname" ] || continue
      fid=$(field_id "$fname")
      if [ -z "$fid" ]; then
        [ "$PLAN_MODE" = plan ] && [ "$(jq length <<<"$missing")" -gt 0 ] ||
          manual "view '$name': set $key to $fname (the field isn't on the project yet)"
        continue
      fi
      body=$(jq -c --arg k "$key" --argjson id "$fid" '. + {($k): [$id]}' <<<"$body")
    done
    change "view \`$name\`: create ($layout$([ -z "$filter" ] || echo ", filter $filter")$([ -z "$group" ] || echo ", grouped by $group")$([ -z "$vgroup" ] || echo ", columns by $vgroup"))" \
      api -X POST -H "X-GitHub-Api-Version: $VIEWS_API_VERSION" \
        "orgs/$ORG/projectsV2/$NUMBER/views" --input - <<<"$body" >/dev/null
    continue
  fi
  # Exists: compare only (the API can't update views).
  a_layout=$(jq -r .layout <<<"$actual")
  a_filter=$(jq -r '.filter // ""' <<<"$actual")
  a_group=$(jq -r '[.groupByFields.nodes[].name] | join(",")' <<<"$actual")
  a_vgroup=$(jq -r '[.verticalGroupByFields.nodes[].name] | join(",")' <<<"$actual")
  [ "$a_layout" = "$(layout_enum "$layout")" ] || manual "view '$name': layout is $a_layout, set it to $layout"
  [ "$a_filter" = "$filter" ] || manual "view '$name': filter is '$a_filter', set it to '$filter'"
  if [ -n "$group$a_group" ] && [ "${a_group,,}" != "${group,,}" ] && ! { [ "${group,,}" = type ] && [ "${a_group,,}" = "issue type" ]; }; then
    manual "view '$name': grouped by '${a_group:-nothing}', group it by $group"
  fi
  if [ -n "$vgroup$a_vgroup" ] && [ "${a_vgroup,,}" != "${vgroup,,}" ]; then
    manual "view '$name': columns by '${a_vgroup:-nothing}', set columns to $vgroup"
  fi
  echo "    view '$name': exists (compared)"
done < <(jq -c '.project.views[]' "$CONFIG")

while IFS= read -r extra; do
  manual "view '$extra' is not in config: delete it, or add it to config/planning.json"
done < <(jq -r --argjson declared "$(cfg '[.project.views[].name]')" \
  '.views.nodes[].name | select(. as $n | $declared | index($n) | not)' <<<"$state")

echo "==> Built-in workflows (compare only; the API can't switch them)"
while IFS=$'\t' read -r wname want; do
  got=$(jq -r --arg n "$wname" '[.workflows.nodes[] | select(.name == $n) | .enabled] | if length == 0 then false else .[0] end' <<<"$state")
  # A workflow that GitHub doesn't list (such as Auto-add before it's set up) is off.
  if [ "$got" = "$want" ]; then
    echo "    $wname: enabled=$got, as configured"
  else
    manual "workflow '$wname': turn it $([ "$want" = true ] && echo on || echo off) under Workflows"
  fi
done < <(jq -r '.project.workflows | to_entries[] | [.key, (.value | tostring)] | @tsv' "$CONFIG")

if [ "$PLAN_MODE" = apply ] && [ "${#MANUAL[@]}" -gt 0 ]; then
  # One warning for everything the API can't do, with the steps; the log has the same list.
  steps=$(printf '%s; ' "${MANUAL[@]}")
  echo "::warning title=planning: ${#MANUAL[@]} step(s) to do by hand on the project::${steps%; } (https://github.com/orgs/$ORG/projects/$NUMBER)"
  if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
    echo "### By hand on [the project](https://github.com/orgs/$ORG/projects/$NUMBER) (the API can't do these)"
    printf -- '- %s\n' "${MANUAL[@]}"
  fi >> "${GITHUB_STEP_SUMMARY:-/dev/null}"
fi
echo "==> Done: $DRIFT drift warning(s), ${#MANUAL[@]} step(s) by hand. Project: https://github.com/orgs/$ORG/projects/$NUMBER"
}

plan_run setup_planning
