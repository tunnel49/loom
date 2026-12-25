## Summary

Every agent in the factory needs a token to reach Claude. Today that token sits with GitHub, as a secret of the whole organization, so any workflow in any of our repositories can ask for it. That is far more doors than we need. Only one job really uses it: the one where the agent runs.

So what changes? That job fetches the token from Google instead, where it is the only one allowed in. It already signs in to Google for other things, so it needs no new key.

What could go wrong? We build the factory with the factory, and if the token can't be read, nothing gets built. That is why there is a switch. While a setting is missing, everything works as today. Once the setting is there, only Google counts. And if Google says no, the job stops and tells us why. It doesn't quietly fall back to the old token, because then we would never notice.

You say yes to two things: that the token leaves GitHub in small steps, and that for a while it is kept in two places. You are also asked to paste it into Google yourself, once, before the switch is turned on.

## Script

**The setting:** the machine where an agent is about to work. The agent isn't there yet.

**The actors:** the job, which prepares the agent's room. Google, which keeps the token. The proxy, which stands at the only door out of the room and shows the token to Claude.

### Scene 1: The token comes from Google

**Narrator:** The job has just started. On its list is a new line, which says where the token is kept.

**Job:** Google, I'm the job that runs the agent. May I have the token for Claude?

**Google:** You're the only one who may. Here it is.

**Job:** GitHub, whatever you write in the log, hide this. Proxy, it's yours now.

**Narrator:** The agent comes in and starts to work. It talks to Claude through the proxy, and never sees the token.

*The token is in Google. The log after the token was read.*

### Scene 2: Google says no

**Narrator:** Another day, the same request. But nobody has pasted a token.

**Job:** Google, may I have the token?

**Google:** There is nothing in there.

**Narrator:** The job has the old token from GitHub in its pocket. Does it use that one?

**Job:** No. If I did, everything would look fine, and nobody would know. I stop here, and I write down exactly what Google said.

**Narrator:** No agent has started, so nothing is lost but a minute.

*Google refuses to give the token.*

### Scene 3: Before the switch

**Narrator:** The new code is there, but the line that says where the token is kept isn't.

**Job:** Nothing on my list about Google. Then I take the token GitHub gave me, as always.

*The setting isn't there yet.*

## Diagram

```mermaid
sequenceDiagram
  participant S as Settings
  participant J as Job
  participant G as Google
  participant P as Proxy
  S->>J: is the token in Google?
  alt yes
    J->>G: the token, please
    alt Google gives it
      G-->>J: the token
      J->>P: the token, hidden in the log
    else Google refuses
      G-->>J: why not
      J->>J: stops, and shows why
    end
  else not set
    J->>P: the token from GitHub, as today
  end
```
