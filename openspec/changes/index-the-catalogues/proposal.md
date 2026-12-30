## Why

Repositories of tunnel49 describe themselves in a catalogue, in Backstage's format: what they consist of, whom it belongs to and what it depends
on. Each catalogue is only in its own repository. A question that goes over several, such as what depends on a key in Tackler, takes opening
every repository, and nothing notices a link that leads nowhere. A script that put the catalogues together once found three, with 31 entities and
60 links, and the result was 27 KB. So one small file can hold them all, for a program or an agent to query.

Task: [loom#1145](https://github.com/tunnel49/loom/issues/1145), part of [loom#1130](https://github.com/tunnel49/loom/issues/1130).

## What Changes

- A new command, `go run ./cmd/catalogue <folder>`, reads the catalogue of every public repository of tunnel49 from GitHub and writes them as one
  index, `index.json`, into that folder. It makes the folder when it isn't there.
- The index also names what is wrong in the catalogues. That stops nothing: the command succeeds all the same.
- When GitHub doesn't give all that the command asks for, it fails and writes nothing, since a short outage would otherwise look like a repository
  without a catalogue. An index from an earlier run stays as it was.

Nothing starts the command yet, and nobody gets the index by it. Publishing it is a Task of its own.

## The index

```json
{
  "read": {
    "tackler": {"commit": "4f1c…", "at": "2026-12-30T12:00:00Z"}
  },
  "entities": {
    "resource:tackler-state-bucket": {
      "from": "tackler/catalog/resource-tackler-state-bucket.yaml",
      "kind": "Resource",
      "metadata": {"name": "tackler-state-bucket", "labels": {"tunnel49.net/data-class": "internal"}},
      "spec": {"type": "bucket", "owner": "group:maintainers", "system": "tackler", "dependsOn": ["resource:tackler-key-ring"]}
    }
  },
  "links": [
    {"from": "resource:tackler-state-bucket", "kind": "system", "to": "system:tackler"},
    {"from": "resource:tackler-state-bucket", "kind": "dependsOn", "to": "resource:tackler-key-ring"}
  ],
  "problems": [
    {
      "kind": "link-to-nowhere",
      "repository": "tackler",
      "file": "tackler/catalog/resource-tackler-state-bucket.yaml",
      "text": "resource:tackler-state-bucket has a dependsOn link to resource:tackler-key-ring, which no catalogue has."
    }
  ]
}
```

- `file` is written like `from`. The `kind` of a problem is `link-to-nowhere`, `unreadable-file`, `no-catalogue` or `name-used-twice`, and `text`
  is one plain sentence, in words like those above.
- A part without entries is `{}` or `[]`, never `null`.

## Limits to hold to

- No server, no database and no new Go module: `go.yaml.in/yaml/v3` is there already. It is kept small, because we expect to rewrite it.
- The organization is always `tunnel49`. No list of its repositories is kept in loom.
- The command uses `GITHUB_API_URL` and `GH_TOKEN`, as `internal/github` does, and no other token. It only reads. The time comes in from outside,
  so that a test can set it.
- The token can be a person's and see private repositories. So what counts is the `visibility` of each repository in GitHub's answer, not only that
  public ones were asked for.
- `cmd/catalogue` only calls `Main` of `internal/catalogue`. A test runs every other line of the new code, the handling of errors included.
- Read into a Go `any`, an unquoted `2026-12-30` becomes a time and comes out as `2026-12-30T00:00:00Z`. Tried with the module above. Some YAML has
  no form in JSON, such as `.nan` or a key `true`, and fails the encoding.
- It doesn't compare a catalogue with what is live.

## What GitHub answers

From memory: **none of it was tried.** `<commit>` and `<blob>` are SHAs.

| Request | Answer |
|---|---|
| `GET /orgs/tunnel49/repos?type=public&per_page=100&page=1` | A list of `{"name": "loom", "visibility": "public", "archived": false}`, at most 100 a page |
| `GET /repos/tunnel49/loom/branches/main` | `{"commit": {"sha": "<commit>"}}`. Without that branch, also in an empty repository: status 404 and `{"message": "Branch not found"}` |
| `GET /repos/tunnel49/loom/git/trees/<commit>?recursive=1` | `{"tree": [{"path": "catalog/system-loom.yaml", "type": "blob", "sha": "<blob>"}], "truncated": false}`, with every file. `truncated` is true when files are missing from it |
| `GET /repos/tunnel49/loom/git/blobs/<blob>` | `{"content": "…", "encoding": "base64"}`, with line breaks in `content` |

Read this way, a missing file shows in the list of files, and only the 404 `Branch not found` isn't a refusal. Any other 404 is one.

## Capabilities

### New Capabilities

- `catalogue-index`

### Modified Capabilities

None.

## Impact

- New: `cmd/catalogue`, `internal/catalogue` and a section in `docs/design.md`. `internal/github` where it lacks something.
- A public file is copied as it is, so a private repository that such a file names is in the index by that. It is public already.
- **After the merge, by hand:** somebody runs the command against GitHub, looks whether every public repository is in `read`, and compares loom's part
  with its catalogue. As that was on 30 December 2026, it gives 12 entities, the `Location` among them, and 17 links. Each App added to it since, as
  the others are, makes that one entity and two links more. This run is also the first time that GitHub's real answers are seen.
- Whether the token of a job in loom can read all of this shows only in a job, so with the Task that publishes the index.
