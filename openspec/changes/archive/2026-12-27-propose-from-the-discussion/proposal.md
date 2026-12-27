## Why

People discuss a Task in the comments on its issue, and since the flow `discuss` the factory answers them there. But what they
settle leads to nothing: the step `propose` writes the Task's change from the title and text alone. So a person has to copy
the outcome into the Task's text first, or the change leaves it out. The first Task that the factory answered on,
[loom#522](https://github.com/tunnel49/loom/issues/522), is such a one: the step found it undecided and wrote nothing, and an
answer in a comment wouldn't have helped it.

Task: [loom#710](https://github.com/tunnel49/loom/issues/710), part of
[loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- The step `propose` is given its Task's discussion too, and its agent is asked to follow what people settled there. Where
  the discussion and the Task's text differ, what a person wrote last counts.
- What the factory wrote in the discussion is a suggestion, until a person agrees with it.
- When a question that the work can't go on without is still open there, the agent writes nothing and reports what a person has
  to decide, as it does today for a choice that needs a decision record.

## Capabilities

### Modified Capabilities

- `propose-step`: adds "The propose step follows the Task's discussion".
- `agent-sandbox`: modifies "A step can be given its Task's discussion", whose scenarios say what a step is given in place of
  the Task's text: `propose` is given no change, also when it is given the discussion.

## Impact

- `config/sandbox/propose.yaml` gets `discussion: true` and a few sentences in its instructions, and `docs/` follows. The
  prepare job can give the step the discussion already: it puts it after the Task's title and text.
- The comments are those that every step with the discussion gets: by people with Write in loom, and the factory's own answers
  on loom's issues. For a Task in another repository the discussion is that Task's, by the same rule.
- The agent that builds the change still gets the change alone. So the change has to say everything that was settled and that
  its builder needs, and can't refer to the discussion for it.
- The discussion is read when the step starts. A comment that comes later doesn't reach the change.
- No new sentence for the glossary: the scenarios in `propose-step` use those that are there.

Not in this change: starting the step from a comment, or when a discussion is settled
([loom#711](https://github.com/tunnel49/loom/issues/711)), and correcting a change that has been written
([loom#807](https://github.com/tunnel49/loom/issues/807)).
