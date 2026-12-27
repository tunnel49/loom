## Summary

We want tests that try what really happens when Google doesn't answer. The factory encrypts every file that it hands from one
job to the next, with a key service of Google's called Cloud K M S. When that service doesn't answer, the factory asks again,
and gives up within a minute. That works, and stays as it is. So why change the code? The part that sends the request also
decides whether to send another. To test it, we gave it a clock that only tests use, so the real waiting was never tested.
With this change, one part only sends the request and says what came back, and another decides what to do. The clock for tests
goes, since Go can now run a test's waiting time in an instant. So what could go wrong? A rule could get lost on the way, and a
short outage would cost a run. The tests therefore try every answer that leads to another request. If you say yes, the factory
does the same as before, and its tests show it.

## Script

Setting: a job encrypts a file before it hands it on.

Actors: Narrator; Request, the part that calls Google's key service; Encryption, the part that encrypts files.

### Scene 1: The first call isn't answered

**Request:** No answer in eight seconds.

**Encryption:** I wait a second and ask again.

**Request:** Here is the key.

**Narrator:** Until now, the first of the two would have decided that by itself.

*Cloud KMS doesn't answer the first call*

### Scene 2: The key service refuses

**Request:** Google says that we aren't allowed to use this key.

**Encryption:** Asking again won't change that. I stop, and the log gets Google's own words.

*Cloud KMS refuses a call*

