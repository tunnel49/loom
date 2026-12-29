## Summary

We have nine principles that we want to get better at, and a score for each of them. What we can't see is where the factory's time goes. Which
principle got a whole day of work, and which got nothing for a week? With this change, the factory says for each piece of its work which
principle it was for. It reads that from the task, or from the nearest piece of planning above the task that says so. And each time the factory finishes
something, it names all nine, so that an empty one shows up as well. So what could go wrong? Nobody has tried whether the factory may read this
from GitHub. If GitHub says no, the work goes on, and a warning says why the principle is missing. If GitHub hides it without a word, the
work would look as if it were for no principle at all, and that is why somebody should look at the first real build. If you say yes, you say yes to
the names that the picture will be built on. The picture itself is made afterwards, by hand.

## Choices

- **Spans of their own, and not a mark on the step's span.** What is sent today then stays as it is. It also keeps two cases apart: a step for no
  principle has a span without a name, and a step whose principle couldn't be read has none of these spans.
- **The nine are sent also when GitHub refuses.** They are known without GitHub, so the graph keeps its nine rows. The price is that a day on which
  GitHub refused shows empty rows, and only the warning on the run page says why.
- **Work for no principle gets a row only when there is some.** The Themes also send a span without length for "no Theme". Nothing asks for that here.
- **GraphQL, and not GitHub's other interface.** It gives the field's name, its value and the issue above in one answer. It also refuses a
  question that has a wrong name in it, so a mistake there shows as a warning.
- **A value that is none of the nine is sent without a position.** Its time is kept, and it stands apart from the nine.
