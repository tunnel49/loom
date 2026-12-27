## Why

A design can be heard on a page of its own. That page links "The pull request" and doesn't say which one, and its title is "A design,
heard" for every design. So a page that is open on its own, or one of several in a browser's tabs, doesn't tell what it is about.

In the pull request, the link to the page stands at the end of the What. Whoever wants to listen first has to read past the text that
the recording is there to spare them. On [loom PR 859](https://github.com/tunnel49/loom/pull/859) it was twelve lines down.

Task: [loom#958](https://github.com/tunnel49/loom/issues/958), part of [loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The page's link to the pull request reads as the pull request's title and number, such as "docs: changes are reviewed without a
  second model (#957)". The page's own title, which a browser shows on the tab, is the same.
- The button to play and the bar stay first on the page, and the link comes right after them.
- The description of a design's pull request begins with the link to the page, above `## What`.
- The request for a recording also holds the pull request's title.

A page keeps the title that the pull request had when the design was recorded.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `design-page`: modifies "The page is one file that plays the recording". Adds "The page names its pull request".
- `step-result`: modifies "A proposal links the page of its design", "A proposal's design is recorded on request" and "The pull request of
  a design or a record says what and why".

## Impact

- `internal/designpage`, `internal/finalize` and `docs/`.
- The command `design-page` gets the title as a fourth argument, after the page to write. It can be left out, and the link is then the
  repository and the number, such as "loom#957". `tunnel49/starling` calls the command with three arguments and runs it from loom's
  `main`, so it has to go on working until that repository is changed too.
- The title goes into the request's `client_payload` as `title`. The workflow in `tunnel49/starling` ignores what it doesn't know.
- By hand, in `tunnel49/starling`: `.github/workflows/pages.yaml` hands the title to the command. That can only be merged once this is built,
  since the command refuses a fourth argument today.
- The check `pr-title` takes text above `## What`. It passed on [loom PR 957](https://github.com/tunnel49/loom/pull/957), whose link was moved
  there by hand.
- Pages that are on the site already stay as they are until their design is recorded again.
