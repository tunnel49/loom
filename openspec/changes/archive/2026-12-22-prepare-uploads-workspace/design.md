## Context

`internal/prepare` packs a commit, `internal/envelope` encrypts a file with a data key that Cloud
KMS wraps. The key and the workload identity provider are live (tackler#213). The provider
accepts GitHub's tokens from loom's `main` only, and the key's grant names the environment
`prepare`.

## Decisions

**Google's sign-in action makes the access token.** `google-github-actions/auth` exchanges the
job's GitHub token for a federated one that Cloud KMS takes directly, with no service account and
no credentials file. Alternative: the exchange in our own Go code; that is a second copy of what
the action, already used by Tackler, does.

**Plaintext stays out of the upload folder.** The files are packed in a temporary folder and only
sealed ones are written where the upload step looks, after both are sealed.

**The key's name is a file, `config/sandbox/artifact-key`,** as the image pin is, since the act and
finalize jobs need it too. It is an address, not a secret.

**The environment has no protection rules of its own yet.** GitHub makes it at the job's first run.
That opens nothing: the provider refuses any token not from `main`, whatever the environment says.
Tackler declares it once it manages repositories (tackler#221).
