# YAML files end in `.yaml`

**Decided:** every YAML file in loom's repos ends in `.yaml`: workflows, actions, configuration, test data.

**For your change**
- A file whose tool documents only `.yml` keeps that name. The list is in
  [conventions.md](../../conventions.md), and ci fails on any other.
- To add an exception, change the list and the pattern in `.github/actions/yaml-ext` together.
- Renaming a workflow starts a new history for it in Actions and breaks links and callers.

**Turned down**
- `.yml`, or either: both work on GitHub, so agents copied whichever they saw first.

**Look again when** a tool we need reads only `.yml` for files we write often.

**Evidence:** 2026-12-10. [yaml.org](https://yaml.org/faq.html) and
[RFC 9512](https://www.rfc-editor.org/rfc/rfc9512) recommend `.yaml`. [What the renaming changed](evidence.md).
