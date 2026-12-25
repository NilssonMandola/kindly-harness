package main

import (
	"bufio"
	"strings"
	"testing"

	"github.com/NilssonMandola/kindly-harness/internal/agent"
)

func TestChooseAgent(t *testing.T) {
	both := agent.Known
	for _, c := range []struct {
		name, flag, typed string
		answers           bool
		installed         []agent.Agent
		want, err         string
	}{
		{"the flag", "codex", "", false, both, "codex", ""},
		{"the only one", "", "", false, both[:1], "claude", ""},
		{"picked, after a wrong answer", "", "7\n2\n", true, both, "codex", ""},
		{"nobody answers", "", "", true, both, "", "no agent chosen"},
		{"nobody is there", "", "", false, both, "", "--agent: claude or codex"},
		{"not installed", "codex", "", true, both[:1], "", "found claude here"},
		{"none installed", "", "", true, nil, "", "neither claude nor codex"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out strings.Builder
			got, err := chooseAgent(terminal{out: &out, answers: c.answers}, bufio.NewReader(strings.NewReader(c.typed)), c.flag, c.installed)
			if got.Name != c.want || (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) {
				t.Errorf("got %q, %v\n%s", got.Name, err, out.String())
			}
		})
	}
}

func TestNothingStartsWithoutAYes(t *testing.T) {
	for _, c := range []struct {
		typed   string
		answers bool
		goes    bool
	}{{"y\n", true, true}, {"\n", true, false}, {"no\n", true, false}, {"y\n", false, false}} {
		var out strings.Builder
		if err := confirm(terminal{out: &out, answers: c.answers}, bufio.NewReader(strings.NewReader(c.typed)), "Go?"); (err == nil) != c.goes {
			t.Errorf("%q with somebody there %t: %v", c.typed, c.answers, err)
		}
	}
}
