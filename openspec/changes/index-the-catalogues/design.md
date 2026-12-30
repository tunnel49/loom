## Summary

Many of our repositories describe themselves: which parts they have, who owns them and what they need from each other. But each description sits in
its own repository, so nobody can ask a question across all of them. This change adds a small command that collects them. It asks GitHub which
public repositories we have, reads each description, and writes everything into one file that a program or an agent can search. The file also says
what is wrong, such as a link that leads nowhere, or a repository without a description. None of that stops the rest. What does stop it is GitHub.
If GitHub refuses even one request, there is no new file at all, because half a file would look like a whole one. So what could go wrong? We
haven't tried the requests to GitHub for real, so the first run by hand may show something to correct. And the file is public, so a private
repository must never get into it. The command only takes repositories that GitHub calls public. For now, somebody has to start it by hand, and
publishing the file comes later. What you say yes to is the form of that file, and the rule that it is written whole or not at all.
