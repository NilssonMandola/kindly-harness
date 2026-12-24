package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/NilssonMandola/kindly-harness/harness"
	"github.com/NilssonMandola/kindly-harness/internal/features/project"
	"github.com/NilssonMandola/kindly-harness/internal/features/review"
)

const usage = `kindly: would you kindly follow the conventions?

usage:
  kindly review [--base <commit>] [dir]
                      print a brief for the AI that reviews your change: what a maintainer would look for
  kindly init [dir]   tell the project's coding agents to run kindly review and to write corrections down, in the
                      instruction file they read; run it again to update that section
  kindly version

--base is where the change starts; without it, where the branch left the default branch.
`

// run carries out the command in args.
func run(ctx context.Context, w io.Writer, args []string) error {
	if len(args) == 0 || args[0] == "help" || slices.Contains(args, "--help") || slices.Contains(args, "-h") {
		_, err := fmt.Fprint(w, usage)
		return err
	}
	command := args[0]
	dir, base, err := parse(command, args[1:])
	if err != nil {
		return err
	}
	switch command {
	case "review":
		brief, err := review.Prepare(ctx, dir, base)
		if err != nil {
			return err
		}
		printBrief(w, brief)
	case "init":
		files, err := project.Init(dir, harness.Instructions)
		printFiles(w, files)
		return err
	case "version", "--version":
		fmt.Fprintln(w, currentVersion())
	default:
		return fmt.Errorf("unknown command %s; 'kindly help' lists them", command)
	}
	return nil
}

func parse(command string, args []string) (dir, base string, err error) {
	dir = "."
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--base" && command == "review":
			if i++; i == len(args) {
				return "", "", errors.New("--base needs a commit")
			}
			base = args[i]
		case strings.HasPrefix(args[i], "-"):
			return "", "", fmt.Errorf("unknown option %s for kindly %s", args[i], command)
		default:
			dir = args[i]
		}
	}
	return dir, base, nil
}

// printBrief prints what an AI needs to review the change.
func printBrief(w io.Writer, b review.Brief) {
	untracked := ""
	if len(b.Untracked) > 0 {
		untracked = ", without these new files: " + strings.Join(b.Untracked, ", ")
	}
	fmt.Fprint(w, strings.NewReplacer("{base}", b.Base[:min(12, len(b.Base))], "{untracked}", untracked).Replace(harness.Review))
}

func printFiles(w io.Writer, files []project.File) {
	changed := false
	for _, f := range files {
		fmt.Fprintf(w, "%-12s kindly's section in %s\n", f.State, f.Path)
		changed = changed || f.State != project.Current
		if f.Ignored {
			fmt.Fprintf(w, "%-12s git ignores this file, so your teammates would not get it; 'git add -f %s' shares it\n", "", f.Path)
		}
	}
	if changed {
		fmt.Fprintln(w, "\nCommit it, and your coding agents run 'kindly review' before a pull request and write down the corrections they get.")
	}
}

// version is set by the release workflow. A build through go install takes the version of its module.
var version string

func currentVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
