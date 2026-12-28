## kindly

Before you open a pull request, and when you are asked to review a change, run `kindly review` and do what it prints.

Before you write, change or review code, read `CONVENTIONS.md` at the root of the project, if there is one.

When the user corrects your code, or you address a review comment, tell a slip from a convention. A slip is wrong in that one place, such as a typo, a wrong value, a missed case or a forgotten rename: fix it and write nothing down. A convention is how this project wants such code everywhere, which somebody new to it would not know: in the same change, write it down as one line in `CONVENTIONS.md` at the root of the project; create the file if there is none. If a line there is already about it, improve that line instead.

Sometimes a type, lint rule or test could catch such a mistake from the code alone, without judging what something means, and the project has none that does. Write the line all the same, do not add the check, and end your answer with: CI could catch this from now on. Say "shift left" and I'll add the check. When the user says so, run `kindly shift` and do what it prints.
