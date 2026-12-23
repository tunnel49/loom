Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0009 — Flow Apps as code: manifests, app-setup and app-drift

Date: 2026-12-09 · Status: accepted (operator: no clickops; scripted App creation, 2026-12-09)

## Context
Each privileged flow has its own GitHub App (ADR 0006). Creating one by hand takes about ten
minutes in a phone browser, including copying a `.pem` file into an environment secret, and
nothing records what the App's permissions should be. GitHub offers:

- **App manifests**: a JSON description that GitHub turns into an App after one tap. The browser
  must POST the manifest; GitHub redirects back with a one-time code (single use, one hour),
  which `POST /app-manifests/{code}/conversions` (no auth) turns into the App's id, client id
  and private key.
- **Device flow**: a job can get a short-lived user token after the operator enters a code at
  github.com/login/device.
- **No API to change an existing App's permissions**, or to install it.

## Decision
- **Manifests in loom**: `apps/<role>.json`, one per flow, the source of truth for each App's
  permissions and events. Names follow ADR 0006 and the role names of #39: `tunnel49-loom-<role>`.
- **Bootstrap page**: `site/apps/index.html`, published to GitHub Pages by the `pages` workflow,
  which uploads `site/` only (so docs are never served as a site; amended 2026-12-09). It POSTs the
  chosen manifest to the org's "new App" page and shows the returned code.
- **app-setup** (`app-setup.yaml`, `scripts/app-setup.sh`), dispatched with only the code (the flow is read from the name of the App the code created, so a run can't be set up for the wrong App; amended 2026-12-09 after a mismatched run):
  converts the code at once (no approval wait, so the code is spent before anyone reading the
  public run could use it), signs the operator in with the device flow, checks the token is the
  actor's own, then creates the flow's environment (operator as required reviewer, `main` only)
  and stores `APP_PRIVATE_KEY` and `APP_CLIENT_ID` in it. The key never appears in a log.
- The device flow goes through **`tunnel49-loom-app-setup`**, a keyless App installed on loom
  only, with repo Administration, Environments and Variables. Its user tokens act as the
  operator within those permissions and only after the operator enters the device code. It is
  created first, by the same page; its own key is discarded.
- **app-drift**: a weekly workflow reads each App (`GET /apps/{slug}`) and compares it with its
  manifest, opening or updating one issue with the differences and links to the permissions
  pages, and closing it when they match. Every privileged run also compares its own App and what
  its installation accepted (ops.yaml, warnings only).

## Consequences
- Bootstrapping a fresh org: set Pages' source to GitHub Actions and run `pages`, then per App: tap
  Create on the page, run app-setup, enter the device code, tap Install. app-setup's own App
  also needs "Enable Device Flow" ticked once; manifests can't set it.
- Changing permissions stays a manual step (edit the manifest in a PR, then change the App to
  match on its settings page); app-drift makes any difference visible within a week.
- 2026-12-15 amendment (#102): the weekly sweep is retired. It read each App with the workflow's
  `GITHUB_TOKEN`, which gets 403 on a private App, so it never compared anything. The per-run
  check in ops.yaml stays; a weekly check of every App, each read as itself, is planned in
  Tackler (tunnel49/tackler#156).
- An App can't be recreated under its existing name: delete it first. The existing
  `tunnel49-loom-warp` App is replaced by `tunnel49-loom-repo-setup` in the wider rename (#39, ADR 0010).
- The device-flow token can't be revoked without a client secret, which loom doesn't keep; it
  never leaves the job and GitHub expires it after eight hours.
- 2026-12-23 amendment ([loom#358](https://github.com/tunnel49/loom/issues/358)): `tunnel49-loom-finalize`
  has a manifest but no stored key. GitHub Apps can trust an Actions job's identity token since
  2026-12-18 (public preview), so its App is created from a filled-in form and given one policy by hand,
  without app-setup (`docs/setup.md`, "The App of finalize"). The other Apps keep their keys for now.
