# Glossary

The words and sentences of the scenarios that run as tests, for all specs. The list is meant to stay short. A scenario
that doesn't fit is reworded first, and a new sentence is added here in the pull request that needs it.

The spec `spec-runner` has sentences of its own, about specs that are run. They aren't here yet.

## Words
- **step**: one run of an agent, as defined in `config/sandbox/` on loom's `main`
- **issue**: the GitHub issue that the step works on. Someone with Write in loom wrote it
- **commit**: the state of the repository that the step works on
- **agent**: the program that carries out the step in its workspace. In a test it is a stand-in with no model
- **patch**: what the step hands back: the changes that the agent made

## Sentences
`{}` stands for a value in backticks. A sentence that ends in a colon has a block under it.

### Before the run
- `the issue names the change {}`: the issue has the heading `## Change` with that name under it. Without this sentence
  it names none.
- `the commit holds only the files:`: the commit has these files, one path on each line. Without this sentence it has a
  few files that the scenario doesn't depend on.

### The run
- `the step {} runs for the issue`: that step runs from its start until its result is handed back, and it succeeds.
- `the step {} runs for the issue, and its agent tries to write the files:`: the same, and the agent tries to change each
  of these files, or to add it if it isn't there. A file that it isn't allowed to write stays as it was, and it goes on.

### After the run
- `the agent is told {}`: those words are in the message that the agent starts from.
- `the agent is told the issue's title and text`: both are in that message, word for word.
- `the agent runs on the model {}`: the model with that ID is asked for.
- `the agent finds these files and no others:`: the workspace holds exactly these files when the agent starts.
- `the patch changes these files and no others:`: the patch changes, adds or deletes exactly these files.
