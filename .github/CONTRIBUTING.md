# Contributing

Thanks for helping. You need Go and [golangci-lint](https://golangci-lint.run).

```sh
make verify    # everything CI runs
```

Commits and pull request titles follow [Conventional Commits](https://www.conventionalcommits.org/). Say in the pull request how you validated the change.

| Path | Purpose |
|---|---|
| [`harness/`](../harness) | kindly's two texts |
| [`internal/features/`](../internal/features) | What `kindly review` and `kindly init` do |
| [`cli/kindly/`](../cli/kindly) | The command line that calls them |
| [`eval/`](../eval) | The experiments behind every number we give, and their results |

## Change what kindly says

kindly is two short texts and the command that delivers them. Each earned its words in a measurement, and so should a change to them:

- [`harness/review.md`](../harness/review.md) is what `kindly review` prints. [`eval/`](../eval) compares it with the same AI without kindly, on pull requests whose review comments we already know.
- [`harness/instructions.md`](../harness/instructions.md) is the section `kindly init` writes into projects. After changing it, run `make run ARGS=init`, because this repository uses its own kindly and `make test` fails until it does.

Much of what kindly once had is gone because it measured no better than a sentence. [What we tried and dropped](../eval#what-we-tried-and-dropped) lists it with the numbers; look there before proposing a feature.

## Release

Pushing a `vX.Y.Z` tag on main builds a release once `make verify` passes. Its notes are the changelog, so say there when `kindly init` has a new section to write.
