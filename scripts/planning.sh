#!/usr/bin/env bash
# shellcheck disable=SC2016  # GraphQL variables live in single-quoted queries
# planning — apply config/planning.json: the org's issue types and the Loom GitHub Project.
# Safe to re-run: every step finds by name and creates or updates in place. ADR 0008.
#
#   scripts/planning.sh tunnel49
#
# Normally run by the planning workflow (Actions → "Setup · Issue types and project" → Run workflow, then Approve) as the
# tunnel49-loom-planning App: org Issue types and Projects (read and write), repo Issues (read).
# Locally it needs an org owner's gh login with the `project` and `admin:org` scopes.
#
# What the API can't do, so this script only reports it as drift (a warning, not a failure):
#   - change or delete an existing view: views are created when missing, compared otherwise;
#   - switch a project's built-in workflows on or off: compared with config only.
# Requires: gh (GH_TOKEN or a gh login), jq.
set -euo pipefail

ORG="${1:-}"; [ -n "$ORG" ] || { sed -n '6p' "$0" | sed 's/^# *//' >&2; exit 2; }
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
drift() {
  DRIFT=$((DRIFT + 1))
  echo "::warning title=planning drift::$*"
  [ -z "${GITHUB_STEP_SUMMARY:-}" ] || echo "- $*" >> "$GITHUB_STEP_SUMMARY"
}

cfg() { jq -c "$@" "$CONFIG"; }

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
    echo "    update $name (enabled: $enabled)"
    api -X PUT "orgs/$ORG/issue-types/$id" --input - <<<"$body" >/dev/null
  elif [ "$enabled" = true ]; then
    echo "    create $name"
    api -X POST "orgs/$ORG/issue-types" --input - <<<"$body" >/dev/null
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

project=$(find_project)
if [ -z "$project" ]; then
  echo "    create (private)"
  owner_id=$(api "orgs/$ORG" --jq .node_id)
  project=$(gql -f query='mutation($owner: ID!, $title: String!) {
      createProjectV2(input: {ownerId: $owner, title: $title}) { projectV2 { id number title } } }' \
    -f owner="$owner_id" -f title="$TITLE" | jq -c .data.createProjectV2.projectV2)
fi
PID=$(jq -r .id <<<"$project")
NUMBER=$(jq -r .number <<<"$project")
echo "    #$NUMBER: https://github.com/orgs/$ORG/projects/$NUMBER"

gql -f query='mutation($id: ID!, $d: String!) {
    updateProjectV2(input: {projectId: $id, shortDescription: $d, public: false}) { projectV2 { id } } }' \
  -f id="$PID" -f d="$(jq -r '.project.short_description // ""' "$CONFIG")" >/dev/null

state=$(gql -f query='query($id: ID!) { node(id: $id) { ... on ProjectV2 {
    repositories(first: 100) { nodes { name } }
    fields(first: 50) { nodes { ... on ProjectV2FieldCommon { name databaseId dataType } } }
    workflows(first: 50) { nodes { name enabled } }
    views(first: 50) { nodes { name layout filter
      groupByFields(first: 5) { nodes { ... on ProjectV2FieldCommon { name } } }
      verticalGroupByFields(first: 5) { nodes { ... on ProjectV2FieldCommon { name } } } } } } } }' \
  -f id="$PID" | jq -c .data.node)

echo "==> Linked repositories"
while IFS= read -r repo; do
  if jq -e --arg r "$repo" '.repositories.nodes | any(.name == $r)' <<<"$state" >/dev/null; then
    echo "    $repo: linked"
  else
    echo "    link $repo"
    repo_id=$(api "repos/$ORG/$repo" --jq .node_id)
    # Linking may need more than the App's repo permissions: report, don't fail, since adding
    # the repo's issues below doesn't depend on the link.
    gql -f query='mutation($p: ID!, $r: ID!) {
        linkProjectV2ToRepository(input: {projectId: $p, repositoryId: $r}) { repository { id } } }' \
      -f p="$PID" -f r="$repo_id" >/dev/null ||
      drift "could not link $repo to the project (error above); link it from the repo's Projects tab"
  fi
done < <(jq -r '.project.repositories[]' "$CONFIG")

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
    echo "    create view '$name'"
    body=$(jq -nc --arg name "$name" --arg layout "$layout" --arg filter "$filter" '{name: $name, layout: $layout}
      + (if $filter != "" then {filter: $filter} else {} end)')
    for pair in "group_by:$group" "vertical_group_by:$vgroup"; do
      key="${pair%%:*}"; fname="${pair#*:}"
      [ -n "$fname" ] || continue
      fid=$(field_id "$fname")
      if [ -z "$fid" ]; then
        drift "view '$name': field '$fname' not found in the project, created without $key"
        continue
      fi
      body=$(jq -c --arg k "$key" --argjson id "$fid" '. + {($k): [$id]}' <<<"$body")
    done
    api -X POST -H "X-GitHub-Api-Version: $VIEWS_API_VERSION" \
      "orgs/$ORG/projectsV2/$NUMBER/views" --input - <<<"$body" >/dev/null
    continue
  fi
  # Exists: compare only (the API can't update views).
  a_layout=$(jq -r .layout <<<"$actual")
  a_filter=$(jq -r '.filter // ""' <<<"$actual")
  a_group=$(jq -r '[.groupByFields.nodes[].name] | join(",")' <<<"$actual")
  a_vgroup=$(jq -r '[.verticalGroupByFields.nodes[].name] | join(",")' <<<"$actual")
  [ "$a_layout" = "$(layout_enum "$layout")" ] || drift "view '$name': layout is $a_layout, config says $layout"
  [ "$a_filter" = "$filter" ] || drift "view '$name': filter is '$a_filter', config says '$filter'"
  if [ -n "$group$a_group" ] && [ "${a_group,,}" != "${group,,}" ] && ! { [ "${group,,}" = type ] && [ "${a_group,,}" = "issue type" ]; }; then
    drift "view '$name': grouped by '$a_group', config says '$group'"
  fi
  if [ -n "$vgroup$a_vgroup" ] && [ "${a_vgroup,,}" != "${vgroup,,}" ]; then
    drift "view '$name': columns by '$a_vgroup', config says '$vgroup'"
  fi
  echo "    view '$name': exists (compared)"
done < <(jq -c '.project.views[]' "$CONFIG")

while IFS= read -r extra; do
  drift "view '$extra' is in the project but not in config (delete it in the UI if unwanted)"
done < <(jq -r --argjson declared "$(cfg '[.project.views[].name]')" \
  '.views.nodes[].name | select(. as $n | $declared | index($n) | not)' <<<"$state")

echo "==> Built-in workflows (compare only; the API can't switch them)"
while IFS=$'\t' read -r wname want; do
  got=$(jq -r --arg n "$wname" '[.workflows.nodes[] | select(.name == $n) | .enabled] | if length == 0 then "missing" else .[0] end' <<<"$state")
  if [ "$got" = "$want" ]; then
    echo "    $wname: enabled=$got, as configured"
  else
    drift "workflow '$wname': enabled=$got, config says $want; switch it on the project's Workflows page"
  fi
done < <(jq -r '.project.workflows | to_entries[] | [.key, (.value | tostring)] | @tsv' "$CONFIG")

echo "==> Items: open issues of the linked repositories"
added=0
while IFS= read -r repo; do
  page=1
  while :; do
    batch=$(api "repos/$ORG/$repo/issues?state=open&per_page=100&page=$page")
    [ "$(jq length <<<"$batch")" -gt 0 ] || break
    # The issues endpoint also lists pull requests; only issues go on the project here.
    while IFS= read -r node; do
      [ -n "$node" ] || continue
      # Adding an item that is already in the project returns the existing item.
      gql -f query='mutation($p: ID!, $c: ID!) {
          addProjectV2ItemById(input: {projectId: $p, contentId: $c}) { item { id } } }' \
        -f p="$PID" -f c="$node" >/dev/null
      added=$((added + 1))
    done < <(jq -r '.[] | select(.pull_request | not) | .node_id' <<<"$batch")
    page=$((page + 1))
  done
done < <(jq -r '.project.repositories[]' "$CONFIG")
echo "    $added open issues are on the project"

if [ "$DRIFT" -gt 0 ]; then
  echo "==> Done with $DRIFT drift warning(s); see above. Project: https://github.com/orgs/$ORG/projects/$NUMBER"
else
  echo "==> Done, no drift. Project: https://github.com/orgs/$ORG/projects/$NUMBER"
fi
