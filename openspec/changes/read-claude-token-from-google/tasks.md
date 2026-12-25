# Tasks

- [ ] 1.1 Scenario "The token is in Google"
- [ ] 1.2 Scenario "The token was pasted with a line break"
- [ ] 1.3 Scenario "The log after the token was read"
- [ ] 1.4 Scenario "Google refuses to give the token", for a sign-in that may not read it (`403`) and a secret with no version (`404`)
- [ ] 1.5 Scenario "Google gives no token": no connection, an answer that isn't JSON, one without a value, and one whose value is only a line break
- [ ] 1.6 Scenario "The setting isn't there yet"
- [ ] 1.7 Scenario "The job has no token", whose error now names the setting and where it belongs, `settings.env` on the branch `environment`
- [ ] 2.1 `docs/sandbox.md` says where the act job gets the model credential, with and without the setting, what it does when Google refuses,
  and that the job's sign-in, which an agent that escapes gVisor could use, now also reads this token
- [ ] 2.2 `docs/setup.md` lists the setting, and says there and in `docs/usage.md` that a new token goes in both places: the organization secret and a new version of `claude-token` in Google
