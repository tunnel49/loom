## MODIFIED Requirements

### Requirement: A page stays until its design is recorded again
A new recording for the same repository and issue SHALL replace the page, also when the two were asked for shortly after
each other: the one that was asked for last stays. When a recording fails, the run SHALL fail with the message of what
failed, and the page SHALL stay as it was.

#### Scenario: A design that is written again
- **WHEN** a design has a page, and a recording is asked for with a newer commit of it
- **THEN** the page at the same address plays the newer design

#### Scenario: A design that can't be recorded
- **WHEN** a design has a page, and a recording is asked for with a commit whose design has no Summary
- **THEN** the run fails and says that the Summary is missing, and the page still plays the earlier design
