# Guide

## Commands

| Command | |
|---|---|
| `kindly review` | Print the brief for the AI that reviews your change. Works in any git repository, without setup |
| `kindly init` | Add kindly's section to the instructions your agents read. Run it again to update the section |
| `kindly shift` | Print how to turn a mistake into a check that CI runs. Your agent runs it when you say "shift left" |
| `kindly try` | See what kindly would have caught in your project, before you add it |
| `kindly version` | Print the version |

You rarely type the first one: the section tells your agents to run it before they open a pull request, and when you ask for a review.

A change starts where your branch left the default branch. `kindly review --base <commit or branch>` compares with something else.

## Try it on your own pull requests

`kindly try` takes the 10 newest pull requests that people reviewed on GitHub, and has your agent review them again with kindly's brief, as they were when the reviewer commented. It shows what your reviewers asked for that the agent caught, what it missed, and how many comments it made that nobody else did.

It needs [`gh`](https://cli.github.com), and Claude Code or Codex. It asks which one to use when you have both, and again before it starts: two sessions for each pull request, on your account. With a Claude subscription they count towards your plan's usage limits and cost nothing extra; at API prices the 10 pull requests come to about $2 to $4. `--agent`, `--pulls`, `--model` and `--yes` answer the questions up front, and `--json` gives everything it found.

It changes nothing in your project and posts nothing. The agent can only read, in a copy without history, and settings or hooks in a pull request are left out.

## What `init` writes

One section of about 200 words, [this one](../harness/instructions.md), in `AGENTS.md`. If the project has a `CLAUDE.md`, `GEMINI.md` or `.github/copilot-instructions.md` with text of its own, it goes there too. kindly touches nothing outside its section, and adds no other files.

Everybody on the project needs kindly installed for the reviews. Without it, corrections still work: that part is only instructions.

## Corrections

They go in `CONVENTIONS.md` at the root of the project, one line each. Your agent makes the file with the first one, and reads it before it writes or reviews code:

```markdown
# Conventions

- Call `t.Parallel()` at the top of each unit test function and inside each subtest.
- Make boolean arguments keyword-only (`def _set_power(self, *, on: bool)`).
```

The agent writes down how the project wants its code, and leaves out slips such as a typo or a missed case. The lines are yours to edit. When a newer model stops making a mistake, delete its line.

Up to 0.2 they went under a Conventions heading in `AGENTS.md`. Those lines keep working where they are. Run `kindly init` again to get the new section, and move them if you want a shorter `AGENTS.md`.

## Shift left

A line helps the agents that read it. A check in CI stops the mistake whoever makes it. After a correction that a program could check, your agent ends with:

> CI could catch this from now on. Say "shift left" and I'll add the check.

It adds nothing until you do. Then it writes a type, lint rule or test with the tools your project has, makes sure a workflow runs it, and shows it failing on the mistake and passing on the fix. Everything it adds has `kindly` in its name, and the line in `CONVENTIONS.md` stays.

Read what the agent says the check misses before you trust a green tick. In [our test](../eval/README.md#shift-left-can-ci-catch-it-from-then-on) 6 of 9 checks caught the mistake every time and 3 never did, and some reported code that was fine.

## In CI

Have your AI reviewer run `kindly review --base <commit>` first, with the commit the pull request is compared with, and do what it prints.

To hear less, keep only the comments with a likelihood of 30 or more. In [our test](../eval/README.md#the-likelihoods-are-worth-reading) that left 3.0 comments per pull request instead of 5.6. They caught 191 of 628 requests instead of 264, exactly as many as an ordinary review. With a larger model they caught 159 of 462, and an ordinary review 123.

## Install

On macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/NilssonMandola/kindly-harness/main/install.sh | sh
```

[The script](../install.sh) downloads the latest release, compares it with its checksum and puts `kindly` in `~/.local/bin`, without sudo. `KINDLY_DIR` and `KINDLY_VERSION` choose another folder or version: `curl … | KINDLY_VERSION=0.1.0 sh`.

With Go: `go install github.com/NilssonMandola/kindly-harness/cli/kindly@latest`.

On Windows, or by hand: the [releases](https://github.com/NilssonMandola/kindly-harness/releases) have builds for every system, with checksums and build provenance.

## Update

Run the install line again. Nothing breaks if you never do: a release changes what kindly says only after it passed a test with marks set before. Run `kindly init` again when the release notes mention the section.

## Remove

Delete the section, and the `kindly` file. There is nothing else.
