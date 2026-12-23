# A GitHub App is described by its manifest in `apps/`

**Decided:** `apps/<role>.json` says what each of loom's Apps may do. An App is created from it on the
bootstrap page, and app-setup stores its key.

**For your change**
- Change permissions in the manifest first, by pull request, then by hand on the App's page: GitHub has no
  API for it. Each privileged run warns when the two differ.
- The one-time code works once, for an hour. Check everything that can fail before it is used.
- An App can't be made again under the same name until the old one is deleted.
- Prefer an App without a stored key: GitHub can trust the job's own identity (public preview). finalize's
  App works that way and is set up by hand ([setup.md](../../setup.md)).

**Turned down**
- Creating Apps by hand: ten minutes each, with a key file to copy, and no record of the permissions.

**Look again when** the keyless way is out of preview, since app-setup is then no longer needed.

**Evidence:** 2026-12-09, amended up to 2026-12-23, [what GitHub offers and how app-setup works](evidence.md).
