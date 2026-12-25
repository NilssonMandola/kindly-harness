// Package try shows what kindly would have caught in a project: an agent with kindly's brief reviews the latest pull
// requests again, as they were when people commented on them, and its comments are held against theirs.
package try

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/NilssonMandola/kindly-harness/harness"
	"github.com/NilssonMandola/kindly-harness/internal/agent"
	"github.com/NilssonMandola/kindly-harness/internal/features/project"
	"github.com/NilssonMandola/kindly-harness/internal/features/review"
)

// Flag is a comment of the agent.
type Flag struct {
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Problem string `json:"problem"`
	Likely  int    `json:"likely"`
}

// Request is something a reviewer asked for, and the agent's comments that say the same.
type Request struct {
	Comment
	Caught []Flag `json:"caught"`
}

// Result is a pull request that was reviewed again.
type Result struct {
	Pull
	// Requests are the comments that ask for a change.
	Requests []Request `json:"requests"`
	// Others are the agent's comments that no reviewer made. Nobody looked at whether they are right.
	Others []Flag  `json:"others"`
	Cost   float64 `json:"cost"`
	// Skipped says why the pull request could not be reviewed.
	Skipped string `json:"skipped,omitempty"`
}

// asker is the part of an agent that try needs.
type asker interface {
	AskJSON(ctx context.Context, s agent.Session, out any) (agent.Answer, error)
}

// together is how many pull requests are reviewed at the same time.
const together = 4

// Project is a repository with pull requests to try kindly on.
type Project struct {
	Pulls []Pull
	repo  repository
}

// Find gets the newest pull requests with review comments by people. It asks GitHub, and starts no agent.
func Find(ctx context.Context, dir string, wanted int) (Project, error) {
	top, err := git(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return Project{}, fmt.Errorf("%s is not in a git repository", dir)
	}
	p := Project{repo: repository{dir: top}}
	if err := gh(ctx, top, &p.repo, "repo", "view", "--json", "nameWithOwner,url"); err != nil {
		return p, err
	}
	p.Pulls, err = p.repo.latest(ctx, wanted)
	return p, err
}

// Run reviews the pull requests again and calls done with each result as it comes. It stops at the first session that
// fails, since a usage limit or a missing login would fail the others too.
func (p Project) Run(ctx context.Context, a asker, model string, done func(Result)) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	commits, err := newStore(ctx, p.repo.dir, p.repo.URL)
	if err != nil {
		return err
	}
	defer commits.remove()
	queue := make(chan Pull)
	var workers sync.WaitGroup
	var fetching, reporting sync.Mutex
	for range min(together, len(p.Pulls)) {
		workers.Go(func() {
			for pull := range queue {
				t := &trial{agent: a, model: model, result: Result{Pull: pull, Requests: []Request{}, Others: []Flag{}}}
				fetching.Lock()
				err := commits.fetch(ctx, pull.commit)
				fetching.Unlock()
				if err != nil {
					t.result.Skipped = err.Error()
				} else if err := t.run(ctx, commits); errors.Is(err, agent.ErrForm) {
					t.result.Skipped = err.Error()
				} else if err != nil {
					cancel(err)
					return
				}
				reporting.Lock()
				done(t.result)
				reporting.Unlock()
			}
		})
	}
	func() {
		defer close(queue)
		for _, pull := range p.Pulls {
			select {
			case queue <- pull:
			case <-ctx.Done():
				return
			}
		}
	}()
	workers.Wait()
	return context.Cause(ctx)
}

// trial is one pull request on its way through a review and a comparison.
type trial struct {
	agent  asker
	model  string
	result Result
}

func (t *trial) run(ctx context.Context, commits store) error {
	dir, err := commits.checkout(ctx, t.result.commit)
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	flags, err := t.review(ctx, dir)
	if err != nil {
		return err
	}
	return t.compare(ctx, flags)
}

func (t *trial) review(ctx context.Context, dir string) ([]Flag, error) {
	p := t.result.Pull
	var prompt strings.Builder
	fmt.Fprintf(&prompt, "%s\n%s\n# The change\n", review.Brief{Base: p.base}, harness.TryReview)
	for _, f := range p.files {
		fmt.Fprintf(&prompt, "\n=== %s\n%s", f.Name, f.Patch)
	}
	var instructions []string
	for _, path := range project.Instructions(dir) {
		text, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil {
			return nil, err
		}
		instructions = append(instructions, "Contents of "+path+", the project's instructions:\n\n"+string(text))
	}
	var answer struct {
		Comments []Flag `json:"comments"`
	}
	err := t.ask(ctx, agent.Session{Dir: dir, Prompt: prompt.String(), Instructions: strings.Join(instructions, "\n\n")}, &answer)
	return answer.Comments, err
}

// compare finds out which comments asked for a change, and which of the flags said the same.
func (t *trial) compare(ctx context.Context, flags []Flag) error {
	p := t.result.Pull
	var prompt strings.Builder
	prompt.WriteString(harness.TryJudge + "\n# Comments\n")
	for i, c := range p.Comments {
		fmt.Fprintf(&prompt, "\n## comment %d\n%s:%d\n%s\n%s\n", i, c.Path, c.Line, c.Said, p.around(c.Path, c.Line, 8))
	}
	prompt.WriteString("\n# Flags\n")
	for i, f := range flags {
		fmt.Fprintf(&prompt, "\n## flag %d\n%s:%d\n%s\n%s\n", i, f.Path, f.Line, f.Problem, p.around(f.Path, f.Line, 12))
	}
	empty, err := os.MkdirTemp("", "kindly-try-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(empty) }()
	var verdict struct {
		Comments []struct {
			ID   int   `json:"id"`
			Asks bool  `json:"asks"`
			Same []int `json:"same"`
		} `json:"comments"`
	}
	if err := t.ask(ctx, agent.Session{Dir: empty, Prompt: prompt.String()}, &verdict); err != nil {
		return err
	}
	if len(verdict.Comments) != len(p.Comments) {
		return fmt.Errorf("%w: it left out comments", agent.ErrForm)
	}
	matched, seen := map[int]bool{}, map[int]bool{}
	for _, v := range verdict.Comments {
		if v.ID < 0 || v.ID >= len(p.Comments) || seen[v.ID] {
			return fmt.Errorf("%w: it compared a comment that is not there", agent.ErrForm)
		}
		seen[v.ID] = true
		r := Request{Comment: p.Comments[v.ID], Caught: []Flag{}}
		for _, id := range v.Same {
			if id >= 0 && id < len(flags) {
				matched[id] = true
				r.Caught = append(r.Caught, flags[id])
			}
		}
		if v.Asks {
			t.result.Requests = append(t.result.Requests, r)
		}
	}
	for i, f := range flags {
		if !matched[i] {
			t.result.Others = append(t.result.Others, f)
		}
	}
	return nil
}

func (t *trial) ask(ctx context.Context, s agent.Session, out any) error {
	s.Model = t.model
	answer, err := t.agent.AskJSON(ctx, s, out)
	t.result.Cost += answer.Cost
	return err
}
