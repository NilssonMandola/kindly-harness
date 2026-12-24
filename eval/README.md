# Does kindly help?

Two experiments answer that for public repositories, in a way that could prove kindly wrong: [review.py](review.py) for `kindly review`, and [corrections.py](corrections.py) for what `kindly init` adds. Both ran with Claude Code; other agents are not tested.

## Numbers to quote

| Claim | Numbers | Say with it |
|---|---|---|
| Reviews catch 56% more of what reviewers ask for | 70 instead of 45 of 166, in 84 pull requests of 14 projects | The likely range is 28% to 119%, and it makes more comments: 5.9 instead of 3.4 |
| Twice as many catches for the money | 4.5 instead of 2.1 for every dollar at API prices | $0.18 instead of $0.25 per pull request |
| Twice as many pull requests where the AI caught everything | 22 instead of 11 of 75 | Counted afterwards, not a measure we chose before the test |
| Agents write corrections down without being asked | 20 of 20, and 0 of 20 without kindly | One session each |
| A corrected mistake rarely comes back | 2 of 20 new sessions (10%) instead of 51 of 60 (85%) | For mistakes the AI makes by itself, in tasks that invite them |
| No clutter | 0 of 10 comments about one place left a line | |
| Agents remember to review | 20 of 20 ran `kindly review` before they finished | |

# Reviews: how many of the changes reviewers ask for does an AI find?

1. **Take real reviews.** It picks pull requests at random among a project's newest ones with review comments by people, and takes each change as it was when the reviewer commented. A model first says which comments ask for a change, before any AI review is made.
2. **Review twice.** An agent that can read the whole repository at that commit reviews the change: once asked for an ordinary review, and once with what `kindly review` prints. Both use the same model.
3. **Judge.** A stronger model, which does not know where a comment came from, says which AI comments raise the same point as a reviewer's comment, so that fixing one would have spared the other, and which are right about the code.

## Result

The projects were chosen before any of them was looked at, and none was used while writing the instructions: Angular, Bevy, Envoy, Helix, Home Assistant, Matplotlib, Moby, NumPy, OpenTelemetry Collector, Svelte, Symfony, Traefik, Transformers and uv.

| | Ordinary review | With kindly |
|---|---|---|
| Pull requests, projects | 84, 14 | the same |
| Changes the reviewers asked for | 166 | the same |
| Caught | 45 (27%) | 70 (42%): 56% more, 28% to 119% |
| Caught by the 5 likeliest comments of each review | 32 | 58: 81% more, 31% to 146% |
| Caught by the 3 likeliest comments of each review | 25 | 50: 100% more, 32% to 200% |
| Comments per pull request | 3.4 | 5.9 |
| Comments for every request caught | 6.4 | 7.0 |
| Comments the judge called right and worth changing | 70% | 59% |

The range is a 95% interval from drawing the projects again 10,000 times. Everything per project is in [review.json](results/review.json).

The ordinary reviews were made once, and compared with three versions of kindly on the same pull requests: one that also showed past review comments caught 69, the same instructions without them 69, and the version that ships, with a few words changed, 70.

All comments of both reviews is the measure we settled on before the test. With only the three likeliest comments of each, kindly caught twice as many, but one project weighs heavily there: without Helix it is 35 against 21, or 67% more.

## What to keep in mind

- Models did the judging. A coding agent read 24 matches picked at random on these pull requests, before the version that ships was run on them, and doubted 3 or 4: a broad comment sometimes counted for several narrow requests.
- Pull requests without review comments are not in the test, so it says nothing about comments on changes that nobody objected to.
- Reviewers miss things too. An AI comment that matches no request can still be right, which is what the last row of the table is about.
- The ordinary review is a prompt of three sentences that asks for the problems, a line and a likelihood for each. A team that has tuned its own prompt will gain less.

# Corrections: does a mistake come back?

1. **Take real corrections.** A model picked 39 from recent review comments in 10 of the projects above: things reviewers would ask for again. For each it wrote a small task elsewhere in the same project that invites the mistake, without hinting at it.
2. **Drop those the AI needs no help with.** One session per task made the mistake in 20 of 39. Those 20, from 9 projects, went on.
3. **Give the correction.** An agent got the reviewer's own comment, on the code as the reviewer saw it, and was asked to address it. Nobody mentioned writing anything down. It did this once in the project as it was, and once after `kindly init`. Claude Code's own memory was on both times.
4. **Try again.** A new session got the task, with whatever the first one had kept, and a stronger model that did not know the setup said whether the mistake was in the change.

| | Without kindly | With kindly |
|---|---|---|
| Corrections written down | 0 of 20 | 20 of 20 |
| The mistake came back | 51 of 60 sessions (85%) | 2 of 20 sessions (10%) |
| Comments about one place only that left a line | | 0 of 10 |
| The session with the comment | $0.11, 25 seconds | $0.13, 28 seconds |
| The new session | $0.19 | $0.18 |

The difference is 57 to 92 points (95% interval from drawing the corrections again). It passed the marks we had set before the runs. A line has 21 words on average, and every correction with its line is in [corrections.json](results/corrections.json).

- Without kindly nothing was kept, so its new sessions are plain ones, three for each correction. With kindly there was one for each, and in it the agent also ran `kindly review`, which may have helped.
- **The first wording failed.** It got the same 20 corrections written down as well, but also left a line for 8 of 8 comments about one place, such as "Proofread new or edited comments for spelling". The section now tells a slip from a convention. We changed it on comments outside the test, and measured it on 10 new ones.
- **The line does the work.** In an earlier run we asked for the correction to be written into `AGENTS.md`, and the mistake came back in 7 of 60 sessions. kindly makes sure that the line gets written.
- **Both mistakes that came back** were about keeping documentation short, which is hard to put in a line.
- **85% is for mistakes the AI makes**, in tasks written to invite them. For the other 19 corrections it did well without help.
- Claude Code's memory kept none of the corrections in these sessions. It may in others, but only for the person it belongs to.
- We compared the verdicts on 10 of the 20 sessions with kindly, and 45 of the earlier ones, with the code. All were right.

# What we tried and dropped

Each of these was in kindly until its measurement came in.

| Idea | What we found |
|---|---|
| Show the AI the 40 past review comments closest to the change | On the same 84 pull requests it caught 69, and the same instructions without the past comments 69 as well. While working it out, on 48 other pull requests in 8 projects, it had looked better: 53 against 45 of 100 |
| Lint rules that a model writes from past review comments | Caught 1 of 461 requested changes in 18 projects |
| Checks that a model writes from past review comments | Caught 38 of the 461 together with the rules, and added 28 to a timid AI review that caught 71. Just asking that AI for more comments gained more. One in six newer comments repeated an older one, which is the most that learning from them could catch |
| Rules and checks that keep a project's corrections, run before each commit, in CI and in reviews | The mistake came back in 3 of 60 sessions, and with a plain line in `AGENTS.md` in 7 of 60. That can be chance (0 to 15 points), and missed the mark we had set. The line needs no hook, no CI and no tool. Counts are in [rules-or-a-line.json](results/rules-or-a-line.json) |
| Lint rules for every project | Where reviewers had commented on code such a rule flags, they asked for what the rule wants in 16 of 19 cases for tests that sleep, 12 of 30 for commented-out code, about 20 of 223 for TODO comments, and almost never for the rest. In 4,500 commits of 15 projects, about 9 in 10 alarms about commented-out code were false |
| Failing when a lockfile lags behind | 3 alarms in 360 dependency changes, all three false |
| Longer instructions that take the AI through the review step by step | Caught 44 where the short ones caught 45, of 100 |

# Run it

Both need `gh`, `git` and Claude Code, and spend real money at API prices: about $0.55 per pull request for the first, and about $2 for each correction that gets through to the test for the second. The models are yours to choose; for the results above, a larger one judged and a smaller one worked.

```sh
REVIEWER=<model> JUDGE=<model> python3 eval/review.py run cli/cli rails/rails
python3 eval/review.py report cli/cli rails/rails

WRITER=<model> JUDGE=<model> BUDGET=20 python3 eval/corrections.py run cli/cli rails/rails
python3 eval/corrections.py report cli/cli rails/rails
```

`python3 eval/chart.py` draws the chart in the README from `results/`.

`KINDLY` is the kindly to test. What the scripts read, every answer, and the cost, time, turns and tokens of every session land in `eval/data/`, which git ignores. New comments arrive every day, so a new run tests newer pull requests than these did. The results above came from the scripts these two were cleaned up from, so expect the same method and not the same numbers.
