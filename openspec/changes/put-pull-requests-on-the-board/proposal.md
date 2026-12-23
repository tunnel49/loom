## Why

The Weave board, the organization's GitHub Project, is where people look for what is going on and what waits for them.
It shows only issues. Pull requests are what most often waits for a person, and they aren't there.

Task: [loom#534](https://github.com/tunnel49/loom/issues/534), part of
[loom#82](https://github.com/tunnel49/loom/issues/82).

## What Changes

- A new command, `cmd/intake`, puts the open pull requests of the board's repositories on the board.
- It keeps their Status right: In progress for a draft, In review for one that is ready.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `project-intake`: adds the requirements "Open pull requests are on the project", "A pull request's Status follows
  its draft state" and "A refusal doesn't stop the rest".

## Impact

- `cmd/intake` only calls `Main` in `internal/intake`. GitHub is called through `internal/github`, with no new
  dependency. Tests use a stand-in for GitHub's API.
- No workflow runs the command yet. That, the decision record and the rest of the documentation come in a pull request
  made by hand.
- Issues stay with `scripts/intake.sh`. The command leaves every item on the project that isn't a pull request alone.
- Merged and closed pull requests are none of its business: the project's own workflows set them to Done.
- The job's environment has `GH_TOKEN`, `GITHUB_API_URL` and `GITHUB_REPOSITORY_OWNER`, the organization. The command
  runs in a checkout of loom and reads `config/planning.json` there: `project.number`, `project.repositories_topic`
  and `project.repositories`.

GitHub's API, as the command needs it:

- The repositories with the topic: `GET /search/repositories?q=org:<org>+topic:<topic>&per_page=100`, names in
  `items[].name`.
- A repository's open pull requests: `GET /repos/<org>/<repo>/pulls?state=open&per_page=100&page=<n>`, each with
  `number`, `node_id` and `draft`. A page with fewer than 100 is the last.
- The rest is GraphQL, `POST /graphql`. The project, with its Status options:
  `query($org: String!, $n: Int!) { organization(login: $org) { projectV2(number: $n) { id closed field(name: "Status") { ... on ProjectV2SingleSelectField { id options { id name } } } } } }`
- Adding a pull request by its `node_id`. For one that is already there, GitHub answers with the item it has:
  `mutation($p: ID!, $c: ID!) { addProjectV2ItemById(input: {projectId: $p, contentId: $c}) { item { id isArchived fieldValueByName(name: "Status") { ... on ProjectV2ItemFieldSingleSelectValue { name } } } } }`
- Setting the Status, which GitHub refuses for an archived item:
  `mutation($p: ID!, $i: ID!, $f: ID!, $o: String!) { updateProjectV2ItemFieldValue(input: {projectId: $p, itemId: $i, fieldId: $f, value: {singleSelectOptionId: $o}}) { projectV2Item { id } } }`
