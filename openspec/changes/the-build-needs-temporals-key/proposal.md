## Why

A build signs in to Temporal with a key. When the key is missing, the code doesn't stop: it connects without signing in, and
also without encryption, since Temporal's library turns that on only when it gets a key. The report of what Temporal bills
connects in the same way. This branch is there for the tests alone, because Temporal's local server needs no key. In
production, a missing key is a fault, and the run page should say so instead of what comes of an attempt without one. The
fault was found in the code; no run is known to have lacked its key.

The rule behind it: a test may use other values than production, such as a key of its own, but never so that they tell the
two apart. A missing value is an error, and never means "this is a test" or "this is production". No branch in the code is
there only for a test.

Task: [loom#796](https://github.com/tunnel49/loom/issues/796), part of
[loom#792](https://github.com/tunnel49/loom/issues/792).

## What Changes

- Without Temporal's key, a flow's job and the report of Temporal's use stop before they connect, and say that the key is
  missing.
- Both always encrypt the connection, and check the server's certificate against the authorities that they are handed: in
  production the public ones, in a test the test's own.
- The tests with Temporal's local server hand in a key of their own.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: adds "A build connects to Temporal only with a key, and encrypted".
- `temporal-use`: adds "The report connects to Temporal only with a key, and encrypted".

## Impact

- `build/` alone, with its commands `cmd/build` and `cmd/use`. No workflow file changes: `build.yaml` hands both commands the
  key as `TEMPORAL_API_KEY` already. An empty value counts as missing. No page in `docs/` says otherwise today.
- The branch for a missing key is in `dial` in `build/use.go`, which both call.

Limits to hold to:

- The authorities to trust are a value that the caller hands in, as it does the environment. The two commands hand in the
  machine's public authorities by name (`x509.SystemCertPool`), and fail when those can't be read. No environment variable
  of ours names them. Without authorities, connecting fails before anything is sent, as it does without a key: Go would
  silently use the public ones. A unit test covers that.
- Nothing switches encryption or the check of the certificate off, for a test either: no `TLSDisabled` and no
  `InsecureSkipVerify`. Such a switch could send the real key unencrypted, or to the wrong server.
- With a key, a build and the report do what they did.
- Reading the environment in one place, and a linter for it, are Tasks of their own under loom#792.

The tests:

- Temporal's local server takes a key, but no encryption. So a small relay in the tests accepts the encrypted connection with
  a certificate of the test's own, and passes on what it gets to the local server. This was tried on 2026-12-26 with Temporal's
  CLI 1.11.0 and its Go library 1.53.0: with that certificate among the trusted ones the call went through, and without it the
  connection was refused.
- The relay has to offer the protocol `h2` in the handshake (`NextProtos`). Without it the library refuses the connection,
  also when it trusts the certificate.
- The clients that a test itself uses to look into the local server or to start something there aren't what is tested, and
  can go on connecting to it directly.
- Tests with the local server skip themselves where `LOOM_TEMPORAL` doesn't name its program, as in the agent's sandbox, and
  run in ci. A missing key and a server that can't be trusted need no Temporal, so their tests run everywhere.

That the commands reach Temporal Cloud as before shows in the first build after the merge.
