# Tasks

## 1. The step and what its agent is told (specs refine-step and agent-sandbox)

- [ ] 1.1 The scenarios of `refine-step` run as tests and pass, with the definition and the prompt as the proposal has them
- [ ] 1.2 Scenarios "The prompt of a step that hands back issues" and "A kind of result that doesn't exist"
- [ ] 1.3 Scenarios "An idea and a Story", "Another kind of issue" and "An issue in another repository"
- [ ] 1.4 Scenarios "What was filed before", "An issue that is a sub-issue and links it" and "Nothing is filed yet"
- [ ] 1.5 Scenarios "What isn't an issue of loom's" and "Written by someone without Write"
- [ ] 1.6 Scenario "A long history", and a list of more than 100 sub-issues
- [ ] 1.7 Scenario "GitHub refuses the list", for each of the three

## 2. What the act job hands back (spec step-artifacts)

- [ ] 2.1 Scenarios "Issues are handed on" and "Nothing is settled"
- [ ] 2.2 Scenarios "A task without its change" and "No issues handed back"

## 3. The check (spec step-result)

- [ ] 3.1 Scenarios "Issues that pass" and "An issue that holds a workflow command"
- [ ] 3.2 Scenarios "Issues in the wrong form", "Too many issues" and "One title twice"
- [ ] 3.3 Scenarios "A change that isn't the task's own", for each of the three, and "A text that names a change"
- [ ] 3.4 Scenario "A task that can't be unblocked", for each of the four

## 4. Filing, with `file-issues` as an argument of `cmd/finalize` (spec step-result)

- [ ] 4.1 Scenarios "A Story becomes a decision and a Task" and "The change that a filed Task names"
- [ ] 4.2 Scenarios "An idea becomes Stories" and "A task from an idea"
- [ ] 4.3 Scenarios "A Task that rests on a decision" and "A Story from a Story"
- [ ] 4.4 Scenarios "A Task that rests on an issue that is there" and "A number that is no issue"
- [ ] 4.5 Scenarios "The same issues again", "One that is closed" and "Another title for the same change"
- [ ] 4.6 Scenarios "Blocked by one that is there" and "GitHub refuses to say what is there"
- [ ] 4.7 Scenarios "GitHub refuses an issue", "GitHub refuses a link" and "GitHub drops the type"
- [ ] 4.8 Scenarios "Some of it is filed" and "Nothing to file"
- [ ] 4.9 `apps/finalize.json` has the permission Issues: write, and its description says that the App files issues too

## 5. Documentation

- [ ] 5.1 `docs/sandbox.md` has a section on the step beside those on the other steps, which says that a person has to edit a
  filed issue before a step works on it, and is right about the kinds of result and their prompts and artifacts
- [ ] 5.2 `docs/factory-loop.md` says what the step is for, and that no flow runs it yet
- [ ] 5.3 `docs/setup.md` has the App's new permission, in the text and in the link to the filled-in form
