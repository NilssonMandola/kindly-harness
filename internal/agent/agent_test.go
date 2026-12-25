package agent

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestAskReadsWhatEachAgentPrints runs scripts named like the agents, which print what the real ones do.
func TestAskReadsWhatEachAgentPrints(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell")
	}
	const codexAnswers = `while [ $# -gt 0 ]; do [ "$1" = --output-last-message ] && printf 'done' > "$2"; shift; done`
	for _, c := range []struct{ name, agent, script, text, err string }{
		{"claude answers", "claude", `echo '{"result": "done", "total_cost_usd": 0.5}'`, "done", ""},
		{"claude is at its limit", "claude", `echo '{"is_error": true, "result": "limit reached"}'; exit 1`, "", "Claude Code: limit reached"},
		{"claude crashes", "claude", `echo oops >&2; exit 1`, "", "gave no answer (oops)"},
		{"codex answers", "codex", codexAnswers, "done", ""},
		{"codex is at its limit", "codex", `echo '{"type":"turn.failed","error":{"message":"limit reached"}}'; exit 1`, "", "Codex: limit reached"},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := t.TempDir()
			if err := os.WriteFile(filepath.Join(bin, c.agent), []byte("#!/bin/sh\ncat > /dev/null\n"+c.script+"\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+":/usr/bin:/bin")
			found := Installed()
			if len(found) != 1 || found[0].Name != c.agent {
				t.Fatalf("installed: %+v", found)
			}
			answer, err := found[0].Ask(context.Background(), Session{Dir: t.TempDir(), Prompt: "Hi"})
			if answer.Text != c.text || (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) {
				t.Errorf("got %+v, %v", answer, err)
			}
		})
	}
}

func TestOnlySessionsThatEditMayWrite(t *testing.T) {
	for _, a := range Known {
		look, edit := strings.Join(a.args(Session{}, files{}), " "), strings.Join(a.args(Session{Edit: true, Model: "m"}, files{}), " ")
		if strings.Contains(look, "Write") || strings.Contains(look, "workspace-write") || look == edit || !strings.Contains(edit, "--model m") {
			t.Errorf("%s looks with %q and edits with %q", a.Name, look, edit)
		}
	}
}

func TestAskLeavesNoFolderBehind(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell")
	}
	bin, home, dir := t.TempDir(), t.TempDir(), t.TempDir()
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	made := filepath.Join(home, "projects", notInName.ReplaceAllString(real, "-"))
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\ncat > /dev/null\nmkdir -p '"+made+"/memory'\necho '{}'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("CLAUDE_CONFIG_DIR", home)
	if _, err := Known[0].Ask(context.Background(), Session{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(made); !os.IsNotExist(err) {
		t.Errorf("%s is still there", made)
	}
}

func TestSettingsOfTheFolderDoNotCount(t *testing.T) {
	if args := strings.Join(Known[0].args(Session{}, files{}), " "); !strings.Contains(args, "--setting-sources user") {
		t.Errorf("a hook in the folder could run: %s", args)
	}
}
