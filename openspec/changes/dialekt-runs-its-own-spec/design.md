## Summary

Today, our specifications say what the code should do. But most of them can't check it. A person or an agent reads the
text, writes a test, and hopes that the two mean the same. What if the specification were the test? That is what dialekt
is for. It is a small language that runs. It knows nothing about lamps, or trades, or our factory. Each subject brings its
own words, and for every word there is a piece of code behind it. dialekt sees to it that a sentence can only ever mean one
thing. And who checks dialekt? It does so itself: its first specification is its own. So what could go wrong? A language
that ignores its own failures would find that everything is fine. That is why a few ordinary tests stand outside, and look
at exactly that. The other danger is size. This is a larger piece of work than we usually give the factory at once. If you
say yes, you approve the language as it is described here, and the factory builds it from this text.

## Script

Setting: a desk, with a specification on it that nobody has run yet.

Actors: Narrator; Writer, who writes a specification; dialekt, which runs it; Domain, which knows about lamps.

### Scene 1: The first run

**Writer:** Here is a lamp. I call it A. Here is another one, and I call it B. The lamp A is switched on. Then the lamp A
is lit, and the lamp B isn't.

**dialekt:** I don't know what a lamp is. But I know who does. Domain, switch on the first one, please.

**Domain:** Done.

**dialekt:** And is it lit?

**Domain:** It is. The other one is dark.

**Narrator:** So the scenario passes. Nobody wrote a test for it. Those sentences were the test.

*Two things of one kind, The scenarios of every requirement are run*

### Scene 2: Which lamp?

**Writer:** Here is a lamp, A. Here is a lamp, B. The lamp is lit.

**dialekt:** Which one?

**Writer:** The one I just spoke of. Anyone can see that.

**dialekt:** You gave them names. Use one.

**Narrator:** It is a little stiff, and that is the point. Nobody who reads the sentence later has to work out what it was
about.

*A thing can't be pointed at without its name*

### Scene 3: A slip of the pen

**Writer:** The lamp A isn't litt. With two T's.

**Narrator:** Is that true? In a way it is, for no lamp was ever litt. A careless language would nod, and pass.

**dialekt:** I don't know that word. It is on line four. I haven't run anything.

**Writer:** Nothing at all? The other scenarios were fine.

**dialekt:** Nothing at all. First we agree on what it says.

*A word that isn't known, One mistake stops everything*

### Scene 4: Two readings

**Domain:** I have a new sentence for you. A room gets a lamp with a number of watts.

**dialekt:** But I have that one already. A room gets a lamp, and every lamp can have its watts.

**Domain:** You could take the one that fits best.

**dialekt:** Then nobody could tell by reading which one it was. No. Choose other words.

**Narrator:** So the vocabulary is refused, long before anyone is misled by it.

*A pattern overlaps with a longer one*

## What happens to a specification

```mermaid
flowchart LR
  spec["Specification<br/>spec.md or feature"] --> read["Read whole<br/>every step gets its one meaning"]
  words["Vocabulary<br/>of the domain, as text"] --> clash["Checked for clashes"]
  clash --> read
  read -->|a mistake| refused["Refused<br/>nothing runs"]
  read -->|no mistake| run["Run, scenario by scenario"]
  run <-->|calls the function behind each step| domain["Domain<br/>in Go"]
```

The principles behind the language are on [a page of their own](https://claude.ai/artifact/JhokeXpNZM7NXKrKu1QhYM).

## Decisions

1. **The specification stays in OpenSpec's format,** although OpenSpec has no background. A change that holds one fails the
   strict check, and archiving drops it. What the scenarios share is therefore one step, "the lamp vocabulary".
2. **Patterns have a small syntax of their own instead of regular expressions.** Two regular expressions can't be compared
   for a common match in any simple way. These patterns can, so a clash is found in the vocabulary and not in a sentence.
3. **A thing is pointed at by its name only.** "The lamp" could also mean the last lamp, or the last thing if it is a
   lamp. Each needs rules that a reader has to know. The scenarios of all four trial domains could be written with names,
   and a form without a name can be added later without changing what is already written.
4. **A block is always YAML.** It has one type, so it needs no label, and the domain gets data instead of parsing text
   itself. A table is a shorter way to write the same data. The price is a line `|` above plain text. Raw text now and
   YAML later would have changed what a block already written means.
5. **A few tests stay outside dialekt.** In a trial, 35 faults were planted, and dialekt's own specification noticed 32. The
   other three let a failing check pass, or went on after one. Only the tests outside saw those.
