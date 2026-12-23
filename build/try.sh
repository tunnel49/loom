#!/usr/bin/env bash
# Runs one case of the trial and prints what Temporal and GitHub say happened.
set -uo pipefail
go build -o "$RUNNER_TEMP/build" ./cmd/build || exit 1
job() { "$RUNNER_TEMP/build"; echo "the job ended with $?"; }
case "$CASE" in
  plain) job ;;
  killed)
    "$RUNNER_TEMP/build" & sleep 20; kill -9 $!; echo "killed the job's program"
    job ;;
  lost-answer)
    python3 lose_answer.py & sleep 1
    GITHUB_API_URL=http://127.0.0.1:8099 job ;;
  cancelled)
    job & sleep 25; "$RUNNER_TEMP/temporal" workflow cancel --workflow-id "$REPOSITORY"; wait ;;
esac
"$RUNNER_TEMP/temporal" workflow show --workflow-id "$REPOSITORY" | cut -c1-200
echo "GitHub's runs for this build:"
curl -sS -H "Authorization: Bearer $GH_TOKEN" "$GITHUB_API_URL/repos/$GITHUB_REPOSITORY/actions/workflows/sandbox.yaml/runs?event=workflow_dispatch" |
  jq -r --arg t "implement $REPOSITORY#$ISSUE" '.workflow_runs[] | select(.display_title == $t) | [.id, .display_title, .status, .conclusion, .created_at, .updated_at] | @tsv'
