## Summary

Before the factory hands a file on, it locks it, and for that it asks Google for a key. Sometimes Google is away for a moment.
Then we ask again, a little later, and after a minute at most we give up. That works, and it stays exactly as it is. So why
touch it? Because the part that makes the call also decides whether to call again. To test that, we had to give it a toy
clock, and so our tests never tried the real waiting. With this change, the caller only calls and tells what it heard.
Somebody else decides. The toy clock goes, because Go can now make time fly in a test all by itself. So what could go wrong?
While moving the rules, we could lose one, and a short outage would cost a run again. That is why the tests go through every
answer that leads to another call. If you say yes, nothing looks different from the outside, and the rules are in one place.

## Script

Setting: the factory's mail room, where every file is locked before it leaves.

Actors: Narrator; Caller, who phones Google; Clerk, who locks the files; Google, who keeps the master key.

### Scene 1: Nobody picks up

**Clerk:** I have a file to lock. Call Google, please.

**Caller:** Eight seconds, and not a word.

**Narrator:** Until now, the caller would have made up its own mind. Now it only tells what it heard.

**Clerk:** Then I wait a second. Call once more.

**Google:** Here I am. Your key is ready.

*Cloud KMS doesn't answer the first call*

### Scene 2: Google stays away

**Caller:** That was the fifth call. They say they are unavailable.

**Clerk:** Then that's enough. I stop here, and I write down what Google said.

**Narrator:** The file doesn't leave the room. The run fails in under a minute, and its log says why.

*Cloud KMS stays unavailable*

### Scene 3: A clear no

**Google:** You are not allowed to use this key.

**Caller:** They said no, and these were their words.

**Clerk:** A no stays a no. We don't call again.

*Cloud KMS refuses a call*
