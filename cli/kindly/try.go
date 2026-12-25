package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/NilssonMandola/kindly-harness/internal/agent"
	"github.com/NilssonMandola/kindly-harness/internal/features/try"
)

func runTry(ctx context.Context, t terminal, o options) error {
	wanted := 10
	if o.pulls != "" {
		var err error
		if wanted, err = strconv.Atoi(o.pulls); err != nil || wanted < 1 {
			return fmt.Errorf("--pulls %s: needs a number from 1", o.pulls)
		}
	}
	in := bufio.NewReader(t.in)
	a, err := chooseAgent(t, in, o.agent, agent.Installed())
	if err != nil {
		return err
	}
	project, err := try.Find(ctx, o.dir, wanted)
	if err != nil {
		return err
	}
	if len(project.Pulls) == 0 {
		return errors.New("found no pull requests with review comments by people, so there is nothing to compare with")
	}
	if !o.yes {
		question := fmt.Sprintf("Review %s again with %s? That starts 2 sessions for each, on your account.", count(len(project.Pulls), "pull request"), a.Title)
		if err := confirm(t, in, question); err != nil {
			return err
		}
	}
	results := []try.Result{}
	err = project.Run(ctx, a, o.model, func(r try.Result) {
		results = append(results, r)
		if !o.json {
			printTried(t.out, r)
		}
	})
	if o.json {
		encoder := json.NewEncoder(t.out)
		encoder.SetIndent("", "  ")
		return errors.Join(encoder.Encode(results), err)
	}
	printTrySummary(t.out, results)
	return err
}

func printTried(w io.Writer, r try.Result) {
	fmt.Fprintf(w, "#%d %s\n", r.Number, short(r.Title, 90))
	if r.Skipped != "" {
		fmt.Fprintf(w, "  skipped: %s\n\n", r.Skipped)
		return
	}
	for _, q := range r.Requests {
		if len(q.Caught) > 0 {
			fmt.Fprintf(w, "  caught  %s\n          reviewer: %s\n          kindly:   %s\n", q.URL, short(q.Said, 200), short(q.Caught[0].Problem, 200))
		}
	}
	for _, q := range r.Requests {
		if len(q.Caught) == 0 {
			fmt.Fprintf(w, "  missed  %s\n          reviewer: %s\n", q.URL, short(q.Said, 90))
		}
	}
	if len(r.Requests) == 0 {
		fmt.Fprintln(w, "  the reviewers asked for no change")
	}
	fmt.Fprintf(w, "  %s no reviewer made\n\n", count(len(r.Others), "comment"))
}

func printTrySummary(w io.Writer, results []try.Result) {
	asked, caught, others, reviewed, cost := 0, 0, 0, 0, 0.0
	for _, r := range results {
		cost += r.Cost
		if r.Skipped != "" {
			continue
		}
		reviewed++
		others += len(r.Others)
		for _, q := range r.Requests {
			if asked++; len(q.Caught) > 0 {
				caught++
			}
		}
	}
	fmt.Fprintf(w, "With kindly, your agent caught %d of the %s your reviewers asked for in %s, and made %s they did not.", caught, count(asked, "change"), count(reviewed, "pull request"), count(others, "comment"))
	if cost > 0 {
		fmt.Fprintf(w, " $%.2f at API prices.", cost)
	}
	fmt.Fprintln(w, "\nYour agent compared the comments itself, and so few pull requests are an impression, not a measurement.\n--json shows every comment. The measurements: https://github.com/NilssonMandola/kindly-harness/blob/main/eval/README.md")
}
