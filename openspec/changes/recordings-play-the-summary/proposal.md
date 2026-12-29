## Why

Designs no longer hold acted scenes ([loom#1011](https://github.com/tunnel49/loom/pull/1011)). The command `design-page`, which makes
the recording, refuses a design without a `## Script`. So a new design gets no recording, the link "Listen to the design" at the top of its pull
request leads nowhere, and the build of every new design ends with a warning. Whoever wants to listen to a design before deciding on it can't.

Task: [loom#1012](https://github.com/tunnel49/loom/issues/1012), part of [loom#961](https://github.com/tunnel49/loom/issues/961).

## What Changes

- The recording holds the text under `## Summary` in the narrator's voice, and nothing else. A `## Script` in an older design is passed over, whatever
  is in it.
- The page shows that text without the name of a speaker, since there is only one.
- What only the scenes needed goes, from the code, the tests and the settings: scenes and their headings, actors and their names, and `actors` and
  `others` in `config/design-page.yaml`. Settings that still hold these two are refused, as any unknown name is. The file keeps `narrator`, with the voice
  and the pace it has now.

How the command is called, how the summary's text is read and split into sentences, and everything else about the page stay as they are.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `design-page`
- `design-site`

Three requirements of `design-page` are removed, and two added in their place, because scenarios of theirs go. A modified requirement can't leave out a
scenario.

## Impact

- `internal/designpage`, the comment in `cmd/design-page/main.go`, `config/design-page.yaml` and `docs/usage.md`.
- `design-site` describes the workflow in `tunnel49/starling`, which runs this command from loom's `main`. Its one changed scenario follows from the
  command's new message, so there is nothing to build or test for it here, and nothing changes in `tunnel49/starling`.
- A test runs every line of Go that this changes.
- By hand, after the merge: the Purpose of `openspec/specs/design-page/spec.md` ends in "plays its summary and its script", and has to end in "plays its
  summary". Archiving a change leaves the Purpose of a spec as it is.
- Pages that are on the site stay as they are. A design whose recording failed gets its page only when a recording is asked for again.
