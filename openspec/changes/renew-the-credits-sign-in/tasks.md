# Tasks

## 1. A new sign-in while the agent works (spec model-proxy)

- [ ] 1.1 Scenario "The first sign-in says when its token ends"
- [ ] 1.2 Scenario "A review that outlasts several tokens"
- [ ] 1.3 Scenario "An answer that is still being streamed", through the real Envoy
- [ ] 1.4 Scenario "A Step that isn't a review"
- [ ] 1.5 Scenario "A job that isn't told that the credits pay"

## 2. The subscription takes over (spec model-proxy)

- [ ] 2.1 Scenario "One try fails"
- [ ] 2.2 Scenario "Every try fails"
- [ ] 2.3 Scenario "GitHub doesn't answer"

## 3. What the run page says, and what the agent can find (spec agent-sandbox)

- [ ] 3.1 Scenario "The credits paid to the end"
- [ ] 3.2 Scenario "The subscription took over"
- [ ] 3.3 Scenario "The agent fails after the subscription took over"
- [ ] 3.4 Scenario "GitHub can't be reached"
- [ ] 3.5 Scenario "A program looks after a new sign-in", in the containers for real, in `internal/act/credentials_test.go`
- [ ] 3.6 Case: the search of 3.5 finds and names each of those tokens when it is let into the container, in its environment and in files

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md` says how the sign-in is renewed, what happens when that fails, what the job has to be given for it, and that
  `sandbox.yaml` doesn't give it yet, and no longer that nothing renews the token. What it says of how the proxy gets its token and of the
  tokens that `credentials_test.go` looks for is right again
- [ ] 4.2 `docs/design.md` says how the sign-in is renewed and what happens when that fails
