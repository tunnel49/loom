# Design

## Pinning the field to Capture is a step by hand

GitHub shows a pinned field on the issues of the types it is pinned to. Neither the REST API
(`orgs/{org}/issue-fields`: name, description, data type, visibility, options) nor the GraphQL
reference offers pinning, so planning can't set it or read it. The config names the type the
field is for, in a comment, and `docs/setup.md` lists pinning as a one-time step in the org's
settings. Planning doesn't list it on every run: it can't tell whether the step is done, and a
step listed on every run would be a warning on the happy path. Revisit when GitHub offers it.

## Options are matched by name

An update replaces the field's whole option set, and an option sent without its `id` is made
anew, which would drop the values issues hold. Planning sends every option GitHub already has
with its `id`, matched to the config by name (case-insensitive, as for issue types), declared
ones as declared and undeclared ones unchanged after the declared ones, then new options.

## Visibility

`all` makes the field visible wherever the issue is, including on public repos' issues and the
Weave Project's views. The config says `all` for Capture kind: the kind is no more private than
the issue type. GitHub answers with `organization_members_only` for a restricted field and
accepts `restricted` on writes; planning compares `restricted` as equal to it.

## Migration

Capture comes in beside Signal and Idea. Once the owner's planning run has created it, the open
Signals and Ideas are retyped to Capture with the matching kind (REST issue field values), and a
later PR sets Signal and Idea to `enabled: false`.
