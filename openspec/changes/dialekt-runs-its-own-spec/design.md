## Summary

Today, our specifications say what the code should do. But most of them can't check it. A person or an agent reads the
text, writes a test, and hopes that the two mean the same. What if the specification were the test? That is what dialekt
is for. It is a small language that runs. It knows nothing about lamps, or trades, or our factory. Each subject brings
its own words, a specification says at the top whose words it uses, and for every word there is a piece of code behind
it. dialekt sees to it that a sentence can only ever mean one thing. And who checks dialekt? It does so itself: its
first specification is its own. So what could go wrong? A language that ignores its own failures would find that
everything is fine. That is why a few ordinary tests stand outside, and look at exactly that. The other danger is size.
This is a larger piece of work than we usually give the factory at once. If you say yes, you approve the language as it
is described here, and the factory builds it from this text.

## Script

Setting: a desk, with a specification on it that nobody has run yet.

Actors: Narrator; Writer, who writes a specification; dialekt, which runs it; Domain, which knows about lamps.

### Scene 1: The first run

**Writer:** I will use the words for lamps. Here is a lamp, and I call it A. Here is another one, and I call it B. A is
switched on. Then A is lit, and B isn't.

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

**Narrator:** It is a little stiff, and that is the point. Nobody who reads the sentence later has to work out what it
was about.

*Nothing but the name points at a thing*

### Scene 3: A slip of the pen

**Writer:** A isn't litt. With two T's.

**Narrator:** Is that true? In a way it is, for no lamp was ever litt. A careless language would nod, and pass.

**dialekt:** I don't know that word. It is on line seven. I haven't run anything.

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

### Scene 5: Two vocabularies at one desk

**Writer:** Today I use the words for lamps, and the words for torches.

**dialekt:** Both of them say that something is switched on. Which one do you mean?

**Writer:** It's a lamp. You can see that from its name.

**dialekt:** I could. But whoever reads the sentence alone couldn't. Take one of them, or ask for another wording.

**Writer:** And my colleague, who only uses lamps?

**dialekt:** Won't notice a thing.

*Two vocabularies with the same sentence*

### Scene 6: The lamp that is gone

**Writer:** A isn't lit.

**dialekt:** Domain, is it lit?

**Domain:** I can't find it. Somebody lost it.

**Writer:** Then it surely isn't lit. Let it pass.

**dialekt:** That was no answer. Nobody has seen that lamp dark. The scenario stops here, and it says why.

*A check that can't be answered*

## What happens to a specification

```mermaid
flowchart LR
  spec["Specification<br/>spec.md or feature"] --> read["Read whole<br/>every step gets its one meaning"]
  words["Vocabularies<br/>that it lists, as text"] --> clash["Checked for clashes<br/>with each other"]
  clash --> read
  read -->|a mistake| refused["Refused<br/>nothing runs"]
  read -->|no mistake| run["Run, scenario by scenario"]
  run <-->|calls the function behind each step| domain["Domain<br/>in Go"]
```

The principles behind the language are on [a page of their own](https://claude.ai/artifact/JhokeXpNZM7NXKrKu1QhYM).

## Decisions

1. **The specification stays in OpenSpec's format,** although OpenSpec has no background. A change that holds one fails
   the strict check, and archiving drops it. The scenarios therefore repeat what they share. The list of vocabularies
   stands under the Purpose, the one free text that archiving keeps.
2. **Patterns have a small syntax of their own instead of regular expressions.** Two regular expressions can't be
   compared for a common match in any simple way. These patterns can, so a clash is found in the vocabulary and not in a
   sentence.
3. **A thing is pointed at by its name only,** without its kind. The price is that two kinds can't have a clause in the
   same words, even where the name would tell them apart: whoever reads the clause alone couldn't tell. "The lamp" could
   also mean the last lamp, or the last thing if it is a lamp. Each needs rules that a reader has to know. The scenarios
   of all four trial domains could be written with names, and a form without a name can be added later without changing
   what is already written.
4. **dialekt has values, but no relation between them.** The types are YAML's. A scenario that needs more than those
   describes details instead of behaviour. "Equals" is a word of a vocabulary, and so is every later relation. The price
   is one more line in most lists. In return, "greater than" can be added without touching dialekt.
5. **A specification lists its vocabularies, and clashes count only among those.** Otherwise every new vocabulary in a
   repository could break specifications that have nothing to do with it. The price is that the same sentence can mean
   something else in another file, so the list stands at the top.
6. **The list names the version of the language, and `go.mod` pins the release.** The version says what a specification
   is written against. The pin makes sure that nothing changes until someone changes it, so even an alpha is safe to
   use.
7. **An error is never an answer, and neither are two types.** With only yes and no, "isn't lit" would pass when the
   lamp couldn't be read, and "doesn't equal" when a number was compared with a text. Types are known from the text
   alone, so nearly all of those are refused before anything runs. `<number>` is wider than YAML's types, so that nobody
   has to write the same pattern four times for whole numbers and decimals.
8. **A few tests stay outside dialekt.** In a trial, 71 faults were planted, and dialekt's own specification noticed 67.
   Three of the others let a failing check pass, or went on after one, and the fourth gave a function another type than
   its pattern names. Only the tests outside saw those.
