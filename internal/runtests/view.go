// Package runtests runs the agent's builds and tests over the whole tree, in a container of their
// own (docs/sandbox.md, "A build or test needs the whole repository").
package runtests

import (
	"io/fs"
	"os"
	"path/filepath"
)

// View builds the full view at dst, a folder that doesn't exist yet: a copy of the checkout with
// the agent's workspace copied over it, so the tests build the agent's current files with
// everything around them. Links are copied as links, never followed, and special files are left
// out. Everything is readable by anyone (folders 755, files 644, or 755 if executable), so the
// tests' user, who owns nothing in it, can read it.
func View(checkout, workspace, dst string) error {
	if err := os.Mkdir(dst, 0o755); err != nil {
		return err
	}
	if err := os.Chmod(dst, 0o755); err != nil { // whatever the umask
		return err
	}
	if err := copyOver(checkout, dst); err != nil {
		return err
	}
	return copyOver(workspace, dst)
}

// copyOver copies the tree src into dst, replacing what is there under the same names. A folder
// is made before anything in it, and whatever stood under its name (a file, a link) is removed
// first, so nothing is ever written through a link.
func copyOver(src, dst string) error { //nolint:gocognit // older than the limit
	return filepath.WalkDir(src, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil || rel == "." {
			return err
		}
		out := filepath.Join(dst, rel)
		existing, err := os.Lstat(out)
		switch {
		case err == nil && !(e.IsDir() && existing.IsDir()):
			if err := os.RemoveAll(out); err != nil {
				return err
			}
		case err != nil && !os.IsNotExist(err):
			return err
		}
		switch {
		case e.IsDir():
			if existing != nil && existing.IsDir() {
				return nil
			}
			if err := os.Mkdir(out, 0o755); err != nil {
				return err
			}
			return os.Chmod(out, 0o755)
		case e.Type()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(target, out)
		case e.Type().IsRegular():
			info, err := e.Info()
			if err != nil {
				return err
			}
			mode := fs.FileMode(0o644)
			if info.Mode()&0o111 != 0 {
				mode = 0o755
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if err := os.WriteFile(out, data, mode); err != nil {
				return err
			}
			return os.Chmod(out, mode)
		}
		return nil // special files never come in
	})
}
