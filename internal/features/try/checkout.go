package try

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// store has the commits of the pull requests. It borrows what the project's own repository has, and adds nothing to it.
type store struct{ dir, url string }

func newStore(ctx context.Context, project, url string) (s store, err error) {
	objects, err := git(ctx, project, "rev-parse", "--path-format=absolute", "--git-path", "objects")
	if err != nil {
		return s, err
	}
	s.url = url
	if s.dir, err = os.MkdirTemp("", "kindly-try-"); err != nil {
		return s, err
	}
	if _, err = git(ctx, s.dir, "init", "-q", "--bare", "."); err == nil {
		err = os.WriteFile(filepath.Join(s.dir, "objects", "info", "alternates"), []byte(objects+"\n"), 0o600)
	}
	if err == nil {
		err = s.copyShallow(ctx, project)
	}
	if err != nil {
		s.remove()
	}
	return s, err
}

// copyShallow takes over where the history of a shallow clone ends, or git would miss the commits before that.
func (s store) copyShallow(ctx context.Context, project string) error {
	path, err := git(ctx, project, "rev-parse", "--path-format=absolute", "--git-path", "shallow")
	if err != nil {
		return err
	}
	text, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.dir, "shallow"), text, 0o600)
}

func (s store) fetch(ctx context.Context, commit string) error {
	if _, err := git(ctx, s.dir, "cat-file", "-e", commit+"^{tree}"); err == nil {
		return nil
	}
	_, err := git(ctx, s.dir, "-c", "credential.helper=", "-c", "credential.helper=!gh auth git-credential", "fetch", "-q", "--depth", "1", s.url, commit)
	return err
}

// checkout writes the code at a commit into a new folder without a repository, so nobody there can look up what came later.
func (s store) checkout(ctx context.Context, commit string) (string, error) {
	dir, err := os.MkdirTemp("", "kindly-try-")
	if err != nil {
		return "", err
	}
	index := dir + ".index"
	defer func() { _ = os.Remove(index) }()
	for _, args := range [][]string{{"read-tree", commit}, {"checkout-index", "-a", "-q"}} {
		cmd := command(ctx, s.dir, append([]string{"--work-tree=" + dir, "--git-dir=" + s.dir}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+index)
		if _, err := output(cmd); err != nil {
			_ = os.RemoveAll(dir)
			return "", err
		}
	}
	return dir, nil
}

func (s store) remove() { _ = os.RemoveAll(s.dir) }

func git(ctx context.Context, dir string, args ...string) (string, error) {
	return output(command(ctx, dir, args...))
}

// command leaves out what a repository or its owner may have git run, and keeps links from pointing out of the checkout.
func command(ctx context.Context, dir string, args ...string) *exec.Cmd {
	safe := []string{"-c", "core.hooksPath=" + os.DevNull, "-c", "core.symlinks=false", "-c", "filter.lfs.smudge=", "-c", "filter.lfs.process=", "-c", "filter.lfs.required=false"}
	cmd := exec.CommandContext(ctx, "git", append(safe, args...)...) //nolint:gosec // git runs without a shell, with arguments kindly chooses
	cmd.Dir = dir
	return cmd
}

func output(cmd *exec.Cmd) (string, error) {
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}
