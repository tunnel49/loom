# Issue types and the project's settings are code

**Decided:** the organization's issue types and fields are declared in loom's `config/planning.json`, and
the planning flow applies them. The GitHub Project's title, description, Status options and views are
declared in Tackler.

**For your change**
- Don't change any of these in GitHub's settings.
- planning also puts loom's repos' open issues on the Project. It reports issue types that aren't declared, and never
  deletes one.
- What GitHub's API can't change is reported as a difference, not passed over.
- Extend this in Tackler rather than in planning, which it is taking over.

**Turned down**
- Settings changed by hand: no review and no history.
- Adding this to repo-setup's App: one key would then reach both repo settings and the organization.

**Look again when** Tackler has taken over issue types and items
([tackler#168](https://github.com/tunnel49/tackler/issues/168)).

**Evidence:** 2026-12-09, amended 2026-12-22, [what the API could do then](evidence.md).
