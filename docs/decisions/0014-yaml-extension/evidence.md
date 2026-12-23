Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0014 — YAML files end in .yaml

Date: 2026-12-10 · Status: accepted (chosen 2026-12-10)

## Context
Loom's workflows and actions ended in `.yml`, its actionlint config in `.yaml`. Both work on
GitHub, so nothing kept them consistent, and agents copied whichever they saw first. The YAML
FAQ (yaml.org) and RFC 9512, which registers the `application/yaml` media type, recommend
`.yaml`. A few tools document only a `.yml` name.

## Decision
- Every YAML file in a Loom repo ends in `.yaml`: workflows, actions, configs, fixtures. The
  existing files were renamed; git history is not rewritten.
- Files whose tool documents only `.yml` keep it. The list, with a doc for each, is in
  `docs/conventions.md` ("File names").
- ci enforces it: `.github/actions/yaml-ext` fails on any other `.yml` file. loom's ci runs it;
  product repos can call it from their ci.
- repo-setup accepts `ci` and `pr-title` workflows under either extension, so a repo that isn't
  renamed yet keeps its required checks.

## Consequences
- A workflow's file name is its id: renamed workflows start a new history on the Actions page
  (old runs stay under the old name), links to `actions/workflows/<file>.yml` break, and
  scheduled workflows (intake, app-drift) register again under the new name.
- Product repos call loom's reusable workflows by path, so their callers must switch to
  `<role>.yaml@main` when loom's rename merges. loom-e2e changes in a PR merged right after
  loom's; a repo created later from loom-template gets the new names.
- Branches opened before the rename that add or edit workflows must rebase and rename.
