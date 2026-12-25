# kindly

> *Would you kindly follow the conventions?*

Your coding agent, reviewing more like a maintainer and remembering your corrections. Atlas steered Jack through Rapture with three words; your agent takes [129](harness/review.md).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/results-dark.svg">
  <img src="docs/results-light.svg" width="640" alt="Reviewer requests the AI caught: 27% without kindly, 42% with kindly. Corrected mistakes that came back: 85% without kindly, 10% with kindly.">
</picture>

<sub>The same AI on real open source code: 166 requests in 14 projects, 20 corrections in 9. [How we measured](eval/README.md)</sub>

## Install

```sh
go install github.com/NilssonMandola/kindly-harness/cli/kindly@latest
kindly init    # in your project
```

Commit the section this adds to your `AGENTS.md` or `CLAUDE.md`, and you are done. No hooks, no account, no tracking.

Not sure yet? `kindly try` has your agent review your project's last 10 reviewed pull requests again, and shows what it would have caught and missed. That starts sessions on your account, about $2 to $4 at API prices, so it asks first.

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

- It says more, and more of it is wrong: 5.9 comments per pull request instead of 3.4, 59% of them right instead of 70%.
- The 42% is for a review in a session of its own. Agents that reviewed their own change fixed 13 of 53 requests before a reviewer saw it, instead of 8, and polished more along the way.
- It misses more than half of what reviewers ask for. Keep your human reviewers.
- We tested it with Claude Code, and the corrections on mistakes it makes without help.

[Guide](docs/guide.md) · [Numbers and method](eval/README.md) · [Contributing](.github/CONTRIBUTING.md) · [Security](.github/SECURITY.md) · [MIT license](LICENSE)
