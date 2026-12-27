# temporal-use Specification

## Purpose

Says how Loom keeps track of what Temporal Cloud bills for its builds, and when it warns.

## Requirements

### Requirement: Use and cost are shown
The report SHALL show the Actions that Temporal bills for the repository's last build, for the builds
started this month (UTC), and for all builds that the namespace still keeps, each with its cost at
list price. Every try of an Activity SHALL count. A lock SHALL count with the build that held it, and SHALL NOT be taken
for a build. When the use can't be read, the report SHALL fail with Temporal's own message.

#### Scenario: A build that tried several times
- **WHEN** the last build, which held no lock, started an Activity that succeeded at its third try
- **THEN** the report shows 4 Actions for it, one for the build and three for the tries, and their cost

#### Scenario: A build that held a lock
- **WHEN** the last build, `loom-e2e#41`, started an Activity that succeeded at its first try, and freed its lock with a signal
- **THEN** the report shows 4 Actions for it, one for the build, one for the try, and two for the lock's start and its signal, and the same 4 in the totals

#### Scenario: Builds with the old and the new name
- **WHEN** the namespace holds a build of loom-e2e named `loom-e2e`, a later one named `loom-e2e#41`, and a still later one of another repository named `loom#7`
- **THEN** the report shows `loom-e2e#41` as the last build of loom-e2e, and counts all three in the totals

#### Scenario: A build that was cancelled between two tries
- **WHEN** a build is cancelled while its Activity waits for its next try
- **THEN** the tries made until then are counted

#### Scenario: Builds of an earlier month
- **WHEN** the namespace holds only builds from an earlier month
- **THEN** the report shows no Actions for this month, and all of them in the total

#### Scenario: The use can't be read
- **WHEN** Temporal can't be reached
- **THEN** the report fails with the reason

### Requirement: An issue warns before use costs money
The report SHALL open an issue in loom, assigned to who started the build, when this month's cost
passes 1 dollar, when half the credit is used, and when the credit ends within 14 days. It SHALL open
one issue for each of these, and for the first one each month.

#### Scenario: The month passes 1 dollar
- **WHEN** this month's builds cost more than 1 dollar at list price
- **THEN** an issue says so, with the Actions and the cost

#### Scenario: Half the credit is used
- **WHEN** all builds together cost more than half the credit, and the credit hasn't ended
- **THEN** an issue says so, with what is left of it

#### Scenario: The credit ends soon
- **WHEN** the credit ends in 14 days or less
- **THEN** an issue names the day, and says what this month's use costs without the credit

#### Scenario: Below every limit
- **WHEN** no limit is passed
- **THEN** no issue is opened

#### Scenario: The issue exists already
- **WHEN** a limit is still passed and its issue exists, open or closed
- **THEN** no second issue is opened
