# Tasks

## 1. What the agent is told (specs agent-sandbox and discuss-step)

- [ ] 1.1 Scenarios "A Task with a discussion", "An issue that names no change", "A long discussion" and "Nobody has written
  anything" of the discussion, now with each comment's address
- [ ] 1.2 Scenario "The factory's own answer"
- [ ] 1.3 Scenario "Someone changes the factory's answer", for each of the two
- [ ] 1.4 Scenarios "Someone without Write" and "What only looks like the factory's answer", for each of its three
- [ ] 1.5 Scenarios "A Task whose change isn't written yet", "A Task whose change is there", also in the archive alone, and
  "An issue without a change to name", for each of the two
- [ ] 1.6 Scenarios "An issue that names a change" and "A change that isn't in the commit" still hold for the other steps

## 2. The step and its result (specs discuss-step and agent-sandbox)

- [ ] 2.1 Scenarios "What the discuss agent is asked" and "Told when nothing needs an answer"
- [ ] 2.2 Scenario "The prompt of a step that hands back an answer"
- [ ] 2.3 Scenario "What the discuss agent can change"
- [ ] 2.4 Scenarios "An answer", "Only questions" and "Nothing needs an answer"
- [ ] 2.5 Scenarios "A question without a suggestion" and "No answer handed back"
- [ ] 2.6 A definition with a result that is none of the kinds is still refused, and the message names those there are

## 3. What finalize does with it (specs step-result and step-artifacts)

- [ ] 3.1 Scenarios "An answer on the run page" and "Nothing to answer"
- [ ] 3.2 Scenario "An answer in the wrong form", for each of the three
- [ ] 3.3 Scenario "An answer that holds a workflow command"
- [ ] 3.4 Scenario "No right to write", with the conditions in `finalize.yaml` as they are
- [ ] 3.5 Scenario "An answer that is handed on", with `answer.json` in `UPLOAD_DIR`
- [ ] 3.6 Scenarios "A comment that comes later", "A comment that was left out" and "No comment to name", from what the prepare
  job hands on to `answer.json`
- [ ] 3.7 Scenario "Downloading a run's artifacts", for the answer that the act job uploads

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md` has a section on the step beside those on the other steps, and is right about the kinds of result,
  their prompts, tools and artifacts, and about whose comments an agent gets
- [ ] 4.2 `docs/factory-loop.md` says what the step is for, and that no flow runs it yet
