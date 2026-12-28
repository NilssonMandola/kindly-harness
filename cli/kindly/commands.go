package main

import (
	"context"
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
  kindly shift        print a brief for your AI: how to turn a mistake into a lint rule, type or test that CI runs
  kindly try [--agent <name>] [--model <name>] [--pulls <number>] [--yes] [--json] [dir]
                      see what kindly would have caught in this project: your agent reviews its latest pull requests
                      again, next to what the reviewers asked for; needs gh, and asks before it starts the agent
  kindly version

--base is where the change starts; without it, where the branch left the default branch.
--agent is claude or codex; without it, kindly asks when both are installed. --yes starts without asking.
`

// terminal is where kindly prints, and asks if somebody is there to answer.
type terminal struct {
	in      io.Reader
	out     io.Writer
	answers bool
}

// options are what a command line says besides the command.
type options struct {
	dir, base, agent, model string
	pulls                   string
	yes, json               bool
}

// run carries out the command in args.
func run(ctx context.Context, t terminal, args []string) error {
	w := t.out
	if len(args) == 0 || args[0] == "help" || slices.Contains(args, "--help") || slices.Contains(args, "-h") {
		_, err := fmt.Fprint(w, usage)
		return err
	}
	command := args[0]
	o, err := parse(command, args[1:])
	if err != nil {
		return err
	}
	switch command {
	case "review":
		brief, err := review.Prepare(ctx, o.dir, o.base)
		if err != nil {
			return err
		}
		fmt.Fprint(w, brief)
	case "init":
		files, err := project.Init(o.dir, harness.Instructions)
		printFiles(w, files)
		return err
	case "shift":
		fmt.Fprint(w, harness.Shift)
	case "try":
		return runTry(ctx, t, o)
	case "version", "--version":
		fmt.Fprintln(w, currentVersion())
	default:
		return fmt.Errorf("unknown command %s; 'kindly help' lists them", command)
	}
	return nil
}

func parse(command string, args []string) (options, error) {
	o := options{dir: "."}
	values, switches := map[string]*string{}, map[string]*bool{}
	switch command {
	case "review":
		values["--base"] = &o.base
	case "try":
		values["--agent"], values["--model"], values["--pulls"] = &o.agent, &o.model, &o.pulls
		switches["--yes"], switches["--json"] = &o.yes, &o.json
	}
	needs := map[string]string{"--base": "a commit", "--agent": "a name", "--model": "a name", "--pulls": "a number"}
	for i := 0; i < len(args); i++ {
		if value := values[args[i]]; value != nil {
			if i++; i == len(args) {
				return o, fmt.Errorf("%s needs %s", args[i-1], needs[args[i-1]])
			}
			*value = args[i]
		} else if on := switches[args[i]]; on != nil {
			*on = true
		} else if strings.HasPrefix(args[i], "-") {
			return o, fmt.Errorf("unknown option %s for kindly %s", args[i], command)
		} else {
			o.dir = args[i]
		}
	}
	return o, nil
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
