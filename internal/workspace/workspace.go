// Package workspace builds the agent's workspace: a copy of a checkout holding only the files
// its sandbox definition makes readable or writable (docs/sandbox.md, "Files: permissions and
// policy").
package workspace

import (
	"archive/tar"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
)

// Secret reports whether a file name is one that the workspace never holds, as secret does.
func Secret(name string) bool { return secret(name) }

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
// Files belong to the caller and its group. Readable ones are mode 644, or 755 if executable in src;
// writable ones (where both lists match, writable wins) are also writable by the group, which the
// agent, another user, is given (docker run --group-add), so it can change them, and add files beside
// those that d doesn't open by their name. A folder that d makes writable is writable too, whatever
// it holds, so the agent can add folders there, and delete and rename files and folders: such a
// folder is not sticky, any other with a writable file in it is. Every other file is left out, name included, and so
// are links, special files and secret-bearing files, whatever d says.
func Build(src, dst string, d definition.Definition) error { //nolint:gocognit // older than the limit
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
		info, err := e.Info()
		if err != nil {
			return err
		}
		executable := info.Mode() & 0o111
		out := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(out, data, 0o644|executable); err != nil {
			return err
		}
		if !writable {
			return nil
		}
		if err := os.Chmod(out, 0o664|executable); err != nil {
			return err
		}
		if !d.WritableBeside(repoPath) {
			return nil
		}
		// Its folder is writable by the group too, so the agent can add files beside it, and its
		// setgid bit gives what is made in it the folder's group. A folder that the definition opens
		// whole has no sticky bit, so the agent can delete and rename what is in it; any other keeps
		// it, so the agent can't remove the files beside the ones it may write.
		if err := os.Chmod(filepath.Dir(out), shared(d, path.Dir(repoPath))); err != nil {
			return err
		}
		for folder := path.Dir(path.Dir(repoPath)); folder != "." && d.WritableFolder(folder); folder = path.Dir(folder) {
			if err := os.Chmod(filepath.Join(dst, filepath.FromSlash(folder)), shared(d, folder)); err != nil {
				return err
			}
		}
		return nil
	})
}

// shared is the mode of a folder the agent can write in, at a repository path: group-writable and
// setgid, and sticky unless the definition makes the whole folder writable.
func shared(d definition.Definition, folder string) os.FileMode {
	mode := 0o775 | os.ModeSetgid
	if !d.WritableFolder(folder) {
		mode |= os.ModeSticky
	}
	return mode
}

// Pack writes the checkout src to w as a tar archive of its regular files at their repository
// paths, with git's modes (644, or 755 for an executable), for the act job to unpack. .git,
// links, special files and secret-bearing files are left out, as Build leaves them out. Entries
// carry no owner and no time, so the same tree always gives the same bytes.
func Pack(src string, w io.Writer) error {
	tw := tar.NewWriter(w)
	err := filepath.WalkDir(src, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() && e.Name() == ".git" {
			return filepath.SkipDir
		}
		if !e.Type().IsRegular() || secret(e.Name()) {
			return nil
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		mode := int64(0o644)
		if info.Mode()&0o111 != 0 {
			mode = 0o755
		}
		if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: filepath.ToSlash(rel), Mode: mode, Size: info.Size()}); err != nil {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(tw, f)
		return err
	})
	if err != nil {
		return err
	}
	return tw.Close()
}

// Unpack writes the files of an archive that Pack made into the folder dst, at their repository
// paths and with their modes. Nothing is written outside dst.
func Unpack(r io.Reader, dst string) error {
	root, err := os.OpenRoot(dst)
	if err != nil {
		return err
	}
	defer root.Close()
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := root.MkdirAll(path.Dir(h.Name), 0o755); err != nil {
			return err
		}
		f, err := root.OpenFile(h.Name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, h.FileInfo().Mode().Perm())
		if err != nil {
			return err
		}
		if _, err := io.Copy(f, tr); err != nil {
			f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
	}
}
