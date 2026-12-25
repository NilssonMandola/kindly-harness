package try

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Comment is what a reviewer wrote about a line of a change.
type Comment struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Said string `json:"said"`
	URL  string `json:"url"`
}

// Pull is a pull request at the commit that got the most comments.
type Pull struct {
	Number   int       `json:"number"`
	Title    string    `json:"title"`
	URL      string    `json:"url"`
	Comments []Comment `json:"-"`

	commit, base string
	files        []file
}

type file struct {
	Name  string `json:"filename"`
	Patch string `json:"patch"`
}

// repository is where a project's pull requests are.
type repository struct {
	Name string `json:"nameWithOwner"`
	URL  string `json:"url"`
	dir  string
}

const (
	// pages of a hundred comments to look through at most
	pages = 10
	// a change is shown to the agent up to this many bytes
	mostShown = 60_000
)

var (
	bot   = regexp.MustCompile(`(?i)bot\b|copilot`)
	words = regexp.MustCompile(`\w+`)
	hunk  = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)`)
)

func gh(ctx context.Context, dir string, out any, args ...string) error {
	cmd := exec.CommandContext(ctx, "gh", args...) //nolint:gosec // gh runs without a shell, with arguments kindly chooses
	cmd.Dir = dir
	text, err := cmd.Output()
	if err != nil {
		if failed := (*exec.ExitError)(nil); errors.As(err, &failed) && len(failed.Stderr) > 0 {
			return fmt.Errorf("gh: %s", strings.TrimSpace(string(failed.Stderr)))
		}
		return fmt.Errorf("gh, which reads the pull requests: %w", err)
	}
	return json.Unmarshal(text, out)
}

type reviewComment struct {
	User struct {
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"user"`
	Path    string `json:"path"`
	Body    string `json:"body"`
	URL     string `json:"html_url"`
	Pull    string `json:"pull_request_url"`
	Commit  string `json:"original_commit_id"`
	Side    string `json:"side"`
	Line    int    `json:"original_line"`
	ReplyTo int    `json:"in_reply_to_id"`
}

// byPeople tells whether a person started a conversation about a line of the new code.
func (c reviewComment) byPeople() bool {
	return c.User.Type != "Bot" && !bot.MatchString(c.User.Login) && c.ReplyTo == 0 && c.Side == "RIGHT" && c.Line > 0 && len(words.FindAllString(c.Body, 3)) == 3
}

// latest finds the newest pull requests that people commented on, whatever they said there.
func (r repository) latest(ctx context.Context, wanted int) ([]Pull, error) {
	var order []string
	comments := map[string][]reviewComment{}
	// some have nothing to compare with, and the oldest may have more comments on the next page, so this looks for more than wanted
	for page := 1; page <= pages && len(order) <= 2*wanted; page++ {
		var found []reviewComment
		if err := gh(ctx, r.dir, &found, "api", fmt.Sprintf("repos/%s/pulls/comments?sort=created&direction=desc&per_page=100&page=%d", r.Name, page)); err != nil {
			return nil, err
		}
		for _, c := range found {
			if !c.byPeople() {
				continue
			}
			if comments[c.Pull] == nil {
				order = append(order, c.Pull)
			}
			comments[c.Pull] = append(comments[c.Pull], c)
		}
		if len(found) < 100 {
			break
		}
	}
	var pulls []Pull
	for _, url := range order {
		if len(pulls) == wanted {
			break
		}
		p, err := r.pull(ctx, url[strings.LastIndex(url, "/")+1:], comments[url])
		if err != nil {
			return nil, err
		}
		if len(p.Comments) > 0 {
			pulls = append(pulls, p)
		}
	}
	return pulls, nil
}

// pull fills in a pull request. It has no comments when none is left to compare with.
func (r repository) pull(ctx context.Context, number string, comments []reviewComment) (Pull, error) {
	var p struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
		URL    string `json:"html_url"`
		User   struct {
			Login string `json:"login"`
		} `json:"user"`
		Base struct {
			SHA string `json:"sha"`
		} `json:"base"`
	}
	if err := gh(ctx, r.dir, &p, "api", "repos/"+r.Name+"/pulls/"+number); err != nil {
		return Pull{}, err
	}
	at := map[string]int{}
	comments = slices.DeleteFunc(comments, func(c reviewComment) bool { return c.User.Login == p.User.Login })
	most := ""
	for _, c := range comments {
		if at[c.Commit]++; at[c.Commit] > at[most] {
			most = c.Commit
		}
	}
	if most == "" {
		return Pull{}, nil
	}
	pull := Pull{Number: p.Number, Title: p.Title, URL: p.URL, commit: most}
	var change struct {
		Start struct {
			SHA string `json:"sha"`
		} `json:"merge_base_commit"`
		Files []file `json:"files"`
	}
	if err := gh(ctx, r.dir, &change, "api", "repos/"+r.Name+"/compare/"+p.Base.SHA+"..."+most); err != nil {
		if strings.Contains(err.Error(), "HTTP 404") {
			return Pull{}, nil // the commit was replaced and is gone
		}
		return Pull{}, err
	}
	pull.base = change.Start.SHA
	size, shown := 0, map[string]bool{}
	for _, f := range change.Files {
		if f.Patch != "" && size+len(f.Patch) <= mostShown {
			size += len(f.Patch)
			f.Patch = numbered(f.Patch)
			pull.files, shown[f.Name] = append(pull.files, f), true
		}
	}
	for _, c := range comments {
		if c.Commit == most && shown[c.Path] {
			pull.Comments = append(pull.Comments, Comment{Path: c.Path, Line: c.Line, Said: c.Body, URL: c.URL})
		}
	}
	return pull, nil
}

// numbered puts the line numbers of the new file at the left of a patch.
func numbered(patch string) string {
	var out strings.Builder
	n := 0
	for line := range strings.Lines(patch) {
		line = strings.TrimSuffix(line, "\n")
		switch m := hunk.FindStringSubmatch(line); {
		case m != nil:
			n, _ = strconv.Atoi(m[1])
			fmt.Fprintln(&out, line)
		case strings.HasPrefix(line, "-"):
			fmt.Fprintf(&out, "      %s\n", line)
		case !strings.HasPrefix(line, `\`):
			fmt.Fprintf(&out, "%5d %s\n", n, line)
			n++
		}
	}
	return out.String()
}

// around is the part of a file's patch near a line.
func (p Pull) around(path string, line, size int) string {
	for _, f := range p.files {
		if f.Name != path {
			continue
		}
		lines := strings.Split(f.Patch, "\n")
		at := max(0, slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, fmt.Sprintf("%5d ", line)) }))
		return "```\n" + strings.Join(lines[max(0, at-size):min(len(lines), at+size+1)], "\n") + "\n```"
	}
	return ""
}
