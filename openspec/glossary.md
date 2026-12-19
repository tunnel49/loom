# Step glossary

The steps the scenarios in `openspec/specs/` may use: our language for executable specs. Each
entry is a step as a scenario writes it after its keyword (GIVEN, WHEN, THEN or AND), with `{}`
for each value in backticks, then what the step means. The spec runner (`internal/specrun`)
fails a scenario that uses a step not listed here, and a test that defines one. A new step comes
in by adding it here, so it is reviewed with the spec that uses it.

## spec-runner

- `the spec:`: the spec under test is the fenced block below the step.
- `the glossary:`: the step glossary the spec under test is checked against is the fenced block below the step; without it the spec under test is not checked.
- `the step {} is defined`: the test registers a definition for that step that passes.
- `the step {} is defined to fail with {}`: the test registers a definition for that step that fails with that message.
- `the spec is run`: the spec runner runs every scenario of the spec under test with the definitions registered so far.
- `the scenario {} passed`: the run reports that scenario as passed.
- `the scenario {} failed`: the run reports that scenario as failed.
- `the run failed`: the run as a whole failed, before any scenario ran.
- `its failure says {}`: a failure of the run, or of one of its scenarios, holds that text.
- `the steps ran in this order:`: the definitions that ran, in order, are the lines of the fenced block below the step.
- `the step {} got the arguments:`: that step's definition got the lines of the fenced block below the step as its arguments, in order.
- `the step {} got the block:`: that step's definition got the fenced block below the step, whole.
- `the spec has 1 scenario`: the run reports exactly one scenario.
- `the step {} did not run`: that step's definition never ran.
