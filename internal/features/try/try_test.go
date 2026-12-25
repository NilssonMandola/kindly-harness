package try

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/NilssonMandola/kindly-harness/internal/agent"
)

// fakeGitHub answers gh from files, for a project at dir with a pull request that has a commit there.
func fakeGitHub(t *testing.T, dir, commit string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell")
	}
	bin := t.TempDir()
	put := func(name, text string) {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(text), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	comment := func(id, user, kind, body, more string) string {
		return `{"user":{"login":"` + user + `","type":"` + kind + `"},"path":"a.go","body":"` + body + `","html_url":"u` + id + `","pull_request_url":"x/pulls/7","original_commit_id":"` + commit + `","side":"RIGHT","original_line":2` + more + `}`
	}
	put("comments", "["+strings.Join([]string{
		comment("1", "ann", "User", "Please wrap this error", ""),
		comment("2", "ann", "User", "Why is this here?", ""),
		comment("3", "helper[bot]", "Bot", "Please rename this now", ""),
		comment("4", "ann", "User", "I agree with that", `,"in_reply_to_id":1`),
		comment("5", "author", "User", "Note to my reviewers", ""),
		comment("6", "ann", "User", "Add a test here", ""),
	}, ",")+"]")
	put("pull", `{"number":7,"title":"Do it","html_url":"p","user":{"login":"author"},"base":{"sha":"b"}}`)
	put("compare", `{"merge_base_commit":{"sha":"0123456789abcdef"},"files":[{"filename":"a.go","patch":"@@ -1 +1,2 @@\n one\n+two"}]}`)
	put("repo", `{"nameWithOwner":"o/r","url":"`+dir+`"}`)
	put("gh", "#!/bin/sh\ncase \"$*\" in *pulls/comments*) f=comments;; *compare*) f=compare;; *pulls/7*) f=pull;; *) f=repo;; esac\ncat \""+bin+"/$f\"\n")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

type scripted struct {
	t                *testing.T
	verdict          string
	fail             error
	review, compared agent.Session
}

func (s *scripted) AskJSON(_ context.Context, q agent.Session, out any) (agent.Answer, error) {
	if s.fail != nil {
		return agent.Answer{}, s.fail
	}
	text := s.verdict
	if strings.Contains(q.Prompt, "# Flags") {
		s.compared = q
	} else {
		s.review = q
		text = `{"comments":[{"path":"a.go","line":2,"problem":"the error is bare","likely":80},{"path":"a.go","line":1,"problem":"odd name","likely":10}]}`
		if code, err := os.ReadFile(filepath.Join(q.Dir, "a.go")); err != nil || string(code) != "one\ntwo\n" {
			s.t.Errorf("the reviewer sees %q, %v", code, err)
		}
		if _, err := os.Stat(filepath.Join(q.Dir, ".git")); err == nil {
			s.t.Error("the reviewer can look at the history")
		}
	}
	return agent.Answer{Cost: 1}, json.Unmarshal([]byte(text), out)
}

func TestRun(t *testing.T) {
	limit := errors.New("usage limit")
	for _, c := range []struct {
		name, verdict            string
		fail                     error
		requests, caught, others int
		skipped                  bool
	}{
		{"one of two is caught", `{"comments":[{"id":0,"asks":true,"same":[0]},{"id":1,"asks":false,"same":[]},{"id":2,"asks":true,"same":[]}]}`, nil, 2, 1, 1, false},
		{"a flag that is not there catches nothing", `{"comments":[{"id":0,"asks":true,"same":[9]},{"id":1,"asks":false},{"id":2,"asks":false}]}`, nil, 1, 0, 2, false},
		{"a comment is left out", `{"comments":[{"id":0,"asks":true,"same":[0]}]}`, nil, 0, 0, 0, true},
		{"the agent fails", "", limit, 0, 0, 0, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, commit := sample(t)
			fakeGitHub(t, dir, commit)
			found, err := Find(context.Background(), dir, 10)
			if err != nil || len(found.Pulls) != 1 || len(found.Pulls[0].Comments) != 3 {
				t.Fatalf("found %+v, %v; want one pull request with the reviewer's 3 comments", found.Pulls, err)
			}
			a, got := &scripted{t: t, verdict: c.verdict, fail: c.fail}, []Result{}
			err = found.Run(context.Background(), a, "", func(r Result) { got = append(got, r) })
			if c.fail != nil {
				if !errors.Is(err, c.fail) || len(got) != 0 {
					t.Errorf("got %+v, %v", got, err)
				}
				return
			}
			if err != nil || len(got) != 1 {
				t.Fatalf("got %+v, %v", got, err)
			}
			caught := 0
			for _, r := range got[0].Requests {
				if len(r.Caught) > 0 {
					caught++
				}
			}
			if r := got[0]; len(r.Requests) != c.requests || caught != c.caught || len(r.Others) != c.others || (r.Skipped != "") != c.skipped || r.Cost != 2 {
				t.Errorf("got %+v", r)
			}
			if !strings.Contains(a.review.Prompt, "    2 +two") || !strings.Contains(a.review.Prompt, "0123456789ab") || !strings.Contains(a.review.Instructions, "Be kind") || strings.Contains(a.review.Prompt, "wrap this error") {
				t.Errorf("the reviewer was told:\n%s\n%s", a.review.Instructions, a.review.Prompt)
			}
			if status, _ := git(context.Background(), dir, "status", "--porcelain"); status != "" {
				t.Errorf("the project was changed:\n%s", status)
			}
		})
	}
}

func sample(t *testing.T) (dir, commit string) {
	t.Helper()
	dir = t.TempDir()
	for name, text := range map[string]string{"a.go": "one\ntwo\n", "AGENTS.md": "Be kind\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=k", "-c", "user.email=k@example.com", "commit", "-qm", "start"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%s", out)
		}
	}
	commit, err := git(context.Background(), dir, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	return dir, commit
}

func TestAShallowCloneIsEnough(t *testing.T) {
	origin, old := sample(t)
	for _, args := range [][]string{{"-c", "user.name=k", "-c", "user.email=k@example.com", "commit", "-q", "--allow-empty", "-m", "later"}, {"config", "uploadpack.allowAnySHA1InWant", "true"}} {
		if _, err := git(context.Background(), origin, args...); err != nil {
			t.Fatal(err)
		}
	}
	clone := filepath.Join(t.TempDir(), "clone")
	if _, err := git(context.Background(), origin, "clone", "-q", "--depth", "1", "file://"+origin, clone); err != nil {
		t.Fatal(err)
	}
	commits, err := newStore(context.Background(), clone, "file://"+origin)
	if err != nil {
		t.Fatal(err)
	}
	defer commits.remove()
	if err := commits.fetch(context.Background(), old); err != nil {
		t.Error(err)
	}
}
