// Package workspace builds the agent's workspace: a copy of a checkout holding only the files
// its sandbox definition makes readable or writable (docs/sandbox.md, "Files: permissions and
// policy").
package workspace

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
)

// secret reports whether a file name is one that holds secrets by convention: environment files
// and keys. They never come in, whatever the definition says.
func secret(name string) bool {
	name = strings.ToLower(name)
	for _, p := range []string{".env", ".env.*", "*.pem", "*.key", "*.p12", "*.pfx", "id_rsa*", "id_dsa*", "id_ecdsa*", "id_ed25519*"} {
		if ok, _ := path.Match(p, name); ok {
			return true
		}
	}
	return false
}

// Build copies the files of the checkout src that d opens into dst, at their repository paths.
// Files belong to the caller and its group. Readable ones are mode 644; writable ones (where both
// lists match, writable wins) are also writable by the group, which the agent, another user, is
// given (docker run --group-add), so it can change them and add files beside them. Every other
// file is left out, name included, and so are links, special files and secret-bearing
// files, whatever d says.
func Build(src, dst string, d definition.Definition) error {
	return filepath.WalkDir(src, func(p string, e fs.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return err // folders are made as their files need them; links and special files never come in
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		repoPath := filepath.ToSlash(rel)
		writable := d.Writable(repoPath)
		if secret(e.Name()) || !(writable || d.Readable(repoPath)) {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(out, data, 0o644); err != nil {
			return err
		}
		if !writable {
			return nil
		}
		// Writable by the group, and its folder too, so the agent can add files beside it; the
		// folder's sticky bit keeps the agent from deleting or renaming files it can't write.
		if err := os.Chmod(out, 0o664); err != nil {
			return err
		}
		return os.Chmod(filepath.Dir(out), 0o775|os.ModeSticky)
	})
}
