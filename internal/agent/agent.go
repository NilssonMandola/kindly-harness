// Package agent starts the coding agents people have installed, for the few commands that need one.
package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Agent is a coding agent with a command line.
type Agent struct {
	// Name is its command, and what --agent takes.
	Name  string
	Title string
	args  func(Session, files) []string
	read  func(stdout []byte, f files) (Answer, error)
}

// Session is one question to an agent, or one piece of work.
type Session struct {
	// Dir is the folder the agent works in.
	Dir    string
	Prompt string
	// Instructions are the project's own, for an agent that does not read them by itself here.
	Instructions string
	// Edit lets the agent change files in Dir. It is never allowed to run the project's code.
	Edit bool
	// Model is the agent's name for a model, or empty for the one it uses anyway.
	Model string
}

// Answer is what the agent said at the end.
type Answer struct {
	Text string
	// Cost is in dollars at API prices, or 0 when the agent does not tell.
	Cost    float64
	Seconds float64
}

// files are written for one session and removed after it.
type files struct{ instructions, answer string }

// Known are the agents kindly was tested with.
var Known = []Agent{
	{Name: "claude", Title: "Claude Code", args: claudeArgs, read: readClaude},
	{Name: "codex", Title: "Codex", args: codexArgs, read: readCodex},
}

// Installed are the known agents on this machine.
func Installed() []Agent {
	var found []Agent
	for _, a := range Known {
		if _, err := exec.LookPath(a.Name); err == nil {
			found = append(found, a)
		}
	}
	return found
}

// Ask runs one session to its end.
func (a Agent) Ask(ctx context.Context, s Session) (Answer, error) {
	temp, err := os.MkdirTemp("", "kindly-session-")
	if err != nil {
		return Answer{}, err
	}
	defer func() { _ = os.RemoveAll(temp) }()
	f := files{answer: filepath.Join(temp, "answer.txt")}
	if s.Instructions != "" {
		f.instructions = filepath.Join(temp, "instructions.md")
		if err := os.WriteFile(f.instructions, []byte(s.Instructions), 0o600); err != nil {
			return Answer{}, err
		}
	}
	cmd := exec.CommandContext(ctx, a.Name, a.args(s, f)...) //nolint:gosec // one of the known agents, started without a shell
	cmd.Dir, cmd.Stdin, cmd.WaitDelay = s.Dir, strings.NewReader(s.Prompt), 5*time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	defer forget(s.Dir)()
	start := time.Now()
	stdout, runErr := cmd.Output()
	if ctx.Err() != nil {
		return Answer{}, ctx.Err()
	}
	answer, err := a.read(stdout, f)
	if err == nil && runErr != nil {
		err = runErr
	}
	if err != nil {
		return Answer{}, fmt.Errorf("%s: %w%s", a.Title, err, lastLine(stderr.String()))
	}
	answer.Seconds = time.Since(start).Seconds()
	return answer, nil
}

// ErrForm means an answer was there, but not in the form asked for.
var ErrForm = errors.New("the agent did not answer in the form it was asked for")

// AskJSON runs a session and reads the JSON in its answer into out. An answer without it gets one more try.
func (a Agent) AskJSON(ctx context.Context, s Session, out any) (Answer, error) {
	var total Answer
	for range 2 {
		answer, err := a.Ask(ctx, s)
		if err != nil {
			return total, err
		}
		total.Text, total.Cost, total.Seconds = answer.Text, total.Cost+answer.Cost, total.Seconds+answer.Seconds
		from, to := strings.Index(answer.Text, "{"), strings.LastIndex(answer.Text, "}")
		if from >= 0 && to > from && json.Unmarshal([]byte(answer.Text[from:to+1]), out) == nil {
			return total, nil
		}
	}
	return total, ErrForm
}

// forget returns what removes the empty folder Claude Code makes for every folder it worked in, unless it was there before.
func forget(dir string) func() {
	home := os.Getenv("CLAUDE_CONFIG_DIR")
	if home == "" {
		user, err := os.UserHomeDir()
		if err != nil {
			return func() {}
		}
		home = filepath.Join(user, ".claude")
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	made := filepath.Join(home, "projects", notInName.ReplaceAllString(dir, "-"))
	if _, err := os.Stat(made); err == nil {
		return func() {}
	}
	return func() {
		// Remove leaves a folder with anything in it
		_ = os.Remove(filepath.Join(made, "memory"))
		_ = os.Remove(made)
	}
}

var notInName = regexp.MustCompile(`[^A-Za-z0-9]`)

func lastLine(text string) string {
	if text = strings.TrimSpace(text); text == "" {
		return ""
	}
	return " (" + text[strings.LastIndex(text, "\n")+1:] + ")"
}

func claudeArgs(s Session, f files) []string {
	tools := "Read,Grep,Glob"
	if s.Edit {
		tools += ",Edit,Write"
	}
	// the folder may hold somebody else's code, whose own settings could run commands
	args := []string{"-p", "--output-format", "json", "--no-session-persistence", "--strict-mcp-config", "--setting-sources", "user", "--tools", tools, "--allowedTools", tools}
	if s.Model != "" {
		args = append(args, "--model", s.Model)
	}
	if f.instructions != "" {
		args = append(args, "--append-system-prompt-file", f.instructions)
	}
	return args
}

func readClaude(stdout []byte, _ files) (Answer, error) {
	var result struct {
		Result  string  `json:"result"`
		IsError bool    `json:"is_error"`
		Cost    float64 `json:"total_cost_usd"`
	}
	if err := json.Unmarshal(stdout, &result); err != nil {
		return Answer{}, errors.New("gave no answer")
	}
	if result.IsError {
		return Answer{}, errors.New(result.Result)
	}
	return Answer{Text: result.Result, Cost: result.Cost}, nil
}

// codexArgs leaves out the instructions, since Codex reads them from the folder.
func codexArgs(s Session, f files) []string {
	sandbox := "read-only"
	if s.Edit {
		sandbox = "workspace-write"
	}
	args := []string{"exec", "--ephemeral", "--skip-git-repo-check", "--sandbox", sandbox, "--config", `web_search="disabled"`, "--json", "--output-last-message", f.answer}
	if s.Model != "" {
		args = append(args, "--model", s.Model)
	}
	return append(args, "-")
}

func readCodex(stdout []byte, f files) (Answer, error) {
	text, err := os.ReadFile(f.answer)
	if err == nil && len(bytes.TrimSpace(text)) > 0 {
		return Answer{Text: string(text)}, nil
	}
	failure := "gave no answer"
	lines := bufio.NewScanner(bytes.NewReader(stdout))
	lines.Buffer(nil, 16<<20)
	for lines.Scan() {
		var event struct {
			Type    string `json:"type"`
			Message string `json:"message"`
			Error   struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(lines.Bytes(), &event) != nil {
			continue
		}
		if message := event.Message + event.Error.Message; message != "" && (event.Type == "error" || event.Type == "turn.failed") {
			failure = message
		}
	}
	return Answer{}, errors.New(failure)
}
