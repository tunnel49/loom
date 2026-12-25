# step-checks Specification

## Purpose

Lets a step's definition say what its result must show, as rules over facts about the files before and after the step,
where the policy only says which files may change.

## Requirements

### Requirement: A step's definition can hold rules for its result
A step's definition SHALL be able to hold `checks`: the collectors that gather the facts it needs, and rules in CEL over
those facts, each with a message. A definition whose checks can't be used SHALL be rejected before the agent runs, with
a message that says what is wrong. A step without `checks` SHALL be judged by its policy alone.

#### Scenario: A definition with checks that can't be used
- **WHEN** a step starts whose definition names a collector or a parameter that loom doesn't have, or has a rule that isn't valid CEL or has no message
- **THEN** the step fails before its agent runs, and says which of these is wrong

#### Scenario: A step without checks
- **WHEN** a step whose definition holds no `checks` hands back a patch within its policy
- **THEN** the patch is accepted

### Requirement: Rules see the changed files' lines
The collector `lines` SHALL give a rule the lines of the changed files that its parameter `of` matches, as they are in
the step's commit and as they are with the patch applied. It SHALL take them from git and never from the file system, so
that a link is seen as the text of its target.

#### Scenario: Only ticks in a task list
- **WHEN** a step's rule allows a task list to change only by a box being ticked, and the patch ticks two boxes and changes another file within the policy
- **THEN** the patch is accepted

#### Scenario: More than ticks in a task list
- **WHEN** the same step's patch ticks a box in the task list and also rewords a task, adds one, removes one or unticks one, or adds or deletes a whole task list
- **THEN** the patch is rejected, and the run page shows the rule's message

#### Scenario: A link in place of the file
- **WHEN** a patch puts a link to a file on the machine in place of a file that a rule sees
- **THEN** the rule sees the text of the link's target as the only line, and nothing of the file it points to

### Requirement: A rule that doesn't pass rejects the patch
A patch SHALL be accepted only when every rule of its step gives true. When one doesn't, the whole patch SHALL be
rejected, nothing SHALL be pushed, and the run page SHALL show the message of every rule that didn't pass.

#### Scenario: Several rules fail
- **WHEN** two of a step's three rules give false
- **THEN** the patch is rejected, and the run page shows the messages of those two and not of the third

#### Scenario: A rule that can't be evaluated
- **WHEN** a rule asks for the lines of a file that the patch didn't change, or for facts that no collector of its definition gathers
- **THEN** the patch is rejected, and the run page shows the rule's message and why it could not be evaluated

### Requirement: Checks come after the policy
The policy SHALL hold for every patch, whatever the step's checks say.

#### Scenario: A patch outside the policy
- **WHEN** a patch changes a file that the policy doesn't allow, and every rule would pass
- **THEN** the patch is rejected, and the run page names the file
