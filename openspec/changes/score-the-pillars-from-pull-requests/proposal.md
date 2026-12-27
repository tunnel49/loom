## Why

[weave#85](https://github.com/tunnel49/weave/issues/85) scores the project on five pillars. The scores were counted once, by hand,
on 2026-12-27. They are out of date the same day, and a second count by someone else could come out differently. With the rules in
code, whoever asks gets the same numbers, whenever they ask.

Five of the metrics can be read from pull requests, and they are enough to score the pillars Building and Intake. The count by hand
took more than a thousand requests to GitHub. A workflow's own token gets 1,000 an hour for each repository, shared with the
factory's other runs, so the same way of counting can't run there.

Task: [loom#892](https://github.com/tunnel49/loom/issues/892), part of [weave#85](https://github.com/tunnel49/weave/issues/85).

## What Changes

- A new command, `go run ./cmd/pillars [end]`, reads the pull requests of one week from GitHub and prints five metrics and the
  scores of their pillars. `end` is a time such as `2026-12-27T10:00:00Z`. The week is the seven days before it, and without it
  the seven days before now. Anything else as `end` is refused before GitHub is asked.
- It only reads. It uses `GITHUB_API_URL` and `GH_TOKEN`, as `internal/github` does, and no token but that one.
- When GitHub refuses or can't be reached, it prints no numbers, says so and why on standard error, and ends with the exit code 1.

What it prints, here with the numbers that were counted by hand:

```markdown
The pillars from 2026-12-20 10:00 to 2026-12-27 10:00 UTC

| Pillar | Metric | Good cases | All cases | Share | Score |
|---|---|---|---|---|---|
| Intake | Work leads back to a Story | 329 | 375 | 87.7% | 4 |
| Intake | Designs hold as the factory wrote them | 4 | 10 | 40.0% | 2 |
| Building | The factory writes the code | 63 | 204 | 30.9% | 2 |
| Building | The factory's code holds as it was written | 28 | 70 | 40.0% | 2 |
| Trust | Nobody had to approve it | 0 | 375 | 0.0% | 1 |

| Pillar | Score |
|---|---|
| Intake | 2.7 |
| Building | 2.0 |
| Trust | none, only 1 of its metrics is measured |
```

A metric with fewer than five cases keeps its two counts, has `–` as its share, and `not measured, fewer than 5 cases` as its score.
A pillar without a measured metric has `none, none of its metrics is measured`. The numbers are public in a job's log, and so is
an error: neither holds a title or text from GitHub, beside GitHub's own message.

## Capabilities

### New Capabilities

- `pillar-scores`: how the metrics are counted and scored. Adds "The pull requests of one week are counted", "A share becomes a
  score", "A pillar's score needs two measured metrics", "Work leads back to a Story", "The factory writes the code", "The factory's
  work holds as it was written", "Nobody had to approve it", "A refusal gives no scores" and "A week takes few requests".

### Modified Capabilities

None.

## New sentences

The scenarios run as tests, and no sentence of the glossary speaks of pull requests or scores. These 19 are new, for a section of
their own, "Sentences about the pillars", which only this spec uses. In them `loom#1` is number 1 in `tunnel49/loom`, and so for the
other repositories. A login that ends in `[bot]` is an App's, and any other is a person's.

Before the run:

- `the pull request {} was merged at {}`: it was merged at that time. Unless another sentence says otherwise, the person `ada` opened
  it from the branch `fix-typo` with one commit of her own, it changed only `README.md`, nobody reviewed it, and its text names no issue.
- `the pull request {} was closed without a merge at {}`: the same, but it was closed at that time and never merged.
- `{} opened the pull request {} from the branch {}`: that login opened it, and wrote its first commit.
- `the pull request {} changed the files:`: exactly these, one path on each line.
- `the pull request {} also has a commit by {}`: one with one parent, by that login, beside the commits it has.
- `{} merged main into the pull request {}`: it also has a commit with two parents, by that login.
- `{} gave the pull request {} a review that is now {}`: GitHub lists that review, by that login, with that state.
- `the text of the pull request {} has the line {}`: that line is in its text, with other text above it.
- `the issue {} is a {}`: that issue exists and has that type. Without the next sentence it has no issue above it. An issue that a
  scenario doesn't name doesn't exist.
- `the issue {} is under {}`: the second is the issue right above the first.
- `there are {} more pull requests like {}`: so many more in the same repository, each with a number of its own, and in all else as the
  scenario has described that one so far. If its text names an issue, each names one of its own, with the same type and under the same issue.
- `GitHub refuses every request after the first {} and says {}`: it answers so many requests, and then each with status 403 and that message.

The run:

- `the pillars are scored for the week that ends at {}`: the command runs with that time as its `end`.

After the run:

- `the metric {} has {} good cases of {}, the share {} and the score {}`: the command succeeded and printed exactly that for it.
- `the metric {} has {} good cases of {} and isn't measured`: the command succeeded, printed both counts, and said that it isn't measured.
- `the pillar {} has the score {}`: the command succeeded and printed that score for it.
- `the pillar {} has no score`: the command succeeded and said that it has none.
- `the scoring fails, gives no score and says {}`: the exit code is 1, standard output is empty, and those words are in the error.
- `GitHub was asked at most {} times`: every request that reached GitHub counts, through REST and GraphQL alike.

## What GitHub answers

Seen on 2026-12-27 through the REST API. Only the needed fields are shown. Lists have at most 100 entries a page (`per_page=100&page=2`).

| Request | Answer |
|---|---|
| `GET /repos/tunnel49/loom/pulls?state=closed&sort=updated&direction=desc` | A list of `{"number": 844, "merged_at": "2026-12-27T10:10:12Z", "closed_at": "2026-12-27T10:10:12Z", "updated_at": "2026-12-27T10:10:13Z", "user": {"login": "tunnel49-loom-finalize[bot]", "type": "Bot"}, "head": {"ref": "implement/802-…"}, "body": "## What…"}`. `merged_at` is null when it was closed without a merge |
| `GET /repos/tunnel49/loom/pulls/869/files` | A list of `{"filename": "build/build.go", "status": "modified"}` |
| `GET /repos/tunnel49/loom/pulls/869/reviews` | A list of `{"state": "COMMENTED", "user": {"login": "…", "type": "Bot"}}`. An approval has the state `APPROVED`, or `DISMISSED` once a later push took it away. A person's `type` is `User` |
| `GET /repos/tunnel49/loom/pulls/853/commits` | A list of `{"sha": "…", "author": {"login": "claude", "type": "User"}, "parents": [{"sha": "…"}]}`. A merge has two parents. `author` can be null |
| `GET /repos/tunnel49/loom/issues/848` | `{"number": 848, "type": {"name": "Task"}, "repository_url": "https://api.github.com/repos/tunnel49/loom"}`. `type` can be null, and a pull request has the field `pull_request` |
| `GET /repos/tunnel49/loom/issues/848/parent` | The issue above it, in the same form, also when it is in another repository. Without one: status 404 and `{"message": "No parent issue found"}` |

One REST request for each pull request and issue is too many, so files, reviews and issues have to come through GraphQL, many in
one query. `internal/github/threads.go` and `internal/intake` use GraphQL already. The fields named here are in GitHub's published schema
(`@octokit/graphql-schema` 16.0.0, looked up on 2026-12-27). **No such query has been tried on the real GitHub**, so how it answers, and
the limits below, are from memory:

- `repository(owner, name) { pullRequests(first, after, states: [MERGED, CLOSED], orderBy: {field: UPDATED_AT, direction: DESC}) }`, with
  `number`, `mergedAt`, `closedAt`, `updatedAt`, `headRefName`, `body`, `author { __typename login }`, `files(first) { nodes { path } }` and
  `reviews(first) { nodes { state author { __typename login } } }`. A list inside it has a `pageInfo` of its own.
- `repository(owner, name) { issueOrPullRequest(number) { ... on Issue { issueType { name } parent { … } } } }`. One query can ask for many
  under aliases, and `parent` can be nested. `issue(number)` finds no pull requests, and `Refs #471` can name one.
- An App's login has no `[bot]` here, and its `__typename` is `Bot`.
- For a number that isn't there, GitHub answers 200 with null in its place and an error of the type `NOT_FOUND`, beside the data
  of the others. `github.Call` turns any error into a failure of the whole call, so this case needs something more there.
- A commit's author may lack its account when that is an App. The REST list of commits gives the account's login, and the count by
  hand used REST. Only the factory's own pull requests need their commits, about 80 in the week counted by hand.
- GitHub limits a query by the number of entries it can give, inner lists included: 500,000, and a hundred requests for lists cost
  one of the 1,000 points an hour that a workflow's token has for GraphQL. Pages of 50 pull requests stay far below both.

A pull request that was merged or closed in the week was last updated then or later. So a repository's list, newest update first, is
read until an entry was updated before the week began, and an entry updated since the week ended is no reason to stop.

## Impact

- New: `cmd/pillars`, a package for it in `internal/`, and a section in `docs/usage.md`. `internal/github` where it lacks something. No new
  dependency, setting or right.
- The spec's test names the change `score-the-pillars-from-pull-requests`, as `TestProposeSpec` in `internal/act` names its own. If one package in
  `internal/` holds the definitions of every spec's sentences by the time of the build, this spec's go there. Otherwise they are in the
  tests of the new package.
- The sentences above are in `openspec/specs/glossary.md` with this proposal, since the building agent can't write there. Their code can't be
  there first, since it calls what this change builds. So the agent writes it, to the meanings above.
- **After the merge, by hand:** the command is run for the week that ends at `2026-12-27T10:00:00Z` and compared with the numbers above. They
  should be nearly the same. It is also the first time that GitHub's real answers through GraphQL are seen. Whether a workflow's own
  token can read all six repositories shows only in a workflow.

Not in this change: sending the numbers anywhere, a workflow that runs the command, the other metrics and the other pillars.
