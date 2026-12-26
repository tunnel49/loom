## Purpose
Says how dialekt, the language for specifications that run, reads a specification, what a step in it means, and when a
scenario passes. Its scenarios are written in dialekt, and dialekt runs them.

The specifications inside the scenarios are about lamps, only because something has to be specified there: a lamp is lit
once it has been switched on, and a room has the lamps that it got.

Uses:
  data v0
  dialekt v0

## ADDED Requirements

### Requirement: A domain brings a vocabulary
A domain SHALL bring a vocabulary, which has a name, a version and three lists: kinds, actions and checks. A kind has
properties, each of a type of YAML's or another kind, or it is a list of fixed things. An action or a check is a
pattern with one function behind it. In a pattern, `<lamp>` points at a thing, `<new lamp>` introduces one, and
`[is | isn't]` holds a wording and its opposite. Every kind can be introduced.

#### Scenario: The vocabularies that the examples use
- **WHEN** the lamp vocabulary is checked
- **THEN** the lamp vocabulary is sound
- **AND** the text of the lamp vocabulary equals:
  ````
  |
    Kinds
      lamp: watts <number>, label <str>, timer <seq>
    Actions
      <lamp> is switched on
      <lamp> gets lost
      the label of <lamp> is read as <new str>
    Checks
      <lamp> [is | isn't] lit
  ````
- **AND** the text of the room vocabulary equals:
  ````
  |
    Kinds
      room: label <str>
    Actions
      <room> gets <new lamp>
    Checks
      <room> [has | doesn't have] <new lamp>
  ````
- **AND** the text of the data vocabulary equals:
  ````
  |
    Checks
      <value> [equals | doesn't equal] <value>
      <value> [equals | doesn't equal]: <value>
  ````

### Requirement: A specification names its vocabularies
A specification SHALL list the vocabularies that its sentences come from, under a line `Uses:` above its first
scenario: on each line a name and a version. The list stands once and ends at a blank line. Two vocabularies that claim
the same sentence are refused only where one specification uses both. A vocabulary can use a kind that another one on
the list brings. A mistake in the list is told before any step is read.

#### Scenario: Two vocabularies in one specification
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0
        rooms v0

      Scenario: a lamp for a room
        Given a room $R
        When $R gets a lamp $A
        And $A is switched on
        Then $A is lit
        And $R has a lamp
  ````
- **WHEN** $S is run
- **THEN** $S passes

#### Scenario: A sentence from a vocabulary that isn't listed
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: a room
        Given a lamp $A
        And a room $R
        Then $A isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 7, word "room" and cause the unknown word

#### Scenario: Nothing is listed
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Scenario: no words at all
        Given a lamp $A
        Then $A isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has 2 mistakes

#### Scenario: Two vocabularies with the same sentence
- **GIVEN** a vocabulary $V with name "torches", version "v0" and text:
  ````
  |
    Kinds
      torch:
    Actions
      <torch> is switched on
  ````
- **AND** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0
        torches v0

      Scenario: a lamp
        Given a lamp $A
        Then $A isn't lit
  ````
- **AND** a specification $T with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: a lamp
        Given a lamp $A
        Then $A isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 2 and cause the clash
- **WHEN** $T is read
- **THEN** $T isn't refused

#### Scenario: A kind from a vocabulary that isn't listed
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        rooms v0

      Scenario: an empty room
        Given a room $R
        Then $R doesn't have a lamp
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 2, word "lamp" and cause the unknown kind

#### Scenario: A vocabulary or a version that isn't there
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        candles v0
        lamps v9

      Scenario: a lamp
        Given a lamp $A
        Then $A isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 3, word "candles" and cause the unknown vocabulary
- **AND** $S has a mistake with line 4, word "v9" and cause the unknown vocabulary

#### Scenario: Two specifications use two versions
- **GIVEN** a vocabulary $V with name "lamps", version "v1" and text:
  ````
  |
    Kinds
      lamp:
    Checks
      <lamp> [shines | doesn't shine]
  ````
- **AND** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: the old words
        Given a lamp $A
        Then $A isn't lit
  ````
- **AND** a specification $T with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v1

      Scenario: the new words
        Given a lamp $A
        Then $A doesn't shine
  ````
- **WHEN** $S is read
- **THEN** $S isn't refused
- **WHEN** $T is read
- **THEN** $T isn't refused

#### Scenario: One specification uses two versions
- **GIVEN** a vocabulary $V with name "lamps", version "v1" and text:
  ````
  |
    Kinds
      torch:
  ````
- **AND** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0
        lamps v1

      Scenario: a lamp
        Given a lamp $A
        Then $A isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 4, word "lamps" and cause the taken name

#### Scenario: A line that isn't a name and a version
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps
        - rooms v0
        rooms v0 as house

      Scenario: a lamp
        Given a lamp $A
        Then $A isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 3 and cause the stray line
- **AND** $S has a mistake with line 4 and cause the stray line
- **AND** $S has a mistake with line 5 and cause the stray line

#### Scenario: The list ends at a blank line
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Everything here is about light.

      Scenario: a lamp
        Given a lamp $A
        Then $A isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S isn't refused

#### Scenario: A second list
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Uses:
        rooms v0

      Scenario: a lamp
        Given a lamp $A
        Then $A isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 5 and cause the stray line

### Requirement: A step points at a thing by its name
A step that introduces or finds a thing SHALL be able to give it a name, as in "a lamp $A". Later steps point at it by
that name alone, as in "$A is lit", and in no other way. A name is given once in a scenario, whatever the kind. A step
that points at a name nobody gave, or at a thing of a kind that doesn't fit there, is refused before anything runs.

#### Scenario: Two things of one kind
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: two lamps
        Given a lamp $A
        And a lamp $B
        When $A is switched on
        Then $A is lit
        And $B isn't lit
  ````
- **WHEN** $S is run
- **THEN** the scenario "two lamps" passes

#### Scenario: A name that no step has given
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: no lamp B
        Given a lamp $A
        Then $B isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 7, word "$B" and cause the unknown name

#### Scenario: A thing of the wrong kind
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0
        rooms v0

      Scenario: a room for a lamp
        Given a room $R
        Then $R isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 8, word "$R" and cause the wrong kind

#### Scenario: A name is given once
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0
        rooms v0

      Scenario: a lamp and a room
        Given a lamp $A
        And a room $A
        Then $A isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 8, word "$A" and cause the taken name

#### Scenario: Nothing but the name points at a thing
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: only the kind
        Given a lamp $A
        Then the lamp isn't lit

      Scenario: only a pronoun
        Given a lamp $A
        Then it isn't lit

      Scenario: the kind and the name
        Given a lamp $A
        Then the lamp $A isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 7 and cause the unknown word
- **AND** $S has a mistake with line 11 and cause the unknown word
- **AND** $S has a mistake with line 15 and cause the unknown word

### Requirement: A check that isn't so fails its scenario
A scenario SHALL fail at the first check that isn't so, and a check in its opposite wording fails when it is so.

#### Scenario: A check that isn't so
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: never switched on
        Given a lamp $A
        Then $A is lit
  ````
- **WHEN** $S is run
- **THEN** the scenario "never switched on" fails at line 7

#### Scenario: The opposite wording of what is so
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: switched on
        Given a lamp $A
        When $A is switched on
        Then $A isn't lit
  ````
- **WHEN** $S is run
- **THEN** the scenario "switched on" fails at line 8

### Requirement: An error is never an answer
A function that can't answer a check SHALL give an error, and the scenario then stops at that step, whichever wording
it has. An action that can't be done stops it too. The failure says "it couldn't be answered" or "it couldn't be done",
with the error's own text.

#### Scenario: A check that can't be answered
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Background:
        Given a lamp $A
        When $A gets lost

      Scenario: one wording
        Then $A is lit

      Scenario: the opposite wording
        Then $A isn't lit
  ````
- **WHEN** $S is run
- **THEN** the scenario "one wording" stops at line 10 with "it couldn't be answered: the lamp is lost"
- **AND** the scenario "the opposite wording" stops at line 13 with "it couldn't be answered: the lamp is lost"

#### Scenario: Looking for a thing that can't be read
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0
        rooms v0

      Background:
        Given a room $R
        When $R gets a lamp $A with watts 40
        And $A gets lost

      Scenario: one wording
        Then $R has a lamp with watts 40

      Scenario: the opposite wording
        Then $R doesn't have a lamp with watts 40
  ````
- **WHEN** $S is run
- **THEN** the scenario "one wording" stops at line 12 with "it couldn't be answered: the lamp is lost"
- **AND** the scenario "the opposite wording" stops at line 15 with "it couldn't be answered: the lamp is lost"

#### Scenario: A property that can't be read
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Scenario: lost
        Given a lamp $A with watts 40
        When $A gets lost
        Then the watts of $A equals 40
  ````
- **WHEN** $S is run
- **THEN** the scenario "lost" stops at line 9 with "it couldn't be answered: the lamp is lost"

#### Scenario: An action that can't be done
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: lost
        Given a lamp $A
        When $A gets lost
        And $A is switched on
        Then $A isn't lit
  ````
- **WHEN** $S is run
- **THEN** the scenario "lost" stops at line 8 with "it couldn't be done: the lamp is lost"

### Requirement: A value is written out, or held by a name or a thing
Where a pattern has a type, such as `<str>`, a step SHALL be able to give a value of it in three ways: written out, as
a name that holds one, as in "$t", or as a property of a thing, as in "the label of $A". It is the same clause with the
same function, which gets the value and can't tell which way it was written. An action whose pattern has `<new str>`,
or another type, gives a value a name.

#### Scenario: A value written out, and a name that holds it
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Background:
        Given a lamp $A with label "Desk"
        When the label of $A is read as $t

      Scenario: written out
        Then the label of $A equals "Desk"

      Scenario: held by a name
        Given a lamp $B with label $t
        Then the label of $A equals $t
        And the label of $B equals "Desk"

      Scenario: held by a thing
        Given a lamp $B with label the label of $A
        Then the label of $B equals the label of $A

      Scenario: another text
        Given a lamp $B with label "Shelf"
        Then the label of $B equals $t
  ````
- **WHEN** $S is run
- **THEN** the scenario "written out" passes
- **AND** the scenario "held by a name" passes
- **AND** the scenario "held by a thing" passes
- **AND** the scenario "another text" fails at line 24

#### Scenario: The value of a property
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Scenario: right
        Given a lamp $A with watts 40 and label "Desk"
        Then the watts of $A equals 40
        And the label of $A equals "Desk"

      Scenario: wrong
        Given a lamp $A with watts 40
        Then the watts of $A equals 60
  ````
- **WHEN** $S is run
- **THEN** the scenario "right" passes
- **AND** the scenario "wrong" fails at line 13

#### Scenario: A property that two kinds have
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0
        rooms v0

      Scenario: a room and a lamp
        Given a room $R with label "Study"
        And a lamp $A with label "Desk: left"
        Then the label of $R equals "Study"
        And the label of $A equals "Desk: left"
  ````
- **WHEN** $S is run
- **THEN** $S passes

### Requirement: A pattern says which types it takes
A pattern SHALL take only values of the types that it names, and nothing is converted to fit. `<value>` takes any type,
but every `<value>` of one pattern takes the same one. `<number>` takes an int or a float, and those two are one type
to `<value>`. A type that doesn't fit is refused before anything runs. dialekt itself compares nothing: "equals" comes
from the data vocabulary, which gives an error when two types meet inside a seq or a map.

#### Scenario: Two values of different types
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Background:
        Given a lamp $A with watts 40 and label "40"

      Scenario: one wording
        Then the watts of $A equals "40"

      Scenario: the opposite wording
        Then the watts of $A doesn't equal "40"

      Scenario: two properties
        Then the watts of $A equals the label of $A
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 10, word "40" and cause the wrong kind
- **AND** $S has a mistake with line 13, word "40" and cause the wrong kind
- **AND** $S has a mistake with line 16, word "$A" and cause the wrong kind

#### Scenario: A name or a property of another type
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: a text for a number
        Given a lamp $A with label "40"
        When the label of $A is read as $t
        And a lamp $B with watts $t
        Then $B isn't lit

      Scenario: a number for a text
        Given a lamp $A with watts 40
        And a lamp $B with label the watts of $A
        Then $B isn't lit

      Scenario: a text for a lamp
        Given a lamp $A with label "40"
        When the label of $A is read as $t
        Then $t isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 8, word "$t" and cause the wrong kind
- **AND** $S has a mistake with line 13, word "$A" and cause the wrong kind
- **AND** $S has a mistake with line 19, word "$t" and cause the wrong kind

#### Scenario: A value of another type
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: a text for a number
        Given a lamp $A
        And a lamp $B with watts "40"
        Then $B isn't lit

      Scenario: true for a text
        Given a lamp $A
        And a lamp $B with label true
        Then $B isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 7, word "40" and cause the unknown word
- **AND** $S has a mistake with line 12, word "true" and cause the unknown word

#### Scenario: A whole number and a decimal
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Scenario: two lamps
        Given a lamp $A with watts 40
        And a lamp $B with watts 40.5
        Then the watts of $A equals 40.0
        And the watts of $A doesn't equal the watts of $B
  ````
- **WHEN** $S is run
- **THEN** $S passes

#### Scenario: A block of another type
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Scenario: a list for a label
        Given a lamp $A with label:
          ```
          - Desk
          ```
        Then $A isn't lit

      Scenario: a text compared with a list
        Given a lamp $A
        Then the label of $A equals:
          ```
          - Desk
          ```
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 7 and cause the unknown word
- **AND** $S has a mistake with line 15 and cause the wrong kind

#### Scenario: The types inside a table
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Background:
        Given a lamp $A with timer:
          | from  | watts |
          |-------|-------|
          | 18:00 | 40    |

      Scenario: quotes around a text
        Then the timer of $A equals:
          | from    | watts |
          |---------|-------|
          | "18:00" | 40    |

      Scenario: quotes around a number
        Then the timer of $A equals:
          | from  | watts |
          |-------|-------|
          | 18:00 | "40"  |

      Scenario: another number
        Then the timer of $A equals:
          | from  | watts |
          |-------|-------|
          | 18:00 | 60    |

      Scenario: another way to write a number
        Then the timer of $A equals:
          | from  | watts |
          |-------|-------|
          | 18:00 | 40.0  |
  ````
- **WHEN** $S is run
- **THEN** the scenario "quotes around a text" passes
- **AND** the scenario "quotes around a number" stops at line 19 with "it couldn't be answered: an int can't be compared with a str"
- **AND** the scenario "another number" fails at line 25
- **AND** the scenario "another way to write a number" passes

#### Scenario: Two types in the same words
- **GIVEN** a vocabulary $V with text:
  ````
  |
    Checks
      <str> equals <str>
      <int> equals <int>
  ````
- **AND** a vocabulary $W with text:
  ````
  |
    Checks
      <value> equals <value>
  ````
- **WHEN** $V is checked
- **THEN** $V isn't sound
- **WHEN** $W is checked
- **THEN** $W is sound

### Requirement: A value is YAML, wherever it stands
A value has one of YAML's types: `<str>`, `<int>`, `<float>`, `<bool>`, `<seq>` or `<map>`. It SHALL mean the same on
the step's line, in a table cell and in a block. On the line a str stands in quotes, and a seq or a map can't be
written. A block is one YAML document and the last value of its step. That step ends in `:`, and so does its pattern,
as in `equals: <map>`. A colon has no other use in a step.

#### Scenario: The same value on the line and in a block
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Background:
        Given a lamp $A with watts 40
        And a lamp $B with watts:
          ```
          40
          ```

      Scenario: on the line
        Then the watts of $B equals 40

      Scenario: in a block
        Then the watts of $A equals:
          ```
          40
          ```

      Scenario: another number
        Then the watts of $A equals:
          ```
          60
          ```
  ````
- **WHEN** $S is run
- **THEN** the scenario "on the line" passes
- **AND** the scenario "in a block" passes
- **AND** the scenario "another number" fails at line 23

#### Scenario: A text of several lines
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Background:
        Given a lamp $A with label:
          ```
          |
            Desk
              "by the window"
          ```

      Scenario: the same
        Then the label of $A equals:
          ```
          |
            Desk
              "by the window"
          ```

      Scenario: other spaces
        Then the label of $A equals:
          ```
          |
            Desk
            "by the window"
          ```
  ````
- **WHEN** $S is run
- **THEN** the scenario "the same" passes
- **AND** the scenario "other spaces" fails at line 23

#### Scenario: Data is compared by what it holds
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Background:
        Given a lamp $A with timer:
          ```
          - start: "18:00"
            end: "23:00"
          ```

      Scenario: written another way
        Then the timer of $A equals:
          ```
          [{end: "23:00", start: "18:00"}]
          ```

      Scenario: another end
        Then the timer of $A equals:
          ```
          - start: "18:00"
            end: "22:00"
          ```

      Scenario: no end
        Then the timer of $A equals:
          ```
          - start: "18:00"
            off: "23:00"
          ```

      Scenario: one more
        Then the timer of $A equals:
          ```
          - start: "18:00"
            end: "23:00"
          - start: "05:00"
            end: "07:00"
          ```
  ````
- **WHEN** $S is run
- **THEN** the scenario "written another way" passes
- **AND** the scenario "another end" fails at line 20
- **AND** the scenario "no end" fails at line 27
- **AND** the scenario "one more" fails at line 34

#### Scenario: A block that isn't one YAML document
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Scenario: a colon too many
        Given a lamp $A
        Then the label of $A equals:
          ```
          Desk: by: the window
          ```

      Scenario: two documents
        Given a lamp $A
        Then the timer of $A equals:
          ```
          start: "18:00"
          ---
          end: "23:00"
          ```
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 8 and cause the unreadable block
- **AND** $S has a mistake with line 15 and cause the unreadable block

#### Scenario: A colon announces a block
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Scenario: a block without a colon
        Given a lamp $A with timer
          ```
          []
          ```
        Then $A isn't lit

      Scenario: a table without a colon
        Given a lamp $A with timer
          | start |
          |-------|
        Then $A isn't lit

      Scenario: a colon without a block
        Given a lamp $A
        Then the label of $A equals:
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 7 and cause the unreadable block
- **AND** $S has a mistake with line 14 and cause the unreadable block
- **AND** $S has a mistake with line 21 and cause the unreadable block

#### Scenario: A sentence with a block is another sentence
- **GIVEN** a vocabulary $V with name "signs", version "v0" and text:
  ````
  |
    Kinds
      sign:
    Checks
      <sign> says <str>
      <sign> shows: <str>
  ````
- **AND** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        signs v0

      Scenario: as the vocabulary has them
        Given a sign $A
        Then $A says "Open"
        And $A shows:
          ```
          Open
          ```

      Scenario: the other way round
        Given a sign $A
        Then $A shows "Open"
        And $A says:
          ```
          Open
          ```
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 15 and cause the unknown word
- **AND** $S has a mistake with line 16 and cause the unknown word
- **AND** $S has 2 mistakes

### Requirement: A table under a step is a list
Rows between `|` directly under a step SHALL be read as the YAML list that they stand for, and that list is the last
value of the step. The first row has the names, and every other row is a mapping. A comment in a cell is refused, since
YAML would drop it. A line of dashes under the names is allowed and adds nothing.

#### Scenario: The same list, written in three ways
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Background:
        Given a lamp $A with timer:
          ```
          - {start: "18:00", watts: 40}
          - {start: "23:00", watts: 0}
          ```

      Scenario: with a line of dashes
        Then the timer of $A equals:
          | start | watts |
          |-------|-------|
          | 18:00 | 40    |
          | 23:00 | 0     |

      Scenario: without it
        Then the timer of $A equals:
          | start | watts |
          | 18:00 | 40    |
          | 23:00 | 0     |

      Scenario: a text where the number was
        Then the timer of $A equals:
          | start | watts |
          |-------|-------|
          | 18:00 | "40"  |
          | 23:00 | 0     |
  ````
- **WHEN** $S is run
- **THEN** the scenario "with a line of dashes" passes
- **AND** the scenario "without it" passes
- **AND** the scenario "a text where the number was" stops at line 27 with "it couldn't be answered: an int can't be compared with a str"

#### Scenario: Names without rows are an empty list
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Scenario: empty
        Given a lamp $A with timer:
          | start | watts |
          |-------|-------|
        Then the timer of $A equals:
          ```
          []
          ```
  ````
- **WHEN** $S is run
- **THEN** the scenario "empty" passes

#### Scenario: A table that can't be read
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Scenario: a colon too many
        Given a lamp $A
        Then the timer of $A equals:
          | start |
          |-------|
          | a: b  |

      Scenario: one name twice
        Given a lamp $A
        Then the timer of $A equals:
          | start | start |
          |-------|-------|
          | 18:00 | 23:00 |

      Scenario: a comment
        Given a lamp $A
        Then the timer of $A equals:
          | start      |
          |------------|
          | at dusk #2 |
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 8 and cause the unreadable block
- **AND** $S has a mistake with line 15 and cause the unreadable block
- **AND** $S has a mistake with line 22 and cause the unreadable block

### Requirement: A step can find a thing
A check whose pattern ends in `<new …>` SHALL look for such a thing with the properties that the step gives, and fail
when there is none. What it finds can be given a name. In the opposite wording it fails when there is one.

#### Scenario: What a step finds can be pointed at afterwards
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0
        rooms v0

      Scenario: two lamps
        Given a room $R
        When $R gets a lamp $A with watts 40
        And $R gets a lamp $B with watts 60
        Then $R has a lamp $C with watts 40
        And the watts of $C equals 40
  ````
- **WHEN** $S is run
- **THEN** the scenario "two lamps" passes

#### Scenario: There is none, or there is one
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0
        rooms v0

      Scenario: none, as said
        Given a room $R
        Then $R doesn't have a lamp

      Scenario: none
        Given a room $R
        Then $R has a lamp

      Scenario: one
        Given a room $R
        When $R gets a lamp with watts 40
        Then $R doesn't have a lamp

      Scenario: only another one
        Given a room $R
        When $R gets a lamp with watts 40
        Then $R has a lamp with watts 60
  ````
- **WHEN** $S is run
- **THEN** the scenario "none, as said" passes
- **AND** the scenario "none" fails at line 12
- **AND** the scenario "one" fails at line 17
- **AND** the scenario "only another one" fails at line 22

### Requirement: A step has exactly one meaning
A vocabulary in which one clause can be read in two ways SHALL be refused before anything runs, wherever the two
readings come from: an action, a check, or the introduction of a thing. A name in a clause can stand for a thing of any
kind. A step that fits no pattern is a mistake that names the word where it went wrong. Neither the keyword nor the
steps around it change what a step means.

#### Scenario: A pattern overlaps with a longer one
- **GIVEN** a vocabulary $V with text:
  ````
  |
    Kinds
      lamp: watts <int>
      room:
    Actions
      <room> gets <new lamp>
      <room> gets a lamp with watts <int>
  ````
- **WHEN** $V is checked
- **THEN** $V isn't sound

#### Scenario: A property and a pattern in the same words
- **GIVEN** a vocabulary $V with text:
  ````
  |
    Kinds
      lamp: watts <number>
    Checks
      <number> is high
      the watts of <lamp> is high
  ````
- **WHEN** $V is checked
- **THEN** $V isn't sound

#### Scenario: An action and a check in the same words
- **GIVEN** a vocabulary $V with text:
  ````
  |
    Kinds
      lamp:
      room:
    Actions
      <room> gets <lamp>
    Checks
      <room> gets <lamp>
  ````
- **WHEN** $V is checked
- **THEN** $V isn't sound

#### Scenario: Two kinds in the same words
- **GIVEN** a vocabulary $V with text:
  ````
  |
    Kinds
      lamp:
      room:
    Checks
      <lamp> is ready
      <room> is ready
  ````
- **WHEN** $V is checked
- **THEN** $V isn't sound

#### Scenario: A colon in a pattern
- **GIVEN** a vocabulary $V with text:
  ````
  |
    Kinds
      sign:
    Checks
      <sign> says <str>
      <sign> says: <str>
  ````
- **AND** a vocabulary $W with text:
  ````
  |
    Kinds
      sign:
    Checks
      <sign> says: <str> twice
  ````
- **WHEN** $V is checked
- **THEN** $V is sound
- **WHEN** $W is checked
- **THEN** $W isn't sound

#### Scenario: Two kinds share a fixed thing
- **GIVEN** a vocabulary $V with text:
  ````
  |
    Kinds
      lamp:
      colour: the light
      weight: the light
    Checks
      <lamp> has <colour>
      <lamp> has <weight>
  ````
- **WHEN** $V is checked
- **THEN** $V isn't sound

#### Scenario: A kind that isn't there, and one that is there twice
- **GIVEN** a vocabulary $V with text:
  ````
  |
    Kinds
      lamp:
    Checks
      <lamp> is in <room>
  ````
- **AND** a vocabulary $W with text:
  ````
  |
    Kinds
      lamp: watts <int>
      lamp: label <str>
  ````
- **WHEN** $V is checked
- **THEN** $V isn't sound
- **WHEN** $W is checked
- **THEN** $W isn't sound

#### Scenario: A word that isn't known
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: misspelled
        Given a lamp $A
        Then $A isn't litt
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 7, word "litt" and cause the unknown word

#### Scenario: The keyword doesn't change what a step does
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: a check after Given
        Given a lamp $A
        And $A is lit
        Then $A isn't lit

      Scenario: an action after Then
        Given a lamp $A
        Then $A is switched on
        And $A is lit
  ````
- **WHEN** $S is run
- **THEN** the scenario "a check after Given" fails at line 7
- **AND** the scenario "an action after Then" passes

#### Scenario: A name, a string and a word are never taken for each other
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        data v0
        lamps v0

      Scenario: a string for a name
        Given a lamp $A
        Then "A" isn't lit

      Scenario: a word for a name
        Given a lamp $A
        Then A isn't lit

      Scenario: a name for a string
        Given a lamp $A with label "A"
        Then the label of $A equals $A
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 8 and word "isn't"
- **AND** $S has a mistake with line 12 and word "A"
- **AND** $S has a mistake with line 16 and word "$A"

#### Scenario: A name can be the same as a word of the vocabulary
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: a lamp called lit
        Given a lamp $lit
        Then $lit isn't lit
  ````
- **WHEN** $S is run
- **THEN** $S passes

### Requirement: Nothing is passed over
A specification with a mistake SHALL be refused as a whole, and none of its steps run. A mistake is a step without a
meaning, a line that isn't a step where steps are, a scenario without a check, or a form that dialekt doesn't have yet.
Every mistake is named with its line, but lines that aren't steps come first: the steps are read once those are right.

#### Scenario: One mistake stops everything
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: right
        Given a lamp $A
        Then $A isn't lit

      Scenario: wrong
        Given a lamp $A
        Then the moon is full
  ````
- **WHEN** $S is run
- **THEN** $S is refused
- **AND** $S runs 0 steps

#### Scenario: Every mistake is named
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: two mistakes
        Given the sun is out
        Then the moon is full
  ````
- **WHEN** $S is read
- **THEN** $S has 2 mistakes

#### Scenario: A line that isn't a step
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: a misspelled keyword
        Given a lamp $A
        Adn $A is switched on
        Then $A is lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 7 and cause the stray line

#### Scenario: A misspelled keyword on the first line
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0
        rooms v0

      Scenario: a misspelled keyword
        Givn a lamp $A
        And a room $R
        Then $R doesn't have a lamp
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 7 and cause the stray line

#### Scenario: A scenario that checks nothing
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: no check
        Given a lamp $A
        Then $A is switched on
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 5 and cause the missing check

#### Scenario: What dialekt can't do yet is refused
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario Outline: examples
        Given a lamp $A
        Then $A isn't lit

        Examples:
          | watts |
          | 40    |
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 9 and cause the stray line

### Requirement: Every scenario runs on its own
Every scenario SHALL run in a domain made for it, with no thing or name from another scenario. The steps of the
background come first in each. A scenario stops at its first failure.

#### Scenario: A scenario begins from nothing
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0
        rooms v0

      Scenario: a lamp in the room
        Given a room $R
        When $R gets a lamp
        Then $R has a lamp

      Scenario: another room
        Given a room $R
        Then $R doesn't have a lamp
  ````
- **WHEN** $S is run
- **THEN** $S passes

#### Scenario: A name belongs to its scenario
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: one
        Given a lamp $A
        Then $A isn't lit

      Scenario: two
        Given a lamp $B
        Then $A isn't lit
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 11, word "$A" and cause the unknown name

#### Scenario: The background comes first in every scenario
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Background:
        Given a lamp $A

      Scenario: one
        Then $A isn't lit

      Scenario: two
        When $A is switched on
        Then $A is lit
  ````
- **WHEN** $S is run
- **THEN** $S passes
- **AND** $S runs 5 steps

#### Scenario: It stops at the first failure
- **GIVEN** a specification $S with text:
  ````
  |
    Feature: lamps
      Uses:
        lamps v0

      Scenario: fails early
        Given a lamp $A
        Then $A is lit
        And $A isn't lit
  ````
- **WHEN** $S is run
- **THEN** the scenario "fails early" fails at line 7
- **AND** $S runs 2 steps

### Requirement: An OpenSpec specification runs as it stands
dialekt SHALL run the scenarios in an OpenSpec `spec.md` as it runs those of a feature. The list under `Uses:` stands
in its Purpose, a requirement is a rule, a bullet that begins with a bold keyword is a step, and a code block or a
table under it belongs to that step. A mistake or a failure names its line in the `spec.md`.

#### Scenario: The scenarios of every requirement are run
- **GIVEN** a specification $S with OpenSpec text:
  ````
  |
    # lamps Specification

    ## Purpose
    What a lamp does.

    Uses:
      data v0
      lamps v0

    ## Requirements

    ### Requirement: A lamp is lit once it is switched on
    A lamp SHALL be lit once it is switched on.

    #### Scenario: switched on
    - **GIVEN** a lamp $A
    - **WHEN** $A is switched on
    - **THEN** $A is lit

    #### Scenario: not switched on
    - **GIVEN** a lamp $A with label:
      ```
      Desk
      ```
    - **THEN** the label of $A equals "Desk"
    - **AND** $A is lit
  ````
- **WHEN** $S is run
- **THEN** the scenario "switched on" passes
- **AND** the scenario "not switched on" fails at line 26

#### Scenario: A table stands under its bullet
- **GIVEN** a specification $S with OpenSpec text:
  ````
  |
    # lamps Specification

    Uses:
      data v0
      lamps v0

    ## Requirements

    ### Requirement: A lamp keeps its timer
    A lamp SHALL keep the timer that it was given.

    #### Scenario: a timer
    - **GIVEN** a lamp $A with timer:
      | start | end   |
      |-------|-------|
      | 18:00 | 23:00 |
    - **THEN** the timer of $A equals:
      | start | end   |
      |-------|-------|
      | 18:00 | 23:00 |
  ````
- **WHEN** $S is run
- **THEN** the scenario "a timer" passes

#### Scenario: A mistake keeps its line
- **GIVEN** a specification $S with OpenSpec text:
  ````
  |
    # lamps Specification

    Uses:
      lamps v0

    ## Requirements

    ### Requirement: A lamp is lit once it is switched on
    A lamp SHALL be lit once it is switched on.

    #### Scenario: misspelled
    - **GIVEN** a lamp $A
    - **THEN** $A isn't litt
  ````
- **WHEN** $S is read
- **THEN** $S has a mistake with line 13 and cause the unknown word
