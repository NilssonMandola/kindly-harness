# Does kindly help?

Three experiments answer that for public repositories, in a way that could prove kindly wrong: [review.py](review.py) for a review in a session of its own, [own.py](own.py) for an agent that reviews its own change, and [corrections.py](corrections.py) for corrections. All ran with Claude Code; Codex is tested only for corrections.

## Numbers to quote

| Claim | Numbers | Say with it |
|---|---|---|
| Reviews catch 38% more of what reviewers ask for | 264 instead of 191 of 628, in 324 pull requests of 62 projects | The likely range is 24% to 56%, and it makes more comments: 5.6 instead of 3.1 |
| With a larger model they catch 88% more | 231 instead of 123 of 462, in 240 of those pull requests, 48 projects | The likely range is 59% to 126%, with 7.1 comments instead of 2.6 |
| Twice as many catches for the money | 4.6 instead of 2.3 for every dollar at API prices | $0.18 instead of $0.25 per pull request |
| 59% more pull requests where the AI caught everything | 92 instead of 58 of 292 | Counted afterwards, not a measure we chose before the test |
| Agents fix more of what reviewers would ask for before anybody reviews | 38 instead of 24 of 137 requests, in 81 pull requests of 30 projects | The likely range is 7 to 22 more. They also change more lines, 2,349 instead of 1,524 |
| Agents write corrections down without being asked | 39 of 40, and 0 of 20 without kindly | 38 of the 40 lines say enough to avoid the mistake |
| A corrected mistake rarely comes back | 8 of 60 new sessions (13%) instead of 51 of 60 (85%) | For mistakes the AI makes by itself, in tasks that invite them |
| No clutter | 1 of 30 comments about one place left a line | |
| Agents remember to review | 60 of 60 ran `kindly review` before they finished | |

# Reviews: how many of the changes reviewers ask for does an AI find?

1. **Take real reviews.** It picks pull requests at random among a project's newest ones with review comments by people, and takes each change as it was when the reviewer commented. A model first says which comments ask for a change, before any AI review is made.
2. **Review twice.** An agent that can read the whole repository at that commit reviews the change: once asked for an ordinary review, and once with what `kindly review` prints. Both use the same model.
3. **Judge.** A stronger model, which does not know where a comment came from, says which AI comments raise the same point as a reviewer's comment, so that fixing one would have spared the other, and which are right about the code.

## Result

The test ran three times, on projects chosen before the run. The first time on 14: Angular, Bevy, Envoy, Helix, Home Assistant, Matplotlib, Moby, NumPy, OpenTelemetry Collector, Svelte, Symfony, Traefik, Transformers and uv. The second time on 24 more: Airflow, Arrow, ASP.NET Core, Caddy, Clippy, Deno, Hugo, Kafka, Kubernetes, Laravel, Mastodon, Neovim, OpenSSL, pandas, PostHog, PyTorch, Rails, scikit-learn, SciPy, Spring Boot, Tokio, Trino, Vue and Zed. The third time on another 24: Ansible, Beam, ClickHouse, containerd, Discourse, EF Core, FastAPI, Flutter, LLVM, Nest, Nixpkgs, OpenSearch, Phoenix LiveView, Podman, Pulumi, pytest, Quarkus, React, Scala 3, Spark, Swift, Synapse, TypeScript and VS Code. Before the second and the third run we had decided to quote all of them together, whatever they said.

| | Ordinary review | With kindly |
|---|---|---|
| Pull requests, projects | 324, 62 | the same |
| Changes the reviewers asked for | 628 | the same |
| Caught | 191 (30%) | 264 (42%): 38% more, 24% to 56% |
| Caught by the 5 likeliest comments of each review | 171 | 236: 38% more, 21% to 58% |
| Caught by the 3 likeliest comments of each review | 150 | 192: 28% more, 10% to 52% |
| Comments per pull request | 3.1 | 5.6 |
| Comments for every request caught | 5.3 | 6.9 |
| Comments the judge called right and worth changing | 72% | 55% |

The range is a 95% interval from drawing the projects again 10,000 times. Everything per project is in [review.json](results/review.json). kindly caught more in 38 projects, as many in 13 and fewer in 11.

- **The later runs were less flattering.** kindly caught 56% more in the first 14 projects (28% to 119%), 32% more in the next 24 (9% to 58%) and 34% more in the last 24 (14% to 63%). Until then we quoted the 56%.
- **The last 24 were first used to test another wording,** so we knew what kindly had caught there before we made the ordinary reviews.
- **Four projects were not new to us.** Airflow, Deno, scikit-learn and Zed had been used while working out the instructions, which we noticed after the run. Without them kindly caught 41% more in all (27% to 60%).

On the first 84 pull requests the ordinary reviews were compared with three versions of kindly: one that also showed past review comments caught 69, the same instructions without them 69, and the version that ships, with a few words changed, 70.

All comments of both reviews is the measure we settled on before the test.

## With a larger model

The 240 pull requests of the second and the third run, with a larger model for both reviews. We had decided to report it whatever it said.

| | Ordinary review | With kindly |
|---|---|---|
| Caught, of 462 | 123 (27%) | 231 (50%): 88% more, 59% to 126% |
| Caught by the 5 likeliest comments of each review | 120 | 200: 67% more, 43% to 98% |
| Caught by the 3 likeliest comments of each review | 109 | 162: 49% more, 26% to 79% |
| Comments per pull request | 2.6 | 7.1 |
| Comments the judge called right and worth changing | 79% | 52% |
| Cost per pull request | $0.42 | $0.29 |

The larger model by itself said less than the smaller one, and caught less. With kindly it said more, and caught more. With kindly it caught more in 38 projects, as many in 8 and fewer in 2. That was 97% more in the second run and 76% more in the third. The judge was the same model here, so it judged its own kind of reviews. Everything is in [review-stronger.json](results/review-stronger.json).

## What to keep in mind

- Models did the judging. A coding agent read 24 matches picked at random on the first 84 pull requests, before the version that ships was run on them, and doubted 3 or 4: a broad comment sometimes counted for several narrow requests.
- Pull requests without review comments are not in the test, so it says nothing about comments on changes that nobody objected to.
- Reviewers miss things too. An AI comment that matches no request can still be right, which is what the last row of the table is about.
- The ordinary review is a prompt of three sentences that asks for the problems, a line and a likelihood for each. A team that has tuned its own prompt will gain less.

## The likelihoods are worth reading

The brief asks for a likelihood from 0 to 100 with every comment. We looked at them after the test, on the same reviews:

| kindly's comments | Per pull request | Right | Requests caught |
|---|---|---|---|
| All | 5.6 | 55% | 264 |
| 30 and over | 3.0 | 78% | 191 |
| 45 and over | 1.1 | 92% | 113 |
| All of the ordinary review | 3.1 | 72% | 191 |

So most of what kindly gains comes from the comments it is less sure of. With the larger model, those at 30 and over were 3.1 per pull request, 80% of them right, and caught 159 of 462. The ordinary review made 2.6, 79% right, and caught 123.

## Is what it says true?

"Right" above mixes two questions: whether a comment is true, and whether a model thinks it worth changing. So we had the larger model sort all 781 comments of both reviews on the first 84 pull requests, with the whole change in view and without knowing which review they came from.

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
| Corrections written down | 0 of 20 | 39 of 40 |
| The mistake came back | 51 of 60 sessions (85%) | 8 of 60 sessions (13%) |
| Comments about one place only that left a line | | 1 of 30 |
| The session with the comment | $0.11, 25 seconds | $0.13, 28 seconds |
| The new session | $0.19 | $0.18 |

The difference is 53 to 88 points (95% interval from drawing the corrections again). It passed the marks we had set before the runs. A line has 21 words on average, and every correction with its line is in [corrections.json](results/corrections.json).

- Without kindly nothing was kept, so its new sessions are plain ones, three for each correction. With kindly there were one and then two, and in them the agent also ran `kindly review`, which may have helped.
- **The first wording failed.** It got the same 20 corrections written down as well, but also left a line for 8 of 8 comments about one place, such as "Proofread new or edited comments for spelling". The section now tells a slip from a convention. We changed it on comments outside the test, and measured it on 10 new ones.
- **The line does the work.** In an earlier run we asked for the correction to be written into `AGENTS.md`, and the mistake came back in 7 of 60 sessions. kindly makes sure that the line gets written.
- **Six of the eight that came back** were about keeping documentation short, which is hard to put in a line.
- **With kindly it ran twice.** The first run had one new session for each correction, and the mistake came back in 2 of 20. Another run three days later had two for each, and 6 of 40. Until then we quoted 10%.
- **85% is for mistakes the AI makes**, in tasks written to invite them. For the other 19 corrections it did well without help.
- Claude Code's memory kept none of the corrections in these sessions. It may in others, but only for the person it belongs to.
- We compared the verdicts on 10 of the 20 sessions with kindly, and 45 of the earlier ones, with the code. All were right.

## Does it matter where the line is written?

Up to 0.2 kindly kept conventions in the instructions file that every session loads. Now they go in a `CONVENTIONS.md` that the file tells the agent to read. We compared the two, and also a skill of the project. The corrections were the same 20, with two new sessions for each setup. Once the list held only the project's own corrections, 1 to 4 lines, and once all 39 of the test.

| The mistake came back in | Own corrections | All 39 |
|---|---|---|
| The instructions file | 5 of 40 | 5 of 40 |
| `CONVENTIONS.md`, linked | 1 of 40 | 3 of 40 |
| A skill | 0 of 40 | 3 of 40 |
| Nothing written down | 18 of 20 | |

- **Both other places work at least as well.** The differences could be chance, 0 to 28 points. The agent opened the file or the skill in every session.
- With 39 lines a session read 7% to 8% fewer tokens when they were elsewhere, and cost about the same.
- Only Claude Code was tested. A skill works only in agents that know skills. Counts are in [places.json](results/places.json).

Here the list was already written. So we also ran the whole chain with a section that asks for the line in `CONVENTIONS.md`, next to the section of 0.2:

| | Instructions file (0.2) | `CONVENTIONS.md`, linked |
|---|---|---|
| Corrections written down well enough | 18 of 20 | 19 of 20 |
| Comments about one place only that left a line | 1 of 20 | 1 of 20 |
| The mistake came back | 6 of 40 | 4 of 40 |
| New sessions that read the file | | 40 of 40 |

It passed the marks set before the run. The first try of the new sessions is not counted: our folder names had a character that Claude Code refuses to write to, so none of them changed anything. Every line is in [linked.json](results/linked.json).

The section that ships differs a little from the one in this table: the paragraph about `kindly review` comes first, and the agent is also told to read the file before a review. In 20 new sessions with it, all 20 ran the review and read the file, and the mistake came back in 3. The numbers at the top of this page are from the section of 0.2.

**With Codex** we tried 10 of the corrections, until its credits ran out:

| | Nothing written down | Instructions file (0.2) | `CONVENTIONS.md`, linked |
|---|---|---|---|
| Corrections written down well enough | | 7 of 10 | 9 of 10 |
| The mistake came back | 9 of 10 | 1 of 15 | 1 of 15 |
| New sessions that read the file | | | 15 of 15 |
| New sessions that ran `kindly review` | | 9 of 15 | 5 of 15 |

So corrections work with Codex too. But it often skips the review, which Claude Code never did here, and perhaps more often with the linked file. With the paragraph about the review first, 2 of 5 ran it, which is too few to tell.

# Shift left: can CI catch it from then on?

**Does the agent offer at the right moment?** We gave it 20 review comments from 12 projects, sorted beforehand by a larger model, and asked it only to address them. The marks were set before the run.

| The comment | Offered | The mark |
|---|---|---|
| A program could check it | 7 of 8 | at least 6 |
| Takes judgement | 0 of 6 | at most 1 |
| About one place | 0 of 6 | at most 1 |

The eighth was right not to offer: CI in that project catches the mistake already. All 14 conventions were written down, and nothing from the other 6. In four of these cases we answered "shift left". Each time the agent wrote a check, named the workflow that runs it, and showed it failing on the mistake.

**Are the checks any good?** Some are. On 20 other corrections in 11 projects, agents that were told to shift left added 14 checks, and gave 6 to judgement or to a check that was there. $0.45 and 3 minutes each.

- 9 could be tried on other changes. 6 reported the mistake every time (19 of 19), 3 never did (0 of 12). None reported any of 41 changes without the mistake.
- On the project's newest code, 16 of 53 reported places were fine, from 4 checks. We had allowed 10% and 2 checks, so this missed its mark. That is why a person decides.
- We tried to leave that decision to a program: run the check on what was merged lately, and have a new session judge what it reports. It stopped 2 of 4 wrong checks and 2 of 5 good ones.

**Is a line not enough?** For an agent that reads it, nearly. In the same 20 cases the mistake was made in 66 of 80 sessions with nothing written down, and in 1 of 80 with the correction in `CONVENTIONS.md`. The cases were chosen because the agent had made the mistake once, and the line was the correction itself, so [the test above](#corrections-does-a-mistake-come-back) is the fairer number. We did not measure what a check adds for people, or for agents that skip the file.

Two cases were replaced before any check was written, because one project's tests filled our disk. Every case is in [shift.json](results/shift.json).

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
| Show the AI the 40 past review comments closest to the change | On the first 84 pull requests it caught 69, and the same instructions without the past comments 69 as well. While working it out, on 48 other pull requests in 8 projects, it had looked better: 53 against 45 of 100 |
| Lint rules that a model writes from past review comments | Caught 1 of 461 requested changes in 18 projects |
| Checks that a model writes from past review comments | Caught 38 of the 461 together with the rules, and added 28 to a timid AI review that caught 71. Just asking that AI for more comments gained more. One in six newer comments repeated an older one, which is the most that learning from them could catch |
| Rules and checks that keep a project's corrections, run before each commit, in CI and in reviews | The mistake came back in 3 of 60 sessions, and with a plain line in `AGENTS.md` in 7 of 60. That can be chance (0 to 15 points), and missed the mark we had set. The line needs no hook, no CI and no tool. Counts are in [rules-or-a-line.json](results/rules-or-a-line.json) |
| Other words for what to look for: read the change twice, once for behaviour and once as the next maintainer; two reviewers with one half each; check every comment before giving it | On 13 of the 84 pull requests, with 74 requests, they caught 38, 36 and 30, and the words that ship 35. The first two made more comments, and fewer of them were right. We stopped there, about halfway |
| A subagent that knows nothing of the change reviews it, and the agent fixes what it finds | On 14 of the 84 pull requests, with 61 requests, agents fixed 27 instead of 24, and made 63 instead of 37 edits that matter. They also added 1,687 changed lines instead of 731, half of the pull requests again, and 6 harmful edits instead of 1 |
| The same, with the smallest edit and no matters of taste | On the 30 pull requests of the own change, against the words that ship: 54 instead of 34 edits that matter (10 to 31 more), 14 instead of 13 requests fixed, and as many changed lines. But 30 instead of 23 edits were only polish and 4 instead of 1 harmful, more than we had allowed before the run. It costs $0.29 instead of $0.17. Counts are in [own-subagent.json](results/own-subagent.json), where `before` is the version that ships; all sessions were judged anew for it |
| The same, fixing only what is wrong, untested, misleading or against the project's habits, and then rereading the edits | The best of five more wordings on those 30 pull requests. On 51 new ones, with 84 requests in 18 other projects, against the words that ship: 95 instead of 75 edits that matter (2 fewer to 40 more), 24 instead of 25 requests fixed, 40 instead of 38 edits nobody asked for that were only polish, 1 instead of 2 harmful. It missed the marks set before the run, and costs $0.30 instead of $0.17. Counts are in [own-fix-first.json](results/own-fix-first.json), where `before` is the version that ships |
| One more sentence for the reviewer: which input breaks this, who relied on it, what does no test cover, which text is no longer true? | The best of three wordings on 60 pull requests, where it caught 58 instead of 52 of 118. On 120 new ones it caught 84 instead of 82 of 212 (9% fewer to 14% more), with 9% more comments. All three are in [wordings.json](results/wordings.json) |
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
