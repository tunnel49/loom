## ADDED Requirements

### Requirement: The run page says how much of Claude's limits is used
When the agent has stopped, the act job SHALL say on the run page how much of the subscription's 5-hour limit and of its
weekly limit is used, in whole percents, and when each resets, in UTC, as Claude Code last gave them in that run. It SHALL
say so whether or not the agent failed. Whether Claude Code gives them SHALL NOT change how the job ends.

#### Scenario: Both limits
- **WHEN** Claude Code gives 29% of the 5-hour limit, which resets at 1798060800, and 71% of the weekly limit, which resets at 1798264800
- **THEN** the run page has one notice about the limits, which holds 29% with 2026-12-23 21:20 UTC and 71% with 2026-12-26 06:00 UTC, and says which limit is which

#### Scenario: Limits given more than once
- **WHEN** Claude Code gives the limits twice in a run, with different figures
- **THEN** the run page has one notice about the limits, with the later figures

#### Scenario: Limits of a failed agent
- **WHEN** Claude Code gives the limits and then exits with status 1
- **THEN** the job fails, and the run page has the notice about the limits

#### Scenario: One limit only
- **WHEN** Claude Code gives only one of the two limits
- **THEN** the notice holds that one and doesn't mention the other

#### Scenario: No limits
- **WHEN** Claude Code gives neither limit, or in a form that can't be read
- **THEN** the job succeeds or fails as it would have with them, the run page has no notice about the limits, and the job's log says that there are none
