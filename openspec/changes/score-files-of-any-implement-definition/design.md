## Summary

Once a day we score how much of our merged code the factory would have been allowed to write. For that we look at the list of files that it may
change. But there are two such lists by now, one for Go and one for Rust, and the score knows only the first. So work in our Rust project counts as
out of the factory's reach, even when the factory did it. With this Change every list counts, and a piece of work is within reach when one
list allows all of it. Two lists that each allow half aren't enough, because the factory works with one list at a time. What could go wrong? If any
of the lists is broken, there are no scores at all until it is mended, and the message says which one it is. And the score can jump on the day this
is merged, for past weeks too. Normally a mark tells you when we count in a new way. If you say yes, you say yes to leaving that mark
alone here, since the number rises because the factory may do more.
