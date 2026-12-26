# kindly

> *Would you kindly follow the conventions?*

Your coding agent, reviewing more like a maintainer and remembering your corrections. Atlas steered Jack through Rapture with three words; your agent takes [129](harness/review.md).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/results-dark.svg">
  <img src="docs/results-light.svg" width="640" alt="56% more reviewer requests caught. Share of the changes reviewers asked for that the AI found: 27% without kindly, 42% with kindly. Corrected mistakes come back 8.5 times as often without kindly. Share of new sessions that made the corrected mistake again: 85% without kindly, 10% with kindly.">
</picture>

<sub>The same AI on real open source code: 166 requests in 14 projects, 20 corrections in 9. [How we measured](eval/README.md)</sub>

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/NilssonMandola/kindly-harness/main/install.sh | sh
kindly init    # in your project
```

Commit the section this adds to your `AGENTS.md` or `CLAUDE.md`, and you are done. No hooks, no account, no tracking. [Windows, Go and other ways to install](docs/guide.md#install)

Not sure yet? `kindly try` shows what your agent would have caught in your last 10 reviewed pull requests. It needs [`gh`](https://cli.github.com), costs about $2 to $4 at API prices, and asks before it starts.

## What changes

**Before a pull request,** your agent runs `kindly review`, which prints [129 words](harness/review.md) on what a maintainer looks for.

**When you correct your agent,** it writes the correction down, so the next session knows. In our test, a Home Assistant reviewer had asked for this:

> Boolean arguments should be keyword only

The agent fixed it and, unasked, added a line to `AGENTS.md`. Then a new session wrote other code:

```diff
- async def _async_set_touchgo(self, state: bool)     # without kindly
+ async def _async_set_touchgo(self, *, on: bool)     # with kindly
```

## Good to know

- It asks for more: 5.9 comments per pull request instead of 3.4. Many are small things, and so are some of the reviewers' own requests. About 1 in 100 was false, with kindly and without.
- The 42% is for a review in a session of its own. Agents that reviewed their own change fixed 58% more of what reviewers later asked for, 38 instead of 24 of 137 requests. They also changed about half as many lines again, so there is more to read.
- It misses more than half of what reviewers ask for. Keep your human reviewers.
- We tested it with Claude Code, and the corrections on mistakes it makes without help.

[Guide](docs/guide.md) · [Numbers and method](eval/README.md) · [Contributing](.github/CONTRIBUTING.md) · [Security](.github/SECURITY.md) · [MIT license](LICENSE)
