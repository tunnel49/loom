## Why

Since [loom PR 1011](https://github.com/tunnel49/loom/pull/1011), a design no longer has a `## Script` with acted scenes. The command
`design-page`, which makes the recording, still refuses a design without one. So a new design gets no recording, the link "Listen to
the design" at the top of its pull request leads nowhere, and the Flow that wrote the design ends with a warning. Whoever wants to
listen to a design before deciding on it can't.

Task: [loom#1012](https://github.com/tunnel49/loom/issues/1012), part of [loom#961](https://github.com/tunnel49/loom/issues/961).

## What Changes

- The recording holds the text under `## Summary`, spoken by the narrator, and nothing else of the design. A script in an older design is
  passed over, and nothing in it can make the command fail any more.
- A design without a Summary, or with nothing to be heard in it, still fails with a message that says so.
- What only the scenes needed goes from the code, the settings and the docs: the scenes' headings, the actors and their names, and the
  settings `actors` and `others`. `config/design-page.yaml` keeps `narrator` alone, with the voice and the pace it has now.
- The page no longer shows a name before each paragraph. With one speaker, it would say "Narrator" every time.

## Limits to hold to

- Everything else about the page and the command stays: the button, the bar, the link and the title, the arguments, the pauses, how a
  sentence is found, and what isn't heard in a paragraph. Headings inside the Summary are passed over today too.
- In the Summary, a name in bold at the start of a paragraph is text like any other words in bold, and is heard.
- `actors` and `others` aren't accepted and ignored: they are refused like any setting that doesn't exist.
- A test runs every changed line of Go, the handling of errors included, and checks what the line does. Where no test can reach a line,
  the code changes so that the line goes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `design-page`:
  - renames "The summary and the scenes are heard" to "Only the Summary is heard", and modifies it
  - modifies "Sentences are heard apart", "The page is one file that plays the recording" and "The design's text is only text"
  - removes "An actor keeps one voice"
  - replaces "Voices and pace are settings" with "The narrator's voice and pace are settings"
  - replaces "Without a whole recording there is no page" with "No page without the whole recording". Only its scenario on a design without
    a summary or script is another one.
- `design-site`: modifies "A page stays until its design is recorded again". Its example of a design that can't be recorded was one
  without a script, and is now one without a Summary. The message is the command's own, so nothing else is built for it.

## Impact

- `internal/designpage`, a comment in `cmd/design-page`, `config/design-page.yaml` and `docs/usage.md`.
- `tunnel49/starling`, which publishes the pages, runs the command from loom's `main` with the same arguments. So its next recording
  after the merge is made the new way.
- Pages that are on the site stay as they are until their design is recorded again.

By hand, after the merge:

- The Purpose of `openspec/specs/design-page/spec.md` ends with "plays its summary and its script". Archiving a Change leaves a spec's
  Purpose as it is, so a person changes it to "plays its Summary".
- A design whose recording failed before the merge, this one included, has no page until somebody asks for its recording again.
