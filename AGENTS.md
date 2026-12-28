# kindly-harness

- kindly is three texts and the command that delivers them: `harness/review.md`, which `kindly review` prints, `harness/shift.md`, which `kindly shift` prints, and `harness/instructions.md`, which `kindly init` writes into projects. These three call no model; the agent that ran them does the work. Only `kindly try` starts an agent, when a person runs it, and it asks first.
- The features in `internal/features` do the work and return results; they never print. `cli/kindly` calls them and prints the results. Another way in, such as an MCP server, would get its own folder and call the same features.
- `eval/` holds the experiments behind every number in the README. Measure a change to any of them on projects it has not seen, against the same AI without kindly, and set the pass mark before the run.
- After changing `harness/instructions.md`, run `make run ARGS=init`; `make test` fails until you do.
- `make verify` runs everything CI does.

<!-- kindly:begin, rewritten by kindly init -->

## kindly

Before you open a pull request, and when you are asked to review a change, run `kindly review` and do what it prints.

Before you write, change or review code, read `CONVENTIONS.md` at the root of the project, if there is one.

When the user corrects your code, or you address a review comment, tell a slip from a convention. A slip is wrong in that one place, such as a typo, a wrong value, a missed case or a forgotten rename: fix it and write nothing down. A convention is how this project wants such code everywhere, which somebody new to it would not know: in the same change, write it down as one line in `CONVENTIONS.md` at the root of the project; create the file if there is none. If a line there is already about it, improve that line instead.

Sometimes a type, lint rule or test could catch such a mistake from the code alone, without judging what something means, and the project has none that does. Write the line all the same, do not add the check, and end your answer with: CI could catch this from now on. Say "shift left" and I'll add the check. When the user says so, run `kindly shift` and do what it prints.
<!-- kindly:end -->
