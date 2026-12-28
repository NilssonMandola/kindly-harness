# kindly

> *Would you kindly follow the conventions?*

In Rapture, Atlas steered Jack with three words: *would you kindly*. With kindly, your coding agent takes [129](harness/review.md). It reviews more like a maintainer, and learns from your corrections.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/results-dark.svg">
  <img src="docs/results-light.svg" width="640" alt="38% more reviewer requests caught. Share of the changes reviewers asked for that the AI found: 30% without kindly, 42% with kindly. 88% more with a larger model. The same share, with a larger model for both reviews: 27% without kindly, 50% with kindly. Corrected mistakes come back 6.4 times as often without kindly. Share of new sessions that made the corrected mistake again: 85% without kindly, 13% with kindly.">
</picture>

<sub>The same AI on real open source code, reviewing in a session of its own: 628 requests in 62 projects (462 in 48 with the larger model), 20 corrections in 9. [How we measured](eval/README.md)</sub>

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/NilssonMandola/kindly-harness/main/install.sh | sh
kindly init    # in your project
```

Commit the section this adds to your `AGENTS.md` or `CLAUDE.md`, and you are done. Teammates install kindly too, for the reviews. No hooks, no account, no tracking. [Windows, Go and other ways to install](docs/guide.md#install)

Not sure yet? `kindly try` shows what your agent would have caught in your last 10 reviewed pull requests. It runs on the subscription you already have (about $2 to $4 if you pay by API), needs [`gh`](https://cli.github.com) and Claude Code or Codex, and asks before it starts.

## What changes

**Before a pull request,** your agent runs `kindly review`, which tells it what a maintainer looks for. In our tests it then fixed 58% more of what reviewers later asked for.

**When you correct your agent,** it writes the correction down, so the next session knows. In our test, a Home Assistant reviewer had asked for this:

> Boolean arguments should be keyword only

The agent fixed it and, unasked, added a line to `CONVENTIONS.md`. Then a new session wrote other code:

```diff
- async def _async_set_touchgo(self, state: bool)        # without kindly
+ async def _async_set_touchgo(self, *, state: bool)     # with kindly
```

**When CI could catch it from then on,** your agent says so. Answer *shift left*, and it adds a lint rule, type or test with `kindly` in its name, and shows you that it fails on the mistake. [What such checks catch and miss](docs/guide.md#shift-left)

**Keep your human reviewers.** kindly makes more comments than an ordinary AI review, 5.6 per pull request instead of 3.1 (7.1 instead of 2.6 with the larger model), and still misses at least half of what people ask for. We tested it with Claude Code. With Codex, corrections work too, but it often skips the review, and we have not tried *shift left*.

[Guide](docs/guide.md) · [Numbers and method](eval/README.md) · [Contributing](.github/CONTRIBUTING.md) · [Security](.github/SECURITY.md) · [MIT license](LICENSE)
