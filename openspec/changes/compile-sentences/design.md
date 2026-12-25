# Design

## Summary

Today, every sentence in our specifications is a thing of its own. Somebody wrote the whole sentence, and somebody wrote the code
behind it. If you want to say almost the same thing, you start over. So what changes? The words become the pieces. One says which pull
request you mean, another says what is true about it, and you put them together. Before anything runs, the whole text is checked. Can
every sentence be understood, and in only one way? If not, nothing runs, and you're told where it went wrong. And what could go
wrong with this? A word can still promise something that its code doesn't do. No check of the text can see that. This is a trial, and
its code is thrown away. What you say yes to is finding out whether a few words are enough.

## Script

**The setting:** a person writes what the factory should do. The compiler reads it before anything happens.

### Scene 1: The words are put together

**Narrator:** The person writes that the last pull request doesn't touch the checks. Nobody has ever written that sentence before.

**Compiler:** I know "the last pull request", and I know what it means not to touch something. The two fit, and there is only one way to read
it. Here are the calls.

**Narrator:** The calls run, and the scenario passes.

*Another way to point at the same thing, A negative that is true*

### Scene 2: The moon is full

**Narrator:** Next, the person writes two scenarios. The last line of the second one says that the moon is full.

**Compiler:** I have no word for that. I'm not running any of it, not even the first scenario.

**Person:** Then I have to say it differently, or ask for a new word.

*A sentence that no word says*

### Scene 3: Nothing to look at

**Narrator:** The person writes that the pull request doesn't touch the checks. But the build failed, and there is no pull request.

**Compiler:** The sentence is fine, so I run it.

**Narrator:** It would be easy to say yes here. A pull request that isn't there touches nothing. But that isn't what the person meant, so the
scenario fails and says that there is no pull request.

*A negative about nothing*
