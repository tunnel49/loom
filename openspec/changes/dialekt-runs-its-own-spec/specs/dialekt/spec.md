## Purpose
Says how dialekt, the language for specifications that run, reads a specification, what a step in it means, and when a
scenario passes. Its scenarios are written in dialekt, and dialekt runs them.

## ADDED Requirements

### Requirement: A domain brings a vocabulary
A domain SHALL bring three lists: kinds, actions and checks. A kind has properties, each a number, a text or another
kind, or it is a list of fixed things. An action or a check is a pattern with one function behind it. In a pattern,
`<box>` points at a thing, `<new ball>` introduces one, `<it: box | ball>` is the word "it", and `[is | isn't]` holds
a wording and its opposite. Every kind can be introduced ("a box $A with label "x""), and its properties can be
checked.

#### Scenario: The vocabulary that most scenarios here use
- **WHEN** the box vocabulary is read
- **THEN** the box vocabulary isn't refused
- **AND** the text of the box vocabulary is
  ````
  Kinds
    ball: weight <number>, label <text>
    box: label <text>
    place: the shelf | the floor
    person:
  Actions
    <person> drops <new ball>
    <box> is put on <place>
    <ball> is put in <box>
  Checks
    <box> [stands | doesn't stand] on <place>
    <box> [contains | doesn't contain] <ball>
    <box> [contains | doesn't contain] <new ball>
    <it: box | ball> [is | isn't] labelled <text>
  ````

### Requirement: A step points at a thing in two ways
A step SHALL point at a thing by its variable, as in "the box $A", or as the last thing on the stack, as in "the box"
or "it". A step puts a thing on the stack only when it introduces or finds it. A variable is given once in a
scenario. A step that points at nothing, or at a thing of another kind, is refused before anything runs.

#### Scenario: A thing is pointed at by its name
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: two boxes
      Given a box $A
      And a box $B
      And the box $A is put on the shelf
      Then the box $A stands on the shelf
      And the box $B doesn't stand on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "two boxes" passes

#### Scenario: Without a name it is the last thing on the stack
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: the last box
      Given a box $A
      And a box $B
      And the box $B is put on the shelf
      Then the box stands on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "the last box" passes

#### Scenario: The last thing on the stack is of another kind
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: a ball in between
      Given a box $A
      And a ball $red
      Then the box doesn't stand on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake with line 5 and cause the unknown thing
- **AND** the feature $S runs 0 steps

#### Scenario: Mentioning or checking a thing doesn't put it on the stack
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: still box B
      Given a box $A
      And the box $A is put on the shelf
      And a box $B
      Then the box $A stands on the shelf
      And the box doesn't stand on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "still box B" passes

#### Scenario: "It" is the last thing on the stack, of any kind that the pattern lists
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: a box and a ball
      Given a box $A with label "Fragile"
      Then it is labelled "Fragile"
      Given a ball $red with label "Heavy"
      Then it is labelled "Heavy"
      And it isn't labelled "Fragile"
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "a box and a ball" passes

#### Scenario: "It" is of a kind that the pattern doesn't list
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: a person
      Given a box $A
      And a person $Ada
      Then it is labelled "Ada"
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake with line 5, word "it" and cause the unknown thing
- **AND** the feature $S runs 0 steps

#### Scenario: A name that no step has given
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: no box B
      Given a box $A
      Then the box $B doesn't stand on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake with line 4, word "$B" and cause the unknown thing
- **AND** the feature $S runs 0 steps

#### Scenario: A name is given once
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: twice
      Given a box $A
      And a box $A
      Then the box $A doesn't stand on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake with line 4, word "$A" and cause the taken name

### Requirement: A check that isn't so fails its scenario
A scenario SHALL fail at the first check that isn't so, and a check in its opposite wording fails when it is so. The
value of a property is compared as it stands. A block under a step is the last text of that step, with every space
and line of it.

#### Scenario: A fact that isn't so fails
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: empty
      Given a box $A
      And a ball $red
      Then the box $A contains the ball $red
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "empty" fails at line 5

#### Scenario: A negative that isn't so fails
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: on the shelf
      Given a box $A
      And the box $A is put on the shelf
      Then the box $A doesn't stand on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "on the shelf" fails at line 5

#### Scenario: The value of a property
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: right
      Given a ball $red with weight 3 and label "Handle with care"
      Then the weight of the ball $red is 3
      And the label of the ball $red is "Handle with care"

    Scenario: wrong
      Given a ball $red with weight 3
      Then the weight of the ball $red is 4
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "right" passes
- **AND** the scenario "wrong" doesn't pass

#### Scenario: A block is the last text of its step, exactly as it stands
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Background:
      Given a ball $red with label
        ```
        Handle
          with "care"
        ```

    Scenario: the same
      Then the label of the ball is
        ```
        Handle
          with "care"
        ```

    Scenario: other spaces
      Then the label of the ball is
        ```
        Handle
        with "care"
        ```
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "the same" passes
- **AND** the scenario "other spaces" doesn't pass

### Requirement: A step can find a thing
A check whose pattern ends in `<new …>` SHALL look for such a thing with the properties that the step gives, and fail
when there is none. What it finds goes on the stack and can be given a variable. In the opposite wording it fails when
there is one.

#### Scenario: What a step finds can be spoken of afterwards
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: found
      Given a box $A
      And a ball $red with weight 3
      And the ball $red is put in the box $A
      Then the box $A contains a ball $inside
      And the weight of the ball $inside is 3

    Scenario: found without a name
      Given a box $A
      And a ball $red with weight 3
      And the ball $red is put in the box $A
      And a ball $blue with weight 5
      Then the box $A contains a ball
      And the weight of the ball is 3

    Scenario: another weight
      Given a box $A
      And a ball $red with weight 3
      And the ball $red is put in the box $A
      Then the box $A contains a ball with weight 4
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "found" passes
- **AND** the scenario "found without a name" passes
- **AND** the scenario "another weight" fails at line 21

#### Scenario: Finding nothing
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: empty
      Given a box $A
      Then the box $A doesn't contain a ball

    Scenario: not empty
      Given a box $A
      And a ball $red with weight 3
      And the ball $red is put in the box $A
      Then the box $A doesn't contain a ball

    Scenario: nothing to find
      Given a box $A
      Then the box $A contains a ball
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "empty" passes
- **AND** the scenario "not empty" fails at line 10
- **AND** the scenario "nothing to find" fails at line 14

### Requirement: A step has exactly one meaning
A vocabulary in which one clause can be read in two ways SHALL be refused before anything runs, wherever the two
readings come from: an action, a check, or what every kind can do. A step that fits no pattern is a mistake that names
the word where it went wrong. Neither the keyword nor the steps around it change what a step means.

#### Scenario: A word that isn't known
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: misspelled
      Given a box $A
      Then the box $A stands on the shlef
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake
- **AND** the cause of the mistake is the unknown word
- **AND** the word of the mistake is "shlef"
- **AND** the line of the mistake is 4

#### Scenario: A thing of the wrong kind
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: a ball on the shelf
      Given a ball $red
      Then the ball $red stands on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake
- **AND** the line of the mistake is 4

#### Scenario: The keyword doesn't change what a step does
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: a check after Given
      Given a box $A
      And the box $A stands on the shelf
      Then the box $A doesn't stand on the shelf

    Scenario: an action after Then
      Given a box $A
      Then the box $A is put on the shelf
      And the box $A stands on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "a check after Given" fails at line 4
- **AND** the scenario "an action after Then" passes

#### Scenario: Two clauses of different length that overlap
- **GIVEN** a vocabulary $likes with text
  ````
  Kinds
    ball: weight <number>
    person:
  Actions
    <person> drops <new ball>
    <person> drops a ball with weight <number>
  ````
- **AND** a feature $S with text
  ````
  Feature: boxes
    Scenario: a person
      Given a person $Ada
      And a ball $red with weight 3
      Then the weight of the ball is 3
  ````
- **WHEN** the feature $S is run with the vocabulary $likes
- **THEN** the vocabulary $likes is refused
- **AND** the feature $S runs 0 steps

#### Scenario: What is done and what is true need different words
- **GIVEN** a vocabulary $drops with text
  ````
  Kinds
    ball: weight <number>
    person:
  Actions
    <person> drops <ball>
  Checks
    <person> drops <ball>
  ````
- **AND** a feature $S with text
  ````
  Feature: boxes
    Scenario: a ball
      Given a ball $red with weight 3
      Then the weight of the ball is 3
  ````
- **WHEN** the feature $S is run with the vocabulary $drops
- **THEN** the vocabulary $drops is refused
- **AND** the feature $S runs 0 steps

#### Scenario: A variable, a string and a word are never taken for each other
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: a string for a variable
      Given a box $A
      Then the box "A" stands on the shelf

    Scenario: a word for a variable
      Given a box $A
      Then the box A stands on the shelf

    Scenario: a variable for a string
      Given a box $A with label "A"
      Then the label of the box $A is $A
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake with line 4 and word "A"
- **AND** the feature $S has a mistake with line 8 and word "A"
- **AND** the feature $S has a mistake with line 12 and word "$A"

#### Scenario: A variable can be called like a word of the vocabulary
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: a box called stands
      Given a box $stands
      And the box $stands is put on the shelf
      Then the box $stands stands on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "a box called stands" passes

#### Scenario: A vocabulary with a kind that isn't there
- **GIVEN** a vocabulary $V with text
  ````
  Kinds
    box: weight <number>
  Checks
    <box> contains <ball>
  ````
- **AND** a feature $S with text
  ````
  Feature: boxes
    Scenario: a box
      Given a box $A with weight 1
      Then the weight of the box $A is 1
  ````
- **WHEN** the feature $S is run with the vocabulary $V
- **THEN** the vocabulary $V is refused
- **AND** the feature $S runs 0 steps

#### Scenario: Words that clash
- **GIVEN** a vocabulary $lights with text
  ````
  Kinds
    box: weight <number>
    lamp: the light
    colour: the light
  Checks
    <box> has <lamp>
    <box> has <colour>
  ````
- **AND** a feature $S with text
  ````
  Feature: boxes
    Scenario: a box
      Given a box $A with weight 1
      Then the weight of the box $A is 1
  ````
- **WHEN** the feature $S is run with the vocabulary $lights
- **THEN** the vocabulary $lights is refused
- **AND** the feature $S runs 0 steps

#### Scenario: A kind that is defined twice
- **GIVEN** a vocabulary $V with text
  ````
  Kinds
    box: weight <number>
    box: label <text>
  ````
- **AND** a feature $S with text
  ````
  Feature: boxes
    Scenario: a box
      Given a box $A with weight 1
      Then the weight of the box $A is 1
  ````
- **WHEN** the feature $S is run with the vocabulary $V
- **THEN** the vocabulary $V is refused
- **AND** the feature $S runs 0 steps

### Requirement: Nothing is passed over
A feature with a mistake SHALL be refused as a whole, and none of its steps run. A mistake is a step without a
meaning, a line that isn't a step where steps are, a scenario without a check, or a form that dialekt doesn't have
yet. Every mistake is named with its line, but lines that aren't steps come first: the steps are read once those are
right.

#### Scenario: One mistake stops everything
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: fine
      Given a box $A
      Then the box $A doesn't stand on the shelf

    Scenario: not fine
      Then the moon is full
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S is refused
- **AND** the feature $S runs 0 steps

#### Scenario: Every mistake is named
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: two
      Given the sun is out
      Then the moon is full
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has 2 mistakes

#### Scenario: A line that isn't a step
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: a typing mistake
      Given a box $A
      Adn the box $A is put on the shelf
      Then the box $A doesn't stand on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake
- **AND** the cause of the mistake is the stray line
- **AND** the line of the mistake is 4

#### Scenario: A misspelled keyword on the first line
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: a typing mistake
      Givn a box $A
      And a ball $red with weight 3
      Then the weight of the ball is 3
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake with line 3 and cause the stray line
- **AND** the feature $S runs 0 steps

#### Scenario: A scenario that checks nothing
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: no check
      Given a box $A
      Then the box $A is put on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake
- **AND** the cause of the mistake is the missing check

#### Scenario: What dialekt can't do yet is refused
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: a table
      Given a box $A
        | weight | 3 |
      Then the box $A stands on the shelf

    Scenario Outline: many boxes
      Given a box $A
      Then the box $A stands on <place>

      Examples:
        | place     |
        | the shelf |
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake with line 3 and cause the stray line
- **AND** the feature $S has a mistake with line 9 and cause the unknown word
- **AND** the feature $S has a mistake with line 11 and cause the stray line

### Requirement: Every scenario runs on its own
Every scenario SHALL run in a domain made for it, with no variable, thing or stack from another scenario. The steps of
the background come first in each. A scenario stops at its first failure.

#### Scenario: It stops at the first failure
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: fails early
      Given a box $A
      Then the box $A stands on the shelf
      And the box $A doesn't stand on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "fails early" fails at line 4
- **AND** the feature $S runs 2 steps

#### Scenario: Each scenario begins from nothing
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: one
      Given a box $A
      And the box $A is put on the shelf
      Then the box $A stands on the shelf

    Scenario: two
      Given a box $A
      Then the box $A doesn't stand on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S passes

#### Scenario: A name belongs to its scenario
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: one
      Given a box $A
      Then the box $A doesn't stand on the shelf

    Scenario: two
      Given a box $B
      Then the box $A doesn't stand on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake with line 8, word "$A" and cause the unknown thing

#### Scenario: A background begins every scenario
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Background:
      Given a box $A

    Scenario: one
      Then the box $A doesn't stand on the shelf

    Scenario: two
      Then the box $A doesn't stand on the floor
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S passes
- **AND** the feature $S runs 4 steps

#### Scenario: Something new can come into being in what somebody does
- **GIVEN** a feature $S with text
  ````
  Feature: boxes
    Scenario: a dropped ball
      Given a person $Ada
      When the person $Ada drops a ball $red with weight 3
      Then the weight of the ball is 3
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "a dropped ball" passes

### Requirement: An OpenSpec specification runs as it stands
dialekt SHALL run the scenarios in an OpenSpec `spec.md` as it runs those of a feature. A requirement is a rule, a
bullet that begins with a bold keyword is a step, and a code block under it is the block of that step. A mistake or a
failure names its line in the `spec.md`.

#### Scenario: The scenarios of every requirement are run
- **GIVEN** a feature $S with OpenSpec text
  ````
  # boxes Specification

  ## Purpose
  What can be done with boxes.

  ## Requirements

  ### Requirement: A box stands where it is put
  A box SHALL stay on its shelf.

  #### Scenario: put on the shelf
  - **GIVEN** a box $A
  - **WHEN** the box $A is put on the shelf
  - **THEN** the box $A stands on the shelf

  #### Scenario: never put anywhere
  - **GIVEN** a box $A with label
    ```
    Fragile
    ```
  - **THEN** it is labelled "Fragile"
  - **AND** the box $A stands on the shelf
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the scenario "put on the shelf" passes
- **AND** the scenario "never put anywhere" fails at line 22

#### Scenario: A mistake in an OpenSpec specification keeps its line
- **GIVEN** a feature $S with OpenSpec text
  ````
  # boxes Specification

  ## Requirements

  ### Requirement: A box stands where it is put
  A box SHALL stay on its shelf.

  #### Scenario: a typing mistake
  - **GIVEN** a box $A
  - **THEN** the box $A stands on the shlef
  ````
- **WHEN** the feature $S is run with the box vocabulary
- **THEN** the feature $S has a mistake with line 10 and cause the unknown word
- **AND** the feature $S runs 0 steps
