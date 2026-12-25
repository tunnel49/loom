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
