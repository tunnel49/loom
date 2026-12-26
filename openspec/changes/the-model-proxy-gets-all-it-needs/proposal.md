## Why

The model proxy holds the model's credential, and how it checks who it talks to is what guards that credential. Today this is
set up in one way in tests and in another in production. The proxy trusts the certificates in its own image unless
`ANTHROPIC_CA` names others, and goes to the real address of the model unless `ANTHROPIC_ADDRESS` names another. Only tests
set the two. So an empty value means "this is production", and most container tests run a setup that production never has.

The rule behind the change: a test may use other values than production, such as an authority of its own, but never so that
they tell the two apart. A missing value is an error, and never means "this is a test" or "this is production". No branch in
the code is there only for a test.

Task: [loom#795](https://github.com/tunnel49/loom/issues/795), part of
[loom#792](https://github.com/tunnel49/loom/issues/792).

## What Changes

- The model proxy always gets the address of the model and the certificates to trust, in production as in a test. Without one
  of them it doesn't start, and says which is missing.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `model-proxy`: modifies "The credential is added outside the sandbox", which now says whose certificates count, and "A proxy
  that can't start fails the step", which now says what the proxy has to be given.

## Limits to hold to

- The act job still reads the two from its environment, under the names they have: `ANTHROPIC_ADDRESS`, as `host:port`, and
  `ANTHROPIC_CA`, the path of a PEM file on the job's machine with the certificates of the authorities to trust.
- The code has no default for either, and doesn't fall back to the certificates in the proxy's image. The file that
  `ANTHROPIC_CA` names always takes their place. No code and no comment says that a value is only for tests.
- The proxy goes on checking that the server's certificate is for `api.anthropic.com`, whatever the address is.
- `.github/workflows/sandbox.yaml` has to set both, and the agent that builds this can't change it. So its report says that
  the pull request must not be merged before that file sets both.
- The tests that start the real proxy skip themselves where there is no Podman, so also for the agent that builds this. ci runs
  them. The tests of the act job with stand-ins run everywhere. They need both values now, too.
- How the program reads its environment stays as it is, and so do its other settings.

## Impact

- `internal/modelproxy`, `internal/act`, their tests, and `docs/sandbox.md`.
- By hand, on the same pull request and **before its merge**, since no agent can write there: the step of the act job in
  `.github/workflows/sandbox.yaml` that runs `cmd/act`. Without this, every step of the factory fails, in every repository.
  - Its `env` gets `ANTHROPIC_ADDRESS: api.anthropic.com:443` and `ANTHROPIC_CA: /etc/ssl/certs/ca-certificates.crt`.
  - Its `names` gets `ANTHROPIC_ADDRESS,ANTHROPIC_CA`, or `sudo` drops both.
  - Today's code takes the two values as well, so the lines do no harm if they come first.
- In production, the public authorities are then those that the runner's Ubuntu trusts, in place of those in Envoy's image.
  Nothing in loom's setup of that machine adds one. That GitHub's runner image adds none either is assumed, not checked.
- The merge starts the step `trial` with the real model. That run shows whether production's two values are right.
