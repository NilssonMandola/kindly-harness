package main

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/NilssonMandola/kindly-harness/internal/agent"
)

// chooseAgent takes the agent named by --agent, the only one installed, or the one somebody picks.
func chooseAgent(t terminal, in *bufio.Reader, name string, installed []agent.Agent) (agent.Agent, error) {
	var names []string
	for _, a := range installed {
		if a.Name == name {
			return a, nil
		}
		names = append(names, a.Name)
	}
	switch {
	case name != "":
		return agent.Agent{}, fmt.Errorf("--agent %s: kindly can start claude and codex, and found %s here", name, orNone(names))
	case len(installed) == 0:
		return agent.Agent{}, errors.New("found neither claude nor codex on this machine, and this command needs one of them")
	case len(installed) == 1:
		return installed[0], nil
	case !t.answers:
		return agent.Agent{}, fmt.Errorf("choose an agent with --agent: %s", strings.Join(names, " or "))
	}
	fmt.Fprintln(t.out, "Which agent should do it?")
	for i, a := range installed {
		fmt.Fprintf(t.out, "  %d. %s\n", i+1, a.Title)
	}
	for {
		fmt.Fprint(t.out, "Number: ")
		answer, err := in.ReadString('\n')
		if n, wrong := strconv.Atoi(strings.TrimSpace(answer)); wrong == nil && n >= 1 && n <= len(installed) {
			return installed[n-1], nil
		}
		if err != nil {
			return agent.Agent{}, errors.New("no agent chosen")
		}
	}
}

func orNone(names []string) string {
	if len(names) == 0 {
		return "neither"
	}
	return strings.Join(names, " and ")
}

// confirm asks before anything is spent. Where nobody can answer, only --yes will do.
func confirm(t terminal, in *bufio.Reader, question string) error {
	if !t.answers {
		return errors.New("this starts sessions on your account; add --yes to go ahead without being asked")
	}
	fmt.Fprint(t.out, question+" [y/N] ")
	answer, _ := in.ReadString('\n')
	if answer = strings.ToLower(strings.TrimSpace(answer)); answer != "y" && answer != "yes" {
		return errors.New("nothing was started")
	}
	return nil
}

func short(text string, most int) string {
	runes := []rune(strings.Join(strings.Fields(text), " "))
	if len(runes) <= most {
		return string(runes)
	}
	return string(runes[:most-1]) + "…"
}

func count(n int, thing string) string {
	if n != 1 {
		thing += "s"
	}
	return fmt.Sprintf("%d %s", n, thing)
}
