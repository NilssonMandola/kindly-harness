Shift this mistake left: fix it, then see whether a check can catch it next time, before a person has to.

1. Decide whether the mistake has a clear shape in the code, one a program can tell from code that is fine. If that takes judgement, such as whether a text is too long or a name is clear, add no check: say why and stop. The line in `CONVENTIONS.md` does the work.
2. Find the earliest thing that could have caught it: a type that makes it impossible, or else a lint rule, or else a test. Use the type checker, linter or test runner this project already has, so the check runs wherever those run. Open the CI workflow and make sure it runs there too. Add no new tool. When the project has none that fits, write a small script and a workflow named `kindly.yml` that runs it.
3. Check for this kind of mistake everywhere it could happen in the project, not only where it happened now. Let the message say what to do instead.
4. Start the name of every file, rule and test you add with `kindly`, in the spelling the project uses, so people can tell where it came from.
5. Prove it, and undo each trial afterwards. Write the mistake in three or more ways that others would write it, such as through a variable, under another name or in another file, and see the check fail on each. Write it right in three or more ways and see the check pass on each. Then run it on the whole project and read what it reports: narrow the check until everything it reports is this mistake. Fix those places when they are few, or else list them as known exceptions.
6. If it still reports code that is fine, take the check out again. A check that is wrong costs everybody more than one that misses a case.
7. Keep the line in `CONVENTIONS.md`, also when the check covers it. The check comes on top.

End with what you added, the workflow that runs it, how it failed on the mistake and passed on the fix, and what it misses.
