package finalize

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/prtext"
)

// TextsFile is where the first run leaves the title, the What and the Why of the pull request, decrypted and checked, in
// RUNNER_TEMP, for the second run, like ReportFile.
const TextsFile = "pull-request-texts.json"

// keepTexts decrypts the texts for the pull request, if d asks for them, into RUNNER_TEMP, and fails, saying what is
// wrong, if they are missing or can't be used. It runs once the patch has passed: a patch that changes nothing is
// said so first. Otherwise it removes what an earlier use of the folder left.
func keepTexts(getenv func(string) string, d definition.Definition) error {
	path := filepath.Join(getenv("RUNNER_TEMP"), TextsFile)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if !d.PullRequest {
		return nil
	}
	if _, err := os.Stat(filepath.Join(getenv("ARTIFACT_DIR"), "texts.sealed")); errors.Is(err, os.ErrNotExist) {
		return prtext.Missing()
	} else if err != nil {
		return err
	}
	data, err := open(getenv, "texts")
	if err != nil {
		return err
	}
	texts, err := prtext.ParseTexts(data)
	if err != nil {
		return err
	}
	if _, err := prtext.Prepare(texts); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// readyTexts gives the texts for the pull request of step, which the first run left. A step that has none gets none.
func readyTexts(getenv func(string) string) (*prtext.Ready, error) {
	if step := getenv("STEP"); step != definition.Propose && step != definition.Record {
		return nil, nil
	}
	data, err := os.ReadFile(filepath.Join(getenv("RUNNER_TEMP"), TextsFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, prtext.Missing()
	}
	if err != nil {
		return nil, err
	}
	var texts prtext.Texts
	if texts, err = prtext.ParseTexts(data); err != nil {
		return nil, err
	}
	ready, err := prtext.Prepare(texts)
	if err != nil {
		return nil, err
	}
	return &ready, nil
}
