package finalize

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/testhook"
)

// TestsFile is where the first run leaves the result of the step implement's tests, decrypted, in RUNNER_TEMP, for the second run
// that pushes the commit, like ReportFile. It isn't read there: that run reads it when it makes the commit's message.
const TestsFile = "tests-result.json"

// keptTests is what TestsFile holds: the result as the act job handed it on, and whether the first run archived the Change after the
// tests ran.
type keptTests struct {
	Result   string `json:"result"`
	Archived bool   `json:"archived"`
	// Unreadable is why the result couldn't be decrypted, if it couldn't: the second run says so in its log.
	Unreadable string `json:"unreadable,omitempty"`
}

// keepTests decrypts the result of the tests, if the step is implement and the act job handed one on, into RUNNER_TEMP, and
// removes what an earlier use of the folder left. A result that can't be decrypted or read is found out when the commit is made.
func keepTests(getenv func(string) string, archived bool) error {
	path := filepath.Join(getenv("RUNNER_TEMP"), TestsFile)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if getenv("STEP") != definition.Implement {
		return nil
	}
	if _, err := os.Stat(filepath.Join(getenv("ARTIFACT_DIR"), "tests.sealed")); err != nil {
		return nil // no result was handed on
	}
	var keep keptTests
	if data, err := open(getenv, "tests"); err != nil {
		// A result is optional, the finished build isn't: the second run says why the message is the title alone.
		keep = keptTests{Unreadable: err.Error()}
	} else {
		keep = keptTests{Result: string(data), Archived: archived}
	}
	kept, _ := json.Marshal(keep) // two strings and a boolean
	return os.WriteFile(path, kept, 0o600)
}

// commitMessage gives the message of the commit that is pushed for the step implement: the title, and after it the result of the tests that
// the first run left, with the ID of tree, the commit's own, and whether the Change was archived after them. A run without a result, has the title alone. When there is a result that can't be read, it has the title alone, and says why.
func commitMessage(getenv func(string) string, title, tree string) (string, error) {
	data, err := os.ReadFile(filepath.Join(getenv("RUNNER_TEMP"), TestsFile))
	if errors.Is(err, os.ErrNotExist) {
		return title, nil
	}
	result, archived, err := readKept(data, err)
	if err != nil {
		return title, fmt.Errorf("finalize: the result of the tests couldn't be read, so the commit's message is the title alone: %w", err)
	}
	block := testhook.Message(result, tree, archived)
	if block == "" {
		return title, nil
	}
	return strings.TrimRight(title, "\n") + "\n\n" + block, nil
}

// readKept reads what keepTests left in TestsFile, as ReadFile gave it: the result, and whether the Change was archived after it.
func readKept(data []byte, err error) (testhook.Result, bool, error) {
	if err != nil {
		return testhook.Result{}, false, err
	}
	var kept keptTests
	if err := json.Unmarshal(data, &kept); err != nil {
		return testhook.Result{}, false, err
	}
	if kept.Unreadable != "" {
		return testhook.Result{}, false, errors.New(kept.Unreadable)
	}
	result, err := testhook.Parse([]byte(kept.Result))
	return result, kept.Archived, err
}
