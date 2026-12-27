## Why

The factory has each new design recorded, and its page has an address that anyone can open
([loom#653](https://github.com/tunnel49/loom/issues/653)). But only the flow's run page shows that address. A person who
opens the pull request or its Task, often on a phone, can't tell that there is a page that reads the design aloud.

Task: [loom#654](https://github.com/tunnel49/loom/issues/654), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The description of a pull request from the step `propose` has a link to the page of its design.
- When the design has been recorded, the flow `propose` puts the same link in a comment on the Task's issue in loom.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: adds "A proposal links the page of its design".
- `change-writing`: adds "The Task links the page of its design".

## Limits to hold to

- The address is `https://tunnel49.github.io/starling/<repository>-<issue>.html`, such as
  `https://tunnel49.github.io/starling/loom-654.html`. It is written out, not hidden behind other words.
- In the description it is a paragraph of its own, the last one under `## What`: "Listen to the design:
  https://tunnel49.github.io/starling/loom-654.html (the page comes a few minutes after this pull request)."
- The issue's own text stays as it is. The sandbox works on an issue only when someone with Write in loom last wrote it,
  so a text that the flow had changed would stop the Task from being built.
- The flow's token can write issues in loom and nowhere else. For a Task in another repository there is no comment.

## Impact

- The code is in `internal/finalize` and `build/`. The factory builds it, after loom#653. No workflow, App or token
  changes.
- A pull request's description becomes the message of its commit on `main`, so the link is kept there too.
- A pull request that a person opens for a change gets no link by this.
