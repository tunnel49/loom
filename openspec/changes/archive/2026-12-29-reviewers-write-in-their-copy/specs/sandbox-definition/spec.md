## MODIFIED Requirements

### Requirement: Complete isolation unless the definition names an opening
A step SHALL start from complete isolation: nothing readable, no network and no credential. An agent step adds only the
model proxy. Every other opening SHALL be named in the definition, and one that a definition can't name SHALL be
refused. Making every path writable SHALL be refused unless the result is findings. A `policy.allow` that allows every
path SHALL be refused whatever the result.

#### Scenario: A general loosening
- **WHEN** a definition asks for something that is not a named opening (network on, an added capability, a credential in the container)
- **THEN** the definition is rejected before any job runs

#### Scenario: Every path writable in a review
- **WHEN** a definition whose result is findings makes every path writable
- **THEN** the definition is accepted, and every file is writable

#### Scenario: Every path writable with another result
- **WHEN** a definition whose result is a patch, an answer or Tasks makes every path writable
- **THEN** the definition is rejected before any job runs, with a message naming the pattern

#### Scenario: Every path allowed
- **WHEN** the `policy.allow` of a definition allows every path, also where the result is findings
- **THEN** the definition is rejected before any job runs, with a message naming the pattern
