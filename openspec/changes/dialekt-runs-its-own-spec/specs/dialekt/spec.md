## Purpose
Says how dialekt, the language for specifications that run, reads a specification, what a step in it means, and when a
scenario passes. Its scenarios are written in dialekt, and dialekt runs them.

The specifications inside the scenarios are about lamps, only because something has to be specified there: a lamp is lit
once it has been switched on, and a room has the lamps that it got.

## ADDED Requirements

### Requirement: A domain brings a vocabulary
A domain SHALL bring three lists: kinds, actions and checks. A kind has properties, each a number, a text, data or
another kind, or it is a list of fixed things. An action or a check is a pattern with one function behind it. In a pattern,
`<lamp>` points at a thing, `<new lamp>` introduces one, and `[is | isn't]` holds a wording and its opposite. Every
kind can be introduced ("a lamp $A with watts 40"), and its properties can be checked.

#### Scenario: The vocabulary that the examples use
- **WHEN** the lamp vocabulary is read
- **THEN** the lamp vocabulary isn't refused
- **AND** the text of the lamp vocabulary is
  ````
  |
    Kinds
      room:
      lamp: watts <number>, label <text>, timer <data>
    Actions
      <lamp> is switched on
      <room> gets <new lamp>
    Checks
      <lamp> [is | isn't] lit
      <room> [has | doesn't have] <new lamp>
  ````

### Requirement: A step points at a thing by its name
A step that introduces or finds a thing SHALL be able to give it a name, as in "a lamp $A". Later steps point at it by
its kind and that name, as in "the lamp $A", and in no other way. A name is given once in a scenario, whatever the
kind. A step that points at a name nobody gave, or at a thing of another kind, is refused before anything runs.

#### Scenario: Two things of one kind
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: two lamps
        Given a lamp $A
        And a lamp $B
        When the lamp $A is switched on
        Then the lamp $A is lit
        And the lamp $B isn't lit
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "two lamps" passes

#### Scenario: A name that no step has given
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: no lamp B
        Given a lamp $A
        Then the lamp $B isn't lit
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 4, word "$B" and cause the unknown name

#### Scenario: The name of a thing of another kind
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a room for a lamp
        Given a room $R
        Then the lamp $R isn't lit
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 4, word "$R" and cause the unknown name

#### Scenario: A name is given once
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a lamp and a room
        Given a lamp $A
        And a room $A
        Then the lamp $A isn't lit
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 4, word "$A" and cause the taken name

#### Scenario: A thing can't be pointed at without its name
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: only the kind
        Given a lamp $A
        Then the lamp isn't lit

      Scenario: only a pronoun
        Given a lamp $A
        Then it isn't lit
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 4 and cause the unknown word
- **AND** the specification $S has a mistake with line 8 and cause the unknown word

### Requirement: A check that isn't so fails its scenario
A scenario SHALL fail at the first check that isn't so, and a check in its opposite wording fails when it is so. The
value of a property is compared as it stands.

#### Scenario: A check that isn't so
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: never switched on
        Given a lamp $A
        Then the lamp $A is lit
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "never switched on" fails at line 4

#### Scenario: The opposite wording of what is so
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: switched on
        Given a lamp $A
        When the lamp $A is switched on
        Then the lamp $A isn't lit
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "switched on" fails at line 5

#### Scenario: The value of a property
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: right
        Given a lamp $A with watts 40 and label "Desk"
        Then the watts of the lamp $A is 40
        And the label of the lamp $A is "Desk"

      Scenario: wrong
        Given a lamp $A with watts 40
        Then the watts of the lamp $A is 60
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "right" passes
- **AND** the scenario "wrong" fails at line 9

### Requirement: A block under a step is YAML
A code block under a step SHALL be read as YAML, and it is the last value of that step. A string fits where the pattern
says `<text>`, with its spaces and lines as YAML keeps them. A list or a mapping fits where it says `<data>`, and two of
those are equal when they hold the same, however they are written. A block that holds anything else than one of these is
a mistake.

#### Scenario: A text of several lines
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Background:
        Given a lamp $A with label
          ```
          |
            Desk
              "by the window"
          ```

      Scenario: the same
        Then the label of the lamp $A is
          ```
          |
            Desk
              "by the window"
          ```

      Scenario: other spaces
        Then the label of the lamp $A is
          ```
          |
            Desk
            "by the window"
          ```
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "the same" passes
- **AND** the scenario "other spaces" fails at line 19

#### Scenario: Data is compared by what it holds
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Background:
        Given a lamp $A with timer
          ```
          - start: "18:00"
            end: "23:00"
          ```

      Scenario: written another way
        Then the timer of the lamp $A is
          ```
          [{end: "23:00", start: "18:00"}]
          ```

      Scenario: another end
        Then the timer of the lamp $A is
          ```
          - start: "18:00"
            end: "22:00"
          ```
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "written another way" passes
- **AND** the scenario "another end" fails at line 16

#### Scenario: Data where the pattern asks for a text, and a text where it asks for data
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a list for a label
        Given a lamp $A
        Then the label of the lamp $A is
          ```
          - Desk
          ```

      Scenario: a text for a timer
        Given a lamp $A
        Then the timer of the lamp $A is
          ```
          evening
          ```
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 4 and cause the unknown word
- **AND** the specification $S has a mistake with line 11 and cause the unknown word

#### Scenario: A block that isn't one YAML document
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a colon too many
        Given a lamp $A
        Then the label of the lamp $A is
          ```
          Desk: by: the window
          ```

      Scenario: two documents
        Given a lamp $A
        Then the timer of the lamp $A is
          ```
          start: "18:00"
          ---
          end: "23:00"
          ```
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 4 and cause the unreadable block
- **AND** the specification $S has a mistake with line 11 and cause the unreadable block

### Requirement: A table under a step is a list
Rows between `|` directly under a step SHALL be read as the YAML list that they stand for, and that list is the last value
of the step. The first row has the names, and every other row is a mapping. A cell is read as YAML reads a value, so
`40` is a number, and a comment in a cell is refused. A line of dashes under the names is allowed and adds nothing.

#### Scenario: The same list, written in three ways
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Background:
        Given a lamp $A with timer
          ```
          - {start: "18:00", watts: 40}
          - {start: "23:00", watts: 0}
          ```

      Scenario: with a line of dashes
        Then the timer of the lamp $A is
          | start | watts |
          |-------|-------|
          | 18:00 | 40    |
          | 23:00 | 0     |

      Scenario: without it
        Then the timer of the lamp $A is
          | start | watts |
          | 18:00 | 40    |
          | 23:00 | 0     |

      Scenario: a text where the number was
        Then the timer of the lamp $A is
          | start | watts |
          |-------|-------|
          | 18:00 | "40"  |
          | 23:00 | 0     |
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "with a line of dashes" passes
- **AND** the scenario "without it" passes
- **AND** the scenario "a text where the number was" fails at line 23

#### Scenario: Names without rows are an empty list
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: empty
        Given a lamp $A with timer
          | start | watts |
          |-------|-------|
        Then the timer of the lamp $A is
          ```
          []
          ```
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "empty" passes

#### Scenario: A table that can't be read
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a colon too many
        Given a lamp $A
        Then the timer of the lamp $A is
          | start |
          |-------|
          | a: b  |

      Scenario: one name twice
        Given a lamp $A
        Then the timer of the lamp $A is
          | start | start |
          |-------|-------|
          | 18:00 | 23:00 |

      Scenario: a comment
        Given a lamp $A
        Then the timer of the lamp $A is
          | start      |
          |------------|
          | at dusk #2 |
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 4 and cause the unreadable block
- **AND** the specification $S has a mistake with line 11 and cause the unreadable block
- **AND** the specification $S has a mistake with line 18 and cause the unreadable block

### Requirement: A step can find a thing
A check whose pattern ends in `<new …>` SHALL look for such a thing with the properties that the step gives, and fail
when there is none. What it finds can be given a name. In the opposite wording it fails when there is one.

#### Scenario: What a step finds can be pointed at afterwards
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: two lamps
        Given a room $R
        When the room $R gets a lamp $A with watts 40
        And the room $R gets a lamp $B with watts 60
        Then the room $R has a lamp $C with watts 40
        And the watts of the lamp $C is 40
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "two lamps" passes

#### Scenario: There is none, or there is one
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: none, as said
        Given a room $R
        Then the room $R doesn't have a lamp

      Scenario: none
        Given a room $R
        Then the room $R has a lamp

      Scenario: one
        Given a room $R
        When the room $R gets a lamp with watts 40
        Then the room $R doesn't have a lamp

      Scenario: only another one
        Given a room $R
        When the room $R gets a lamp with watts 40
        Then the room $R has a lamp with watts 60
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "none, as said" passes
- **AND** the scenario "none" fails at line 8
- **AND** the scenario "one" fails at line 13
- **AND** the scenario "only another one" fails at line 18

### Requirement: A step has exactly one meaning
A vocabulary in which one clause can be read in two ways SHALL be refused before anything runs, wherever the two
readings come from: an action, a check, or what every kind can do. A step that fits no pattern is a mistake that names
the word where it went wrong. Neither the keyword nor the steps around it change what a step means.

#### Scenario: A pattern overlaps with a longer one
- **GIVEN** a vocabulary $V with text
  ````
  |
    Kinds
      lamp: watts <number>
      room:
    Actions
      <room> gets <new lamp>
      <room> gets a lamp with watts <number>
  ````
- **WHEN** the vocabulary $V is read
- **THEN** the vocabulary $V is refused

#### Scenario: An action and a check in the same words
- **GIVEN** a vocabulary $V with text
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
- **WHEN** the vocabulary $V is read
- **THEN** the vocabulary $V is refused

#### Scenario: Two kinds share a fixed thing
- **GIVEN** a vocabulary $V with text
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
- **WHEN** the vocabulary $V is read
- **THEN** the vocabulary $V is refused

#### Scenario: A kind that isn't there, and one that is there twice
- **GIVEN** a vocabulary $V with text
  ````
  |
    Kinds
      lamp:
    Checks
      <lamp> is in <room>
  ````
- **AND** a vocabulary $W with text
  ````
  |
    Kinds
      lamp: watts <number>
      lamp: label <text>
  ````
- **WHEN** the vocabulary $V is read
- **THEN** the vocabulary $V is refused
- **WHEN** the vocabulary $W is read
- **THEN** the vocabulary $W is refused

#### Scenario: Nothing runs with a refused vocabulary
- **GIVEN** a vocabulary $V with text
  ````
  |
    Kinds
      lamp: watts <number>
      lamp: label <text>
  ````
- **AND** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a lamp
        Given a lamp $A with watts 40
        Then the watts of the lamp $A is 40
  ````
- **WHEN** the specification $S is run with the vocabulary $V
- **THEN** the vocabulary $V is refused
- **AND** the specification $S runs 0 steps

#### Scenario: A word that isn't known
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: misspelled
        Given a lamp $A
        Then the lamp $A isn't litt
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 4, word "litt" and cause the unknown word

#### Scenario: A thing of the wrong kind
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a room
        Given a room $R
        Then the room $R isn't lit
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 4 and cause the unknown word

#### Scenario: The keyword doesn't change what a step does
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a check after Given
        Given a lamp $A
        And the lamp $A is lit
        Then the lamp $A isn't lit

      Scenario: an action after Then
        Given a lamp $A
        Then the lamp $A is switched on
        And the lamp $A is lit
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "a check after Given" fails at line 4
- **AND** the scenario "an action after Then" passes

#### Scenario: A name, a string and a word are never taken for each other
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a string for a name
        Given a lamp $A
        Then the lamp "A" isn't lit

      Scenario: a word for a name
        Given a lamp $A
        Then the lamp A isn't lit

      Scenario: a name for a string
        Given a lamp $A with label "A"
        Then the label of the lamp $A is $A
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 4 and word "A"
- **AND** the specification $S has a mistake with line 8 and word "A"
- **AND** the specification $S has a mistake with line 12 and word "$A"

#### Scenario: A name can be the same as a word of the vocabulary
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a lamp called lit
        Given a lamp $lit
        Then the lamp $lit isn't lit
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the specification $S passes

### Requirement: Nothing is passed over
A specification with a mistake SHALL be refused as a whole, and none of its steps run. A mistake is a step without a
meaning, a line that isn't a step where steps are, a scenario without a check, or a form that dialekt doesn't have
yet. Every mistake is named with its line, but lines that aren't steps come first: the steps are read once those are
right.

#### Scenario: One mistake stops everything
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: right
        Given a lamp $A
        Then the lamp $A isn't lit

      Scenario: wrong
        Given a lamp $A
        Then the moon is full
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the specification $S is refused
- **AND** the specification $S runs 0 steps

#### Scenario: Every mistake is named
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: two mistakes
        Given the sun is out
        Then the moon is full
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has 2 mistakes

#### Scenario: A line that isn't a step
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a misspelled keyword
        Given a lamp $A
        Adn the lamp $A is switched on
        Then the lamp $A is lit
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 4 and cause the stray line

#### Scenario: A misspelled keyword on the first line
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a misspelled keyword
        Givn a lamp $A
        And a room $R
        Then the room $R doesn't have a lamp
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 3 and cause the stray line

#### Scenario: A scenario that checks nothing
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: no check
        Given a lamp $A
        Then the lamp $A is switched on
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 2 and cause the missing check

#### Scenario: What dialekt can't do yet is refused
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario Outline: examples
        Given a lamp $A
        Then the lamp $A isn't lit

        Examples:
          | watts |
          | 40    |
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 6 and cause the stray line

### Requirement: Every scenario runs on its own
Every scenario SHALL run in a domain made for it, with no thing or name from another scenario. The steps of
the background come first in each. A scenario stops at its first failure.

#### Scenario: A scenario begins from nothing
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: a lamp in the room
        Given a room $R
        When the room $R gets a lamp
        Then the room $R has a lamp

      Scenario: another room
        Given a room $R
        Then the room $R doesn't have a lamp
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the specification $S passes

#### Scenario: A name belongs to its scenario
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: one
        Given a lamp $A
        Then the lamp $A isn't lit

      Scenario: two
        Given a lamp $B
        Then the lamp $A isn't lit
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 8, word "$A" and cause the unknown name

#### Scenario: The background comes first in every scenario
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Background:
        Given a lamp $A

      Scenario: one
        Then the lamp $A isn't lit

      Scenario: two
        When the lamp $A is switched on
        Then the lamp $A is lit
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the specification $S passes
- **AND** the specification $S runs 5 steps

#### Scenario: It stops at the first failure
- **GIVEN** a specification $S with text
  ````
  |
    Feature: lamps
      Scenario: fails early
        Given a lamp $A
        Then the lamp $A is lit
        And the lamp $A isn't lit
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "fails early" fails at line 4
- **AND** the specification $S runs 2 steps

### Requirement: An OpenSpec specification runs as it stands
dialekt SHALL run the scenarios in an OpenSpec `spec.md` as it runs those of a feature. A requirement is a rule, a
bullet that begins with a bold keyword is a step, and a code block or a table under it belongs to that step. A mistake or a
failure names its line in the `spec.md`.

#### Scenario: The scenarios of every requirement are run
- **GIVEN** a specification $S with OpenSpec text
  ````
  |
    # lamps Specification

    ## Purpose
    What a lamp does.

    ## Requirements

    ### Requirement: A lamp is lit once it is switched on
    A lamp SHALL be lit once it is switched on.

    #### Scenario: switched on
    - **GIVEN** a lamp $A
    - **WHEN** the lamp $A is switched on
    - **THEN** the lamp $A is lit

    #### Scenario: not switched on
    - **GIVEN** a lamp $A with label
      ```
      Desk
      ```
    - **THEN** the label of the lamp $A is "Desk"
    - **AND** the lamp $A is lit
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "switched on" passes
- **AND** the scenario "not switched on" fails at line 22

#### Scenario: A table stands under its bullet
- **GIVEN** a specification $S with OpenSpec text
  ````
  |
    # lamps Specification

    ## Requirements

    ### Requirement: A lamp keeps its timer
    A lamp SHALL keep the timer that it was given.

    #### Scenario: a timer
    - **GIVEN** a lamp $A with timer
      | start | end   |
      |-------|-------|
      | 18:00 | 23:00 |
    - **THEN** the timer of the lamp $A is
      | start | end   |
      |-------|-------|
      | 18:00 | 23:00 |
  ````
- **WHEN** the specification $S is run with the lamp vocabulary
- **THEN** the scenario "a timer" passes

#### Scenario: A mistake keeps its line
- **GIVEN** a specification $S with OpenSpec text
  ````
  |
    # lamps Specification

    ## Requirements

    ### Requirement: A lamp is lit once it is switched on
    A lamp SHALL be lit once it is switched on.

    #### Scenario: misspelled
    - **GIVEN** a lamp $A
    - **THEN** the lamp $A isn't litt
  ````
- **WHEN** the specification $S is read with the lamp vocabulary
- **THEN** the specification $S has a mistake with line 10 and cause the unknown word
