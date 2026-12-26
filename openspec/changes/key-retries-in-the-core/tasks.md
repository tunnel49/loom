# Tasks

The tests of the four older scenarios are in `internal/envelope/retry_test.go`. They keep what they check, and no test sets a
clock or waits in real time. The times below are the test's own, counted from the first call.

- [ ] 1.1 Scenario "Cloud KMS doesn't answer the first call": the second call comes after 9 seconds
- [ ] 1.2 Scenario "Cloud KMS is unavailable for a moment"
- [ ] 1.3 Scenario "Cloud KMS stays unavailable": 5 calls, after 0, 1, 3, 7 and 15 seconds
- [ ] 1.4 Scenario "Cloud KMS refuses a call"
- [ ] 1.5 Scenario "Cloud KMS never answers": 5 calls, and it gives up after 55 seconds
- [ ] 1.6 Case: another call follows each of 429, 500, 502, 503 and 504, a connection that breaks, and an answer that stops
  halfway for longer than 8 seconds
- [ ] 1.7 Case: no other call follows a 400, a 401, or a 200 that can't be read or lacks the key
- [ ] 1.8 Case: the code that sends a request to Cloud KMS, called by itself, sends one, also when the answer is 503 or none comes
