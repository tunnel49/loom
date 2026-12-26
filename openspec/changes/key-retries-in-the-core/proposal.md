## Why

`internal/envelope/cloudkms.go` sends the requests to Cloud KMS, and in the same functions decides which answers are worth
another call, how long to wait and when to give up. What talks to the outside should only send a request and hand back the
answer. Deciding belongs in the core, here the code that encrypts and decrypts files.

Because the two are mixed, the type that calls Cloud KMS has a clock of its own that only tests replace. So the tests of the
retries run it in a way that production never does, and the waits and the timeout that production uses aren't tested.

Task: [loom#790](https://github.com/tunnel49/loom/issues/790), part of
[loom#742](https://github.com/tunnel49/loom/issues/742).

## What Changes

- One call to Cloud KMS sends one request and gives back what Cloud KMS said, or that the connection broke, or that it said
  nothing in time. It doesn't say whether another call is worth it.
- The code that encrypts and decrypts files decides from that whether to call again, after how long, and when to stop.
- The clock goes, and so does the function in `export_test.go` that sets it. The tests run the code as production does.
- The spec gets a scenario for a first call that isn't answered. Today's code does that already, but no test shows it.

What the jobs do stays the same.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-artifacts`: "A short Cloud KMS outage doesn't cost a run" gets the scenario "Cloud KMS doesn't answer the first
  call". Its text and its other scenarios stay as they are.

## Impact

- Only `internal/envelope`. The jobs' packages `internal/prepare`, `internal/act` and `internal/finalize` stay as they are, and
  their tests keep passing unchanged. No page in `docs/` describes the retries, so none changes.
- These limits stay:
  - At most 5 calls. Each gets 8 seconds, until its answer has been read to the end.
  - Waits of 1, 2, 4 and 8 seconds between them. So it gives up after 55 seconds at the latest.
  - Another call follows the statuses 429, 500, 502, 503 and 504, a broken connection, and no answer in time.
  - None follows any other status, or a 200 whose content can't be read or lacks the key. None follows once the caller's
    context has ended either.
- The errors keep their words, since they end up in the jobs' logs: Cloud KMS's own status and message, "Cloud KMS didn't
  answer within 8s", and how many calls were made before giving up. The logs are public, and the token is never in an error.
- The tests need no clock: in Go's `testing/synctest`, time passes at once when everything waits. Tried on 2026-12-26 with
  today's code and Go 1.27, a Cloud KMS that never answers got 5 calls in 55 seconds of the test's time, and the test took
  milliseconds. It takes three things:
  - The stand-in for Cloud KMS is made with `httptest.NewTestServer` inside the `synctest` test, and called with the client
    that the server's `Client()` gives. One on a real local port stops the test's time.
  - A handler that doesn't answer reads the request's body first and then waits for the request's context to end. Otherwise
    the test never ends.
  - So a test still passes in the HTTP client, as it does the address. That is neither a clock nor a decision.
- Not in it: where Cloud KMS is found and the token, which `internal/envelope` keeps reading from the settings itself. Nor the
  clock in `build/build.go`, or tests of other packages that wait in real time.
