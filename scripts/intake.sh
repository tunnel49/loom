#!/usr/bin/env bash
# shellcheck disable=SC2016  # GraphQL variables live in single-quoted queries
# intake — put the open issues of Loom's repos on the Weave project (ADR 0013), and give those
# there without a Status the Status Backlog (spec project-intake).
#
#   scripts/intake.sh tunnel49                         every open issue
#   scripts/intake.sh tunnel49 <issue node id> <ref>   one issue (ref such as loom#12, for the log)
#
# Run by the intake workflow ("Setup · Add issues and PRs to the project") as tunnel49-loom-intake: org
# Projects (read and write), repo Issues (read). No approval: it only adds issues to the project,
# which planning's Apply would add anyway, and never changes a Status that is set. The project and its repos come from
# config/planning.json, as for planning: every repo with the topic, plus any listed by name.
# Errors are GitHub's own, from gh. Requires: gh (GH_TOKEN), jq.
set -euo pipefail

ORG="${1:-}"; [ -n "$ORG" ] || { sed -n '5,6p' "$0" | sed 's/^# *//' >&2; exit 2; }
NODE="${2:-}"; REF="${3:-$NODE}"
CONFIG="${PLANNING_CONFIG:-$(dirname "$0")/../config/planning.json}"
NUMBER=$(jq -r '.project.number // empty' "$CONFIG")
gql() { gh api graphql "$@"; }

if [ -z "$NUMBER" ]; then
  echo "::error::config/planning.json gives no project.number. Run Setup · Issue types and project, then set the number it reports."
  exit 1
fi
# By number, which a rename doesn't change. gh shows GitHub's own message if it can't be read.
project=$(gql -f query='query($org: String!, $n: Int!) {
    organization(login: $org) { projectV2(number: $n) { id number title closed
      field(name: "Status") { ... on ProjectV2SingleSelectField { id options { id name } } } } } }' \
  -f org="$ORG" -F n="$NUMBER" | jq -c '.data.organization.projectV2 // empty') || {
  echo "::error::Can't read project #$NUMBER of $ORG (project.number in config/planning.json)."
  exit 1
}
if [ -z "$project" ] || [ "$(jq -r .closed <<<"$project")" = true ]; then
  echo "::error::No open project #$NUMBER in $ORG. Run Setup · Issue types and project first."
  exit 1
fi
PID=$(jq -r .id <<<"$project")
echo "==> Project $(jq -r .title <<<"$project"): https://github.com/orgs/$ORG/projects/$NUMBER"

FIELD=$(jq -r '.field.id // empty' <<<"$project")
BACKLOG=$(jq -r '[.field.options // [] | .[] | select(.name == "Backlog") | .id][0] // empty' <<<"$project")
# What intake reads of an item, and which ones it gives a Status: open issues that have none.
ITEM='id isArchived fieldValueByName(name: "Status") { ... on ProjectV2ItemFieldSingleSelectValue { name } }
  content { ... on Issue { id number state repository { name } } }'
IS_BLANK='.fieldValueByName == null and .content.state == "OPEN" and (.isArchived | not)'
# set_backlog <item id> <ref>: give the item the Status Backlog, unless it got one since it was
# read (GitHub sets one when a pull request is linked, for example).
set_backlog() {
  local now
  now=$(gql -f query='query($id: ID!) { node(id: $id) { ... on ProjectV2Item { '"$ITEM"' } } }' -f id="$1")
  if ! jq -e ".data.node | $IS_BLANK" <<<"$now" >/dev/null; then
    echo "    $2: Status left as it is"
    return
  fi
  if [ -z "$BACKLOG" ]; then
    echo "::error::The project's Status field has no option Backlog, so $2 has no Status. Tackler keeps the options (tunnel49/tackler, config/github/projects.yaml)."
    exit 1
  fi
  gql -f query='mutation($p: ID!, $i: ID!, $f: ID!, $o: String!) {
      updateProjectV2ItemFieldValue(input: {projectId: $p, itemId: $i, fieldId: $f,
        value: {singleSelectOptionId: $o}}) { projectV2Item { id } } }' \
    -f p="$PID" -f i="$1" -f f="$FIELD" -f o="$BACKLOG" >/dev/null
  echo "    $2: Status Backlog"
}

# Issues already on the project, and those among them to give a Status.
on_project='[]'; blank='[]'; cursor=null
while :; do
  after=(); [ "$cursor" = null ] || after=(-f after="$cursor")
  page=$(gql -f query='query($id: ID!, $after: String) { node(id: $id) { ... on ProjectV2 {
      items(first: 100, after: $after) { pageInfo { hasNextPage endCursor }
        nodes { '"$ITEM"' } } } } }' -f id="$PID" "${after[@]}" | jq -c .data.node.items)
  on_project=$(jq -c --argjson p "$page" '. + [$p.nodes[].content.id // empty]' <<<"$on_project")
  blank=$(jq -c --argjson p "$page" --arg n "$NODE" '. + [$p.nodes[] | select('"$IS_BLANK"')
      | select($n == "" or .content.id == $n)
      | {item: .id, ref: "\(.content.repository.name)#\(.content.number)"}]' <<<"$blank")
  [ "$(jq -r .pageInfo.hasNextPage <<<"$page")" = true ] || break
  cursor=$(jq -r .pageInfo.endCursor <<<"$page")
done

if [ -n "$NODE" ]; then
  missing=$(jq -nc --arg n "$NODE" --arg r "$REF" '[{node_id: $n, ref: $r}]')
else
  topic=$(jq -r '.project.repositories_topic // empty' "$CONFIG")
  repos=$( {
    jq -r '.project.repositories // [] | .[]' "$CONFIG"
    [ -z "$topic" ] || gh api "search/repositories?q=org:$ORG+topic:$topic&per_page=100" --jq '.items[].name'
  } | sort -u)
  echo "==> Repositories (topic ${topic:-none}): $(echo $repos)"
  missing='[]'
  while IFS= read -r repo; do
    [ -n "$repo" ] || continue
    pg=1
    while :; do
      batch=$(gh api "repos/$ORG/$repo/issues?state=open&per_page=100&page=$pg")
      [ "$(jq length <<<"$batch")" -gt 0 ] || break
      # The issues endpoint lists pull requests too. The page goes on stdin: as an argument,
      # 100 issues with their bodies are too long ("Argument list too long").
      missing=$(jq -c --argjson acc "$missing" \
        '$acc + [.[] | select(.pull_request | not) | {node_id, ref: "\(.repository_url | split("/") | last)#\(.number)"}]' <<<"$batch")
      pg=$((pg + 1))
    done
  done <<<"$repos"
fi
missing=$(jq -c --argjson have "$on_project" 'map(select(.node_id as $n | $have | index($n) | not))' <<<"$missing")

[ "$(jq length <<<"$missing")" != 0 ] || echo "    already on the project: ${REF:-every open issue}"
while IFS=$'\t' read -r node ref; do
  item=$(gql -f query='mutation($p: ID!, $c: ID!) {
      addProjectV2ItemById(input: {projectId: $p, contentId: $c}) { item { id } } }' \
    -f p="$PID" -f c="$node" | jq -r .data.addProjectV2ItemById.item.id)
  echo "    added $ref"
  blank=$(jq -c --arg i "$item" --arg r "$ref" '. + [{item: $i, ref: $r}]' <<<"$blank")
done < <(jq -r '.[] | [.node_id, .ref] | @tsv' <<<"$missing")

while IFS=$'\t' read -r item ref; do
  set_backlog "$item" "$ref"
done < <(jq -r '.[] | [.item, .ref] | @tsv' <<<"$blank")
