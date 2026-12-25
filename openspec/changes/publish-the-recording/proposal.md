## Why

`cmd/design-page` turns a change's design into a page that reads it aloud, but only for a person who starts it on their
own machine. Up to now each page was made and handed over by hand. Whoever decides on a change needs a link that opens
its page on a phone.

GitHub has no place for such a page beside the pull request. It serves a file from a repository as a download, a run's
artifact as a zip file that takes a sign-in, and an artifact on an issue without its sound. All three were tried on
2026-12-24 and 2026-12-25.

Task: [loom#652](https://github.com/tunnel49/loom/issues/652), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

A workflow in a repository of its own, `tunnel49/starling`, makes the page of a proposed change and puts it on that
repository's GitHub Pages site. The page's address follows from the repository and the Task alone:
`https://tunnel49.github.io/starling/loom-652.html`.

## Capabilities

### New Capabilities

- `design-site`: adds "A design's page has an address that is known in advance", "A page stays until its design is
  recorded again", "The site's other pages stay", "Another workflow asks for a recording", "What reads a design has no
  rights" and "The programs are the ones that were checked".

### Modified Capabilities

None.

## The message that asks for a recording

A `repository_dispatch` to `tunnel49/starling`, of the type `record-a-design`, with this `client_payload`:

```json
{
  "repository": "loom",
  "issue": 652,
  "pull_request": 690,
  "commit": "<the full SHA that holds the design>",
  "change": "publish-the-recording"
}
```

The design is `openspec/changes/<change>/design.md` at that commit of `tunnel49/<repository>`.

## Impact

- It is built by hand, as one workflow file in `tunnel49/starling`. The factory's agents don't write workflow files. That
  repository is called `recordings` until [tackler#405](https://github.com/tunnel49/tackler/issues/405) is applied. The
  workflow doesn't name its own repository, so it can be built before that.
- Loom gets this spec and nothing else: no page, no sound and no workflow. The pull request in `starling` names this
  Task, and a `docs` pull request in loom archives the change after it.
- The tests are a run of the workflow itself: a pull request there that changes it makes a real page, and publishes
  nothing. What publishes can first run after the merge.
- Nothing asks for a recording yet. That comes with [loom#653](https://github.com/tunnel49/loom/issues/653), from a flow
  in Temporal, and needs the App `tunnel49-loom-finalize` on `starling` with its right to write contents.
- The first recording after the merge is asked for by hand, once, to see that it is published.
