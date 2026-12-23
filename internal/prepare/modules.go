package prepare

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/tunnel49/loom/internal/definition"
)

// modules puts the Go modules that the code in commit needs in its folder vendor, where Go finds them
// with no network, when d opens the go.mod in its root. They come from proxy, or from Go's own proxy when
// that is empty, never from a module's own server, and Go checks them against go.sum.
func modules(commit string, d definition.Definition, proxy string) error {
	if !d.Readable("go.mod") && !d.Writable("go.mod") {
		return nil
	}
	if _, err := os.Stat(filepath.Join(commit, "go.mod")); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	if proxy == "" {
		proxy = "https://proxy.golang.org"
	}
	cmd := exec.Command("go", "mod", "vendor")
	cmd.Dir = commit
	cmd.Env = append(os.Environ(), "GOPROXY="+proxy, "GOTOOLCHAIN=local")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("prepare: getting the commit's Go modules: go mod vendor: %w\n%s", err, bytes.TrimSpace(out))
	}
	return nil
}
