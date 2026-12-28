// Package project adds kindly's instructions to a project, in the files its coding agents read.
package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// instructionFiles are where agents read a project's instructions.
var instructionFiles = []string{"AGENTS.md", "CLAUDE.md", "GEMINI.md", ".github/copilot-instructions.md"}

// kindly's section stands between these lines. Text after "kindly:begin" may change between releases.
const (
	beginMark = "<!-- kindly:begin"
	begin     = beginMark + ", rewritten by kindly init -->"
	end       = "<!-- kindly:end -->"
)

// State is what Init did to a file.
type State string

const (
	Added   State = "added"
	Updated State = "updated"
	Current State = "up to date"
)

// File is a file with kindly's section.
type File struct {
	// Path is relative to the top of the repository.
	Path  string
	State State
	// Ignored means git ignores the file, so nobody else gets it.
	Ignored bool
}

// Init writes the instructions as a section into every file the agents of the repository at dir read, once where files
// link to or import each other, and into a new AGENTS.md when there is none. Run again, it updates the section and
// leaves the rest of the file alone.
func Init(dir, instructions string) ([]File, error) {
	top, err := git(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("%s is not in a git repository", dir)
	}
	paths := targets(top)
	if len(paths) == 0 {
		paths = instructionFiles[:1]
	}
	var files []File
	for _, path := range paths {
		state, err := writeSection(top, path, instructions)
		if err != nil {
			return files, err
		}
		_, notIgnored := git(top, "check-ignore", "--quiet", "--", path)
		files = append(files, File{Path: path, State: state, Ignored: notIgnored == nil})
	}
	return files, nil
}

// targets are the instruction files the repository has, without those that link to or import another one.
func targets(top string) []string {
	existing := Instructions(top)
	var own []string
	for _, path := range existing {
		if !importsAny(top, path, existing) {
			own = append(own, path)
		}
	}
	if len(own) == 0 && len(existing) > 0 {
		return existing[:1]
	}
	return own
}

// find returns the project's spelling of an instruction file, such as agents.md for AGENTS.md, so kindly adds to the
// file the project has instead of creating a second one where names are case-sensitive.
func find(top, path string) (string, bool) {
	parent, name := filepath.Split(path)
	entries, err := os.ReadDir(filepath.Join(top, parent))
	if err != nil {
		return "", false
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.EqualFold(entry.Name(), name) {
			return parent + entry.Name(), true
		}
	}
	return "", false
}

// contains reports whether path is one of paths, or a link to one.
func contains(top string, paths []string, path string) bool {
	info, err := os.Stat(filepath.Join(top, path))
	if err != nil {
		return false
	}
	for _, other := range paths {
		if otherInfo, err := os.Stat(filepath.Join(top, other)); err == nil && os.SameFile(info, otherInfo) {
			return true
		}
	}
	return false
}

// imported matches the @path imports that Claude Code and Gemini CLI follow.
var imported = regexp.MustCompile(`(?m)(?:^|\s)@([\w./-]*\w)`)

func importsAny(top, path string, others []string) bool {
	text, err := os.ReadFile(filepath.Join(top, path))
	if err != nil {
		return false
	}
	for _, match := range imported.FindAllStringSubmatch(string(text), -1) {
		target := filepath.Join(filepath.Dir(path), match[1])
		if target != path && contains(top, others, target) {
			return true
		}
	}
	return false
}

// Instructions are the instruction files the repository at top has, by their paths, each once where one links to another.
func Instructions(top string) []string {
	var existing []string
	for _, path := range instructionFiles {
		if path, ok := find(top, path); ok && !contains(top, existing, path) {
			existing = append(existing, path)
		}
	}
	return existing
}

// writeSection puts the instructions between kindly's markers in the file, or at its end when it has none.
func writeSection(top, path, instructions string) (State, error) {
	target := filepath.Join(top, path)
	if err := insideRepository(top, target); err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	content, err := os.ReadFile(target)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	text, section := string(content), begin+"\n\n"+strings.TrimSpace(instructions)+"\n"+end+"\n"
	start := strings.Index(text, beginMark)
	if start < 0 {
		if text != "" {
			text = strings.TrimRight(text, "\n") + "\n\n"
		}
		return Added, write(target, text+section)
	}
	length := strings.Index(text[start:], end)
	if length < 0 {
		return "", fmt.Errorf("%s has kindly's section without its last line, %q; restore that line or remove the section", path, end)
	}
	stop := start + length + len(end)
	if stop < len(text) && text[stop] == '\n' {
		stop++
	}
	if text[start:stop] == section {
		return Current, nil
	}
	return Updated, write(target, text[:start]+section+text[stop:])
}

// insideRepository keeps kindly from following a link out of the repository, to somebody's personal instructions say.
func insideRepository(top, target string) error {
	resolved, err := filepath.EvalSymlinks(target)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if top, err = filepath.EvalSymlinks(top); err != nil {
		return err
	}
	if relative, err := filepath.Rel(top, resolved); err != nil || !filepath.IsLocal(relative) {
		return errors.New("links to a file outside the repository, so kindly leaves it alone")
	}
	return nil
}

func write(target, text string) error {
	mode := os.FileMode(0o644)
	if info, err := os.Stat(target); err == nil {
		mode = info.Mode().Perm()
	}
	return os.WriteFile(target, []byte(text), mode)
}

func git(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output() //nolint:gosec // git runs without a shell, with arguments kindly chooses
	return strings.TrimSpace(string(out)), err
}
