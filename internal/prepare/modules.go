package prepare

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"

	"github.com/tunnel49/loom/internal/definition"
)

// modules puts the Go modules that the code in commit needs in the folder vendor beside each go.mod
// that d opens, where Go finds them with no network. They come from proxy, or from Go's own proxy when
// that is empty, never from a module's own server, and Go checks them against go.sum.
func modules(commit string, d definition.Definition, proxy string) error {
	var mods []string // the folders of the go.mod files d opens, relative to commit, slash-separated
	err := filepath.WalkDir(commit, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			if n := e.Name(); n == "vendor" || n == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if e.Name() != "go.mod" || !e.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(commit, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.Readable(rel) || d.Writable(rel) {
			mods = append(mods, path.Dir(rel))
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(mods) == 0 {
		return nil
	}
	if proxy == "" {
		proxy = "https://proxy.golang.org"
	}
	for _, dir := range mods {
		cmd := exec.Command("go", "mod", "vendor")
		cmd.Dir = filepath.Join(commit, filepath.FromSlash(dir))
		cmd.Env = append(os.Environ(), "GOPROXY="+proxy, "GOTOOLCHAIN=local")
		if out, err := cmd.CombinedOutput(); err != nil {
			where := ""
			if dir != "." {
				where = " in " + dir + "/"
			}
			return fmt.Errorf("prepare: getting the commit's Go modules%s: go mod vendor: %w\n%s", where, err, bytes.TrimSpace(out))
		}
	}
	return nil
}
