package finalize

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/tunnel49/loom/internal/definition"
)

// NotArchivedFile is where the first run leaves why the built change isn't archived, in RUNNER_TEMP, for the second
// run that opens the pull request. It holds no link and no closing keyword (defang).
const NotArchivedFile = "not-archived.md"

// changeName is what a change's name looks like: it is a folder's name in openspec/changes, and an argument.
var changeName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// unticked finds a task of a task list that isn't ticked.
var unticked = regexp.MustCompile(`^\s*[-*+]\s+\[ \]\s*(.*)$`)

// reference finds the number of an issue or pull request after a #.
var reference = regexp.MustCompile(`#(\d)`)

// notArchivedLimit is the most bytes of the reason that the pull request holds.
const notArchivedLimit = 4 << 10

// today gives the day in UTC that an archived change's folder is named by. It is a variable for the tests.
var today = func() string { return time.Now().UTC().Format("2006-01-02") }

// refusal is why a change can't be merged and archived, as opposed to an error of the job's.
type refusal struct{ error }

// mergeAndArchive merges the change into the specs in the folder openspec of work and moves it to the archive. It
// changes nothing when it refuses the change.
//
//nolint:staticcheck // whole sentences, which the pull request shows
func mergeAndArchive(work, name, day string) error {
	changes := filepath.Join(work, "openspec", "changes")
	target := filepath.Join(changes, "archive", day+"-"+name)
	if _, err := os.Lstat(target); err == nil {
		return refusal{fmt.Errorf("the archive has the folder %s-%s already.", day, name)}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(changes, name, "specs"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	merged := map[string]string{}
	for _, e := range entries {
		if !e.IsDir() || !changeName.MatchString(e.Name()) {
			return refusal{fmt.Errorf("%s under specs isn't the folder of a spec.", e.Name())}
		}
		partPath := filepath.Join(changes, name, "specs", e.Name(), "spec.md")
		part, err := readRegular(partPath)
		if errors.Is(err, os.ErrNotExist) {
			return refusal{fmt.Errorf("the spec %s: the change's part has no spec.md.", e.Name())}
		} else if err != nil {
			return err
		}
		specPath := filepath.Join(work, "openspec", "specs", e.Name(), "spec.md")
		spec, err := readRegular(specPath)
		exists := err == nil
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		text, err := mergePart(e.Name(), string(spec), exists, string(part))
		if err != nil {
			return refusal{err}
		}
		merged[specPath] = text
	}
	for path, text := range merged {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.Rename(filepath.Join(changes, name), target)
}

// readRegular reads a file that isn't a link, since a link in the checkout could lead out of it.
//
//nolint:staticcheck // whole sentences, which the pull request shows
func readRegular(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, refusal{fmt.Errorf("%s isn't a regular file.", filepath.Base(filepath.Dir(path)))}
	}
	return os.ReadFile(path)
}

// archiveBuilt archives the change that the step built, if there is one, in the index of the checkout. It sets archived
// when it did, and gives why it isn't archived, when it isn't: empty when it is, or when there is nothing to archive. Only an error that
// has nothing to do with the change fails the job.
func archiveBuilt(getenv func(string) string, archived *bool) (notArchived string, err error) {
	name, err := changeBuilt(getenv)
	if err != nil || name == "" || getenv("STEP") == definition.Propose || getenv("STEP") == definition.Record {
		return "", err
	}
	if !changeName.MatchString(name) {
		return "The change's name isn't a name that a change has, so it isn't archived.", nil
	}
	checkout := getenv("COMMIT_DIR")
	tasks := "openspec/changes/" + name + "/tasks.md"
	listed, err := gitOut(checkout, nil, "ls-files", "-z", "--", "openspec/changes/"+name)
	if err != nil {
		return "", err
	}
	if len(listed) == 0 {
		// The commit holds the change in the archive, or not at all: it stays as it is.
		return "", nil
	}
	data, err := gitOut(checkout, nil, "cat-file", "blob", ":"+tasks)
	if err != nil {
		return fmt.Sprintf("The change %s isn't archived: it has no task list.", name), nil
	}
	var open []string
	for line := range strings.Lines(string(data)) {
		if m := unticked.FindStringSubmatch(strings.TrimRight(line, "\r\n")); m != nil {
			open = append(open, "- [ ] "+m[1])
		}
	}
	if len(open) > 0 {
		return fmt.Sprintf("The change %s isn't archived: %d of its tasks aren't ticked:\n%s", name, len(open), strings.Join(open, "\n")), nil
	}
	work, err := os.MkdirTemp("", "archive-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	// The index holds the patch's changes; the working tree doesn't.
	files, err := gitOut(checkout, nil, "ls-files", "-z", "--", "openspec")
	if err != nil {
		return "", err
	}
	if _, err := gitOut(checkout, files, "checkout-index", "-z", "--stdin", "--prefix="+work+string(filepath.Separator)); err != nil {
		return "", err
	}
	if err := mergeAndArchive(work, name, today()); err != nil {
		var refused refusal
		if errors.As(err, &refused) {
			return fmt.Sprintf("The change %s isn't archived: %v", name, err), nil
		}
		return "", err
	}
	if _, err := gitOut(checkout, nil, "--work-tree="+work, "add", "--all", "--", "openspec"); err != nil {
		return "", err
	}
	*archived = true
	return "", nil
}

// changeBuilt gives the name of the change that the step's issue names, which prepare handed on, or empty.
func changeBuilt(getenv func(string) string) (string, error) {
	if _, err := os.Stat(filepath.Join(getenv("ARTIFACT_DIR"), "change.md.sealed")); errors.Is(err, os.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	name, err := open(getenv, "change.md")
	return strings.TrimSpace(string(name)), err
}

// keepNotArchived leaves why the change isn't archived in RUNNER_TEMP for the second run, or removes what an earlier
// use of the folder left.
func keepNotArchived(getenv func(string) string, why string) error {
	path := filepath.Join(getenv("RUNNER_TEMP"), NotArchivedFile)
	if why == "" {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	return os.WriteFile(path, []byte(defang(why)), 0o600)
}

// defang makes text, which an agent or a package may have written, one that links and closes nothing, in a
// description or on the run page: no reference with #, no mention, no address. It is cut at notArchivedLimit.
func defang(s string) string {
	if len(s) > notArchivedLimit {
		cut := notArchivedLimit
		for cut > 0 && s[cut]&0xC0 == 0x80 {
			cut--
		}
		s = s[:cut] + "\n(cut)"
	}
	s = strings.NewReplacer("@", "@\u200b", "://", ":\u200b//").Replace(s)
	return reference.ReplaceAllString(s, "#\u200b$1")
}

// notArchivedSection is what the description says when the change isn't archived, with the reason in a code fence
// that it can't close, or empty.
func notArchivedSection(getenv func(string) string) string {
	data, err := os.ReadFile(filepath.Join(getenv("RUNNER_TEMP"), NotArchivedFile))
	if err != nil || strings.TrimSpace(string(data)) == "" {
		return ""
	}
	text := strings.TrimSpace(string(data))
	fence := strings.Repeat("`", max(3, longestBackticks(text)+1))
	return "\n## Not archived\nThe change that this pull request builds wasn't archived when it was opened. Unless a later commit here archived it, a person does after the merge (docs/conventions.md). Why:\n" +
		fence + "text\n" + text + "\n" + fence + "\n"
}

func longestBackticks(s string) int {
	longest, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}

// gitOut runs git in dir with stdin and gives its output; its error holds git's message.
func gitOut(dir string, stdin []byte, args ...string) ([]byte, error) {
	// --work-tree is an option of git, not of its command.
	var opts []string
	for len(args) > 0 && strings.HasPrefix(args[0], "--work-tree=") {
		opts, args = append(opts, args[0]), args[1:]
	}
	cmd := exec.Command("git", append(append([]string{"-C", dir}, opts...), args...)...)
	cmd.Stdin = bytes.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}
