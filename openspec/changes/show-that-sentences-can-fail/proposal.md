## Why

A scenario is only as strong as the code behind its sentences. When the definition of a sentence always agrees, every scenario
that uses it passes, whatever the factory does, and nobody notices. We have had that fault in the runner itself, which passed
with no step run until [PR 404](https://github.com/tunnel49/loom/pull/404). The specs that run show that a definition agrees
when its sentence is true. Nothing shows that it disagrees when the sentence isn't.

Task: [loom#740](https://github.com/tunnel49/loom/issues/740), part of [loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- The glossary has a counterexample for each sentence about an outcome: a scenario that isn't true because of its last step.
- The counterexamples are run with the specs. One that doesn't fail there, or a sentence that has none, fails the tests.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `spec-runner`: adds the requirement "Sentences about an outcome can fail".

## New sentences

Two, which are in the glossary with this proposal:
- `the glossary's counterexamples are run`: runs each of them, and reports as failed one whose last step doesn't fail, or that
  fails before it.
- `the agent will try to delete the files:`: the agent tries to delete these files, and changes no other unless told to. Two
  counterexamples use it, since a check that saw edits and missed deletions is a fault we have had
  ([PR 661](https://github.com/tunnel49/loom/pull/661)).

## Impact

- Built after the change `one-definition-per-sentence`. The package with the definitions runs the counterexamples of
  `openspec/specs/glossary.md` too, each as a test of its own, in a file that imports `internal/specrun`, as ci needs it.
- The 23 counterexamples for today's 21 sentences are in the glossary with this proposal. The agent that builds the change can read
  them and can't change them.
- A scenario in the glossary is a counterexample. A sentence under a heading "After the run" needs one that ends in it.
- A definition has to return its failure. Some end the test instead, through a helper that calls `t.Fatal`: `what the step hands
  back can be read only with the key` does, when nothing was handed back. With a counterexample that ends the whole run, so
  those are changed.
- A new sentence comes before its definition, so a counterexample with a sentence that has none is passed over. A spec that
  uses such a sentence fails already.
- One counterexample shows one way in which a definition can disagree, and not every way. For the sentence about the key it
  is a run that hands back nothing, since no run of the factory's hands back something that isn't encrypted.
