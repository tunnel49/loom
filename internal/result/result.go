// Package result checks an agent step's patch against its definition in finalize, on the result
// of applying it to finalize's own checkout of the step's commit (docs/sandbox.md, "Finalize
// decides on the result, not on the patch text"; spec step-result).
package result

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/findings"
)

// Result is what checking a patch found.
type Result struct {
	// Changed lists the added, changed or deleted paths.
	Changed []string
	// Outside lists those of them the policy doesn't allow.
	Outside []string
	// Refused is git's reason when it refuses to apply the patch, such as a write through a
	// link; nothing else is checked then.
	Refused string
}

// Passed reports whether the patch may be pushed: it changes something, all of it allowed.
func (r Result) Passed() bool { return len(r.Changed) > 0 && len(r.Outside) == 0 && r.Refused == "" }

// git runs git in the checkout, reading no configuration but the checkout's and this call's,
// with no hook and no attribute. Attributes are read from git's empty tree, never from the checkout
// or the patch, so no filter or other conversion runs.
func git(checkout string, stdin []byte, args ...string) ([]byte, error) {
	return gitWith(checkout, nil, stdin, args...)
}

// gitWith is git with more in its environment.
func gitWith(checkout string, env []string, stdin []byte, args ...string) ([]byte, error) {
	// Its name depends on the repository's object format, SHA-1 or SHA-256.
	emptyTree, err := run(checkout, nil, nil, "hash-object", "-t", "tree", "--stdin")
	if err != nil {
		return nil, fmt.Errorf("git hash-object: %w", err)
	}
	out, err := run(checkout, env, stdin, append([]string{"--attr-source=" + strings.TrimSpace(string(emptyTree)),
		"-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false"}, args...)...)
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out, nil
}

// run runs git in the checkout, reading no configuration but the checkout's, with env added to the
// little that is in its environment.
func run(checkout string, env []string, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", checkout}, args...)...)
	cmd.Env = append([]string{"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "HOME=/nonexistent",
		"PATH=" + os.Getenv("PATH")}, env...)
	cmd.Stdin = bytes.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, stderr.String())
	}
	return out, nil
}

// changed gives the paths that differ between the checkout's index and the step's commit.
func changed(checkout string) ([]string, error) {
	out, err := git(checkout, nil, "diff", "--cached", "--name-only", "--no-renames", "-z", "HEAD")
	if err != nil || len(out) == 0 {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"), nil
}

// Check applies the patch to the index of the checkout of the step's commit, never writing its
// working tree, and checks the paths the result changed, never the patch's headers.
func Check(d definition.Definition, checkout string, patch []byte) (Result, error) {
	if len(patch) == 0 { // git would refuse it as no patch at all
		return Result{}, nil
	}
	// First without the patch, so that what is wrong with git or the checkout isn't blamed on the patch.
	if _, err := changed(checkout); err != nil {
		return Result{}, err
	}
	if _, err := git(checkout, patch, "apply", "--cached", "--binary", "-"); err != nil {
		return Result{Refused: err.Error()}, nil
	}
	paths, err := changed(checkout)
	if err != nil {
		return Result{}, err
	}
	r := Result{Changed: paths}
	for _, p := range paths {
		if !d.Allowed(p) {
			r.Outside = append(r.Outside, p)
		}
	}
	return r, nil
}

// Lines gives the lines of the changed files that match patterns, as they are in the step's commit and as they are in
// the index Check left, by path. A file that isn't there is left out. The content is read from git's blobs, never
// from the file system, so a link is its target's text.
func Lines(checkout string, patterns []string, changed []string) (before, after map[string][]string, err error) {
	read := func(listing []byte, field func(entry string) (mode, oid string)) (map[string][]string, error) {
		blobs := map[string]string{}
		for _, e := range strings.Split(string(listing), "\x00") {
			meta, p, ok := strings.Cut(e, "\t")
			if !ok {
				continue
			}
			if mode, oid := field(meta); mode != "160000" {
				blobs[p] = oid
			}
		}
		lines := map[string][]string{}
		for _, p := range changed {
			oid, ok := blobs[p]
			if !ok || !definition.Matches(patterns, p) {
				continue
			}
			text, err := git(checkout, nil, "cat-file", "blob", oid)
			if err != nil {
				return nil, err
			}
			lines[p] = splitLines(string(text))
		}
		return lines, nil
	}
	tree, err := git(checkout, nil, "ls-tree", "-r", "-z", "HEAD")
	if err != nil {
		return nil, nil, err
	}
	if before, err = read(tree, func(m string) (string, string) {
		f := strings.Fields(m) // mode type oid
		return f[0], f[2]
	}); err != nil {
		return nil, nil, err
	}
	index, err := git(checkout, nil, "ls-files", "-s", "-z")
	if err != nil {
		return nil, nil, err
	}
	after, err = read(index, func(m string) (string, string) {
		f := strings.Fields(m) // mode oid stage
		return f[0], f[1]
	})
	return before, after, err
}

// splitLines splits text at line feeds. A text that ends in one has an empty last line, so that losing it shows.
func splitLines(text string) []string { return strings.Split(text, "\n") }

// OneChange checks that all the paths are in the folder of one OpenSpec change, directly under openspec/changes/, and
// not in the archive there: it is what a proposal's patch may change.
func OneChange(paths []string) error {
	var names []string
	for _, p := range paths {
		rest, ok := strings.CutPrefix(p, "openspec/changes/")
		name, _, inFolder := strings.Cut(rest, "/")
		switch {
		case !ok || !inFolder || !definition.ChangeName.MatchString(name):
			return fmt.Errorf("a proposal may only change files in the folder of one change, directly under openspec/changes/, and %q isn't in one", p)
		case name == "archive":
			return fmt.Errorf("a proposal may not change the archive of earlier changes: %q", p)
		case !slices.Contains(names, name):
			names = append(names, name)
		}
	}
	if len(names) > 1 {
		slices.Sort(names)
		return fmt.Errorf("a proposal holds one change, and this patch changes %d: %s", len(names), strings.Join(names, ", "))
	}
	return nil
}

// Remote is a repository to push to.
type Remote struct {
	URL string
	// Token is the GitHub token to push with; empty for a repository that asks for none.
	Token string
}

// Commit is what a commit says beside its changes. Its author is its committer too.
type Commit struct{ Name, Email, Message string }

// Push commits the checkout's index, as Check left it, on top of the step's commit and pushes
// it to the step's branch on remote, never forced, so the branch only moves forward from the
// step's commit. The commit's modes come from git's index, never from the sandbox. It gives the ID of
// the commit it pushed.
func Push(checkout string, remote Remote, branch string, c Commit) (string, error) {
	tree, err := git(checkout, nil, "write-tree")
	if err != nil {
		return "", err
	}
	made, err := git(checkout, []byte(c.Message), "-c", "user.name="+c.Name, "-c",
		"user.email="+c.Email, "commit-tree", strings.TrimSpace(string(tree)), "-p", "HEAD")
	if err != nil {
		return "", err
	}
	commit := strings.TrimSpace(string(made))
	push := []string{"push", "--quiet", remote.URL, commit + ":refs/heads/" + branch}
	if remote.Token == "" {
		_, err = git(checkout, nil, push...)
		return commit, err
	}
	// In git's environment: a command line is there for every process to read.
	login := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + remote.Token))
	_, err = gitWith(checkout, []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=http.extraHeader",
		"GIT_CONFIG_VALUE_0=Authorization: Basic " + login}, nil, push...)
	return commit, err
}

// PullRequestBody writes the comment that shows the agent's report to a reader. The agent's report
// is the only text from the agent in it, inside a code fence longer than the longest run of
// backticks in the report, so the report can't close the fence and add live links, images,
// mentions or closing keywords.
func PullRequestBody(summary string) string {
	note := ""
	if len(summary) > SummaryLimit {
		cut := SummaryLimit
		for cut > 0 && !utf8.RuneStart(summary[cut]) {
			cut--
		}
		summary = summary[:cut]
		note = fmt.Sprintf("\n(The report was cut at %d bytes.)\n", SummaryLimit)
	}
	fence := strings.Repeat("`", max(3, longestRun(summary, '`')+1))
	return "The report of the agent that made this pull request, in its own words and shown as written:\n" + fence + "text\n" + summary + "\n" + fence + "\n" + note
}

// SummaryLimit is the most bytes of the agent's report the comment holds.
const SummaryLimit = 16 << 10

// longestRun is the length of the longest run of c in s.
func longestRun(s string, c byte) int {
	longest, run := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == c {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}

// FindingsLimit is the most bytes of findings that a comment on a pull request holds.
const FindingsLimit = 16 << 10

// fenced shows text that an agent wrote in a code fence longer than the longest run of backticks in it, so it can't close
// the fence and add live links, images, mentions or closing keywords. Past FindingsLimit bytes it is cut after a whole
// character, and the note says where all of it is.
func fenced(intro, text, run string, what string) string {
	note := ""
	if len(text) > FindingsLimit {
		cut := FindingsLimit
		for cut > 0 && !utf8.RuneStart(text[cut]) {
			cut--
		}
		text = text[:cut]
		note = fmt.Sprintf("\n(%s were cut at %d bytes. All of them are on the [run's page](%s).)\n", what, FindingsLimit, run)
	}
	fence := strings.Repeat("`", max(3, longestRun(text, '`')+1))
	return intro + fence + "text\n" + text + "\n" + fence + "\n" + note
}

// FindingThread is the body of the review thread for one finding that weighs block or soon. step is the reviewer,
// run the address of the review's run.
func FindingThread(step, run string, f findings.Finding) string {
	intro := fmt.Sprintf("The review by `%s` ([run](%s)) found this, which weighs %s, in the agent's own words and shown as written:\n", step, run, f.Weight)
	return fenced(intro, f.Place+"\n"+f.Problem, run, "The finding was")
}

// FindingsComment is the body of the comment that tells a pull request of a review. step is the reviewer, definition
// the address of its definition as the review ran with it, run the address of the review's run. threaded says for each
// of found whether it got a thread, and may be shorter than found. It holds the place and text of the findings that
// weigh block or soon and got no thread, which an agent wrote, in a code fence they can't close.
func FindingsComment(step, definition, run string, found []findings.Finding, threaded []bool) string {
	count := findings.CountOf(found)
	if len(found) == 0 {
		return fmt.Sprintf("The review by [`%s`](%s) of this pull request's newest commit ([run](%s)) found nothing.\n", step, definition, run)
	}
	head := fmt.Sprintf("The review by [`%s`](%s) of this pull request's newest commit ([run](%s)) found %d block, %d soon and %d note.\n",
		step, definition, run, count.Block, count.Soon, count.Note)
	var text strings.Builder
	threads := 0
	for i, f := range found {
		if i < len(threaded) && threaded[i] {
			threads++
		} else if f.Weight != "note" {
			fmt.Fprintf(&text, "%s: %s\n%s\n\n", f.Weight, f.Place, f.Problem)
		}
	}
	if threads > 0 {
		head += fmt.Sprintf("%d of them are threads on this pull request.\n", threads)
	}
	shown := strings.TrimRight(text.String(), "\n")
	if shown == "" {
		if threads == 0 {
			head += "None of them weighs block or soon.\n"
		}
		return head
	}
	return fenced(head+"The findings that weigh block or soon and got no thread, in the agent's own words and shown as written:\n", shown, run, "The findings")
}

// Staged gives the paths that the checkout's index changes from the step's commit.
func Staged(checkout string) ([]string, error) { return changed(checkout) }

// Indexed gives the paths of the files that the checkout's index has under folder.
func Indexed(checkout, folder string) ([]string, error) {
	out, err := git(checkout, nil, "ls-files", "-z", "--", folder+"/")
	if err != nil || len(out) == 0 {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"), nil
}

// Entry is a file to put in the index, at its repository path.
type Entry struct {
	Path       string
	Data       []byte
	Executable bool
}

// Restage takes the paths in gone out of the checkout's index, and puts the entries in, whatever the index has there. The
// working tree is not written. It gives every failure of git, joined.
func Restage(checkout string, put []Entry, gone []string) error {
	var errs []error
	for _, p := range gone {
		_, err := git(checkout, nil, "update-index", "--force-remove", "--", p)
		errs = append(errs, err)
	}
	for _, e := range put {
		mode := "100644"
		if e.Executable {
			mode = "100755"
		}
		oid, hashErr := git(checkout, e.Data, "hash-object", "-w", "--stdin")
		_, err := git(checkout, nil, "update-index", "--add", "--replace", "--cacheinfo", mode+","+strings.TrimSpace(string(oid))+","+e.Path)
		errs = append(errs, hashErr, err)
	}
	return errors.Join(errs...)
}
