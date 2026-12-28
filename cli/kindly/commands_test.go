package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NilssonMandola/kindly-harness/harness"
)

func TestReviewSaysWhereTheChangeIsAndWhatToLookFor(t *testing.T) {
	dir := repository(t)
	start := strings.TrimSpace(git(t, dir, "rev-parse", "HEAD"))
	write(t, dir, "sub/orders.go", "package sub\n")
	t.Chdir(filepath.Join(dir, "sub"))

	out, err := kindly(t, "review")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer("{base}", start[:12], "{untracked}", ", without these new files: sub/orders.go").Replace(harness.Review)
	if out != want || strings.ContainsAny(out, "{}") {
		t.Errorf("kindly review printed\n%s\nwant\n%s", out, want)
	}
}

func TestReviewExplainsWhatStoppedIt(t *testing.T) {
	dir := repository(t)
	t.Chdir(dir)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"review"}, "nothing changed"},
		{[]string{"review", t.TempDir()}, "not in a git repository"},
		{[]string{"review", "--base", "--output=x"}, "no commit"},
		{[]string{"review", "--base"}, "needs a commit"},
		{[]string{"init", "--base", "main"}, "unknown option --base"},
		{[]string{"rules"}, "unknown command rules"},
	} {
		if out, err := kindly(t, c.args...); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("kindly %s: err = %v, want it to say %q\n%s", strings.Join(c.args, " "), err, c.want, out)
		}
	}
}

func TestShiftPrintsHowToAddACheck(t *testing.T) {
	if out, err := kindly(t, "shift"); err != nil || out != harness.Shift {
		t.Errorf("kindly shift: %v\n%s", err, out)
	}
}

func TestInitSaysWhatItDid(t *testing.T) {
	dir := repository(t)
	write(t, dir, ".gitignore", "AGENTS.md\n")
	t.Chdir(dir)
	out, err := kindly(t, "init")
	if err != nil || !strings.Contains(out, "added        kindly's section in AGENTS.md") || !strings.Contains(out, "'git add -f AGENTS.md'") {
		t.Errorf("first init: %v\n%s", err, out)
	}
	if out, err := kindly(t, "init"); err != nil || !strings.HasPrefix(out, "up to date") || strings.Contains(out, "Commit it") {
		t.Errorf("second init: %v\n%s", err, out)
	}
}

func TestHelpAndVersion(t *testing.T) {
	for args, want := range map[string]string{"": "usage:", "help": "usage:", "review --help": "usage:", "init -h": "usage:", "version": "(devel)"} {
		if out, err := kindly(t, strings.Fields(args)...); err != nil || !strings.Contains(out, want) {
			t.Errorf("kindly %s: %v\n%s", args, err, out)
		}
	}
}

func kindly(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out strings.Builder
	err := run(context.Background(), terminal{in: strings.NewReader(""), out: &out}, args)
	return out.String(), err
}

// repository has one commit, on main.
func repository(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	write(t, dir, "old.txt", "old\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "start")
	return dir
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=kindly", "-c", "user.email=kindly@example.com"}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func write(t *testing.T, dir, path, content string) {
	t.Helper()
	full := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
