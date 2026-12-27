# Issue types and the project's settings are code

**Decided:** the organization's issue types and fields, and the GitHub Project's title, description, Status options
and views, are declared in Tackler. loom's planning flow only puts issues on the Project.

**For your Change**
- Don't change any of these in GitHub's settings.
- planning puts loom's repos' open issues on the Project, and does nothing to issue types and fields.
- What GitHub's API can't change is reported as a difference, not passed over.
- Extend this in Tackler rather than in planning, which it is taking over.

**Turned down**
- Settings changed by hand: no review and no history.
- Adding this to repo-setup's App: one key would then reach both repo settings and the organization.

**Look again when** Tackler has taken over the Project's items
([tackler#168](https://github.com/tunnel49/tackler/issues/168)).

**Evidence:** 2026-12-09, amended 2026-12-22 and 2026-12-27, [what the API could do then](evidence.md).
