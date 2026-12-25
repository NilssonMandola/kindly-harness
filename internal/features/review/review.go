// Package review finds out what an AI has to know before it reviews a change. It calls no model; whoever asked
// for the brief does the reading.
package review

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/NilssonMandola/kindly-harness/harness"
)

// Brief is what to know before reviewing a change.
type Brief struct {
	// Base is the commit the change is counted from.
	Base string
	// Untracked are the new files git does not track yet, which its diff leaves out.
	Untracked []string
}

// String is the brief in words, as kindly review prints it.
func (b Brief) String() string {
	untracked := ""
	if len(b.Untracked) > 0 {
		untracked = ", without these new files: " + strings.Join(b.Untracked, ", ")
	}
	return strings.NewReplacer("{base}", b.Base[:min(12, len(b.Base))], "{untracked}", untracked).Replace(harness.Review)
}

// ErrNothingChanged means there is nothing to review.
var ErrNothingChanged = errors.New("nothing changed")

// Prepare gathers the brief for what changed since base, or since the branch left the default branch when base is empty.
func Prepare(ctx context.Context, dir, base string) (Brief, error) {
	top, err := git(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return Brief{}, fmt.Errorf("%s is not in a git repository", dir)
	}
	dir = top[0]
	if base == "" {
		if base = defaultBranch(ctx, dir); base == "" {
			return Brief{}, errors.New("found no main, master, trunk or develop branch to compare with; choose a commit with --base")
		}
	}
	if base, err = start(ctx, dir, base); err != nil {
		return Brief{}, err
	}
	tracked, err := git(ctx, dir, "diff", "--name-only", base, "--")
	if err != nil {
		return Brief{}, err
	}
	untracked, err := git(ctx, dir, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return Brief{}, err
	}
	if len(tracked)+len(untracked) == 0 {
		return Brief{}, fmt.Errorf("%w since %s; choose what to compare with --base", ErrNothingChanged, base)
	}
	return Brief{Base: base, Untracked: untracked}, nil
}

// start is the commit where HEAD left base, so what others added to base since then is no part of the change. Without
// a common commit, as in a shallow clone, it is base itself.
func start(ctx context.Context, dir, base string) (string, error) {
	commit, err := git(ctx, dir, "rev-parse", "--verify", "--quiet", "--end-of-options", base+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("%s is no commit in this repository", base)
	}
	if left, err := git(ctx, dir, "merge-base", "HEAD", commit[0]); err == nil && len(left) > 0 {
		return left[0], nil
	}
	return commit[0], nil
}

// defaultBranch is the branch changes are made for, or empty when there is none to be found.
func defaultBranch(ctx context.Context, dir string) string {
	names := []string{"main", "master", "trunk", "develop"}
	if configured, err := git(ctx, dir, "config", "init.defaultBranch"); err == nil && len(configured) > 0 {
		names = append(configured[:1:1], names...)
	}
	branches := []string{"origin/HEAD"}
	for _, name := range names {
		branches = append(branches, "origin/"+name, name)
	}
	for _, branch := range branches {
		if _, err := git(ctx, dir, "merge-base", "HEAD", branch); err == nil {
			return branch
		}
	}
	return ""
}

// git returns the lines a git command prints.
func git(ctx context.Context, dir string, args ...string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // git runs without a shell, and a revision from the user is never read as an option
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	if text := strings.TrimSpace(string(out)); text != "" {
		return strings.Split(text, "\n"), nil
	}
	return nil, nil
}
