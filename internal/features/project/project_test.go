package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NilssonMandola/kindly-harness/harness"
)

const (
	instructions = "## kindly\n\nRun it.\n"
	section      = "<!-- kindly:begin, rewritten by kindly init -->\n\n## kindly\n\nRun it.\n<!-- kindly:end -->\n"
)

func TestInitWritesOnceToEachFileAgentsRead(t *testing.T) {
	for _, c := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"no instructions yet", nil, "AGENTS.md"},
		{"only CLAUDE.md", map[string]string{"CLAUDE.md": "# Shop\n"}, "CLAUDE.md"},
		{"two that say different things", map[string]string{"AGENTS.md": "# Shop\n", "CLAUDE.md": "# Shop\n"}, "AGENTS.md CLAUDE.md"},
		{"one that imports the other", map[string]string{"AGENTS.md": "# Shop\n", "CLAUDE.md": "Claude: see @AGENTS.md.\n"}, "AGENTS.md"},
		{"an import from another folder", map[string]string{"AGENTS.md": "# Shop\n", ".github/copilot-instructions.md": "@../AGENTS.md\n"}, "AGENTS.md"},
		{"two that import each other", map[string]string{"AGENTS.md": "@CLAUDE.md\n", "CLAUDE.md": "@AGENTS.md\n"}, "AGENTS.md"},
		{"an address that looks like an import", map[string]string{"CLAUDE.md": "Ask team@AGENTS.md or @claude.\n", "AGENTS.md": "# Shop\n"}, "AGENTS.md CLAUDE.md"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := repository(t)
			for path, text := range c.files {
				put(t, dir, path, text)
			}
			files, err := Init(filepath.Join(dir, "sub"), instructions)
			if err != nil {
				t.Fatal(err)
			}
			var paths []string
			for _, f := range files {
				paths = append(paths, f.Path)
				want := section
				if before := c.files[f.Path]; before != "" {
					want = before + "\n" + section
				}
				if got := read(t, dir, f.Path); got != want || f.State != Added {
					t.Errorf("%s is %s:\n%s\nwant\n%s", f.Path, f.State, got, want)
				}
			}
			if got := strings.Join(paths, " "); got != c.want {
				t.Errorf("wrote to %s, want %s", got, c.want)
			}
		})
	}
}

func TestInitAgainUpdatesOnlyItsSection(t *testing.T) {
	dir := repository(t)
	put(t, dir, "agents.md", "# Shop\n\n"+strings.Replace(section, "Run it.", "Old words.", 1)+"\n## Conventions\n\n- Wrap errors.\n")
	want := "# Shop\n\n" + section + "\n## Conventions\n\n- Wrap errors.\n"
	for _, state := range []State{Updated, Current} {
		files, err := Init(dir, instructions)
		if err != nil || len(files) != 1 || files[0].State != state {
			t.Fatalf("files = %+v, %v; want one that is %s", files, err, state)
		}
		if got := read(t, dir, files[0].Path); got != want {
			t.Errorf("got\n%s\nwant\n%s", got, want)
		}
	}
}

func TestALinkedFileGetsTheSectionOnce(t *testing.T) {
	dir := repository(t)
	put(t, dir, "AGENTS.md", "# Shop\n")
	if err := os.Symlink("AGENTS.md", filepath.Join(dir, "CLAUDE.md")); err != nil {
		t.Skip("needs links")
	}
	if files, err := Init(dir, instructions); err != nil || len(files) != 1 || strings.Count(read(t, dir, "CLAUDE.md"), beginMark) != 1 {
		t.Errorf("files = %+v, %v; want the section once", files, err)
	}
}

func TestInitLeavesAloneWhatItCannotWriteSafely(t *testing.T) {
	dir, outside := repository(t), filepath.Join(t.TempDir(), "personal.md")
	put(t, filepath.Dir(outside), "personal.md", "mine\n")
	if err := os.Symlink(outside, filepath.Join(dir, "AGENTS.md")); err != nil {
		t.Skip("needs links")
	}
	if _, err := Init(dir, instructions); err == nil || read(t, filepath.Dir(outside), "personal.md") != "mine\n" {
		t.Errorf("err = %v, want a file outside the repository to be left alone", err)
	}

	dir = repository(t)
	broken := "# Shop\n\n" + begin + "\n## kindly\n\n## Conventions\n"
	put(t, dir, "AGENTS.md", broken)
	if _, err := Init(dir, instructions); err == nil || read(t, dir, "AGENTS.md") != broken {
		t.Errorf("err = %v, want a section without an end to be left alone", err)
	}
	if _, err := Init(t.TempDir(), instructions); err == nil {
		t.Error("a folder in no repository should be refused")
	}
}

// TestThisRepositoryHasTheSection keeps the instructions kindly is developed with the same as those it ships.
func TestThisRepositoryHasTheSection(t *testing.T) {
	want := begin + "\n\n" + strings.TrimSpace(harness.Instructions) + "\n" + end + "\n"
	if !strings.Contains(read(t, "../../..", "AGENTS.md"), want) {
		t.Error("AGENTS.md has another section than kindly ships; run 'make run ARGS=init'")
	}
}

func repository(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	put(t, dir, "sub/a.txt", "a\n")
	return dir
}

func put(t *testing.T, dir, path, text string) {
	t.Helper()
	full := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, path string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(dir, path))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}
