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

// GiveTo returns the function Build hands writable files and folders to the agent with: it
// makes them belong to the agent's user and group (which needs root, as the sandbox job has).
func GiveTo(uid, gid int) func(path string) error {
	return func(path string) error { return os.Chown(path, uid, gid) }
}

// Build copies the files of the checkout src that d opens into dst, at their repository paths.
// Every file is mode 644 and belongs to the caller, so the agent, another user, can read but not
// change it; Build hands writable files (where both lists match, writable wins) and their folders
// to the agent with giveToAgent. Every other file is left out, name included, and so are links,
// special files and secret-bearing files, whatever d says.
func Build(src, dst string, giveToAgent func(path string) error, d definition.Definition) error {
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
			return nil // the builder's: the agent can read it, not change it
		}
		// The agent's, with its folder, so it can change the file and add files beside it.
		for _, p := range []string{out, filepath.Dir(out)} {
			if err := giveToAgent(p); err != nil {
				return err
			}
		}
		return nil
	})
}
