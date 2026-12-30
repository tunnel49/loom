# Glossary

The words and sentences of the scenarios that run as tests, for all specs. The list is meant to stay short. A scenario
that doesn't fit is reworded first, and a new sentence is added here in the pull request that needs it.

## Words
- **step**: one run of an agent, as defined in `config/sandbox/` on loom's `main`
- **issue**: the GitHub issue that the step works on. Someone with Write in loom wrote it
- **commit**: the state of the repository that the step works on
- **agent**: the program that carries out the step in its workspace. In a test it is a stand-in with no model
- **finding**: one problem that a review found: its weight, its place and what goes wrong
- **patch**: what a step hands back that has no findings to give: the changes that the agent made

## Sentences
`{}` stands for a value in backticks. A sentence that ends in a colon has a block under it.

### Before the run
- `the issue names the change {}`: the issue has the heading `## Change` with that name under it. Without this sentence
  it names none.
- `the commit holds only the files:`: the commit has these files, one path on each line. Without this sentence it has a
  few files that the scenario doesn't depend on.
- `the commit changed only the file {}`: every other file was the same in the commit's parent. Without this sentence the
  commit has a parent, and what it changed doesn't matter to the scenario.
- `the commit has no parent`: it is the first commit of its repository.
- `the commit is on {}`: that branch has the commit. Without this sentence the commit is on none, and its parent is on `main`.
- `its parent isn't on {} and changed only the file {}`: the parent is on no branch of that name, its own parent is, and
  every other file was the same there.
- `GitHub refuses to compare the commit with {} and says {}`: it answers so when asked where the commit left that branch.
- `the step {} is defined as:`: loom's `main` has this definition for that step. Without this sentence it has the one in
  `config/sandbox/`.
- `the agent will try to write the files:`: the agent tries to change each of these files, or to add it if it isn't
  there. One that it isn't allowed to write stays as it was, and it goes on.
- `the agent will hand back the findings:`: they are a JSON list. Without this sentence, an agent that is asked for
  findings hands back an empty list.
- `the agent will hand back no list of findings`: it ends well, but with words instead of a list.

### The run
- `the step {} runs for the issue`: that step runs from its start until it has handed back its result or has failed.

### After the run
- `the agent is told {}`: those words are in the message that the agent starts from.
- `the agent is told the issue's title and text`: both are in that message, word for word.
- `the agent runs on the model {}`: the model with that ID is asked for.
- `the agent finds these files and no others:`: the workspace holds exactly these files when the agent starts.
- `the agent finds in {} what the commit changed`: that file is the diff from the commit's parent, whole and with
  nothing more.
- `the agent finds in {} what both commits changed`: that file is the diff from the parent's parent, whole and with nothing
  more.
- `the agent changed no file`: the workspace holds the same files with the same content as when the agent started.
- `the patch changes these files and no others:`: the step succeeded, and its patch changes, adds or deletes exactly
  these files.
- `the step hands back these findings and nothing else:`: the step succeeded, and gave this JSON list and no patch.
- `what the step hands back can be read only with the key`: what it uploads is encrypted, and the key opens it.
- `the step fails, hands back nothing and says {}`: it uploads nothing, and those words are in its log.

## Sentences about specs that are run
Only the spec `spec-runner` uses these. In them, a **step** is one line of a scenario, not a run of an agent, and **the
spec** is one that the scenario makes up.

### Before the run
- `the spec:`: the spec has this text. Without this sentence there is no spec yet, only a change that adds one.
- `the glossary:`: the repository's glossary has this text. Without this sentence the repository has none.
- `the list of old scenarios:`: the file `old-scenarios.md` beside the spec has this text. Without this sentence there is none.
- `the change {} for the spec:`: an open change of that name has this text for the spec.
- `the change {} is archived`: the repository's archive has a change of that name.
- `the step {} is defined`: a test has a definition for that sentence, and it always succeeds.
- `the step {} is defined to fail with {}`: a test has a definition for that sentence, and it always fails with that message.

### The run
- `the spec is run`: each of the spec's scenarios is run as a test, with no change named.
- `the spec is run with the change {}`: the same, and the test names that change.

### After the run
- `the run passed`: the run could start, and no scenario failed.
- `the run failed and says {}`: the run stopped before any scenario ran, and those words are in its message.
- `the spec has 1 scenario`: the run reported on exactly one scenario.
- `the scenario {} passed`: it ran to its end, and no step failed.
- `the scenario {} failed`: it is reported as failed.
- `the scenario {} was passed over`: it is reported as neither passed nor failed.
- `its failure says {}`: those words are in the message of a scenario that failed.
- `the steps ran in this order:`: exactly these definitions ran, in this order, one on each line.
- `the step {} got the arguments:`: that definition was given these values, one on each line and no others.
- `the step {} got the block:`: that definition was given exactly this block.
- `the step {} did not run`: that definition was never called.

## Sentences about the pillars
Only the spec `pillar-scores` uses these. In them `loom#1` is number 1 in `tunnel49/loom`, and so for the other repositories. A login
that ends in `[bot]` is an App's, and any other is a person's. Grafana's three settings are there unless a sentence says otherwise,
also when the command isn't asked to send, and the key is `a-grafana-key`.

### Before the run
- `the pull request {} was merged at {}`: it was merged at that time. Unless another sentence says otherwise, the person `ada` opened
  it from the branch `fix-typo` with one commit of her own, it changed only `README.md`, nobody reviewed it, and its text names no issue.
- `the pull request {} was closed without a merge at {}`: the same, but it was closed at that time and never merged.
- `{} opened the pull request {} from the branch {}`: that login opened it, and wrote its first commit.
- `the pull request {} changed the files:`: exactly these, one path on each line.
- `the pull request {} also has a commit by {}`: one with one parent, by that login, beside the commits it has.
- `{} merged main into the pull request {}`: it also has a commit with two parents, by that login.
- `{} gave the pull request {} a review that is now {}`: GitHub lists that review, by that login, with that state.
- `the text of the pull request {} has the line {}`: that line is in its text, with other text above it.
- `the issue {} is a {}`: that issue exists and has that type. Without the next sentence it has no issue above it. An issue that a
  scenario doesn't name doesn't exist.
- `the issue {} is under {}`: the second is the issue right above the first.
- `there are {} more pull requests like {}`: so many more in the same repository, each with a number of its own, and in all else as the
  scenario has described that one so far. If its text names an issue, each names one of its own, with the same type and under the same issue.
- `GitHub refuses every request after the first {} and says {}`: it answers so many requests, and then each with status 403 and that message.
- `the metric {} is now counted in the way {}`: the mark beside that metric is this one, and the other metrics keep theirs.
- `Grafana answers with the status {} and the body {}`: it answers every request so. Without this sentence it takes everything, with the
  status 200 and the body `{}`.
- `Grafana can't be reached`: nothing answers at its address.
- `the setting {} is missing`: the environment has no setting of that name, and has the others.
- `the run {} was created at {} and ended as {} at {}`: GitHub lists a run of loom's `build.yaml` with that title, that conclusion and these
  times. A week has no other runs than those that the scenario describes.
- `the run {} was created at {} and hasn't ended`: the same, but it is in progress and has no conclusion. It was last updated when it was created.
- `the run {} was run again and ended as {} at {}`: that run has a second attempt, with that conclusion and that end.
- `there are {} more runs like {}`: so many more with the same flow, repository, times and conclusion, each for an issue of its own that has no
  pull request.
- `the pull request {} was opened at {} and is still open`: in all else it is as one that was merged, until another sentence says otherwise.
- `the pull request {} was opened at {}`: said of one that was merged or closed. Without this sentence it was opened a day before it was merged
  or closed.

### The run
- `the pillars are scored for the week that ends at {}`: the command runs with that time as its `end`.
- `the pillars are scored and sent at {}`: the command runs with `--send` and no end, and that time is now.
- `the pillars are scored and sent for the week that ends at {}`: the command runs with `--send` and with that time as its `end`.

### After the run
- `the metric {} has {} good cases of {}, the share {} and the score {}`: the command succeeded and printed exactly that for it.
- `the metric {} has {} good cases of {} and isn't measured`: the command succeeded, printed both counts, and said that it isn't measured.
- `the pillar {} has the score {}`: the command succeeded and printed that score for it.
- `the pillar {} has no score`: the command succeeded and said that it has none.
- `the pillars are shown in this order:`: the command succeeded, and the table of the pillars' scores has exactly these, one on each line.
- `the score of the pillar {} rests on {} measured metrics`: the command succeeded, and beside that pillar's score stands that number, with no
  warning.
- `the score of the pillar {} rests on one metric only`: the command succeeded, and beside that pillar's score stand the number 1 and the
  warning.
- `the scoring fails, gives no score and says {}`: the exit code is 1, standard output is empty, and those words are in the error.
- `GitHub was asked at most {} times`: every request that reached GitHub counts, through REST and GraphQL alike.
- `Grafana gets {} good cases of {} and the score {} for the metric {}`: in the one request that Grafana got, these are the metric's three numbers,
  each once, with the metric's pillar and the time of the run.
- `Grafana gets {} good cases of {} and no score for the metric {}`: the same for its two counts, and there is no score for it.
- `Grafana gets the score {} for the pillar {}`: in that request, this is the pillar's score, once, with the time of the run.
- `Grafana gets no score for the pillar {}`: in that request, there is none for it.
- `Grafana gets the way of counting {} for the metric {}`: in that request, each number of the metric has that mark.
- `Grafana gets nothing`: no request reached Grafana.
- `the sending fails and says {}`: the exit code is 1, standard output has the scores exactly as a run that doesn't send prints them, and those words
  are in the error.
- `the scoring is refused and says {}`: the exit code is 2, standard output is empty, and those words are in the error.
- `nothing that is printed holds {}`: those words are neither in standard output nor in the error.
