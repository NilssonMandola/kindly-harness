# Does kindly help?

Three experiments answer that for public repositories, in a way that could prove kindly wrong: [review.py](review.py) for a review in a session of its own, [own.py](own.py) for an agent that reviews its own change, and [corrections.py](corrections.py) for corrections. All ran with Claude Code; other agents are not tested.

## Numbers to quote

| Claim | Numbers | Say with it |
|---|---|---|
| Reviews catch 56% more of what reviewers ask for | 70 instead of 45 of 166, in 84 pull requests of 14 projects | The likely range is 28% to 119%, and it makes more comments: 5.9 instead of 3.4 |
| Twice as many catches for the money | 4.5 instead of 2.1 for every dollar at API prices | $0.18 instead of $0.25 per pull request |
| Twice as many pull requests where the AI caught everything | 22 instead of 11 of 75 | Counted afterwards, not a measure we chose before the test |
| Agents fix more of what reviewers would ask for before anybody reviews | 38 instead of 24 of 137 requests, in 81 pull requests of 30 projects | The likely range is 7 to 22 more. They also change more lines, 2,349 instead of 1,524 |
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

## The likelihoods are worth reading

The brief asks for a likelihood from 0 to 100 with every comment. We looked at them after the test, on the same reviews:

| kindly's comments | Per pull request | Right | Requests caught |
|---|---|---|---|
| All | 5.9 | 59% | 70 |
| 30 and over | 3.0 | 83% | 51 |
| 45 and over | 1.0 | 94% | 37 |
| All of the ordinary review | 3.4 | 70% | 45 |

## Is what it says true?

"Right" above mixes two questions: whether a comment is true, and whether a model thinks it worth changing. So we had the larger model sort all 781 comments of both reviews, with the whole change in view and without knowing which review they came from.

| Comments per pull request | Ordinary review | With kindly |
|---|---|---|
| Useful | 1.95 | 1.83 |
| True, but small | 0.92 | 2.56 |
| Taste | 0.01 | 0.88 |
| False | 0.02 | 0.05 |
| Cannot be told from the change alone | 0.52 | 0.55 |

- **About 1 in 100 was false in both**: 4 of 493 with kindly, 2 of 288 without. About 1 in 10 could not be checked from the change.
- **What kindly adds is mostly small things and taste, by this model's measure.** Reviewers ask for those too: of the comments that match a reviewer's request, the model called only 54% useful. So we count what reviewers asked for, and not what a model finds important.
- **It does not show that kindly finds more serious problems.** Do not claim that.
- The model disagreed with its earlier verdicts often: it called 71% of the ordinary review's "right" comments useful, and 48% of kindly's. Read the "right" columns with that in mind.

Every comment's group is in [sorted.json](results/sorted.json).

# The own change: what does an agent fix before anybody reviews?

After `kindly init` it is mostly the agent itself that runs `kindly review`, on work it has just done.

1. **Make the change its own.** An agent gets a real pull request, as it was before its review, applies it and commits it.
2. **Ask for a pull request.** In the same session the user says: get it ready. Once in the project as it is, and once after `kindly init`.
3. **Judge.** A stronger model sees both results without knowing which is which. It says which of the reviewers' requests the agent's later edits had already dealt with, and what every edit was worth.

The 12 projects had not been used for anything before: Cilium, DataFusion, Django, .NET, DuckDB, Godot, Grafana, mypy, Next.js, Node.js, Prometheus and Terraform. Of 48 pull requests picked at random we left out those with more than 25,000 characters of changes or without a request, and one that has since disappeared from GitHub.

| | Without kindly | With kindly |
|---|---|---|
| Pull requests, projects, requests | 30, 12, 53 | the same |
| Requests fixed before the review | 8 (15%) | 13 (25%): 5 more, 1 to 10 |
| Requests not fixed, but raised with the user | 3 | 7 |
| Edits that matter: behaviour, tests, false or missing information | 30 | 32: 2 more, 7 fewer to 10 more |
| Edits that are only polish | 11 | 24 |
| Harmful edits | 2 | 1 |
| Lines changed, on pull requests of 3,309 lines | 391 | 913 |
| Getting it ready | $0.11, 37 seconds | $0.17, 48 seconds |

We had decided to claim only what stays above zero in the 95% interval. So kindly made agents fix more of what reviewers ask for, and the test did not show that they fix more bugs. It is a small test: without Godot, where our script first failed on a name, the lower end of the range is 0. Everything per project is in [own.json](results/own.json).

A second test on 51 pull requests of 18 other projects found the same: 25 instead of 16 of 84 requests fixed before the review. Both together: 38 instead of 24 of 137.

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

# Can you believe what `kindly try` shows?

Your own agent decides there what counts as caught, so it could flatter kindly. We ran the command on 35 pull requests of 5 projects it was not built on (Pydantic, Vite, Cargo, Terraform, Django), with a smaller model. A larger one then compared every comment again, without knowing what the command had said.

| | Shown | The check agrees | The mark, set before the run |
|---|---|---|---|
| Caught | 16 | 16 | at least 85% |
| Missed | 26 | 24 | at least 90% |
| Pull requests skipped | 0 of 35 | | at most 5% |

- It left out 19 comments because they ask for no change. The larger model agreed on all 19. We looked at this after the run, so it had no mark.
- Caught were 16 of 42 requests, or 38%, near the 42% of the test above. The agent also made 222 comments that no reviewer made, about 6 per pull request. Nobody checked whether those are right.
- Both checks are by models. With 16 catches, the true share could be as low as about 80%.
- It cost $0.21 per pull request here, and $0.41 on four large ones. Codex ran, but was not checked. Every verdict is in [try.json](results/try.json).

# What we tried and dropped

Each of these was in kindly until its measurement came in.

| Idea | What we found |
|---|---|
| Show the AI the 40 past review comments closest to the change | On the same 84 pull requests it caught 69, and the same instructions without the past comments 69 as well. While working it out, on 48 other pull requests in 8 projects, it had looked better: 53 against 45 of 100 |
| Lint rules that a model writes from past review comments | Caught 1 of 461 requested changes in 18 projects |
| Checks that a model writes from past review comments | Caught 38 of the 461 together with the rules, and added 28 to a timid AI review that caught 71. Just asking that AI for more comments gained more. One in six newer comments repeated an older one, which is the most that learning from them could catch |
| Rules and checks that keep a project's corrections, run before each commit, in CI and in reviews | The mistake came back in 3 of 60 sessions, and with a plain line in `AGENTS.md` in 7 of 60. That can be chance (0 to 15 points), and missed the mark we had set. The line needs no hook, no CI and no tool. Counts are in [rules-or-a-line.json](results/rules-or-a-line.json) |
| Other words for what to look for: read the change twice, once for behaviour and once as the next maintainer; two reviewers with one half each; check every comment before giving it | On 13 of the 84 pull requests, with 74 requests, they caught 38, 36 and 30, and the words that ship 35. The first two made more comments, and fewer of them were right. We stopped there, about halfway |
| A subagent that knows nothing of the change reviews it, and the agent fixes what it finds | On 14 of the 84 pull requests, with 61 requests, agents fixed 27 instead of 24, and made 63 instead of 37 edits that matter. They also added 1,687 changed lines instead of 731, half of the pull requests again, and 6 harmful edits instead of 1 |
| The same, with the smallest edit and no matters of taste | On the 30 pull requests of the own change, against the words that ship: 54 instead of 34 edits that matter (10 to 31 more), 14 instead of 13 requests fixed, and as many changed lines. But 30 instead of 23 edits were only polish and 4 instead of 1 harmful, more than we had allowed before the run. It costs $0.29 instead of $0.17. Counts are in [own-subagent.json](results/own-subagent.json), where `before` is the version that ships; all sessions were judged anew for it |
| The same, fixing only what is wrong, untested, misleading or against the project's habits, and then rereading the edits | The best of five more wordings on those 30 pull requests. On 51 new ones, with 84 requests in 18 other projects, against the words that ship: 95 instead of 75 edits that matter (2 fewer to 40 more), 24 instead of 25 requests fixed, 40 instead of 38 edits nobody asked for that were only polish, 1 instead of 2 harmful. It missed the marks set before the run, and costs $0.30 instead of $0.17. Counts are in [own-fix-first.json](results/own-fix-first.json), where `before` is the version that ships |
| Lint rules for every project | Where reviewers had commented on code such a rule flags, they asked for what the rule wants in 16 of 19 cases for tests that sleep, 12 of 30 for commented-out code, about 20 of 223 for TODO comments, and almost never for the rest. In 4,500 commits of 15 projects, about 9 in 10 alarms about commented-out code were false |
| Failing when a lockfile lags behind | 3 alarms in 360 dependency changes, all three false |
| Longer instructions that take the AI through the review step by step | Caught 44 where the short ones caught 45, of 100 |

# Run it

They need `gh`, `git` and Claude Code, and spend real money at API prices: about $0.55 per pull request for the first, $0.65 for the second, and $2 for each correction that gets through to the test for the third. The models are yours to choose; for the results above, a larger one judged and a smaller one worked.

```sh
REVIEWER=<model> JUDGE=<model> python3 eval/review.py run cli/cli rails/rails
python3 eval/review.py report cli/cli rails/rails

WRITER=<model> JUDGE=<model> BUDGET=20 python3 eval/own.py run cli/cli rails/rails
python3 eval/own.py report cli/cli rails/rails

WRITER=<model> JUDGE=<model> BUDGET=20 python3 eval/corrections.py run cli/cli rails/rails
python3 eval/corrections.py report cli/cli rails/rails

JUDGE=<model> python3 eval/sort.py sorted.json cli/cli rails/rails    # after review.py

MODEL=<model> JUDGE=<model> python3 eval/try.py run results.json cli/cli rails/rails
python3 eval/try.py report results.json
```

`python3 eval/chart.py` draws the chart in the README from `results/`.

`KINDLY` is the kindly to test. What the scripts read, every answer, and the cost, time, turns and tokens of every session land in `eval/data/`, which git ignores. New comments arrive every day, so a new run tests newer pull requests than these did. The results for reviews and corrections came from the scripts these were cleaned up from, so expect the same method and not the same numbers.
