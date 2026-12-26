## Summary

Our dashboard shows what the factory works on, one line for each task. On a busy day that is a wall of lines. You see that a lot
happened, but not what it was for. With this change, the factory also says which of our themes each step was for. Then the picture
can have one line for each theme. And a theme that nobody works on? It gets a line too, an empty one, because the factory names every open
theme each time it finishes something. So what could go wrong? A theme might look asleep when it isn't, since people work on
things that the factory never touches. That comes later. And if the themes can't be read one day, the picture has a gap and the work goes on. If you say yes,
the factory starts to name the themes. The new picture follows after that.

## Script

Setting: the factory, in the evening. On the wall hangs the board, now with one row for each theme.

Actors: Narrator; Builder, who writes the code; Clerk, who keeps the board; Person, who wonders where the work goes.

### Scene 1: One job, two rows

**Builder:** Done. That was a job for the tests.

**Clerk:** The tests, yes. But planning has it on its list too. I'll mark both rows.

**Person:** Then you count it twice.

**Clerk:** I don't count. I show where something happened.

*A Task in two Themes*

### Scene 2: The empty row

**Person:** Why is there nothing in the row for governance?

**Clerk:** Because the factory did nothing for it.

**Person:** And why is the row there at all?

**Clerk:** So that you would ask.

*A Theme that nothing was done for*

### Scene 3: The lists are locked away

**Clerk:** I can't get at the lists of the themes tonight.

**Builder:** Do I have to wait?

**Narrator:** No. The clerk writes down the work as always, and leaves the rows of the themes alone. There is no guessing. On the page of the build stands one line that says why.

*GitHub refuses*

## What was tried

On 2026-12-26, with the factory's 75 changes since 2026-12-23 in Grafana and its trace store Tempo on a local machine, not on Grafana
Cloud:

- The nine lists were read as the proposal says. 34 changes were in more than one Theme and 5 in none.
- With one row for each Theme, and one for work in no Theme, the graph can be read at a phone's width. The spans without length gave the empty Themes
  their rows.
- Tempo's search refused a range of more than 7 days. So a list of when each Theme had its last step looks back that far at most.

## Why the flow looks the Themes up

- **Not the dashboard:** Grafana can't join what the flows send with GitHub's issues, and a list of Themes kept in the dashboard would have to be
  changed by hand with every Theme.
- **Not a sub-issue or a field:** an issue has one parent, and can be in several Themes. The Theme's own list is where people
  keep this.

## Why work in no Theme gets no name

A name such as "No Theme" could be a real Theme's title, and a sign in front of it would need a rule for titles. Without the attribute the two can't
be mixed up, and Grafana sorts the row last by itself.
