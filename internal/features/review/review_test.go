package review

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheChangeStartsWhereTheBranchLeftItsBase(t *testing.T) {
	for _, c := range []struct{ name, branch, base string }{
		{"main, found by itself", "main", ""},
		{"develop, found by itself", "develop", ""},
		{"a branch by name", "release/2.0-with-a-long-name", "release/2.0-with-a-long-name"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			gitRun(t, dir, "init", "-q", "-b", c.branch)
			commit(t, dir, "a.txt")
			start := gitRun(t, dir, "rev-parse", "HEAD")
			gitRun(t, dir, "switch", "-q", "-c", "feature")
			commit(t, dir, "b.txt")
			gitRun(t, dir, "switch", "-q", c.branch)
			commit(t, dir, "by-somebody-else.txt")
			gitRun(t, dir, "switch", "-q", "feature")

			brief, err := Prepare(context.Background(), dir, c.base)
			if err != nil || brief.Base != start {
				t.Errorf("base = %q, %v; want %q, where the branch started", brief.Base, err, start)
			}
		})
	}
}

func TestAChangeThatOnlyRemovesNeedsAReview(t *testing.T) {
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "main")
	commit(t, dir, "a.txt")
	if _, err := Prepare(context.Background(), dir, ""); !errors.Is(err, ErrNothingChanged) {
		t.Errorf("err = %v, want ErrNothingChanged", err)
	}
	if err := os.Remove(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := Prepare(context.Background(), dir, ""); err != nil {
		t.Error(err)
	}
}

func TestWithoutADefaultBranchItAsksForABase(t *testing.T) {
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "somewhere")
	commit(t, dir, "a.txt")
	if _, err := Prepare(context.Background(), dir, ""); err == nil || !strings.Contains(err.Error(), "--base") {
		t.Errorf("err = %v, want it to ask for --base", err)
	}
}

func commit(t *testing.T, dir, file string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, file), []byte(file+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "commit", "-qm", file)
}

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=kindly", "-c", "user.email=kindly@example.com"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
