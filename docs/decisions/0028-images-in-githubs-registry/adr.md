# Images stay in GitHub's registry for now

**Decided:** the images we build are published to GitHub's container registry. A job that needs one that is
still private pulls it with a token that can only read packages. Google Artifact Registry, set up by Tackler,
is the later way ([tackler#227](https://github.com/tunnel49/tackler/issues/227)).

**For your change**
- The images are meant to be public, so put nothing private in them.
- Pull by digest and check the attestation, as the act job does.
- A new package starts out private, and GitHub has no API to change that.
- Where the token is kept is not decided here.
  [weave/ADR-0012](https://github.com/tunnel49/weave/blob/main/docs/decisions/0012-secrets-in-google-secret-manager/adr.md)
  is newer and makes no exception for it.

**Turned down**
- Artifact Registry now: access would be in code, but every pull to one of GitHub's runners costs money.
- Making each package public by hand: many are planned.
- A GitHub App's token: GitHub's registry doesn't accept it.

**Look again when** a second repo needs a private image, or GitHub's registry accepts an App's token.

**Evidence:** 2026-12-20, from documentation and the measured size of the agent image, in
[tackler#227](https://github.com/tunnel49/tackler/issues/227).
